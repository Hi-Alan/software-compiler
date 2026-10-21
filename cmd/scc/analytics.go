package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
)

// runAnalytics implements `scc analytics <app> [-o out] [--subject role]`.
//
// The pipeline is the one the task fixes:
//
//	BIR ──compile.Check──▶ CapIR ──NewSnapshot──▶ snapshot
//	                                                 │
//	analysis.yaml ──Decode──▶ spec ─────────────────┴──▶ analysis IR
//	                                                            │
//	                                       SQLVocabulary ──▶ sql/*.sql + analytics.json
//
// The snapshot is the seam. The compile front half runs the normal pattern
// expansion, so the analysis track never re-derives a resolution rule, and the
// lowering below reads only the snapshot — it has no access to the BIR at all.
//
// The artifact half is wired to a TARGET's declared storage vocabulary rather
// than to spellings in this file: the SQL text says nothing about how an
// engine casts a key or spells SUM, because the engine's target says so. A
// target that cannot answer fails the command instead of falling back.
//
// Scope note (S7a-1 → S7a-2b): this emits the analysis IR, the authorization
// verdict, the SQL artifact set, and — with -o — catalog.json. The agui
// emitter and the per-app SKILL.md are still S7a-2/S7a-3; see
// reports/S7a-2a.md §pending and reports/R22-s7a2b-catalog.md.
//
// ——— 已过期（S7a-2b 收尾，R64）：本批已落地 ——
// The "per-app SKILL.md is still S7a-2/S7a-3" sentence above is no longer
// true: with -o this command now also seeds
// `.agents/skills/<app>-analytics/SKILL.md` through the S2b writer's once
// contract (see writeAnalyticsSkillOnce below and
// reports/R64-s7a2b-skill-once.md). The comment is kept verbatim above rather
// than rewritten (AGENTS-02 §5 S2: record the supersession, do not delete the
// original). Still pending: the agui emitter remains a separate program.
func runAnalytics(args []string) {
	input := "examples/crm"
	output := ""
	subject := ""
	templates := "templates"
	backend := ""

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
				fatal("--backend requires a target name")
			}
			backend = args[i+1]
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

	// The app check belongs to analytics.Validate (PRES-001), which Compile
	// runs below. Checking it here first would replace a structured diagnostic
	// with a bare fatal and make the two entry points disagree.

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

	if output == "" {
		return
	}

	// The SQL artifact set is generated only after the authorization verdict
	// is clean. GenerateSQL refuses a failed compile on its own, so reaching
	// here with a rejection would already have exited above — the ordering is
	// deliberate rather than incidental: the artifact step must not be able to
	// run on a compile that named a forbidden field.
	tg, err := analyticsTarget(templates, backend)
	if err != nil {
		fatal("%v", err)
	}
	files, manifest, slots, genDiags, err := writeAnalyticsArtifacts(output, result, tg)
	if len(genDiags) > 0 {
		printDiagnostics(os.Stdout, genDiags)
	}
	if err != nil {
		fatal("%v", err)
	}

	for _, f := range files {
		path := filepath.Join(output, filepath.FromSlash(f.FileName))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			fatal("cannot create %s: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, []byte(f.SQL), 0o644); err != nil {
			fatal("cannot write %s: %v", path, err)
		}
	}
	manifestBody, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		fatal("cannot encode analytics manifest: %v", err)
	}
	manifestPath := filepath.Join(output, "analytics.json")
	if err := os.WriteFile(manifestPath, append(manifestBody, '\n'), 0o644); err != nil {
		fatal("cannot write %s: %v", manifestPath, err)
	}

	// The catalog is projected from the SNAPSHOT — the same authorized view the
	// lowering compiled against — never from a presentation view's ReadShape,
	// so it can only name fields this subject may read. It is written last
	// because it is a projection of the compile's own verdict, not an input to
	// it: nothing downstream of the SQL could change a catalog byte.
	catalog := analytics.BuildCatalog(snap, checked.Capability, subject)
	catalogBody, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		fatal("cannot encode analytics catalog: %v", err)
	}
	catalogPath := filepath.Join(output, "catalog.json")
	if err := os.WriteFile(catalogPath, append(catalogBody, '\n'), 0o644); err != nil {
		fatal("cannot write %s: %v", catalogPath, err)
	}

	// The two host-facing artifacts (S7b) are written beside the catalog and
	// for the same reason it is: they are projections of the compile's verdict
	// and of the target's vocabulary, never inputs to it, so nothing
	// downstream of the SQL could move a byte of either.
	//
	// They are what keeps catalog.json clean. A host that has to put a
	// predicate into a statement's hole needs the PHYSICAL table and column
	// for a relation, and the engine's own spelling per dialect — exactly the
	// facts an authoring surface must not carry. Both travel here instead, so
	// catalog.json still names no table and no column.
	slotsBody, err := json.MarshalIndent(slots, "", "  ")
	if err != nil {
		fatal("cannot encode analytics slot list: %v", err)
	}
	slotsPath := filepath.Join(output, "analytics.slots.json")
	if err := os.WriteFile(slotsPath, append(slotsBody, '\n'), 0o644); err != nil {
		fatal("cannot write %s: %v", slotsPath, err)
	}

	projection, err := analytics.BuildProjection(snap, catalog, result, tg)
	if err != nil {
		fatal("%v", err)
	}
	projectionBody, err := json.MarshalIndent(projection, "", "  ")
	if err != nil {
		fatal("cannot encode analytics projection: %v", err)
	}
	projectionPath := filepath.Join(output, "analytics.projection.json")
	if err := os.WriteFile(projectionPath, append(projectionBody, '\n'), 0o644); err != nil {
		fatal("cannot write %s: %v", projectionPath, err)
	}

	// The per-app skill is seeded ONCE (owner ruling, S7a-2b): an existing
	// SKILL.md is preserved byte for byte, so a developer's edits survive every
	// recompile. It is written through the S2b writer contract rather than a
	// hand-rolled Stat/WriteFile, so "preserved" is a reported outcome instead
	// of an accident of an if-statement.
	//
	// Its content owns no field names — the field table forks by subject and
	// lives in catalog.json, which is rewritten on every compile, while this
	// file is one per app and cannot track a subject. See internal/analytics/
	// skill.go for the full argument.
	skillRel := analytics.SkillRelPath(snap.App)
	seeded, err := writeAnalyticsSkillOnce(output, snap.App)
	if err != nil {
		fatal("cannot seed %s: %v", filepath.Join(output, filepath.FromSlash(skillRel)), err)
	}

	fmt.Printf("  wrote: %s\n", filepath.Join(output, "analytics.ir.json"))
	for _, f := range files {
		fmt.Printf("  wrote: %s\n", filepath.Join(output, filepath.FromSlash(f.FileName)))
	}
	fmt.Printf("  wrote: %s\n", manifestPath)
	fmt.Printf("  wrote: %s\n", catalogPath)
	fmt.Printf("  wrote: %s\n", slotsPath)
	fmt.Printf("  wrote: %s\n", projectionPath)
	skillPath := filepath.Join(output, filepath.FromSlash(skillRel))
	if seeded {
		fmt.Printf("  wrote: %s (once)\n", skillPath)
	} else {
		fmt.Printf("  kept:  %s (once; an existing file is never overwritten)\n", skillPath)
	}
}

// writeAnalyticsArtifacts completes the artifact gates and writes the
// traceability root; the caller writes the generated set afterwards.
//
// Both gates that can refuse the SET run before the output directory exists:
// GenerateArtifacts (SQL + manifest + slots in one call, so the slot list cannot
// name a token the text does not carry) and ValidateTwinLinks (PRES-069: a
// consumer resolves main and twin by the twin's compare_of alone, so an
// incoherent pair is undetectable downstream). A failed run therefore leaves no
// analytics.ir.json behind — the IR used to be written first, which made a
// generation failure look like a partial success and contradicted ANL-CONF-003.
//
// The IR is still the FIRST file written: it is the traceability root, and a
// reader who disputes a statement has nothing to check it against without it.
func writeAnalyticsArtifacts(output string, result *analytics.CompileResult, tg analytics.SQLVocabulary) ([]analytics.SQLFile, *analytics.SQLManifest, *analytics.SlotsManifest, []diagnostic.Diagnostic, error) {
	files, manifest, slots, err := analytics.GenerateArtifacts(result, tg)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	if diags := analytics.ValidateTwinLinks(manifest); len(diags) > 0 {
		return nil, nil, nil, diags, fmt.Errorf("analytics manifest states an incoherent compare twin link; no artifact written")
	}

	if err := os.MkdirAll(output, 0o755); err != nil {
		return nil, nil, nil, nil, fmt.Errorf("cannot create %s: %w", output, err)
	}
	irBody, err := json.MarshalIndent(result.IR, "", "  ")
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("cannot encode analysis IR: %w", err)
	}
	irBody = append(irBody, '\n')
	irPath := filepath.Join(output, "analytics.ir.json")
	if err := os.WriteFile(irPath, irBody, 0o644); err != nil {
		return nil, nil, nil, nil, fmt.Errorf("cannot write %s: %w", irPath, err)
	}
	return files, manifest, slots, nil, nil
}

// writeAnalyticsSkillOnce seeds `.agents/skills/<app>-analytics/SKILL.md`
// under outDir and reports whether it created the file.
//
// It is the whole of the "once" behaviour, factored out so a test can pin it
// directly (cmd/scc/analytics_skill_test.go): an existing file is left
// untouched and `seeded` is false. The bytes come from analytics.BuildSkill,
// which is a pure function of the app name and the shared closed sets.
func writeAnalyticsSkillOnce(outDir, app string) (bool, error) {
	w := render2.NewWriter(outDir)
	return w.WriteOnce(analytics.SkillRelPath(app), analytics.BuildSkill(app))
}

// analyticsTarget picks the target whose storage vocabulary the SQL is spelled
// against. Names are the manifest's `name:`, which is the ID the loader indexes
// by, not a directory name.
//
// The choice is the user's, not the compiler's: picking "the first target that
// declares aggregates" would make the emitted SQL a function of directory
// contents, so adding a template would silently change every artifact. When no
// backend is named, the one backend target the templates tree declares is used;
// a tree with several is ambiguous and must be told which one, rather than
// resolved by sort order.
func analyticsTarget(templatesDir, backend string) (*render2.Target, error) {
	backs, err := render2.DiscoverBackends(templatesDir)
	if err != nil {
		return nil, fmt.Errorf("discover targets under %s: %w", templatesDir, err)
	}
	pick := func(tg *render2.Target) (*render2.Target, error) {
		if len(tg.Storage.Aggregates) == 0 {
			return nil, fmt.Errorf("target %s declares no storage.aggregates, so it cannot spell a measure", tg.Name)
		}
		return tg, nil
	}
	if backend != "" {
		tg, ok := backs[backend]
		if !ok {
			names := make([]string, 0, len(backs))
			for name := range backs {
				names = append(names, name)
			}
			sort.Strings(names)
			return nil, fmt.Errorf("--backend %q is not a backend target under %s (have: %v)",
				backend, templatesDir, names)
		}
		return pick(tg)
	}
	if len(backs) != 1 {
		names := make([]string, 0, len(backs))
		for name := range backs {
			names = append(names, name)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("--backend is required: %s declares %d backend targets (%v)",
			templatesDir, len(names), names)
	}
	for _, tg := range backs {
		return pick(tg)
	}
	return nil, fmt.Errorf("no backend target under %s", templatesDir)
}
