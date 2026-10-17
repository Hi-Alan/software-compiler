package v2

import (
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/i18n"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// pageViewID is the view-scope key coordinate for a page path. The key
// builders live in internal/i18n (one derivation, two readers: the key set and
// the render contexts cannot drift).
func pageViewID(path string) string { return i18n.ViewID(path) }

// fieldLabelKey is #3; form fields reuse the entity-level key (§11.1).
func fieldLabelKey(entity, field string) string {
	return entity + ".fields." + field + ".label"
}

// enumValueKey is #4.
func enumValueKey(entity, field, value string) string {
	return entity + ".fields." + field + ".values." + value
}

// i18nGroupOrder is the laravel group closed set in a stable order
// (RFC-0007 §11.8). Only groups that actually carry a key produce a file.
var i18nGroupOrder = []string{
	tir.I18NGroupApp,
	tir.I18NGroupEntities,
	tir.I18NGroupViews,
	tir.I18NGroupMenu,
}

// I18NEntry is one key / text pair in a rendered catalog.
type I18NEntry struct {
	Key  string
	Text string
}

// I18NContext is the context one catalog overlay renders against.
//
// Locale is the declared tag verbatim. IsSource marks the source language,
// whose catalog is built from the IR's source text: the source language has
// no corpus file (§11.4), so there is no other place its catalog could come
// from. Group is empty on a frontend target, where one JSON holds every key.
type I18NContext struct {
	Locale   string
	Source   string
	IsSource bool
	Group    string
	Entries  []I18NEntry
}

// i18nContexts builds the catalog contexts for one overlay.
//
// A target-locale entry is emitted only for keys the corpus supplies. Missing
// keys are NOT filled with source text here: doing so would make a missing
// translation look translated at runtime, while the missing-key report
// (I18N-002) is the one place that fact belongs. The runtime fallback to the
// source language is the shell's job (vue-i18n fallbackLocale / Laravel's
// translator), which is why the catalogs can be sparse.
func i18nContexts(carrier *tir.I18N, cat *i18n.Catalog, groups []string) []*I18NContext {
	if carrier == nil || cat == nil || len(carrier.Locales) == 0 {
		return nil
	}
	if len(groups) == 0 {
		groups = []string{""}
	}
	var out []*I18NContext
	for _, group := range groups {
		for _, locale := range carrier.Locales {
			ctx := &I18NContext{
				Locale:   locale,
				Source:   carrier.Source,
				IsSource: locale == carrier.Source,
				Group:    group,
			}
			for _, k := range carrier.Keys {
				if group != "" && k.Group != group {
					continue
				}
				if ctx.IsSource {
					ctx.Entries = append(ctx.Entries, I18NEntry{Key: k.Key, Text: k.Source})
					continue
				}
				// An empty translation is equivalent to a missing one
				// (RFC-0007 §11.5 C3): omit it so the runtime falls back
				// instead of rendering blank text.
				if text, ok := cat.Messages[locale][k.Key]; ok && strings.TrimSpace(text) != "" {
					ctx.Entries = append(ctx.Entries, I18NEntry{Key: k.Key, Text: text})
				}
			}
			sort.Slice(ctx.Entries, func(i, j int) bool { return ctx.Entries[i].Key < ctx.Entries[j].Key })
			// "无对应 key 的 group 不产出文件" (§11.8): a locale with no
			// translated key for this group produces no file at all.
			if len(ctx.Entries) == 0 {
				continue
			}
			out = append(out, ctx)
		}
	}
	return out
}

// i18nGroups returns the groups the carrier's key set actually contains, in
// the closed-set order. A group with no key produces no file.
func i18nGroups(carrier *tir.I18N) []string {
	if carrier == nil {
		return nil
	}
	present := map[string]bool{}
	for _, k := range carrier.Keys {
		present[k.Group] = true
	}
	out := make([]string, 0, len(present))
	for _, g := range i18nGroupOrder {
		if present[g] {
			out = append(out, g)
		}
	}
	return out
}
