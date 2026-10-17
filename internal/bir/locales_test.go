package bir_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// localesDoc is the smallest document that can carry the top-level
// `locales:` section (BIR 0.6, RFC-0007 §11.3).
const localesDoc = `
version: "0.6"
app: { name: x, title: X }
locales: %s
entities:
  - name: Foo
    label: Foo
    patterns: [crud]
    fields:
      - { name: name, type: string }
`

func parseLocales(t *testing.T, version, locales string) ([]diagnostic.Diagnostic, error) {
	t.Helper()
	doc := strings.Replace(localesDoc, `"0.6"`, `"`+version+`"`, 1)
	doc = strings.Replace(doc, "%s", locales, 1)
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
	return diagnostics, err
}

func TestLocalesPositive(t *testing.T) {
	diagnostics, err := parseLocales(t, "0.6", "[zh_CN, en]")
	if err != nil {
		t.Fatalf("expected valid at 0.6, got %v: %v", err, diagnostics)
	}
	if diagnostic.HasErrors(diagnostics) {
		t.Fatalf("unexpected errors: %v", diagnostics)
	}
}

// TestLocalesVersionGate pins the version bit: `locales:` is a 0.6 declaration.
// The gate reuses PROC-001 — the family code for "this declaration requires a
// newer Business IR version" — and adds no new number (RFC-0007 §11.3 note,
// owner ruling 2026-10-16: 0.5 belongs to RFC-0023's temporal types).
func TestLocalesVersionGate(t *testing.T) {
	for _, version := range []string{"0.1", "0.2", "0.3", "0.4", "0.5"} {
		diagnostics, err := parseLocales(t, version, "[zh_CN, en]")
		if err == nil {
			t.Fatalf("version %s: expected the locales declaration to be rejected", version)
		}
		found := false
		for _, d := range diagnostics {
			if d.Code == "PROC-001" && strings.Contains(d.Message, "locales requires Business IR version 0.6") {
				found = true
			}
		}
		if !found {
			t.Fatalf("version %s: missing PROC-001 locales gate: %v", version, diagnostics)
		}
	}
}

func TestLocalesRejectsInvalidDeclarations(t *testing.T) {
	cases := []struct {
		name    string
		locales string
		want    string
	}{
		{"empty table", "[]", "must not be an empty table"},
		{"duplicate", "[zh_CN, en, zh_CN]", "duplicated"},
		{"malformed tag", "[zh_CN, zh CN]", "malformed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			diagnostics, err := parseLocales(t, "0.6", tc.locales)
			if err == nil {
				t.Fatalf("expected %s to be rejected", tc.name)
			}
			found := false
			for _, d := range diagnostics {
				if d.Code == "I18N-012" && strings.Contains(d.Message, tc.want) {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing I18N-012 (%q): %v", tc.want, diagnostics)
			}
		})
	}
}

// TestEarlierVersionsStillLegal is the additive-MINOR assertion: admitting 0.6
// must not re-close any 0.1–0.5 declaration. The document below declares no
// `locales:`, which is the legal shape for an application that does not use
// i18n.
func TestEarlierVersionsStillLegal(t *testing.T) {
	for _, version := range []string{"0.1", "0.2", "0.3", "0.4", "0.5", "0.6"} {
		doc := strings.Replace(localesDoc, `"0.6"`, `"`+version+`"`, 1)
		doc = strings.Replace(doc, "locales: %s\n", "", 1)
		_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
		if err != nil || diagnostic.HasErrors(diagnostics) {
			t.Fatalf("version %s without locales: expected valid, got %v: %v", version, err, diagnostics)
		}
	}
}

// localizedDoc is a 0.6 document with one localized_string field.
const localizedDoc = `
version: "0.6"
app: { name: x, title: X }
locales: [zh_CN, en]
entities:
  - name: Article
    label: 文章
    patterns: [crud]
    fields:
      - name: title
        type: localized_string
%s
`

func TestLocalizedStringPositive(t *testing.T) {
	doc := strings.Replace(localizedDoc, "%s", "", 1)
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
	if err != nil || diagnostic.HasErrors(diagnostics) {
		t.Fatalf("expected valid localized_string: %v / %v", err, diagnostics)
	}
}

func TestLocalizedStringVersionGate(t *testing.T) {
	doc := strings.Replace(strings.Replace(localizedDoc, `"0.6"`, `"0.5"`, 1), "%s", "", 1)
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
	if err == nil {
		t.Fatal("expected localized_string to be rejected at 0.5")
	}
	found := false
	for _, d := range diagnostics {
		if d.Code == "PROC-001" && strings.Contains(d.Message, "localized_string") {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing PROC-001 localized_string gate: %v", diagnostics)
	}
}

func TestLocalizedStringLocalesConstraint(t *testing.T) {
	cases := []struct {
		name  string
		extra string
		code  string
		want  string
	}{
		{"locale outside application list", "        locales: [zh_CN, ja_JP]", "I18N-008", "ja_JP"},
		{"fallback outside field locales", "        locales: [zh_CN]\n        fallback: en", "I18N-009", "en"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := strings.Replace(localizedDoc, "%s", tc.extra, 1)
			_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
			if err == nil {
				t.Fatalf("expected %s to be rejected", tc.name)
			}
			found := false
			for _, d := range diagnostics {
				if d.Code == tc.code && strings.Contains(d.Message, tc.want) {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing %s naming %q: %v", tc.code, tc.want, diagnostics)
			}
		})
	}
}
