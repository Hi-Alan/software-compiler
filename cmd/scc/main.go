package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/buildinfo"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/conformance"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"gopkg.in/yaml.v3"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "compile":
		input := "examples/crm"
		output := "output"
		templates := "templates"
		backend := "laravel"
		frontend := "vue-tdesign"
		pipeline := compile.PipelineV2
		args := os.Args[2:]
		for i := 0; i < len(args); i++ {
			switch args[i] {
			case "-o", "--output":
				if i+1 >= len(args) {
					fatal("-o requires a path")
				}
				output = args[i+1]
				i++
			case "-templates", "--templates":
				if i+1 >= len(args) {
					fatal("-templates requires a path")
				}
				templates = args[i+1]
				i++
			case "--backend":
				if i+1 >= len(args) {
					fatal("--backend requires a name")
				}
				backend = args[i+1]
				i++
			case "--frontend":
				if i+1 >= len(args) {
					fatal("--frontend requires a name")
				}
				frontend = args[i+1]
				i++
			// ⚠️ The usage text above once read "[--pipeline v1|v2]" and the
			// flag description once ended with "or v1 (full compile + render)".
			// Both asserted a second, selectable pipeline. Both are false: the
			// v1 pipeline was removed in the S3d batch B cutover (5a6c19b), and
			// compile.Run rejects every value but "v2" (internal/compile/
			// compile.go:84). The claim is recorded here rather than deleted, so
			// it is not re-invented (PROGRESS.md §5.8). Keeping it out of the
			// help output matters: a user skimming the Usage line reads the
			// spelling as authoritative.
			case "--pipeline":
				if i+1 >= len(args) {
					fatal("--pipeline requires a value")
				}
				pipeline = args[i+1]
				i++
			default:
				if strings.HasPrefix(args[i], "-") {
					fatal("unknown flag: %s", args[i])
				}
				input = args[i]
			}
		}
		res, err := compile.Run(compile.Options{
			InputDir:       input,
			OutputDir:      output,
			TemplatesDir:   templates,
			BackendTarget:  backend,
			FrontendTarget: frontend,
			Pipeline:       pipeline,
		})
		if err != nil {
			fatal("compile failed: %v", err)
		}
		fmt.Printf("compiled %s → %s\n", input, output)
		fmt.Printf("  entities:  %d\n", len(res.Business.Entities))
		fmt.Printf("  expanded:  %d\n", len(res.Capability.Entities))
		// The v2 pipeline (S3a-1) produces the .v2 Target IRs and renders
		// nothing, so the v1 IR fields are nil there and the summary reports
		// the lowered carriers instead.
		if res.BackendV2 != nil {
			fmt.Printf("  entities:  %d (v2 lowered)\n", len(res.BackendV2.Entities))
			fmt.Printf("  endpoints: %d (v2)\n", len(res.BackendV2.Endpoints))
			fmt.Printf("  pages:     %d (v2)\n", len(res.FrontendV2.Pages))
			if len(res.BackendV2.Pending) != 0 {
				fmt.Printf("  pending:   %d (v2)\n", len(res.BackendV2.Pending))
			}
		}
		printDiagnostics(os.Stdout, res.Diagnostics)
	case "validate":
		input := "examples/crm"
		if len(os.Args) > 3 {
			fatal("validate accepts at most one input directory")
		}
		if len(os.Args) == 3 {
			input = os.Args[2]
		}
		result, err := compile.Check(input)
		if result != nil {
			printDiagnostics(os.Stdout, result.Diagnostics)
		}
		if err != nil {
			fatal("invalid %s: %v", input, err)
		}
		fmt.Printf("valid %s\n", input)
		fmt.Printf("  entities: %d\n", len(result.Business.Entities))
		fmt.Printf("  expanded: %d\n", len(result.Capability.Entities))
	case "normalize":
		input, output := parseNormalizeArgs(os.Args[2:])
		result, err := compile.Normalize(input)
		if result != nil {
			printDiagnostics(os.Stderr, result.Diagnostics)
		}
		if err != nil {
			fatal("normalize failed for %s: %v", input, err)
		}
		body, err := yaml.Marshal(result.Business)
		if err != nil {
			fatal("marshal normalized Business IR: %v", err)
		}
		if output == "" || output == "-" {
			if _, err := os.Stdout.Write(body); err != nil {
				fatal("write normalized Business IR: %v", err)
			}
			break
		}
		if err := writeFileAtomic(output, body); err != nil {
			fatal("write normalized Business IR: %v", err)
		}
		fmt.Printf("normalized %s → %s\n", input, output)
	case "actions":
		// The Canonical Action Contract read-only view (RFC-0020 §4,
		// S5b-B): one YAML list of every derived contract, sorted by
		// (subject, name) — the deterministic reproduction the RFC's
		// acceptance asks for. No separate state: it re-runs Check.
		input := "examples/crm"
		if len(os.Args) > 3 {
			fatal("actions accepts at most one input directory")
		}
		if len(os.Args) == 3 {
			input = os.Args[2]
		}
		result, err := compile.Check(input)
		if result != nil {
			printDiagnostics(os.Stdout, result.Diagnostics)
		}
		if err != nil {
			fatal("actions view requires a valid compile: %v", err)
		}
		body, err := yaml.Marshal(actionContractView(result.Capability))
		if err != nil {
			fatal("marshal action contracts: %v", err)
		}
		if _, err := os.Stdout.Write(body); err != nil {
			fatal("write action contracts: %v", err)
		}
	case "analytics":
		runAnalytics(os.Args[2:])
	case "i18n":
		if len(os.Args) < 3 || os.Args[2] != "scaffold" {
			fatal("i18n accepts exactly one subcommand: scaffold [input-dir] [--locale tag]")
		}
		runI18N(os.Args[3:])
	case "codes":
		fmt.Print(diagnostic.CodeTable())
	case "version":
		fmt.Printf("scc %s\n", buildinfo.CompilerVersion)
		fmt.Printf("BM Spec %s, BIR %s\n", buildinfo.SpecVersion, buildinfo.BIRVersion)
		// The level is not a build fact. Printing it here as one was the
		// self-declaration the layered conformance model forbids.
		fmt.Printf("  conformance: `scc conformance` proves the level (default request: Level %d)\n",
			buildinfo.DefaultRequestedLevel)
	case "conformance":
		suiteDir, templatesDir, level, extensions := parseConformanceArgs(os.Args[2:])
		report, err := conformance.Run(conformance.Options{
			SuiteDir:     suiteDir,
			TemplatesDir: templatesDir,
			Level:        level,
			Extensions:   extensions,
		})
		if err != nil {
			fatal("conformance failed: %v", err)
		}
		if code := printConformanceReport(os.Stdout, report); code != 0 {
			os.Exit(code)
		}
	case "compile-editor-ui":
		out := "cmd/bm-editor/editor/dist"
		source := "examples/bm-editor-ui"
		args := os.Args[2:]
		for i := 0; i < len(args); i++ {
			switch args[i] {
			case "-o", "--output":
				if i+1 >= len(args) {
					fatal("-o requires a path")
				}
				out = args[i+1]
				i++
			case "--source":
				if i+1 >= len(args) {
					fatal("--source requires a path")
				}
				source = args[i+1]
				i++
			default:
				fatal("unknown compile-editor-ui flag: %s", args[i])
			}
		}
		if err := compileEditorUI(out, source); err != nil {
			fatal("compile-editor-ui: %v", err)
		}
	case "help", "-h", "--help":
		usage()
	default:
		fatal("unknown command: %s", os.Args[1])
	}
}

func usage() {
	backends := "laravel (v2)"
	frontends := "vue-tdesign (v2)"
	fmt.Fprintf(os.Stderr, `scc — Software Compiler CLI (MVP)

Usage:
  scc compile [input-dir] [-o output-dir] [-templates templates-dir]
              [--backend name] [--frontend name] [--pipeline v2]
  scc validate [input-dir]
  scc normalize [input-dir] [-o output-file]
  scc actions [input-dir]   (Canonical Action Contract view, RFC-0020)
  scc analytics [input-dir] [-o out] [--subject role] [-templates dir] [--backend name]
                  (analysis track: compile analysis.yaml against the
                  compiled CapIR snapshot; -o emits analytics.ir.json,
                  sql/<id>.<dialect>.sql per statement, and analytics.json;
                  the SQL is spelled by the named target's storage vocabulary)
  scc i18n scaffold [input-dir] [--locale tag]
                  (seed the input corpus i18n/<locale>.yaml once per declared
                  target locale; an existing file is never overwritten)
  scc compile-editor-ui [-o cmd/bm-editor/editor/dist] [--source examples/bm-editor-ui]
                  (compile the Web UI's own BIR/PS, then build and embed the Vue3 bundle)
  scc conformance [--suite path] [--templates path] [--level 1|2|all]
                  [--extension id]...  (ids: %s)
  scc codes
  scc version

Flags:
  --backend   Backend target (default: laravel; available: %s)
  --frontend  Frontend target (default: vue-tdesign; available: %s)
  --pipeline  Compiler pipeline: v2 (default; CapIR → internal/lower →
              internal/tir, writes *.ir.yaml artifacts and renders the
              requested targets via templates/* — laravel backend and
              vue-tdesign frontend). "v2" is the only accepted value;
              every other value is rejected.

Examples:
  scc compile examples/crm -o output
  scc compile examples/crm -o output --backend laravel --frontend vue-tdesign
  scc validate examples/crm
  scc normalize examples/crm -o business.ir.normalized.yaml
  scc conformance
  scc codes
`, strings.Join(conformance.ExtensionIDs, ", "), backends, frontends)
}

// printConformanceReport writes one run's report and returns the process exit
// code. The claim is printed only when the run proved what it was asked to
// prove; a required skip or an unrequested required block withholds it, and
// the reasons are listed rather than inferred from a count.
func printConformanceReport(writer io.Writer, report *conformance.Report) int {
	conformant := report.Conformant()
	if conformant {
		fmt.Fprintf(writer, "conformant: BM Spec %s Level %d\n", report.SpecVersion, report.AchievedLevel)
	} else {
		fmt.Fprintf(writer, "not conformant: Level %d not claimed (%d required skipped)\n",
			report.RequestedLevel, report.RequiredSkipped())
		for _, reason := range conformanceRefusals(report) {
			fmt.Fprintf(writer, "  reason: %s\n", reason)
		}
	}
	fmt.Fprintf(writer, "  checks: %d\n", len(report.Checks))
	for _, check := range report.Checks {
		fmt.Fprintf(writer, "  ✓ %s\n", check)
	}
	// The three verification tiers (plan §9): T0 compiler, T1 target static,
	// T2 behavior. A skip is a check the target declared but the environment
	// could not actually execute — reported, never folded into a pass count.
	fmt.Fprintf(writer, "  T0 compiler: %d passed, %d skipped\n", report.TierPassed(0), report.TierSkipped(0))
	fmt.Fprintf(writer, "  T1 target static: %d passed, %d skipped\n", report.TierPassed(1), report.TierSkipped(1))
	fmt.Fprintf(writer, "  T2 behavior: %d passed, %d skipped\n", report.TierPassed(2), report.TierSkipped(2))
	for _, s := range report.Skipped {
		marker := ""
		if s.Required {
			marker = " (REQUIRED)"
		}
		fmt.Fprintf(writer, "  ⊘ skipped: %s — %s%s\n", s.Check, s.Reason, marker)
	}
	for _, n := range report.NotRun {
		marker := ""
		if n.Required {
			marker = " (REQUIRED)"
		}
		fmt.Fprintf(writer, "  ⊘ not run: %s — %s%s\n", n.Check, n.Reason, marker)
	}
	// Two different roles share the word "extension" (spec/07 §5.1): what the
	// build declares it supports, and which suites this run executed. Printing
	// them as one list would let a declaration read as evidence.
	fmt.Fprintf(writer, "  capability extensions (declared): %s\n", joinedOrNone(report.CapabilityExtensions))
	fmt.Fprintf(writer, "  extension suites (executed): %s\n", joinedOrNone(report.ExtensionSuites))
	if conformant {
		return 0
	}
	return 1
}

func conformanceRefusals(report *conformance.Report) []string {
	var reasons []string
	if n := report.TierSkipped(0); n > 0 {
		reasons = append(reasons, fmt.Sprintf("%d T0 check(s) skipped; T0 must not skip", n))
	}
	if n := report.RequiredSkipped(); n > 0 {
		reasons = append(reasons, fmt.Sprintf("%d required check(s) did not execute", n))
	}
	if n := report.RequiredNotRun(); n > 0 {
		reasons = append(reasons, fmt.Sprintf("%d required block(s) were not requested", n))
	}
	if report.PublishedLevel > 0 && report.RequestedLevel >= report.PublishedLevel && report.AchievedLevel != report.PublishedLevel {
		reasons = append(reasons, fmt.Sprintf(
			"CONF-001: the published declaration claims Level %d, but this run proved Level %d",
			report.PublishedLevel, report.AchievedLevel))
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "the run did not prove the requested level")
	}
	return reasons
}

func joinedOrNone(values []string) string {
	if len(values) == 0 {
		return "(none)"
	}
	return strings.Join(values, ", ")
}

func printDiagnostics(writer io.Writer, diagnostics []diagnostic.Diagnostic) {
	for _, item := range diagnostics {
		fmt.Fprintf(writer, "  %s %s at %s: %s\n", item.Severity, item.Code, item.Location, item.Message)
	}
}

func parseNormalizeArgs(args []string) (input, output string) {
	input = "examples/crm"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-o", "--output":
			if i+1 >= len(args) {
				fatal("-o requires a path")
			}
			output = args[i+1]
			i++
		default:
			if strings.HasPrefix(args[i], "-") {
				fatal("unknown flag: %s", args[i])
			}
			input = args[i]
		}
	}
	return input, output
}

func parseConformanceArgs(args []string) (suiteDir, templatesDir string, level int, extensions []string) {
	suiteDir = "conformance"
	templatesDir = "templates"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--suite":
			if i+1 >= len(args) {
				fatal("--suite requires a path")
			}
			suiteDir = args[i+1]
			i++
		case "-templates", "--templates":
			if i+1 >= len(args) {
				fatal("--templates requires a path")
			}
			templatesDir = args[i+1]
			i++
		case "--level":
			if i+1 >= len(args) {
				fatal("--level requires a value")
			}
			switch args[i+1] {
			case "1":
				level = 1
			case "2", "all":
				level = 2
			default:
				fatal("--level must be 1, 2, or all")
			}
			i++
		case "--extension":
			if i+1 >= len(args) {
				fatal("--extension requires an id")
			}
			extensions = append(extensions, args[i+1])
			i++
		default:
			fatal("unknown conformance argument: %s", args[i])
		}
	}
	return suiteDir, templatesDir, level, extensions
}

func writeFileAtomic(path string, body []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	defer func() {
		if tempName != "" {
			_ = os.Remove(tempName)
		}
	}()
	if err := temp.Chmod(0o644); err != nil {
		_ = temp.Close()
		return err
	}
	if _, err := temp.Write(body); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tempName, path); err != nil {
		return err
	}
	tempName = ""
	return nil
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

// actionContractView flattens the Capability IR's per-entity contracts into
// one list sorted by (subject, name) — the deterministic read-only view of
// `scc actions` (RFC-0020 §4.4: the same declaration set always prints the
// same bytes regardless of declaration order).
func actionContractView(cap *capir.Document) []capir.ActionContract {
	var out []capir.ActionContract
	for i := range cap.Entities {
		out = append(out, cap.Entities[i].ActionContracts...)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Subject != out[j].Subject {
			return out[i].Subject < out[j].Subject
		}
		return out[i].Name < out[j].Name
	})
	return out
}
