package conformance

import (
	"encoding/json"
	"fmt"
	"io/fs"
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

// This file is the analytics.x6 artifact-layer runner (S7a-2).
//
// # What it checks and why it is separate
//
// RunAnalyticsNegativeCases asserts that a bad DECLARATION is refused. Nothing
// in it would notice a lowering that compiles every query correctly and then
// renders the wrong statement — a swapped column, a dropped GROUP BY, a filter
// folded into the wrong measure. Those defects are invisible at the
// diagnostic layer by construction: the compile succeeded.
//
// So this runner takes the base sample (which already compiles clean), runs
// the SQL lowering over it, and compares every emitted artifact BYTE FOR BYTE
// against a checked-in golden. A lowering that answers a different question
// than the spec asked produces different bytes, and that is the only place the
// difference is visible.
//
// # The golden is compared, not merely regenerated
//
// The project's own history has a golden that was written and never read, and
// a conformance run that exited 0 the whole time because of it. Two properties
// guard against repeating that here:
//
//  1. Every artifact is compared with bytes.Equal, and a mismatch names the
//     file and shows the first differing line.
//  2. TestAnalyticsArtifactGoldenGoesRedOnAMutatedSpec (analytics_test.go)
//     proves the comparison has teeth by perturbing one measure and asserting
//     the runner goes red.

// artifactTargetName names the target whose storage vocabulary the artifact
// goldens are rendered against. It is the manifest's `name:`, which is the ID
// the loader indexes by — a directory name is a layout fact and never an ID.
//
// The pin is explicit rather than "the first backend that declares
// aggregates": a golden that silently follows whichever target sorts first
// stops being a golden the moment a template is added, and the diff would then
// be a vocabulary change nobody asked for. It is also NOT a T1 check — no
// target's rendered application is exercised here; the target contributes only
// its declared SQL spellings, which is the same seam the reporting track's
// goldens already cross.
const artifactTargetName = "laravel"

// artifactRegenEnv regenerates the goldens instead of comparing them. It is the
// project's existing regen convention (S3A3_REGEN_V2IR / S3A0_REGEN_CONTRACT /
// UPDATE_GOLDEN), so it is one more name in one list rather than a new
// mechanism.
const artifactRegenEnv = "S7A2_REGEN_SQL"

// RunAnalyticsArtifactCases renders the analytics.x6 base sample's SQL and
// compares every artifact against its golden.
//
// One check is recorded per artifact rather than one for the whole run, so a
// report that says "62 passed" means 62 distinct files were compared and a
// regression names the file that moved.
func RunAnalyticsArtifactCases(manifestPath, templatesDir, idPrefix string, recordPass func(string)) error {
	root := filepath.Dir(manifestPath)
	inputDir := filepath.Join(root, "input")
	expectedDir := filepath.Join(root, "expected")

	tg, err := artifactTarget(templatesDir)
	if err != nil {
		return confError(idPrefix, err)
	}

	res, catalog, snap, err := compileAnalyticsArtifactsWithSnapshot(inputDir)
	if err != nil {
		return confError(idPrefix, err)
	}
	if res.Failed() {
		// The base sample is the positive control for the negative runner: if
		// it does not compile, every negative case above "passed" because the
		// compile was broken, not because the case was refused.
		return confError(idPrefix, fmt.Errorf(
			"base sample must compile clean before its artifacts can be compared: %s",
			summarizeAnalyticsDiagnostics(res.Diagnostics)))
	}

	files, man, slots, err := analytics.GenerateArtifacts(res, tg)
	if err != nil {
		return confError(idPrefix, err)
	}

	regen := os.Getenv(artifactRegenEnv) != ""

	produced := map[string]string{}
	for _, f := range files {
		produced[f.FileName] = f.SQL
	}
	manifestBody, err := marshalAnalyticsManifest(man)
	if err != nil {
		return confError(idPrefix, err)
	}
	produced["analytics.json"] = string(manifestBody)

	// catalog.json is part of the artifact set, so it is compared byte for
	// byte like every statement. It is projected from the SAME snapshot the
	// lowering authorized against, and its bytes depend on that verdict (which
	// fields the subject may read) — so the golden is what makes a catalog
	// that stopped honouring authorization, or that drifted off the shared
	// closed sets, go red instead of quietly publishing a wrong field table.
	catalogBody, err := marshalAnalyticsCatalog(catalog)
	if err != nil {
		return confError(idPrefix, err)
	}
	produced["catalog.json"] = string(catalogBody)

	// analytics.slots.json and analytics.projection.json are the HOST-facing
	// artifacts (S7b), and they are in this set for exactly the reason
	// catalog.json is: they tell a runtime which physical table, which physical
	// column and which predicate hole a statement's rows depend on. A lowering
	// that moved a token, dropped a table from a query's scan set, or let a
	// dialect spelling drift would otherwise be a silent change in what the
	// host guards — invisible here because the STATEMENT's bytes are unchanged.
	//
	// They are produced from the same compile as everything else (the slots
	// from the same call that rendered the statements, the projection from the
	// same catalog), so a golden on them cannot describe a compile that never
	// happened.
	slotsBody, err := marshalAnalyticsSlots(slots)
	if err != nil {
		return confError(idPrefix, err)
	}
	produced["analytics.slots.json"] = string(slotsBody)

	projection, err := analytics.BuildProjection(snap, catalog, res, tg)
	if err != nil {
		return confError(idPrefix, err)
	}
	projectionBody, err := marshalAnalyticsProjection(projection)
	if err != nil {
		return confError(idPrefix, err)
	}
	produced["analytics.projection.json"] = string(projectionBody)

	// The per-app skill is in the artifact set for the same reason catalog.json
	// is: it is handed to an agent, so a build that quoted a drifted vocabulary
	// — or that named a field it must never name — has to show up as a diff
	// rather than a silent change. Its key is the skill's path relative to the
	// output root, which is also the golden's path under expected/.
	//
	// Only the CONTENT is pinned here. "Once" is a write-time property (an
	// existing file is preserved) and this runner never writes to disk, so that
	// axis is pinned separately, by
	// TestWriteAnalyticsSkillOncePreservesTamperedFile in cmd/scc.
	skillRel := analytics.SkillRelPath(catalog.App)
	produced[skillRel] = string(analytics.BuildSkill(catalog.App))

	// Sorted so the regen writes in a stable order and a partially-regenerated
	// tree is still diffable.
	names := make([]string, 0, len(produced))
	for name := range produced {
		names = append(names, name)
	}
	sort.Strings(names)

	if regen {
		for _, name := range names {
			if err := writeArtifact(filepath.Join(expectedDir, name), produced[name]); err != nil {
				return confError(idPrefix, err)
			}
		}
		fmt.Fprintf(os.Stderr, "  [regen] %s: wrote %d artifact(s) under %s\n",
			artifactRegenEnv, len(names), expectedDir)
	}

	// Orphans first: a golden this compile produced nothing for is a
	// structural failure and the more actionable of the two, so it must not be
	// masked by a byte diff elsewhere. Checking it after the comparison would
	// make it unreachable in practice — the manifest always differs first when
	// a query is deleted, and the manifest sorts before every sql/ path.
	stale, err := artifactNamesOnDisk(expectedDir)
	if err != nil {
		return confError(idPrefix, err)
	}
	for _, name := range stale {
		if _, ok := produced[name]; !ok {
			return confError(idPrefix+"."+name, fmt.Errorf(
				"golden %s exists but this compile produced no such artifact; "+
					"a stale golden would keep passing after the query it described was deleted", name))
		}
	}

	// Every mismatch is reported, not just the first: a golden run that stops
	// at one file makes a five-file regression look like a one-file one, and
	// the fix is a second full regen anyway.
	var diffs []string
	for _, name := range names {
		got := produced[name]
		want, readErr := os.ReadFile(filepath.Join(expectedDir, name))
		if readErr != nil {
			if !regen {
				diffs = append(diffs, fmt.Sprintf("  %s: golden is missing (%v); regenerate with %s=1",
					name, readErr, artifactRegenEnv))
			}
			continue
		}
		if string(want) == got {
			recordPass(idPrefix + "." + name)
			continue
		}
		if regen {
			recordPass(idPrefix + "." + name)
			continue
		}
		diffs = append(diffs, firstDiff(name, string(want), got))
	}
	if len(diffs) > 0 {
		return confError(idPrefix, fmt.Errorf(
			"%d artifact(s) differ from their golden:\n%s", len(diffs), strings.Join(diffs, "\n")))
	}
	return nil
}

// artifactTarget loads the one target the goldens are rendered against, and
// refuses a templates tree that does not have it — silently picking another
// one would make the goldens a function of directory contents.
func artifactTarget(templatesDir string) (*render2.Target, error) {
	backs, err := render2.DiscoverBackends(templatesDir)
	if err != nil {
		return nil, fmt.Errorf("artifact goldens need %s under %s: %w", artifactTargetName, templatesDir, err)
	}
	tg, ok := backs[artifactTargetName]
	if !ok {
		return nil, fmt.Errorf("artifact goldens are pinned to target %q, which is not a backend under %s",
			artifactTargetName, templatesDir)
	}
	if len(tg.Storage.Aggregates) == 0 {
		return nil, fmt.Errorf("artifact target %q declares no storage.aggregates, "+
			"so it cannot spell a single measure", artifactTargetName)
	}
	return tg, nil
}

// compileAnalyticsArtifacts runs the front half and the analysis compile over
// one app directory, returning the compiled IR and the catalog projected from
// the same snapshot.
//
// The input contract is built here for the same reason the CLI and the
// negative runner build it: `compile.Check` leaves it nil, and every visibility
// tier would read as unrestricted.
func compileAnalyticsArtifacts(inputDir string) (*analytics.CompileResult, *analytics.Catalog, error) {
	res, cat, _, err := compileAnalyticsArtifactsWithSnapshot(inputDir)
	return res, cat, err
}

// compileAnalyticsArtifactsWithSnapshot is compileAnalyticsArtifacts plus the
// snapshot itself, which the host-facing projection needs: resolving a
// logical field to its physical column is the snapshot's single convention
// (EntityView.columnFor), and re-deriving it here would be a second spelling
// of the same rule.
func compileAnalyticsArtifactsWithSnapshot(inputDir string) (*analytics.CompileResult, *analytics.Catalog, *analytics.Snapshot, error) {
	checked, err := compile.Check(inputDir)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("compile front half: %w", err)
	}
	tables := bir.ValidateUnitTables(checked.Business, func(string, diagnostic.Severity, string, string) {})
	checked.Capability.InputContract = pass.BuildInputContract(checked.Business, tables)

	specPath := filepath.Join(inputDir, analytics.DefaultFilename)
	doc, diags, loadErr := analytics.Load(specPath)
	if loadErr != nil {
		return nil, nil, nil, fmt.Errorf("read analysis spec: %w", loadErr)
	}
	if len(diags) > 0 {
		return nil, nil, nil, fmt.Errorf("analysis spec did not decode: %s",
			summarizeAnalyticsDiagnostics(diags))
	}

	snap := analytics.NewSnapshotFromCompile(checked.Business, checked.Capability)
	res := analytics.Compile(doc, snap, analyticsSubject)
	return res, analytics.BuildCatalog(snap, checked.Capability, analyticsSubject), snap, nil
}

func summarizeAnalyticsDiagnostics(diags []diagnostic.Diagnostic) string {
	codes := summarizeCodes(diags)
	if codes == "" {
		return "(none)"
	}
	return codes
}

// marshalAnalyticsManifest renders the manifest exactly as it is written to
// disk.
//
// The comparison is against the artifact BYTES, not against a re-parsed value,
// so the encoder used here must be the one the writer uses. The indentation and
// the trailing newline are part of the contract: a consumer diffing the file
// must see the shape the compiler produced, and two compiles must differ only
// when their content differs.
func marshalAnalyticsManifest(man *analytics.SQLManifest) ([]byte, error) {
	if man == nil {
		return nil, fmt.Errorf("no manifest to encode")
	}
	body, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode analytics manifest: %w", err)
	}
	return append(body, '\n'), nil
}

// marshalAnalyticsCatalog renders the catalog exactly as the CLI writes it, for
// the same reason the manifest helper does: the comparison is against the
// artifact BYTES, so the encoder here must be the writer's.
func marshalAnalyticsCatalog(cat *analytics.Catalog) ([]byte, error) {
	if cat == nil {
		return nil, fmt.Errorf("no catalog to encode")
	}
	body, err := json.MarshalIndent(cat, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode analytics catalog: %w", err)
	}
	return append(body, '\n'), nil
}

// marshalAnalyticsSlots renders the slot list exactly as the CLI writes it.
func marshalAnalyticsSlots(slots *analytics.SlotsManifest) ([]byte, error) {
	if slots == nil {
		return nil, fmt.Errorf("no slot list to encode")
	}
	body, err := json.MarshalIndent(slots, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode analytics slot list: %w", err)
	}
	return append(body, '\n'), nil
}

// marshalAnalyticsProjection renders the host-only projection exactly as the
// CLI writes it.
func marshalAnalyticsProjection(p *analytics.Projection) ([]byte, error) {
	if p == nil {
		return nil, fmt.Errorf("no projection to encode")
	}
	body, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode analytics projection: %w", err)
	}
	return append(body, '\n'), nil
}

// firstDiff renders the first line where two artifacts diverge.
//
// One line is deliberate: the golden and the artifact are both whole files, and
// pasting both into a conformance error would put a page of SQL into whatever
// reads it. The line number plus the two lines is enough to find the rest.
func firstDiff(name, want, got string) string {
	wl, gl := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(wl) || i < len(gl); i++ {
		var w, g string
		if i < len(wl) {
			w = wl[i]
		}
		if i < len(gl) {
			g = gl[i]
		}
		if w != g {
			return fmt.Sprintf("  first difference at %s:%d\n  golden:    %s\n  generated: %s",
				name, i+1, w, g)
		}
	}
	return fmt.Sprintf("  %s differs only in its trailing bytes", name)
}

// artifactNamesOnDisk lists every golden under the expected directory, so a
// golden with no artifact behind it can be reported.
func artifactNamesOnDisk(expectedDir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(expectedDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(expectedDir, path)
		if relErr != nil {
			return relErr
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(out)
	return out, err
}

func writeArtifact(path, body string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(body), 0o644)
}
