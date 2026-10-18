// Command scc-analytics-session is the versioned session compiler for the
// analysis track: one analysis spec on stdin, one SQL statement (plus its
// column list and its predicate holes) on stdout.
//
// # Where it sits
//
// D-36 #1 splits the runtime into two halves and puts the seam between them at
// a released program:
//
//	host (PHP)  routing · SRA · bind · execute · zero-fill · project
//	program     session spec ──▶ SQL + columns + slots   ← this command
//
// The host therefore never assembles SQL and never re-implements the compiler;
// it asks this program, which is built from the same packages `scc` is. That is
// what keeps one lowering for both the build path and the request path — a
// statement this program emits for a spec is byte-identical to the
// sql/<id>.<dialect>.sql the build would write for the same spec, because both
// go through analytics.Compile + analytics.GenerateArtifacts.
//
// # Why it lives under internal/analytics
//
// It is the track's own entry point, versioned with the track. `cmd/`'s
// programs are compiler-side tools with their own release cadence (agui-emit,
// decisionfmt, scc); this one exists to be invoked by a deployed host, and its
// contract (`analytics.SessionProtocolVersion`) is owned by the same package it
// serves.
//
// # Contract
//
//	stdin   {"version":"1","subject":"finance","dialect":"mysql","spec":{…}}
//	stdout  {"protocol_version":"1", …, "statement":{"query":…,"sql":…,"slots":[…]}}
//	        or {"error":{"code":…,"message":…,"diagnostics":[…],"rejected":[…]}}
//
// A refusal exits 2 and a clean answer exits 0, but the payload is what decides:
// the host reads `error` first, so a program that died after writing a refusal
// still reports the refusal rather than a transport fault.
//
// # Application loading
//
// The compile needs the application's resolved world (entities, field tiers,
// grants) — the same snapshot `scc analytics` builds. It is built here from
// --app, per invocation. That is the honest shape for a one-shot program: the
// alternative, rebuilding it from artifacts, would be a second implementation
// of the snapshot and the first place the request path could answer a question
// the business IR does not contain.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run is main with its world passed in, so a test can drive the whole program —
// argument parsing, app loading, target discovery, the compile and the JSON
// envelope — without spawning a process.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("scc-analytics-session", flag.ContinueOnError)
	flags.SetOutput(stderr)
	app := flags.String("app", "", "application directory (business.ir.yaml and its inputs)")
	templates := flags.String("templates", "templates", "templates root holding the target whose storage vocabulary spells the SQL")
	backend := flags.String("backend", "", "name of the backend target to spell the SQL against; required when the templates root declares more than one")

	if err := flags.Parse(args); err != nil {
		return 2
	}

	if *app == "" {
		return refuse(stderr, stdout, &analytics.SessionRefusal{
			Code:    analytics.SessionCodeInvalidRequest,
			Message: "usage: scc-analytics-session -app <dir> [-templates templates] [-backend name] < request.json",
		})
	}

	raw, err := io.ReadAll(stdin)
	if err != nil {
		return refuse(stderr, stdout, &analytics.SessionRefusal{
			Code:    analytics.SessionCodeInvalidRequest,
			Message: fmt.Sprintf("cannot read the request from stdin: %v", err),
		})
	}
	// The envelope is read with `spec` still RAW, because the spec must be
	// decoded by the SAME strict decoder the build path uses.
	//
	// json.Unmarshal ignores a key it does not know, so decoding the spec into
	// the typed Document here would let a session spec carry `metirc:` and be
	// answered as if the measure were absent — precisely the silent-drop
	// failure PROC-004 exists to prevent on analysis.yaml. YAML is a superset
	// of JSON, so handing the raw bytes to analytics.Decode keeps both paths on
	// one document type, including the custom shapes (a require's
	// `window: inherit` scalar) that have no JSON tags.
	var envelope struct {
		Version string          `json:"version"`
		Subject string          `json:"subject"`
		Dialect string          `json:"dialect"`
		Spec    json.RawMessage `json:"spec"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return refuse(stderr, stdout, &analytics.SessionRefusal{
			Code:    analytics.SessionCodeInvalidRequest,
			Message: fmt.Sprintf("the request is not a session request: %v", err),
		})
	}
	if len(envelope.Spec) == 0 || string(envelope.Spec) == "null" {
		return refuse(stderr, stdout, &analytics.SessionRefusal{
			Code:    analytics.SessionCodeInvalidRequest,
			Message: "the request must carry a session spec under `spec`",
		})
	}

	doc, diags := analytics.Decode(envelope.Spec, "session spec")
	if len(diags) > 0 {
		return refuse(stderr, stdout, &analytics.SessionRefusal{
			Code:        specDecodeCode(diags),
			Message:     "the session spec did not decode",
			Diagnostics: diags,
		})
	}

	req := analytics.SessionRequest{
		Version: envelope.Version,
		Subject: envelope.Subject,
		Dialect: envelope.Dialect,
		Spec:    doc,
	}

	snap, refusal := loadSnapshot(*app)
	if refusal != nil {
		return refuse(stderr, stdout, refusal)
	}
	vocab, refusal := loadVocabulary(*templates, *backend)
	if refusal != nil {
		return refuse(stderr, stdout, refusal)
	}

	result, refusal := analytics.CompileSession(&req, snap, vocab)
	if refusal != nil {
		return refuse(stderr, stdout, refusal)
	}
	return emit(stderr, stdout, result)
}

// specDecodeCode maps the strict decoder's diagnostics onto the session
// refusal codes.
//
// A version outside the closed set is the caller's "fix the version" problem
// and a typo'd key is the caller's "fix the document" problem; collapsing both
// into one code would make the difference invisible in a client's logs.
func specDecodeCode(diags []diagnostic.Diagnostic) string {
	for _, d := range diags {
		if d.Code == "PROC-001" {
			return analytics.SessionCodeSpecVersion
		}
	}
	return analytics.SessionCodeSpecInvalid
}

// loadSnapshot builds the analysis snapshot from the application's own front
// half — the same three steps cmd/scc's `analytics` command performs, kept
// here rather than exported so neither entry point can quietly diverge from the
// other's idea of what an application is.
//
// The input contract is populated explicitly: compile.Check leaves it nil (the
// v2 pipeline fills it), and a snapshot built without it sees every field as
// tier-unknown and therefore unreadable — an authorization pass that would
// refuse every query. That failure mode is documented at Snapshot's
// visibilityTiers; here it would look like a spec bug.
func loadSnapshot(appDir string) (*analytics.Snapshot, *analytics.SessionRefusal) {
	checked, err := compile.Check(appDir)
	if err != nil {
		return nil, &analytics.SessionRefusal{
			Code:    analytics.SessionCodeApp,
			Message: fmt.Sprintf("the application %q does not compile: %v", appDir, err),
		}
	}
	tables := bir.ValidateUnitTables(checked.Business, func(string, diagnostic.Severity, string, string) {})
	checked.Capability.InputContract = pass.BuildInputContract(checked.Business, tables)
	return analytics.NewSnapshotFromCompile(checked.Business, checked.Capability), nil
}

// loadVocabulary picks the target that spells the statement.
//
// The name is explicit when the tree holds several backends, because a program
// that picked "the first one that declares aggregates" would make the emitted
// SQL a function of directory contents: adding a template would silently change
// every answer, including the dialect spelling the host binds against.
func loadVocabulary(templatesDir, backend string) (analytics.SQLVocabulary, *analytics.SessionRefusal) {
	backs, err := render2.DiscoverBackends(templatesDir)
	if err != nil {
		return nil, &analytics.SessionRefusal{
			Code:    analytics.SessionCodeGenerate,
			Message: fmt.Sprintf("cannot discover backend targets under %s: %v", templatesDir, err),
		}
	}

	names := make([]string, 0, len(backs))
	for name := range backs {
		names = append(names, name)
	}
	sort.Strings(names)

	var tg *render2.Target
	switch {
	case backend != "":
		tg = backs[backend]
		if tg == nil {
			return nil, &analytics.SessionRefusal{
				Code: analytics.SessionCodeGenerate,
				Message: fmt.Sprintf("-backend %q is not a backend target under %s (have: %v)",
					backend, templatesDir, names),
			}
		}
	case len(backs) == 1:
		for _, only := range backs {
			tg = only
		}
	default:
		return nil, &analytics.SessionRefusal{
			Code: analytics.SessionCodeGenerate,
			Message: fmt.Sprintf("-backend is required: %s declares %d backend targets (%v)",
				templatesDir, len(names), names),
		}
	}

	if len(tg.Storage.Aggregates) == 0 {
		return nil, &analytics.SessionRefusal{
			Code: analytics.SessionCodeGenerate,
			Message: fmt.Sprintf("target %s declares no storage.aggregates, so it cannot spell a measure",
				tg.Name),
		}
	}
	return tg, nil
}

// emit writes the successful response and reports a clean exit.
func emit(stderr io.Writer, stdout io.Writer, result *analytics.SessionResult) int {
	body, err := json.Marshal(result)
	if err != nil {
		return refuse(stderr, stdout, &analytics.SessionRefusal{
			Code:    analytics.SessionCodeGenerate,
			Message: fmt.Sprintf("cannot encode the session answer: %v", err),
		})
	}
	if _, err := stdout.Write(append(body, '\n')); err != nil {
		fmt.Fprintf(stderr, "scc-analytics-session: write answer: %v\n", err)
		return 2
	}
	return 0
}

// refuse writes the refusal envelope and reports a failed exit.
//
// The exit code is for the supervisor, not the host: the host reads the
// envelope, so a refusal that arrived is never mistaken for a crash.
func refuse(stderr io.Writer, stdout io.Writer, refusal *analytics.SessionRefusal) int {
	fmt.Fprintf(stderr, "scc-analytics-session: %s\n", refusal)
	body, err := json.Marshal(struct {
		Error *analytics.SessionRefusal `json:"error"`
	}{Error: refusal})
	if err != nil {
		return 2
	}
	if _, err := stdout.Write(append(body, '\n')); err != nil {
		fmt.Fprintf(stderr, "scc-analytics-session: write refusal: %v\n", err)
	}
	return 2
}
