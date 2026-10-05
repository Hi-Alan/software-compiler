package pipeline_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/render/pipeline"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// softDeletePairBackendIR builds a BackendIR carrying two soft-delete entities
// (alphas and zebras), which is the smallest input that makes the emitted
// migration filenames observable at all.
//
// The two entities are declared in deliberately non-alphabetical order —
// Zebra before Alpha — so that "the index follows table alphabetical order" is
// an assertion about a transformation rather than a coincidence of the input
// already being sorted. A fixture declared in sorted order would let a
// pass-through implementation satisfy the same expected filenames, which is
// exactly the discriminating power this test needs.
//
// One soft-delete entity is not enough: a single-element map has only one
// iteration order, so the defect this guards against cannot express itself.
// examples/led-erp, the only sample declaring soft_delete, has exactly one
// such entity, which is why the defect stayed latent.
func softDeletePairBackendIR() *tir.BackendIR {
	return &tir.BackendIR{
		Version: "1",
		Target:  "laravel",
		App:     tir.AppMeta{Name: "critters", Title: "Critters"},
		Schema: tir.Schema{Tables: []tir.Table{
			{
				Name: "zebras",
				Columns: []tir.Column{
					{Name: "id", Type: "id"},
					{Name: "name", Type: "string"},
				},
			},
			{
				Name: "alphas",
				Columns: []tir.Column{
					{Name: "id", Type: "id"},
					{Name: "name", Type: "string"},
				},
			},
		}},
		Resources: []tir.Resource{
			{
				Name:   "Zebra",
				Table:  "zebras",
				Fields: []tir.ResourceField{{Name: "name", Column: "name", Type: "string"}},
			},
			{
				Name:   "Alpha",
				Table:  "alphas",
				Fields: []tir.ResourceField{{Name: "name", Column: "name", Type: "string"}},
			},
		},
		Endpoints: []tir.Endpoint{
			{
				Resource:        "Zebra",
				Style:           "rest_resource",
				Path:            "/zebras",
				Parameter:       "zebra",
				Actions:         []string{"list", "create", "get", "update", "delete"},
				DeleteSemantics: "soft_delete",
				DeletedAtColumn: "deleted_at",
			},
			{
				Resource:        "Alpha",
				Style:           "rest_resource",
				Path:            "/alphas",
				Parameter:       "alpha",
				Actions:         []string{"list", "create", "get", "update", "delete"},
				DeleteSemantics: "soft_delete",
				DeletedAtColumn: "deleted_at",
			},
		},
	}
}

// wantSoftDeleteMigrations maps each required migration filename to the table
// its body must target. alphas sorts before zebras, so alphas takes index 01
// regardless of the order the entities were declared in.
var wantSoftDeleteMigrations = map[string]string{
	"20000101000000_01_add_soft_deletes_to_alphas.php": "alphas",
	"20000101000000_02_add_soft_deletes_to_zebras.php": "zebras",
}

// checkSoftDeleteMigrations asserts the emitted soft-delete migration filenames
// are exactly wantSoftDeleteMigrations, and that each file's body targets the
// table its filename names.
//
// The second half matters as much as the first: the index and the table travel
// together in one filename, so a compiler that paired them wrongly would still
// produce the right *set* of names. Asserting the body closes that gap.
func checkSoftDeleteMigrations(t *testing.T, out, label string) {
	t.Helper()
	dir := filepath.Join(out, "database/migrations")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("%s: read %s: %v", label, dir, err)
	}
	var got []string
	for _, e := range entries {
		if name := e.Name(); strings.Contains(name, "_add_soft_deletes_to_") {
			got = append(got, name)
		}
	}
	want := slices.Sorted(maps.Keys(wantSoftDeleteMigrations))
	if !slices.Equal(got, want) {
		t.Fatalf("%s: emitted soft-delete migrations %v, want %v", label, got, want)
	}
	for name, table := range wantSoftDeleteMigrations {
		body, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("%s: read %s: %v", label, name, err)
		}
		if stmt := "Schema::table('" + table + "'"; !strings.Contains(string(body), stmt) {
			t.Errorf("%s: %s does not target %q:\n%s", label, name, stmt, body)
		}
	}
}

// Every official backend target must number the soft-delete migrations by table
// alphabetical order.
//
// The index used to be the position of an entity inside viewModel.SoftDeletes,
// which buildViewModel filled by ranging a Go map. Go randomizes map iteration
// per range statement, so with two soft-delete entities either one could take
// index 01 — and since the index is part of the filename, the same input
// produced differently named files across compiles. That is worse than a noisy
// diff: Laravel executes migrations in filename order, so the artifact decided
// on its own which table's softDeletes() ran first.
//
// The assertion is on the concrete expected filenames, not on two compiles
// agreeing. An "outputs are byte-identical" check would pass by chance half the
// time here (two entities, two orders), making it a flaky gate — the same trap
// the model casts() fix hit. Naming the expected files fails on either
// assignment, so reverting the fix cannot pass by luck.
func TestOfficialBackendTargetsNumberSoftDeleteMigrationsByTableOrder(t *testing.T) {
	root := repoTemplatesRoot(t)
	targets, err := filepath.Glob(filepath.Join(root, "*", "target.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) == 0 {
		t.Fatalf("no backend target manifests under %s", root)
	}

	seen := 0
	for _, manifestPath := range targets {
		dir := filepath.Dir(manifestPath)
		m, err := pipeline.LoadManifest(dir)
		if err != nil {
			t.Fatalf("%s: %v", manifestPath, err)
		}
		if m.Kind != pipeline.KindBackend {
			continue
		}
		seen++
		t.Run(m.Name, func(t *testing.T) {
			out := t.TempDir()
			if err := pipeline.RunBackend(m, softDeletePairBackendIR(), out); err != nil {
				t.Fatalf("RunBackend(%s) with two soft_delete entities: %v", m.Name, err)
			}
			checkSoftDeleteMigrations(t, out, m.Name)
		})
	}
	if seen == 0 {
		t.Fatalf("no backend target under %s", root)
	}
}

// The index assignment is not a one-off: many independent renders of the same
// target must all produce the same filenames.
//
// Go randomizes map iteration per range, so an implementation that reached the
// emitter as a map could not repeat one specific assignment across 50 runs.
// This is what separates "sorted" from "happened to come out sorted this time".
func TestSoftDeleteMigrationFilenamesAreStableAcrossRuns(t *testing.T) {
	root := repoTemplatesRoot(t)
	for _, name := range []string{"laravel", "laravel-cap"} {
		t.Run(name, func(t *testing.T) {
			m, err := pipeline.LoadManifest(filepath.Join(root, name))
			if err != nil {
				t.Fatal(err)
			}
			const runs = 50
			for i := 0; i < runs; i++ {
				out := t.TempDir()
				if err := pipeline.RunBackend(m, softDeletePairBackendIR(), out); err != nil {
					t.Fatalf("run %d: RunBackend(%s): %v", i, name, err)
				}
				checkSoftDeleteMigrations(t, out, name)
			}
		})
	}
}
