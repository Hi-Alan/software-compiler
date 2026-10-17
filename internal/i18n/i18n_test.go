package i18n_test

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/i18n"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

func sampleDoc() *bir.Document {
	return &bir.Document{
		Version: "0.6",
		App:     bir.App{Name: "crm", Title: "客户管理"},
		Locales: []string{"zh_CN", "en"},
		Entities: []bir.Entity{{
			Name:  "Customer",
			Label: "客户",
			Fields: []bir.Field{
				{Name: "name", Type: "string", Label: "名称"},
				{Name: "level", Type: "enum", Values: []string{"gold", "silver"}},
			},
			Constraints: []bir.Constraint{{Name: "name_required", Message: "名称必填"}},
		}},
	}
}

func sampleFrontend() *tir.Frontend {
	return &tir.Frontend{
		Pages: []tir.Page{{
			Kind:   "list",
			Entity: "Customer",
			Label:  "客户",
			Path:   "/customers",
			Columns: []tir.PageCol{
				{Name: "name", Label: "名称"},
				{Name: "level", Label: "等级"},
			},
		}},
		Menus: []tir.Menu{{Title: "客户", Path: "/customers"}},
	}
}

func keyNames(keys []tir.I18NKey) []string {
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, k.Key)
	}
	sort.Strings(out)
	return out
}

// TestDeriveClosedKeySet pins the RFC-0007 §11.1 producer set: #1–#7 and #9
// only. #8 / #10 / #11 must not appear (D6 / D7), and the chrome family
// (#12) never comes from the compiler.
func TestDeriveClosedKeySet(t *testing.T) {
	got := keyNames(i18n.Derive(sampleDoc(), sampleFrontend(), nil))
	want := []string{
		"Customer.constraints.name_required.message",
		"Customer.fields.level.label",
		"Customer.fields.level.values.gold",
		"Customer.fields.level.values.silver",
		"Customer.fields.name.label",
		"Customer.label",
		"app.title",
		"customers.columns.level.label",
		"customers.columns.name.label",
		"customers.label",
		"menu.customers",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("derived keys:\n got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// Source text for #4 is the enum token itself (D6), and for #3 a field
	// with no label falls back to its own name (sc-mini EffectiveLabel).
	for _, k := range i18n.Derive(sampleDoc(), sampleFrontend(), nil) {
		switch k.Key {
		case "Customer.fields.level.values.gold":
			if k.Source != "gold" {
				t.Errorf("enum source = %q, want the token", k.Source)
			}
		case "Customer.fields.name.label":
			if k.Source != "名称" {
				t.Errorf("field label source = %q", k.Source)
			}
		}
	}
}

// TestDeriveCropsAuthorizedFields is C9 on the static track: a field DP has
// cropped contributes no key — neither its label nor its enum values — so no
// translation of it can reach the one catalog every reader receives. The
// entity's own label and constraints are entity-level facts, not field facts,
// and stay.
func TestDeriveCropsAuthorizedFields(t *testing.T) {
	cropped := map[string]map[string]bool{"Customer": {"level": true}}
	got := keyNames(i18n.Derive(sampleDoc(), sampleFrontend(), cropped))
	for _, key := range got {
		if strings.HasPrefix(key, "Customer.fields.level") {
			t.Fatalf("a cropped field still derived %q", key)
		}
	}
	if !contains(got, "Customer.fields.name.label") {
		t.Fatalf("cropping one field must not crop its siblings: %v", got)
	}
	if !contains(got, "Customer.label") {
		t.Fatalf("the entity label is not a field and must survive: %v", got)
	}
}

func writeCorpus(t *testing.T, dir, name, body string) {	t.Helper()
	path := filepath.Join(dir, i18n.CorpusDir)
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func codesWithMessages(diags []diagnostic.Diagnostic) map[string]string {
	out := map[string]string{}
	for _, d := range diags {
		out[d.Code] = d.Message
	}
	return out
}

func TestLoadReportsMissingCorpusAndKeys(t *testing.T) {
	dir := t.TempDir()
	// en is declared but its corpus omits two derived keys.
	writeCorpus(t, dir, "en.yaml", "locale: en\napp.title: CRM\nCustomer.label: Customer\n")
	doc := sampleDoc()
	keys := i18n.Derive(doc, sampleFrontend(), nil)
	_, report, diags := i18n.Load(dir, doc, keys)

	byCode := codesWithMessages(diags)
	if _, ok := byCode["I18N-002"]; !ok {
		t.Fatalf("missing I18N-002: %v", diags)
	}
	if len(report.MissingKeys["en"]) == 0 {
		t.Fatalf("missing-key report is empty: %+v", report)
	}
	if !contains(report.MissingKeys["en"], "Customer.fields.name.label") {
		t.Fatalf("report does not name the derived key: %+v", report.MissingKeys)
	}
	if diagnostic.HasErrors(diags) {
		t.Fatalf("a missing key is a warning, not an error: %v", diags)
	}
}

func TestLoadRejectsSourceLocaleCorpus(t *testing.T) {
	dir := t.TempDir()
	writeCorpus(t, dir, "zh_CN.yaml", "app.title: 客户管理\n")
	doc := sampleDoc()
	_, _, diags := i18n.Load(dir, doc, i18n.Derive(doc, sampleFrontend(), nil))
	if !hasCode(diags, "I18N-004") {
		t.Fatalf("expected I18N-004 for a source-language corpus: %v", diags)
	}
}

func TestLoadRejectsInlineLocaleMismatch(t *testing.T) {
	dir := t.TempDir()
	writeCorpus(t, dir, "en.yaml", "locale: fr\napp.title: CRM\n")
	doc := sampleDoc()
	_, _, diags := i18n.Load(dir, doc, i18n.Derive(doc, sampleFrontend(), nil))
	if !hasCode(diags, "I18N-003") {
		t.Fatalf("expected I18N-003: %v", diags)
	}
}

// TestLoadClassifiesUnknownKeys is the two-code partition: a typo under an
// existing top-level coordinate is I18N-005 (error), an orphan namespace is
// I18N-006 (warning), and chrome prefixes are excluded from BOTH — that
// exclusion is what keeps a target's own shell corpus from being reported.
func TestLoadClassifiesUnknownKeys(t *testing.T) {
	dir := t.TempDir()
	writeCorpus(t, dir, "en.yaml", strings.Join([]string{
		"locale: en",
		"app.title: CRM",
		"Customer.label: Customer",
		"Customer.nope: x",         // top-level exists -> I18N-005
		"ghost.label: Ghost",       // top-level missing -> I18N-006
		"ui.action.save: Save",     // chrome -> excluded
		"err.not_found: Not found", // chrome -> excluded
		"locale.label: Language",   // chrome -> excluded
	}, "\n")+"\n")
	doc := sampleDoc()
	_, _, diags := i18n.Load(dir, doc, i18n.Derive(doc, sampleFrontend(), nil))
	if !hasCode(diags, "I18N-005") {
		t.Fatalf("expected I18N-005: %v", diags)
	}
	if !hasCode(diags, "I18N-006") {
		t.Fatalf("expected I18N-006: %v", diags)
	}
	for _, d := range diags {
		if d.Code == "I18N-005" && strings.HasPrefix(d.Message, "corpus key \"ui.") {
			t.Fatalf("chrome key was not excluded from I18N-005: %v", d)
		}
		if d.Code == "I18N-006" && strings.HasPrefix(d.Message, "corpus key \"err.") {
			t.Fatalf("chrome key was not excluded from I18N-006: %v", d)
		}
	}
}

// TestLoadDoesNotWriteInputDir is the §11.2 side-effect ban: the compile
// path may not create the sc-mini `.source` lock or anything else in the
// corpus directory.
func TestLoadDoesNotWriteInputDir(t *testing.T) {
	dir := t.TempDir()
	writeCorpus(t, dir, "en.yaml", "app.title: CRM\n")
	before := dirEntries(t, filepath.Join(dir, i18n.CorpusDir))
	doc := sampleDoc()
	i18n.Load(dir, doc, i18n.Derive(doc, sampleFrontend(), nil))
	after := dirEntries(t, filepath.Join(dir, i18n.CorpusDir))
	if strings.Join(before, ",") != strings.Join(after, ",") {
		t.Fatalf("Load wrote into the input corpus dir: before=%v after=%v", before, after)
	}
}

func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out
}

func hasCode(diags []diagnostic.Diagnostic, code string) bool {
	for _, d := range diags {
		if d.Code == code {
			return true
		}
	}
	return false
}

func contains(items []string, want string) bool {
	for _, it := range items {
		if it == want {
			return true
		}
	}
	return false
}
