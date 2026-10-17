package compile

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// i18nStrategyClosed is the closed set RFC-0007 §11.6 compares. The compiler
// does not pick a default; a target that names something else — or nothing —
// fails I18N-010 rather than writing a string column.
var i18nStrategyClosed = map[string]bool{
	"entity_json":       true,
	"per_field_json":    true,
	"translation_table": true,
	"locale_columns":    true,
}

// jsonI18NStrategies are the two strategies whose document shape §11.6 fixes
// as `{field: {locale: text}}`, and which therefore must name a column and a
// column type.
var jsonI18NStrategies = map[string]bool{
	"entity_json":    true,
	"per_field_json": true,
}

// checkI18NTargetCatalog enforces the static track's target half (RFC-0007
// §11.8, D-46): an application that declares `locales:` must render through a
// target that has somewhere to write the catalogs. A target with no
// `paths.i18n_catalog` slot cannot publish them, and a build that succeeds
// while dropping every translation is exactly the silent degradation §11
// forbids. The slot is asked of the target, never matched against a list of
// target names, so a new target that declares the slot is covered on arrival.
//
// This is deliberately NOT folded into checkI18NTarget: that function's
// premise is a declared `localized_string` field, this one's is a declared
// `locales:`. One function serving both premises would leave an application
// with locales and no localized_string succeeding in silence — the shape this
// code exists to reject.
func checkI18NTargetCatalog(locales []string, target *render2.Target) []diagnostic.Diagnostic {
	if len(locales) == 0 || target == nil || target.HasSlot("i18n_catalog") {
		return nil
	}
	return []diagnostic.Diagnostic{{
		Code: "I18N-013", Severity: diagnostic.SeverityError,
		Location: "paths.i18n_catalog",
		Message: fmt.Sprintf("target %s has no i18n product path: it declares no paths.i18n_catalog slot, so the catalogs for this application's locales: [%s] could not be written; the build refuses rather than publish an application whose every translation is missing",
			target.Name, strings.Join(locales, ", ")),
		Source: trace.DocumentElement("target.yaml"),
	}}
}

// checkI18NTarget enforces the dynamic track's target half (RFC-0007 §11.6,
// S6b-B): a BIR that declares `localized_string` needs a target whose
// storage.i18n can honour the declaration, and any search over such a field
// needs a strategy that supports it. Both are explicit refusals; neither ever
// degrades to a source-language-only behaviour (I18N-011).
func checkI18NTarget(be *tir.Backend, target *render2.Target) []diagnostic.Diagnostic {
	if be == nil || target == nil {
		return nil
	}
	localized := map[string]map[string]bool{}
	for _, entity := range be.Entities {
		for _, field := range entity.Fields {
			if field.Type != "localized_string" {
				continue
			}
			if localized[entity.Name] == nil {
				localized[entity.Name] = map[string]bool{}
			}
			localized[entity.Name][field.Name] = true
		}
	}
	if len(localized) == 0 {
		return nil
	}
	src := trace.DocumentElement("target.yaml")
	add := func(code string, location, message string) diagnostic.Diagnostic {
		return diagnostic.Diagnostic{
			Code: code, Severity: diagnostic.SeverityError,
			Location: location, Message: message, Source: src,
		}
	}

	strategy := target.Storage.I18N
	if !i18nStrategyClosed[strategy.Strategy] {
		return []diagnostic.Diagnostic{add("I18N-010", "storage.i18n.strategy",
			fmt.Sprintf("target %s declares no usable storage.i18n strategy for the localized_string fields in this application (declared: %q; supported: entity_json, per_field_json, translation_table, locale_columns)",
				target.Name, strategy.Strategy))}
	}
	if jsonI18NStrategies[strategy.Strategy] && (strategy.Column == "" || strategy.ColumnType == "") {
		return []diagnostic.Diagnostic{add("I18N-010", "storage.i18n",
			fmt.Sprintf("target %s selects storage.i18n.strategy %q but does not declare both storage.i18n.column and storage.i18n.column_type",
				target.Name, strategy.Strategy))}
	}

	var out []diagnostic.Diagnostic
	for _, ep := range be.Endpoints {
		fields := localized[ep.Resource]
		if len(fields) == 0 {
			continue
		}
		// C7 / D1: locale MAY take part in query, filter, sort and search —
		// the question is only whether the selected strategy can do it. Every
		// declared surface is checked, not just keyword search: a sort over a
		// JSON column that the strategy cannot index would otherwise fall
		// back to the source language in silence, which is exactly what
		// I18N-011 forbids.
		hits := map[string][]string{}
		note := func(surface string, names []string) {
			for _, name := range names {
				if fields[name] {
					hits[surface] = append(hits[surface], name)
				}
			}
		}
		note("search", []string{ep.Search})
		note("search", ep.SearchFields)
		if ep.Requests != nil {
			note("sort", ep.Requests.Sortable)
			note("search", ep.Requests.SearchKeys)
		}
		if len(hits) == 0 || strategy.Searchable {
			continue
		}
		surfaces := make([]string, 0, len(hits))
		for surface := range hits {
			surfaces = append(surfaces, surface)
		}
		sort.Strings(surfaces)
		var parts []string
		for _, surface := range surfaces {
			names := hits[surface]
			sort.Strings(names)
			parts = append(parts, surface+"("+strings.Join(names, ", ")+")")
		}
		out = append(out, add("I18N-011", "endpoints["+ep.Path+"]",
			fmt.Sprintf("entity %s declares localized_string field(s) in its query surface %s, but target %s's storage.i18n strategy %q cannot serve them; the build refuses rather than silently ordering/searching by the source language",
				ep.Resource, strings.Join(parts, " "), target.Name, strategy.Strategy)))
	}
	return out
}
