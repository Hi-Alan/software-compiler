package compile_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"gopkg.in/yaml.v3"
)

// TestLowerCRMGolden and TestLowerQuoteToCashGolden were removed in the S3d
// batch B (v1 pipeline deletion): they pinned the v1 LowerOnly output and the
// v1 backend.ir.yaml / frontend.ir.yaml golden files, which no longer exist.
// The v2 golden output is exercised by the v2 conformance suite.

func TestCompileRejectsUnknownBackend(t *testing.T) {
	_, err := compile.Run(compile.Options{
		Pipeline:      compile.PipelineV2,
		InputDir:      "../../examples/crm",
		OutputDir:     t.TempDir(),
		TemplatesDir:  "../../templates",
		BackendTarget: "nestjs",
	})
	if err == nil || !strings.Contains(err.Error(), "no v2 backend target") {
		t.Fatalf("expected unknown v2 backend error, got %v", err)
	}
}

// TestCompilePipelineFlag pins the --pipeline contract after the S3d batch B
// (v1 pipeline deletion): the empty value and "v2" both run the only remaining
// pipeline (v2), which writes the .v2 IR artifacts and renders the backend /
// frontend targets through internal/render/v2; any other value is rejected.
func TestCompilePipelineFlag(t *testing.T) {
	base := compile.Options{
		InputDir:     "../../examples/crm",
		OutputDir:    t.TempDir(),
		TemplatesDir: "../../templates",
	}

	// Default (empty) runs the v2 pipeline.
	if _, err := compile.Run(base); err != nil {
		t.Fatalf("default pipeline must run v2, got %v", err)
	}
	// Explicit v2 runs v2.
	if _, err := compile.Run(compile.Options{Pipeline: compile.PipelineV2, InputDir: base.InputDir, OutputDir: t.TempDir(), TemplatesDir: base.TemplatesDir}); err != nil {
		t.Fatalf("explicit v2 must run, got %v", err)
	}
	// v2 without an explicit backend target is target-independent (lead
	// ruling 2026-10-05 on S3b-1 contract alignment): it lowers to the .v2 IR
	// artifacts and touches no templates directory — a bogus TemplatesDir
	// must not matter.
	v2out := t.TempDir()
	if _, err := compile.Run(compile.Options{Pipeline: compile.PipelineV2, InputDir: base.InputDir, OutputDir: v2out, TemplatesDir: "../../no-such-templates-dir"}); err != nil {
		t.Fatalf("v2 IR-only pipeline must run without templates, got %v", err)
	}
	for _, name := range []string{"ir/backend.ir.yaml", "ir/frontend.ir.yaml", "ir/capability.ir.yaml", ".scc-manifest.json"} {
		if _, err := os.Stat(filepath.Join(v2out, filepath.FromSlash(name))); err != nil {
			t.Fatalf("v2 output missing %s: %v", name, err)
		}
	}
	// The forbidden IR literals "ir/backend.ir.yaml" / "ir/frontend.ir.yaml"
	// were dropped here: C1 (a589e9d) mechanically renamed the IR artifacts
	// *.ir.v2.yaml -> *.ir.yaml and rewrote the "required" list above, but
	// these forbidden literals contain no ".v2" so the rename did not touch
	// them — they now name the very files this block requires, making the two
	// lists contradictory. The old name has no observable object any more
	// (the writer only emits *.ir.yaml), so it is asserted by shape instead:
	// no *.ir.v2.yaml may reappear under ir/. The "backend" / "frontend"
	// entries stay: they check the rendered target directories, not the IR.
	for _, forbidden := range []string{"backend", "frontend"} {
		if _, err := os.Stat(filepath.Join(v2out, filepath.FromSlash(forbidden))); err == nil {
			t.Fatalf("v2 IR-only output must not contain %s", forbidden)
		}
	}
	// Old-naming regression guard (replaces the removed forbidden literals):
	// the pre-C1 *.ir.v2.yaml artifacts must not come back.
	if stale, err := filepath.Glob(filepath.Join(v2out, "ir", "*.ir.v2.yaml")); err != nil {
		t.Fatalf("globbing ir/ for stale *.ir.v2.yaml names: %v", err)
	} else if len(stale) != 0 {
		t.Fatalf("v2 IR-only output must not contain old-named IR files: %v", stale)
	}
	// v2 with an explicit backend target renders through the v2 pipeline; no
	// v1-named IR may appear. Without an explicit frontend target the
	// frontend tree stays absent (backend-only; the pipeline reports it).
	v2rendered := t.TempDir()
	if _, err := compile.Run(compile.Options{Pipeline: compile.PipelineV2, InputDir: base.InputDir, OutputDir: v2rendered, TemplatesDir: base.TemplatesDir, BackendTarget: "laravel"}); err != nil {
		t.Fatalf("v2 pipeline must run, got %v", err)
	}
	for _, required := range []string{
		"backend/app/Models/Customer.php",
		"backend/app/Http/Controllers/Api/CustomerController.php",
		".scc-manifest.json",
	} {
		if _, err := os.Stat(filepath.Join(v2rendered, filepath.FromSlash(required))); err != nil {
			t.Fatalf("v2 output missing %s: %v", required, err)
		}
	}
	// Same C1 side effect as above: the forbidden IR literals
	// "ir/backend.ir.yaml" / "ir/frontend.ir.yaml" are now the required IR
	// names, so they can no longer witness "no v1 IR leaked" here either.
	for _, forbidden := range []string{"frontend"} {
		if _, err := os.Stat(filepath.Join(v2rendered, filepath.FromSlash(forbidden))); err == nil {
			t.Fatalf("v2 output must not contain %s (no frontend target was requested)", forbidden)
		}
	}
	// v2 with an explicit frontend target renders the frontend tree next to
	// the backend one (S3b vue batch), through the same staging/publish path.
	v2both := t.TempDir()
	if _, err := compile.Run(compile.Options{Pipeline: compile.PipelineV2, InputDir: base.InputDir, OutputDir: v2both, TemplatesDir: base.TemplatesDir, BackendTarget: "laravel", FrontendTarget: "vue-tdesign"}); err != nil {
		t.Fatalf("v2 pipeline with frontend must run, got %v", err)
	}
	for _, required := range []string{
		"frontend/src/views/CustomerList.vue",
		"frontend/src/views/CustomerForm.vue",
		"frontend/src/api/customers.ts",
		"frontend/src/router/scc_routes.ts",
		"frontend/src/config/scc_menu.ts",
		"backend/app/Models/Customer.php",
	} {
		if _, err := os.Stat(filepath.Join(v2both, filepath.FromSlash(required))); err != nil {
			t.Fatalf("v2 dual-target output missing %s: %v", required, err)
		}
	}
	// A frontend target with no v2 directory is a hard error — no v1 fallback.
	if _, err := compile.Run(compile.Options{Pipeline: compile.PipelineV2, InputDir: base.InputDir, OutputDir: t.TempDir(), TemplatesDir: base.TemplatesDir, BackendTarget: "laravel", FrontendTarget: "no-such-v2-frontend"}); err == nil || !strings.Contains(err.Error(), "no v2 frontend target") {
		t.Fatalf("v2 with unknown frontend must fail, got %v", err)
	}
	// A backend target with no v2 directory is a hard error — no v1 fallback.
	if _, err := compile.Run(compile.Options{Pipeline: compile.PipelineV2, InputDir: base.InputDir, OutputDir: t.TempDir(), TemplatesDir: base.TemplatesDir, BackendTarget: "no-such-v2-target"}); err == nil || !strings.Contains(err.Error(), "no v2 backend target") {
		t.Fatalf("v2 with unknown backend must fail, got %v", err)
	}
	// Unknown values are rejected.
	if _, err := compile.Run(compile.Options{Pipeline: "v3", InputDir: base.InputDir, OutputDir: t.TempDir(), TemplatesDir: base.TemplatesDir}); err == nil || !strings.Contains(err.Error(), "unknown pipeline") {
		t.Fatalf("unknown pipeline must be rejected, got %v", err)
	}
}

func TestQuoteToCashDiagnosticsGolden(t *testing.T) {
	out := t.TempDir()
	result, err := compile.Run(compile.Options{
		Pipeline:       compile.PipelineV2,
		InputDir:       "../../conformance/level-1/quote-to-cash/input",
		OutputDir:      out,
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	})
	if err != nil {
		t.Fatal(err)
	}

	expectedBytes, err := os.ReadFile("../../conformance/level-1/quote-to-cash/expected/diagnostics.json")
	if err != nil {
		t.Fatal(err)
	}
	var expected []diagnostic.Diagnostic
	if err := json.Unmarshal(expectedBytes, &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result.Diagnostics, expected) {
		t.Fatalf("diagnostics mismatch\nwant: %#v\ngot:  %#v", expected, result.Diagnostics)
	}
	assertDiagnosticsFile(t, filepath.Join(out, "ir/diagnostics.json"), expected)
}

func TestCompileIsDeterministic(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")
	options := compile.Options{
		InputDir:       "../../examples/crm",
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	}
	options.OutputDir = first
	if _, err := compile.Run(options); err != nil {
		t.Fatal(err)
	}
	options.OutputDir = second
	if _, err := compile.Run(options); err != nil {
		t.Fatal(err)
	}

	firstFiles := readTree(t, first)
	secondFiles := readTree(t, second)
	if !reflect.DeepEqual(firstFiles, secondFiles) {
		t.Fatal("two compiles of the same input produced different output trees")
	}
}

// examples/led-erp-full is the only shipped sample with a document-flow
// derive that copies line fields, and the laravel-cap controller template is
// the only template that renders them. TestCompileIsDeterministic compiles
// examples/crm, which has neither, so the line-copy path had no end-to-end
// determinism guard: LineFieldColumns was built by ranging over a Go map, so
// the rendered $row['...'] = $line->...; lines came out in a different order
// on most compiles.
//
// Comparing two output trees is not enough on its own — with only four copied
// fields the two compiles coincide by chance roughly a third of the time, so
// a tree-equality-only assertion is a flaky red. This therefore also asserts
// the rendered order directly, which fails whenever the order is wrong, and
// then checks that the whole tree is byte-identical across runs.
func TestDocumentFlowCompileIsDeterministic(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")
	options := compile.Options{
		InputDir:       "../../examples/led-erp-full",
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel-cap",
		FrontendTarget: "vue-cap",
	}
	options.OutputDir = first
	if _, err := compile.Run(options); err != nil {
		t.Fatal(err)
	}
	options.OutputDir = second
	if _, err := compile.Run(options); err != nil {
		t.Fatal(err)
	}

	// The line copy renders as consecutive `$row['<target_column>'] =
	// $line-><source_column>;` statements, in LineFieldColumns order — sorted
	// by source field name, so product/qty/seq/tenant map to
	// product_id/shipped_qty/seq/tenant_id.
	const controller = "backend/app/Http/Controllers/Api/SalesOrderController.php"
	want := []string{"product_id", "shipped_qty", "seq", "tenant_id"}
	for _, dir := range []string{first, second} {
		got := lineCopyColumns(t, filepath.Join(dir, controller))
		if len(got) != len(want) {
			t.Fatalf("%s: rendered %d line copies (%v), want %d", dir, len(got), got, len(want))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s: line copy %d = %q, want %q (full: %v)", dir, i, got[i], want[i], got)
			}
		}
	}

	firstFiles := readTree(t, first)
	secondFiles := readTree(t, second)
	for rel, want := range firstFiles {
		got, ok := secondFiles[rel]
		if !ok {
			t.Errorf("%s missing from second compile", rel)
			continue
		}
		if !bytes.Equal(want, got) {
			t.Errorf("%s differs between two compiles of the same input", rel)
		}
	}
	for rel := range secondFiles {
		if _, ok := firstFiles[rel]; !ok {
			t.Errorf("%s only in second compile", rel)
		}
	}
}

// lineCopyColumns returns the target column of every `$row['x'] = $line->y;`
// statement in a rendered controller, in file order.
func lineCopyColumns(t *testing.T, path string) []string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var columns []string
	for _, line := range strings.Split(string(body), "\n") {
		_, rest, ok := strings.Cut(strings.TrimSpace(line), "$row['")
		if !ok {
			continue
		}
		column, _, ok := strings.Cut(rest, "'] = $line->")
		if !ok {
			continue
		}
		columns = append(columns, column)
	}
	return columns
}

func assertYAMLFile(t *testing.T, path string, got any) {
	t.Helper()
	gotBytes, err := yaml.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if werr := os.WriteFile(path, gotBytes, 0o644); werr != nil {
			t.Fatal(werr)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	wantBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var want any
	var gotNode any
	if err := yaml.Unmarshal(wantBytes, &want); err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(gotBytes, &gotNode); err != nil {
		t.Fatal(err)
	}
	wantNorm, _ := yaml.Marshal(want)
	gotNorm, _ := yaml.Marshal(gotNode)
	if string(wantNorm) != string(gotNorm) {
		t.Fatalf("golden mismatch for %s\nWANT:\n%s\nGOT:\n%s", path, wantNorm, gotNorm)
	}
}

func assertDiagnosticsFile(t *testing.T, path string, expected []diagnostic.Diagnostic) {
	t.Helper()
	if expected == nil {
		expected = []diagnostic.Diagnostic{}
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got []diagnostic.Diagnostic
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("diagnostics file mismatch\nwant: %#v\ngot:  %#v", expected, got)
	}
}

func readTree(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[relative] = bytes.Clone(body)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
