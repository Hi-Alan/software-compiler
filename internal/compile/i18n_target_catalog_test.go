package compile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// The I18N-013 half of the target contract (D-46, S6b-B §9.6): an application
// that declares `locales:` needs a target that has somewhere to write the
// catalogs. The two cap targets declare `paths.i18n_catalog`; the non-cap
// ones (laravel, vue-tdesign, gin) declare no i18n product path at all, so a
// locale-declaring application rendered through them used to succeed while
// producing no corpus — the silent degradation RFC-0007 forbids.
//
// The check is per TARGET, not per build: laravel + vue-tdesign with locales
// is two refusals, not one.
func TestI18NRefusesTargetWithoutCatalogSlot(t *testing.T) {
	// A. locales + laravel + vue-tdesign: both requested targets refuse.
	input := writeInput(t, i18nBusinessIR, i18nEnglishCorpus)
	res, err := compile.Run(compile.Options{
		InputDir:       input,
		OutputDir:      filepath.Join(t.TempDir(), "out"),
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	})
	if err == nil {
		t.Fatalf("a locale-declaring application compiled with laravel + vue-tdesign must fail; it produced %s", listOutput(t, res))
	}
	var named []string
	for _, d := range res.Diagnostics {
		if d.Code != "I18N-013" {
			continue
		}
		if d.Severity != diagnostic.SeverityError {
			t.Errorf("I18N-013 is %q, want error", d.Severity)
		}
		if d.Location != "paths.i18n_catalog" {
			t.Errorf("I18N-013 location = %q, want paths.i18n_catalog", d.Location)
		}
		if !strings.Contains(d.Message, "i18n_catalog") {
			t.Errorf("I18N-013 must name the missing slot: %s", d.Message)
		}
		for _, target := range []string{"laravel", "vue-tdesign"} {
			if strings.Contains(d.Message, "target "+target+" ") {
				named = append(named, target)
			}
		}
	}
	if len(named) != 2 || named[0] == named[1] {
		t.Fatalf("want one I18N-013 naming laravel and one naming vue-tdesign, got %v (all: %s)", named, dump(res))
	}

	// B. locales + laravel-cap + vue-cap: both declare the slot, so the same
	// application builds (TestI18NCompilerOutput is this state end to end).
	if _, err := compile.Run(compile.Options{
		InputDir:       input,
		OutputDir:      filepath.Join(t.TempDir(), "out"),
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel-cap",
		FrontendTarget: "vue-cap",
	}); err != nil {
		t.Fatalf("the cap targets declare paths.i18n_catalog; the build must succeed: %v", err)
	}

	// C. no locales + laravel + vue-tdesign: nothing to publish, nothing to
	// refuse. The non-cap targets stay usable by every other application.
	plain := strings.Replace(i18nBusinessIR, "locales: [zh_CN, en]\n", "", 1)
	if plain == i18nBusinessIR {
		t.Fatal("the fixture no longer carries the locales line; state C would silently test state A")
	}
	if _, err := compile.Run(compile.Options{
		InputDir:       writeInput(t, plain, ""),
		OutputDir:      filepath.Join(t.TempDir(), "out"),
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	}); err != nil {
		t.Fatalf("an application that declares no locales has no i18n product path to miss: %v", err)
	}

	// D. locales with no target requested: the IR-only path renders nothing,
	// so it has no target to judge (I18N-013 condition 2).
	if _, err := compile.Run(compile.Options{
		InputDir:  writeInput(t, i18nBusinessIR, i18nEnglishCorpus),
		OutputDir: filepath.Join(t.TempDir(), "out"),
	}); err != nil {
		t.Fatalf("the IR-only path renders no target, so it must not refuse: %v", err)
	}
}

func writeInput(t *testing.T, business, corpus string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "business.ir.yaml"), []byte(business), 0o644); err != nil {
		t.Fatal(err)
	}
	if corpus == "" {
		return dir
	}
	if err := os.MkdirAll(filepath.Join(dir, "i18n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "i18n", "en.yaml"), []byte(corpus), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func listOutput(t *testing.T, res *compile.Result) string {
	t.Helper()
	if res == nil {
		return "no result"
	}
	names := make([]string, 0, len(res.Diagnostics))
	for _, d := range res.Diagnostics {
		names = append(names, d.Code)
	}
	return "diagnostics [" + strings.Join(names, ", ") + "]"
}

func dump(res *compile.Result) string {
	if res == nil {
		return "no result"
	}
	out := make([]string, 0, len(res.Diagnostics))
	for _, d := range res.Diagnostics {
		out = append(out, d.Code+" "+d.Message)
	}
	return strings.Join(out, " | ")
}
