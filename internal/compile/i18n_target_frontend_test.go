package compile_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// GAP-010: the dynamic i18n track's target half (I18N-010 / I18N-011) used to
// run only when a BACKEND target was requested. `checkI18NTarget` reads a
// BIR premise (a declared `localized_string` field) and a target premise (a
// usable `storage.i18n`), and both premises hold on a frontend-only build —
// yet the check was skipped, so the build succeeded while rendering an
// application whose localized field has no storage contract behind it. That
// is the silent degradation RFC-0007 §11.6 forbids.
//
// The application MUST declare `locales:` to carry a `localized_string` at
// all (I18N-008, internal/bir/locales.go), so this fixture cannot avoid the
// static track's premise as well. That is why the assertion below is on the
// CODE, not on the exit status: with `locales:` declared and a target lacking
// `paths.i18n_catalog`, the frontend-only build already refused with
// I18N-013 before this gap was closed. Only I18N-010/I18N-011 separate the
// two states, and only they can prove the dynamic track now judges a
// frontend target.
func TestI18NFrontendOnlyRefusesLocalizedString(t *testing.T) {
	res, err := compile.Run(compile.Options{
		InputDir:       writeInput(t, localizedBusinessIR, ""),
		OutputDir:      filepath.Join(t.TempDir(), "out"),
		TemplatesDir:   "../../templates",
		FrontendTarget: "vue-tdesign",
	})
	if err == nil {
		t.Fatalf("a frontend-only build of an application declaring localized_string must fail: vue-tdesign declares no storage.i18n; it produced %s", listOutput(t, res))
	}
	if res == nil {
		t.Fatal("compile returned no result carrying the diagnostics")
	}
	var found []diagnostic.Diagnostic
	for _, d := range res.Diagnostics {
		if d.Code == "I18N-010" || d.Code == "I18N-011" {
			found = append(found, d)
		}
	}
	if len(found) == 0 {
		t.Fatalf("the dynamic track must judge the requested frontend target too: want I18N-010 or I18N-011 naming vue-tdesign, got %s", dump(res))
	}
	for _, d := range found {
		if d.Severity != diagnostic.SeverityError {
			t.Errorf("%s is %q, want error", d.Code, d.Severity)
		}
		// The location must name the requested FRONTEND target's storage
		// vocabulary — a diagnostic that only quoted the backend would leave
		// a frontend-only author with nothing to fix in their own target.
		if !strings.HasPrefix(d.Location, "storage.i18n") {
			t.Errorf("%s location = %q, want a storage.i18n path", d.Code, d.Location)
		}
		if !strings.Contains(d.Message, "vue-tdesign") {
			t.Errorf("%s must name the requested target: %s", d.Code, d.Message)
		}
	}
}

// The negative control for the test above: the dynamic track's premise is a
// declared `localized_string`, not "a frontend target was requested". A
// frontend-only build of an application that declares none must still build,
// or the fix would have turned the whole frontend-only path into a refusal.
func TestI18NFrontendOnlyWithoutLocalizedStringBuilds(t *testing.T) {
	if _, err := compile.Run(compile.Options{
		InputDir:       "testdata/frontendroutes/route-converge",
		OutputDir:      filepath.Join(t.TempDir(), "out"),
		TemplatesDir:   "../../templates",
		FrontendTarget: "vue-tdesign",
	}); err != nil {
		t.Fatalf("an application with no localized_string has no storage.i18n premise: %v", err)
	}
}

// The double-track path this gap must NOT move: laravel + vue-tdesign with a
// declared `localized_string` already refused, and it must keep refusing with
// exactly the diagnostic it refused with before — one I18N-010 naming
// laravel, at the backend's `storage.i18n.strategy`. Judge every requested
// target by appending both arms before checking for errors, and this test
// turns red (a second I18N-010 naming vue-tdesign joins the first), which is
// the overreach the closing criteria rule out: a build that already refuses
// on the storage-owning target must not grow a second refusal for the target
// that renders it.
func TestI18NDoubleTrackStillRefusesOnBackendFirst(t *testing.T) {
	res, err := compile.Run(compile.Options{
		InputDir:       writeInput(t, localizedBusinessIR, ""),
		OutputDir:      filepath.Join(t.TempDir(), "out"),
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	})
	if err == nil {
		t.Fatalf("laravel declares no storage.i18n; the build must keep refusing. It produced %s", listOutput(t, res))
	}
	if res == nil {
		t.Fatal("compile returned no result carrying the diagnostics")
	}
	var storage []diagnostic.Diagnostic
	for _, d := range res.Diagnostics {
		if d.Code == "I18N-010" || d.Code == "I18N-011" {
			storage = append(storage, d)
		}
	}
	if len(storage) != 1 {
		t.Fatalf("the double-track path's dynamic-i18n refusals changed: want exactly one, got %s", dump(res))
	}
	if got := storage[0]; !strings.Contains(got.Message, "target laravel ") || got.Location != "storage.i18n.strategy" {
		t.Fatalf("the double-track refusal must still be laravel's storage.i18n.strategy: %+v", got)
	}
	for _, d := range res.Diagnostics {
		if strings.Contains(d.Message, "vue-tdesign") && (d.Code == "I18N-010" || d.Code == "I18N-011") {
			t.Fatalf("the frontend target must not add a second dynamic-i18n refusal on a path that already refuses: %s", dump(res))
		}
	}
}
