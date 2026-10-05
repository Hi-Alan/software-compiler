package pipeline_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/render/pipeline"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// enumCastBackendIR builds the smallest BackendIR that makes modelVM.Casts
// non-empty: one resource carrying several enum fields, each of which becomes a
// `'column' => 'string'` entry in the rendered casts() array.
//
// The enum columns are declared in deliberately non-alphabetical order
// (zeta, mu, alpha, beta) so that "the rendered order is the sorted order" is
// an assertion about a transformation rather than a coincidence of the input
// already being sorted. A fixture declared in sorted order would let a
// pass-through implementation satisfy the same assertion.
func enumCastBackendIR() *tir.BackendIR {
	return &tir.BackendIR{
		Version: "1",
		Target:  "laravel",
		App:     tir.AppMeta{Name: "widgets", Title: "Widgets"},
		Schema: tir.Schema{Tables: []tir.Table{{
			Name: "widgets",
			Columns: []tir.Column{
				{Name: "id", Type: "id"},
				{Name: "zeta", Type: "enum"},
				{Name: "mu", Type: "enum"},
				{Name: "alpha", Type: "enum"},
				{Name: "beta", Type: "enum"},
				{Name: "label", Type: "string", Max: 255},
			},
		}}},
		Resources: []tir.Resource{{
			Name:  "Widget",
			Table: "widgets",
			Fields: []tir.ResourceField{
				{Name: "id", Column: "id", Type: "id"},
				{Name: "zeta", Column: "zeta", Type: "enum"},
				{Name: "mu", Column: "mu", Type: "enum"},
				{Name: "alpha", Column: "alpha", Type: "enum"},
				{Name: "beta", Column: "beta", Type: "enum"},
				{Name: "label", Column: "label", Type: "string"},
			},
		}},
		Endpoints: []tir.Endpoint{{
			Resource:  "Widget",
			Style:     "rest_resource",
			Path:      "/widgets",
			Parameter: "widget",
			Actions:   []string{"list", "create", "get", "update", "delete"},
		}},
	}
}

// wantEnumCastColumns is the sorted order of enumCastBackendIR's enum columns.
var wantEnumCastColumns = []string{"alpha", "beta", "mu", "zeta"}

// renderedCastColumns returns the key of every `'x' => 'y',` entry inside the
// casts() array of a rendered model, in file order.
func renderedCastColumns(t *testing.T, path string) []string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	src := string(body)
	open := strings.Index(src, "return [")
	if open < 0 {
		t.Fatalf("%s: no casts() array found:\n%s", path, src)
	}
	closeAt := strings.Index(src[open:], "];")
	if closeAt < 0 {
		t.Fatalf("%s: unterminated casts() array:\n%s", path, src)
	}
	var columns []string
	for _, line := range strings.Split(src[open:open+closeAt], "\n") {
		_, rest, ok := strings.Cut(strings.TrimSpace(line), "'")
		if !ok {
			continue
		}
		column, _, ok := strings.Cut(rest, "' => '")
		if !ok {
			continue
		}
		columns = append(columns, column)
	}
	return columns
}

// Every official backend target renders the model casts() entries in sorted
// column order.
//
// casts() used to be built from a Go map[string]string and emitted by a
// `range k, v := .Casts` template, but jet v6 does not sort map keys the way
// text/template does — its map ranger walks reflect.MapIter, i.e. Go's
// deliberately randomized map iteration order. The same input therefore
// produced byte-different models across compiles.
//
// The assertion is on the rendered order matching wantEnumCastColumns exactly,
// not on two compiles agreeing: with four cast keys there are 4! = 24 possible
// orders, so an "outputs are byte-identical" check passes by chance 1 time in
// 24 and is a flaky gate (this is the trap the earlier document-flow fix hit).
// Asserting the concrete expected sequence fails on every non-sorted order, so
// reverting the fix cannot pass by luck.
func TestOfficialBackendTargetsRenderSortedModelCasts(t *testing.T) {
	root := repoTemplatesRoot(t)
	targets, err := filepath.Glob(filepath.Join(root, "*", "target.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) == 0 {
		t.Fatalf("no backend target manifests under %s", root)
	}

	for _, manifestPath := range targets {
		dir := filepath.Dir(manifestPath)
		m, err := pipeline.LoadManifest(dir)
		if err != nil {
			t.Fatalf("%s: %v", manifestPath, err)
		}
		if m.Kind != pipeline.KindBackend {
			continue
		}
		t.Run(m.Name, func(t *testing.T) {
			out := t.TempDir()
			if err := pipeline.RunBackend(m, enumCastBackendIR(), out); err != nil {
				t.Fatalf("RunBackend(%s) with enum fields: %v", m.Name, err)
			}
			path := filepath.Join(out, "app/Models/Widget.php")
			got := renderedCastColumns(t, path)
			if len(got) != len(wantEnumCastColumns) {
				t.Fatalf("%s: rendered %d casts() entries (%v), want %d",
					m.Name, len(got), got, len(wantEnumCastColumns))
			}
			for i := range wantEnumCastColumns {
				if got[i] != wantEnumCastColumns[i] {
					t.Fatalf("%s: casts() entry %d = %q, want %q (full: %v)",
						m.Name, i, got[i], wantEnumCastColumns[i], got)
				}
			}
		})
	}
}

// The artifact-level guarantee that the sorted order is not a one-off: many
// independent renders of the same target must all agree on the exact sequence.
//
// Go randomizes map iteration per range statement, so a build that reached the
// template as a map could not repeat one specific order across 50 runs. This
// is what distinguishes "sorted" from "happened to be sorted on this run".
func TestModelCastsOrderIsStableAcrossRuns(t *testing.T) {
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
				if err := pipeline.RunBackend(m, enumCastBackendIR(), out); err != nil {
					t.Fatalf("RunBackend(%s): %v", name, err)
				}
				got := renderedCastColumns(t, filepath.Join(out, "app/Models/Widget.php"))
				if len(got) != len(wantEnumCastColumns) {
					t.Fatalf("run %d: rendered %d casts() entries (%v), want %d",
						i, len(got), got, len(wantEnumCastColumns))
				}
				for j := range wantEnumCastColumns {
					if got[j] != wantEnumCastColumns[j] {
						t.Fatalf("run %d: casts() entry %d = %q, want %q (full: %v)",
							i, j, got[j], wantEnumCastColumns[j], got)
					}
				}
			}
		})
	}
}
