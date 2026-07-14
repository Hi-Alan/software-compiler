package render_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/render"
)

func TestParseAndExecuteJetOverlay(t *testing.T) {
	dir := t.TempDir()
	tmpl := filepath.Join(dir, "hello.jet")
	content := `Hello {{ .Name }}!
{{- if len(.Items) > 0 }}
Items: {{ quoteList(.Items) }}
{{- end }}
`
	if err := os.WriteFile(tmpl, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	set, err := render.ParseOverlays(dir, map[string]any{
		"quoteList": func(items []string) string {
			quoted := make([]string, len(items))
			for i, s := range items {
				quoted[i] = "'" + s + "'"
			}
			return strings.Join(quoted, ", ")
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(dir, "out.txt")
	err = render.ExecuteTemplate(set, "hello.jet", out, map[string]any{
		"Name":  "CRM",
		"Items": []string{"a", "b"},
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want := "Hello CRM!\nItems: 'a', 'b'\n"
	if string(got) != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestParseOverlaysRejectsEmptyDir(t *testing.T) {
	_, err := render.ParseOverlays(t.TempDir(), nil)
	if err == nil {
		t.Fatal("expected error for empty overlays dir")
	}
}

func TestParseOverlaysRecursive(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "methods")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shell.jet"), []byte(`SHELL{{ .Body }}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "list.jet"), []byte(`LIST`), 0o644); err != nil {
		t.Fatal(err)
	}
	// Non-jet must be ignored
	if err := os.WriteFile(filepath.Join(dir, "registry.yaml"), []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	set, err := render.ParseOverlays(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := render.ExecuteToString(set, "methods/list.jet", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != "LIST" {
		t.Fatalf("got %q", got)
	}
}

func TestExecuteDoesNotHTMLEscape(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "code.jet"), []byte(`{{ .Code }}`), 0o644); err != nil {
		t.Fatal(err)
	}
	set, err := render.ParseOverlays(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out.php")
	if err := render.ExecuteTemplate(set, "code.jet", out, map[string]any{
		"Code": `echo "<ok>";`,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `echo "<ok>";` {
		t.Fatalf("HTML escaping leaked into codegen: %q", got)
	}
}

func TestOverlayRegistryResolveAndCompose(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "methods"), 0o755); err != nil {
		t.Fatal(err)
	}
	regYAML := `version: 1
actions:
  list: methods/list.jet
  create: methods/create.jet
action_methods:
  list: index
  create: store
`
	if err := os.WriteFile(filepath.Join(dir, "registry.yaml"), []byte(regYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "methods", "list.jet"), []byte("/*list*/"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "methods", "create.jet"), []byte("/*create*/"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shell.jet"), []byte(`{{ .MethodsBody }}`), 0o644); err != nil {
		t.Fatal(err)
	}

	reg, err := render.LoadOverlayRegistry(dir)
	if err != nil {
		t.Fatal(err)
	}

	set, err := render.ParseOverlays(dir, nil)
	if err != nil {
		t.Fatal(err)
	}

	body, err := render.ComposeFragments(set, reg, "actions", []string{"list", "create"}, func(string) any {
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if body != "/*list*//*create*/" {
		t.Fatalf("compose got %q", body)
	}

	methods, err := reg.MapActionMethods([]string{"list", "create"})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(methods, ","); got != "index,store" {
		t.Fatalf("action methods got %q", got)
	}
}

func TestOverlayRegistryMissingKey(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "registry.yaml"), []byte(`version: 1
actions:
  list: methods/list.jet
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "methods"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "methods", "list.jet"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Need at least one jet for ParseOverlays if called; registry-only tests don't need it.
	reg, err := render.LoadOverlayRegistry(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = reg.Resolve("actions", "export")
	if err == nil {
		t.Fatal("expected not registered error")
	}
	if !strings.Contains(err.Error(), "not registered") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(err.Error(), "list") {
		t.Fatalf("error should list known keys: %v", err)
	}
}

func TestOverlayRegistryMissingFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "registry.yaml"), []byte(`version: 1
actions:
  create: methods/create.jet
`), 0o644); err != nil {
		t.Fatal(err)
	}
	reg, err := render.LoadOverlayRegistry(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = reg.Resolve("actions", "create")
	if err == nil {
		t.Fatal("expected missing file error")
	}
	if !strings.Contains(err.Error(), "file missing") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOverlayRegistryPreflightAggregates(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "registry.yaml"), []byte(`version: 1
actions:
  list: methods/list.jet
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "methods"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "methods", "list.jet"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	reg, err := render.LoadOverlayRegistry(dir)
	if err != nil {
		t.Fatal(err)
	}
	err = reg.Preflight("actions", []string{"list", "export", "archive"})
	if err == nil {
		t.Fatal("expected preflight error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "export") || !strings.Contains(msg, "archive") {
		t.Fatalf("expected aggregated missing keys, got: %v", err)
	}
	if !strings.Contains(msg, "scc overlay:") {
		t.Fatalf("expected scc overlay prefix, got: %v", err)
	}
}

func TestNestedFragmentPreservesLeadingSpaces(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "fields", "string")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	// Jet strips spaces before a leading {{ on a line; emit indent via string literal.
	if err := os.WriteFile(filepath.Join(sub, "init.jet"), []byte("{{\"  \"}}{{ .Name }}: '',\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	set, err := render.ParseOverlays(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := render.ExecuteToString(set, "fields/string/init.jet", map[string]any{"Name": "name"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "  name: '',\n" {
		t.Fatalf("got %q", out)
	}
}
