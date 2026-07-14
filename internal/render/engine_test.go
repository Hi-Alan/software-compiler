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
