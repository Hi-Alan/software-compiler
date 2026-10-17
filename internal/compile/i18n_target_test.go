package compile

import (
	"strings"
	"testing"

	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

func localizedBackend() *tir.Backend {
	return &tir.Backend{
		Entities: []tir.Entity{{
			Name:   "Article",
			Fields: []tir.Field{{Name: "title", Type: "localized_string", Locales: []string{"zh_CN", "en"}}},
		}},
		Endpoints: []tir.Endpoint{{
			Resource:     "Article",
			Path:         "/articles",
			SearchFields: []string{"title"},
		}},
	}
}

func targetWithI18N(strategy render2.I18NStorageDesc) *render2.Target {
	return &render2.Target{Name: "t", Storage: render2.StorageDesc{I18N: strategy}}
}

// TestCheckI18NTargetRefusesMissingStrategy is the I18N-010 half: no strategy,
// an unknown strategy and a JSON strategy missing its column vocabulary all
// fail the same way.
func TestCheckI18NTargetRefusesMissingStrategy(t *testing.T) {
	cases := []render2.I18NStorageDesc{
		{},
		{Strategy: "magic"},
		{Strategy: "entity_json"},
	}
	for _, strategy := range cases {
		diags := checkI18NTarget(localizedBackend(), targetWithI18N(strategy))
		if len(diags) == 0 || diags[0].Code != "I18N-010" {
			t.Fatalf("strategy %+v: expected I18N-010, got %+v", strategy, diags)
		}
	}
}

// TestCheckI18NTargetRefusesUnsupportedSearch is I18N-011: a strategy that
// cannot serve a localized field must refuse, never silently order by the
// source language. All declared surfaces are covered — a sort over the same
// field is as much a locale decision as a keyword search.
func TestCheckI18NTargetRefusesUnsupportedSearch(t *testing.T) {
	strategy := render2.I18NStorageDesc{Strategy: "entity_json", Column: "i18n", ColumnType: "json", Searchable: false}
	diags := checkI18NTarget(localizedBackend(), targetWithI18N(strategy))
	if len(diags) != 1 || diags[0].Code != "I18N-011" {
		t.Fatalf("expected I18N-011, got %+v", diags)
	}
	if !strings.Contains(diags[0].Message, "search(title)") {
		t.Errorf("the refusal does not name the surface: %s", diags[0].Message)
	}

	sorted := localizedBackend()
	sorted.Endpoints[0].SearchFields = nil
	sorted.Endpoints[0].Requests = &tir.RequestSurface{Sortable: []string{"title"}}
	diags = checkI18NTarget(sorted, targetWithI18N(strategy))
	if len(diags) != 1 || diags[0].Code != "I18N-011" || !strings.Contains(diags[0].Message, "sort(title)") {
		t.Fatalf("a declared sort over a localized field must refuse too, got %+v", diags)
	}

	strategy.Searchable = true
	if diags := checkI18NTarget(localizedBackend(), targetWithI18N(strategy)); len(diags) != 0 {
		t.Fatalf("expected no diagnostics when the strategy supports search, got %+v", diags)
	}
}

// TestCheckI18NTargetIgnoresNoLocalizedFields is the negative control: an
// application with no localized_string field is judged by nothing.
func TestCheckI18NTargetIgnoresNoLocalizedFields(t *testing.T) {
	be := localizedBackend()
	be.Entities[0].Fields[0].Type = "string"
	if diags := checkI18NTarget(be, targetWithI18N(render2.I18NStorageDesc{})); len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %+v", diags)
	}
}
