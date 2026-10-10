package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pass"
)

// runAnalytics implements `scc analytics <app> [-o out] [--subject role]`.
//
// The pipeline is the one the task fixes:
//
//	BIR ──compile.Check──▶ CapIR ──NewSnapshot──▶ snapshot
//	                                                 │
//	analysis.yaml ──Decode──▶ spec ─────────────────┴──▶ analysis IR
//
// The snapshot is the seam. The compile front half runs the normal pattern
// expansion, so the analysis track never re-derives a resolution rule, and the
// lowering below reads only the snapshot — it has no access to the BIR at all.
//
// Scope note (S7a-1): this emits the analysis IR and the authorization verdict.
// `sql/<id>.sql`, `catalog.json`, and the SKILL.md are S7a-2 — see
// reports/S7a-1.md §pending.
func runAnalytics(args []string) {
	input := "examples/crm"
	output := ""
	subject := ""

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-o", "--output":
			if i+1 >= len(args) {
				fatal("-o requires a path")
			}
			output = args[i+1]
			i++
		case "--subject":
			if i+1 >= len(args) {
				fatal("--subject requires a role")
			}
			subject = args[i+1]
			i++
		default:
			if strings.HasPrefix(args[i], "-") {
				fatal("unknown flag: %s", args[i])
			}
			input = args[i]
		}
	}

	// Front half: the ordinary compile check. Its diagnostics are the app's own
	// and are reported as-is, because an analysis spec cannot be judged against
	// an app that does not compile.
	checked, err := compile.Check(input)
	if checked != nil {
		printDiagnostics(os.Stdout, checked.Diagnostics)
	}
	if err != nil {
		fatal("compile front half failed for %s: %v", input, err)
	}

	// The input contract is the snapshot's only sanctioned source of field
	// visibility tiers (sensitive / write_only). `compile.Check` alone leaves it
	// nil — the v2 pipeline populates it — and a snapshot built without it would
	// see every field as unrestricted, silently disabling the whole
	// authorization pass. So it is built here, exactly as runV2 does it, rather
	// than depending on a stage this command does not run.
	//
	// This is the same Kernel-side construction the v2 lowering relies on
	// (S3-0 §7.1.2): derived from the BIR once, so the analysis lowering never
	// reads the BIR itself.
	tables := bir.ValidateUnitTables(checked.Business, func(string, diagnostic.Severity, string, string) {})
	checked.Capability.InputContract = pass.BuildInputContract(checked.Business, tables)

	specPath := filepath.Join(input, analytics.DefaultFilename)
	doc, diags, loadErr := analytics.Load(specPath)
	if loadErr != nil {
		fatal("%v", loadErr)
	}
	if len(diags) > 0 {
		printDiagnostics(os.Stdout, diags)
		fatal("invalid analysis spec %s", specPath)
	}

	if doc.App != "" && doc.App != checked.Business.App.Name {
		fatal("analysis spec is for app %q but %s declares %q",
			doc.App, input, checked.Business.App.Name)
	}

	snap := analytics.NewSnapshotFromCompile(checked.Business, checked.Capability)
	result := analytics.Compile(doc, snap, subject)

	if len(result.Diagnostics) > 0 {
		printDiagnostics(os.Stdout, result.Diagnostics)
	}

	// A refusal is a compile failure. Reporting the denial set before exiting is
	// deliberate: an author who names a forbidden field needs to know *which*
	// field and *why*, and a bare "invalid" would send them looking at the spec
	// instead of at the authorization rules.
	if len(result.Rejected) > 0 {
		fmt.Fprintf(os.Stderr, "authorization refused %d field(s) for subject %q:\n",
			len(result.Rejected), subject)
		for _, r := range result.Rejected {
			fmt.Fprintf(os.Stderr, "  %s.%s [%s]: %s\n", r.Entity, r.Field, r.Reason, r.Detail)
		}
	}
	if result.Failed() {
		os.Exit(1)
	}

	fmt.Printf("analytics %s → %s\n", input, checked.Business.App.Name)
	fmt.Printf("  subject: %s\n", subject)
	fmt.Printf("  queries: %d\n", len(result.IR.Queries))
	for _, q := range result.IR.Queries {
		fmt.Printf("    %s on %s: %d measure(s), %d key(s)\n",
			q.ID, q.Entity, len(q.Measure), len(q.Keys))
	}
	fmt.Printf("  authorized fields per query are carried in the IR\n")

	if output != "" {
		body, err := json.MarshalIndent(result.IR, "", "  ")
		if err != nil {
			fatal("cannot encode analysis IR: %v", err)
		}
		// Trailing newline so the artifact is a well-formed text file and two
		// runs differ only if their content differs.
		body = append(body, '\n')
		if err := os.MkdirAll(output, 0o755); err != nil {
			fatal("cannot create %s: %v", output, err)
		}
		path := filepath.Join(output, "analytics.ir.json")
		if err := os.WriteFile(path, body, 0o644); err != nil {
			fatal("cannot write %s: %v", path, err)
		}
		fmt.Printf("  wrote: %s\n", path)
	}
}
