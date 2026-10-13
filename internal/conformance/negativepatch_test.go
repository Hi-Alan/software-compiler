package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"gopkg.in/yaml.v3"
)

// TestAssertDiagnosticCodesAbsent pins the predicate the negative_patch runners
// use for absent_codes: error severity, symmetric with expect_codes. The
// warning case is the discriminating one — the positive runner's any-severity
// hasDiagnostic would call it present, this must not.
func TestAssertDiagnosticCodesAbsent(t *testing.T) {
	cases := []struct {
		name    string
		diags   []diagnostic.Diagnostic
		codes   []string
		wantErr bool
	}{
		{
			name:  "no codes asserted passes",
			diags: []diagnostic.Diagnostic{{Code: "PRES-045", Severity: diagnostic.SeverityError}},
			codes: nil,
		},
		{
			name:  "forbidden code absent passes",
			diags: []diagnostic.Diagnostic{{Code: "PRES-045", Severity: diagnostic.SeverityError}},
			codes: []string{"PRES-044"},
		},
		{
			name:    "forbidden error code present fails",
			diags:   []diagnostic.Diagnostic{{Code: "PRES-044", Severity: diagnostic.SeverityError}},
			codes:   []string{"PRES-044"},
			wantErr: true,
		},
		{
			name: "forbidden code present among others fails",
			diags: []diagnostic.Diagnostic{
				{Code: "PRES-045", Severity: diagnostic.SeverityError},
				{Code: "PRES-044", Severity: diagnostic.SeverityError},
			},
			codes:   []string{"PRES-044"},
			wantErr: true,
		},
		{
			// The error/warning distinction is the whole point of using
			// hasDiagnosticCode rather than hasDiagnostic: a warning sharing
			// the code is not the code the expect_codes half counts.
			name:    "warning severity is not counted as present",
			diags:   []diagnostic.Diagnostic{{Code: "PRES-044", Severity: diagnostic.SeverityWarning}},
			codes:   []string{"PRES-044"},
			wantErr: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := assertDiagnosticCodesAbsent(tc.diags, tc.codes)
			if tc.wantErr && err == nil {
				t.Fatalf("expected an error for %v", tc.codes)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

// TestAssertDiagnosticCodesExact pins the counting assertion: it counts at
// error severity only, {X: 0} is strictly equivalent to absent_codes: [X], and
// a code declared twice or not at all fails. The warning case is the
// discriminating one — an any-severity count would call a lone warning "one
// PRES-044", and this must not.
func TestAssertDiagnosticCodesExact(t *testing.T) {
	cases := []struct {
		name    string
		diags   []diagnostic.Diagnostic
		want    map[string]int
		wantErr bool
	}{
		{
			name:  "empty declaration passes",
			diags: []diagnostic.Diagnostic{{Code: "PRES-044", Severity: diagnostic.SeverityError}},
			want:  nil,
		},
		{
			name:  "count matches passes",
			diags: []diagnostic.Diagnostic{{Code: "PRES-044", Severity: diagnostic.SeverityError}},
			want:  map[string]int{"PRES-044": 1},
		},
		{
			name: "count too high fails",
			diags: []diagnostic.Diagnostic{
				{Code: "PRES-044", Severity: diagnostic.SeverityError},
				{Code: "PRES-044", Severity: diagnostic.SeverityError},
			},
			want:    map[string]int{"PRES-044": 1},
			wantErr: true,
		},
		{
			name:    "count too low fails",
			diags:   []diagnostic.Diagnostic{{Code: "PRES-045", Severity: diagnostic.SeverityError}},
			want:    map[string]int{"PRES-044": 1},
			wantErr: true,
		},
		{
			// {X: 0} is the same claim as absent_codes: [X] — see
			// assertDiagnosticCodesExact. Present ⇒ fail, absent ⇒ pass.
			name:    "zero value present fails",
			diags:   []diagnostic.Diagnostic{{Code: "PRES-044", Severity: diagnostic.SeverityError}},
			want:    map[string]int{"PRES-044": 0},
			wantErr: true,
		},
		{
			name:  "zero value absent passes",
			diags: []diagnostic.Diagnostic{{Code: "PRES-045", Severity: diagnostic.SeverityError}},
			want:  map[string]int{"PRES-044": 0},
		},
		{
			// The discriminating case: a warning sharing the code is not an
			// occurrence, so {X: 1} fails on it and {X: 0} passes.
			name:    "warning severity is not counted (want 1 fails)",
			diags:   []diagnostic.Diagnostic{{Code: "PRES-044", Severity: diagnostic.SeverityWarning}},
			want:    map[string]int{"PRES-044": 1},
			wantErr: true,
		},
		{
			name:  "warning severity is not counted (want 0 passes)",
			diags: []diagnostic.Diagnostic{{Code: "PRES-044", Severity: diagnostic.SeverityWarning}},
			want:  map[string]int{"PRES-044": 0},
		},
		{
			name: "multiple codes all matching passes",
			diags: []diagnostic.Diagnostic{
				{Code: "PRES-044", Severity: diagnostic.SeverityError},
				{Code: "PRES-045", Severity: diagnostic.SeverityError},
				{Code: "PRES-045", Severity: diagnostic.SeverityError},
			},
			want: map[string]int{"PRES-044": 1, "PRES-045": 2},
		},
		{
			name: "multiple codes one mismatch fails",
			diags: []diagnostic.Diagnostic{
				{Code: "PRES-044", Severity: diagnostic.SeverityError},
				{Code: "PRES-045", Severity: diagnostic.SeverityError},
			},
			want:    map[string]int{"PRES-044": 1, "PRES-045": 2},
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := assertDiagnosticCodesExact(tc.diags, tc.want)
			if tc.wantErr && err == nil {
				t.Fatalf("expected an error for %v", tc.want)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestParsePointerDecodesRFC6901Escapes(t *testing.T) {
	cases := []struct {
		pointer string
		want    []string
		wantErr bool
	}{
		{pointer: "", want: nil},
		{pointer: "/views", want: []string{"views"}},
		{pointer: "/entities/0/fields/2/name", want: []string{"entities", "0", "fields", "2", "name"}},
		{pointer: "/a~1b", want: []string{"a/b"}},
		{pointer: "/m~0n", want: []string{"m~n"}},
		{pointer: "/a~01b", want: []string{"a~1b"}},
		{pointer: "views", wantErr: true},
	}
	for _, tc := range cases {
		got, err := parsePointer(tc.pointer)
		if tc.wantErr {
			if err == nil {
				t.Errorf("parsePointer(%q): expected an error", tc.pointer)
			}
			continue
		}
		if err != nil {
			t.Errorf("parsePointer(%q): %v", tc.pointer, err)
			continue
		}
		if len(got) != len(tc.want) {
			t.Errorf("parsePointer(%q) = %v, want %v", tc.pointer, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("parsePointer(%q)[%d] = %q, want %q", tc.pointer, i, got[i], tc.want[i])
			}
		}
	}
}

// TestApplyPatchOps covers every op in the closed set against mapping and
// sequence nodes, plus the failure messages a bad path must produce.
func TestApplyPatchOps(t *testing.T) {
	const doc = `version: "0.1"
app: demo
views:
  - id: a
    kind: list
  - id: b
    kind: form
tags:
  primary: yes
`
	t.Run("replace scalar", func(t *testing.T) {
		got := applyPatchesToYAML(t, doc, Patch{Op: patchOpReplace, Path: "/app", Value: "other"})
		if !strings.Contains(got, "app: other") {
			t.Errorf("replace did not take effect:\n%s", got)
		}
	})
	t.Run("add sequence append", func(t *testing.T) {
		got := applyPatchesToYAML(t, doc, Patch{
			Op: patchOpAdd, Path: "/views/-",
			Value: map[string]any{"id": "c", "kind": "detail"},
		})
		if !strings.Contains(got, "id: c") {
			t.Errorf("append did not take effect:\n%s", got)
		}
	})
	t.Run("add sequence insert at index", func(t *testing.T) {
		got := applyPatchesToYAML(t, doc, Patch{
			Op: patchOpAdd, Path: "/views/0",
			Value: map[string]any{"id": "z", "kind": "form"},
		})
		if strings.Index(got, "id: z") > strings.Index(got, "id: a") {
			t.Errorf("insert at index 0 landed after the existing first element:\n%s", got)
		}
	})
	t.Run("remove mapping key", func(t *testing.T) {
		got := applyPatchesToYAML(t, doc, Patch{Op: patchOpRemove, Path: "/tags"})
		if strings.Contains(got, "primary:") {
			t.Errorf("remove left the key in place:\n%s", got)
		}
		if !strings.Contains(got, "app: demo") {
			t.Errorf("remove dropped an untouched key:\n%s", got)
		}
	})
	t.Run("remove sequence element", func(t *testing.T) {
		got := applyPatchesToYAML(t, doc, Patch{Op: patchOpRemove, Path: "/views/0"})
		if strings.Contains(got, "id: a") {
			t.Errorf("remove left the element in place:\n%s", got)
		}
		if !strings.Contains(got, "id: b") {
			t.Errorf("remove dropped the wrong element:\n%s", got)
		}
	})
	t.Run("replace whole document", func(t *testing.T) {
		got := applyPatchesToYAML(t, doc, Patch{
			Op: patchOpReplace, Path: "",
			Value: map[string]any{"version": "0.2"},
		})
		if strings.Contains(got, "views:") || !strings.Contains(got, `version: "0.2"`) {
			t.Errorf("document replace did not take effect:\n%s", got)
		}
	})
	t.Run("patches apply in order", func(t *testing.T) {
		got := applyPatchesToYAML(t, doc,
			Patch{Op: patchOpReplace, Path: "/app", Value: "first"},
			Patch{Op: patchOpReplace, Path: "/app", Value: "second"},
		)
		if !strings.Contains(got, "app: second") {
			t.Errorf("patches did not apply in declaration order:\n%s", got)
		}
	})
}

// TestApplyPatchRejectsBadInput is the negative half: every one of these must
// fail with a message that names the problem, not silently no-op.
func TestApplyPatchRejectsBadInput(t *testing.T) {
	const doc = `app: demo
views:
  - id: a
`
	cases := []struct {
		name     string
		patch    Patch
		wantText string
	}{
		{"unknown op", Patch{Op: "upsert", Path: "/app", Value: "x"}, "unknown op"},
		{"pointer without leading slash", Patch{Op: patchOpReplace, Path: "app", Value: "x"}, "must start with"},
		{"missing mapping key", Patch{Op: patchOpReplace, Path: "/absent", Value: "x"}, "does not exist"},
		{"missing key under existing parent", Patch{Op: patchOpReplace, Path: "/views/7", Value: "x"}, "out of range"},
		{"descend into scalar", Patch{Op: patchOpReplace, Path: "/app/nested", Value: "x"}, "scalar"},
		{"non-numeric sequence index", Patch{Op: patchOpReplace, Path: "/views/first", Value: "x"}, "not a sequence index"},
		{"dash on replace", Patch{Op: patchOpReplace, Path: "/views/-", Value: "x"}, "only valid for add"},
		{"dash mid-pointer", Patch{Op: patchOpReplace, Path: "/views/-/id", Value: "x"}, "only valid as the last token"},
		{"remove document root", Patch{Op: patchOpRemove, Path: ""}, "refusing to remove"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var node yaml.Node
			if err := yaml.Unmarshal([]byte(doc), &node); err != nil {
				t.Fatal(err)
			}
			err := applyPatch(&node, tc.patch)
			if err == nil {
				t.Fatalf("expected an error for %+v", tc.patch)
			}
			if !strings.Contains(err.Error(), tc.wantText) {
				t.Errorf("error %q does not mention %q", err.Error(), tc.wantText)
			}
		})
	}
}

// TestApplyPatchPreservesUntouchedContent guards the reason for patching a node
// tree instead of round-tripping through a generic value: comments on lines the
// patch does not target must survive.
func TestApplyPatchPreservesUntouchedContent(t *testing.T) {
	const doc = `# leading comment
version: "0.1"
# comment on an untouched key
app: demo
views: # comment on a sequence
  - id: a
`
	got := applyPatchesToYAML(t, doc, Patch{Op: patchOpReplace, Path: "/app", Value: "other"})
	for _, want := range []string{
		"# leading comment",
		"# comment on an untouched key",
		"# comment on a sequence",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("patch discarded %q:\n%s", want, got)
		}
	}
}

func TestLoadNegativePatchCasesValidatesManifest(t *testing.T) {
	cases := []struct {
		name     string
		manifest string
		wantText string
	}{
		{
			name:     "missing id",
			manifest: "tests:\n  - type: negative_patch\n    base: input\n    patches: [{file: a.yaml, op: remove, path: /x}]\n    expect_codes: [E-1]\n",
			wantText: "missing an id",
		},
		{
			name:     "missing base",
			manifest: "tests:\n  - id: a\n    type: negative_patch\n    patches: [{file: a.yaml, op: remove, path: /x}]\n    expect_codes: [E-1]\n",
			wantText: "missing base",
		},
		{
			name:     "no patches",
			manifest: "tests:\n  - id: a\n    type: negative_patch\n    base: input\n    expect_codes: [E-1]\n",
			wantText: "no patches",
		},
		{
			name:     "no expect_codes",
			manifest: "tests:\n  - id: a\n    type: negative_patch\n    base: input\n    patches: [{file: a.yaml, op: remove, path: /x}]\n",
			wantText: "no expect_codes",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "manifest.yaml")
			if err := os.WriteFile(path, []byte(tc.manifest), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := loadNegativePatchCases(path)
			if err == nil {
				t.Fatalf("expected an error for %s", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantText) {
				t.Errorf("error %q does not mention %q", err.Error(), tc.wantText)
			}
		})
	}
}

// TestLoadNegativePatchCasesSkipsOtherTypes confirms the manifest's other test
// types are documentation for checks the runner asserts directly, not inputs to
// this loader.
func TestLoadNegativePatchCasesSkipsOtherTypes(t *testing.T) {
	manifest := `tests:
  - id: presentation.compose_column
    type: generated_target
  - id: data_projection.pres_proj_001
    type: negative_patch
    base: input
    patches: [{file: presentation.yaml, op: add, path: /views/-, value: {id: x}}]
    expect_codes: [PRES-PROJ-001]
    expect_no_publish: true
`
	path := filepath.Join(t.TempDir(), "manifest.yaml")
	if err := os.WriteFile(path, []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	cases, err := loadNegativePatchCases(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 1 || cases[0].id != "data_projection.pres_proj_001" {
		t.Fatalf("expected only the negative_patch entry, got %+v", cases)
	}
	if !cases[0].expectNoPublish {
		t.Error("expect_no_publish: true was not decoded")
	}
}

// TestMaterializePatchedSampleLeavesBaseUntouched is the property that lets
// CheckClosedSetCoverage recompile the same base once per value.
func TestMaterializePatchedSampleLeavesBaseUntouched(t *testing.T) {
	base := t.TempDir()
	original := "app: demo\nviews:\n  - id: a\n"
	if err := os.WriteFile(filepath.Join(base, "presentation.yaml"), []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	first, cleanup, err := materializePatchedSample(negativePatchCase{
		baseDir: base,
		patches: []Patch{{File: "presentation.yaml", Op: patchOpReplace, Path: "/app", Value: "changed"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	patched, err := os.ReadFile(filepath.Join(first, "presentation.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(patched), "app: changed") {
		t.Errorf("patch was not applied:\n%s", patched)
	}
	cleanup()

	second, cleanup, err := materializePatchedSample(negativePatchCase{
		baseDir: base,
		patches: []Patch{{File: "presentation.yaml", Op: patchOpReplace, Path: "/app", Value: "changed"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if first == second {
		t.Error("materialize reused a directory; a stale patch could leak between cases")
	}
	after, err := os.ReadFile(filepath.Join(base, "presentation.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != original {
		t.Errorf("base sample was mutated: got %q, want %q", after, original)
	}
}

func applyPatchesToYAML(t *testing.T, doc string, patches ...Patch) string {
	t.Helper()
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(doc), &node); err != nil {
		t.Fatal(err)
	}
	for _, p := range patches {
		if err := applyPatch(&node, p); err != nil {
			t.Fatalf("applyPatch(%+v): %v", p, err)
		}
	}
	body, err := yaml.Marshal(&node)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
