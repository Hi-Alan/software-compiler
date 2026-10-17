// Package i18n is the compiler side of the static localization track
// (RFC-0007 §11.1–§11.4, S6b-B).
//
// Division of labour (§11.0): the KEY SYSTEM is a compiler mechanism — the
// keys are a function of IR coordinates and the set of producers is closed —
// while the SPELLING of a key's carrier (JSON vs PHP), the output path and
// the target's own chrome vocabulary belong to the target. This package
// therefore derives keys from the BIR / TIR, loads the single input corpus
// that feeds every target, validates it against the closed key set and
// produces the missing-key report. It writes nothing into the input tree.
//
// Key set (RFC-0007 §11.1). Producers #1–#7 and #9 are live; #8, #10, #11 are
// deliberately absent (D6 / D7 — no stable coordinate, so no key), and #12
// (chrome: ui.* / err.* / locale.*) belongs to the target, not the compiler.
package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// CorpusDir is the input corpus directory, relative to the compile input dir
// (RFC-0007 §11.2). It is a compiler input contract, not target vocabulary:
// the same corpus feeds the frontend and the backend target.
const CorpusDir = "i18n"

// chromePrefixes are the fixed shell vocabulary (RFC-0007 §11.1 row 12, D-...).
// They carry no IR coordinate, so the unknown-key judgement (I18N-005 /
// I18N-006) must not apply to them — otherwise a target's own shell corpus
// would be reported as an orphan key the moment it is placed beside the
// derived ones. §11.1 states this exclusion is mandatory in the classifier.
var chromePrefixes = []string{"ui.", "err.", "locale."}

// CorpusRelPath is the corpus file path for one locale, relative to the input
// directory.
func CorpusRelPath(locale string) string {
	return filepath.ToSlash(filepath.Join(CorpusDir, locale+".yaml"))
}

// ScaffoldBytes is the seed content `scc i18n scaffold` writes for one locale:
// the file-name locale plus every derived key with an EMPTY value. The empty
// value is deliberate — the source text lives in the BIR / PS label (§11.4),
// and copying it here would create a second authority. An empty translation
// is treated as missing by Load and by the catalog builder, so a seeded file
// cannot silently render blank text.
func ScaffoldBytes(locale string, keys []tir.I18NKey) []byte {
	sorted := append([]tir.I18NKey(nil), keys...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Key < sorted[j].Key })
	var b strings.Builder
	b.WriteString("# Seeded by `scc i18n scaffold`. Fill in the translations.\n")
	b.WriteString("# This file is never rewritten by a compile; an existing file is preserved.\n")
	fmt.Fprintf(&b, "locale: %s\n", locale)
	for _, k := range sorted {
		fmt.Fprintf(&b, "%s: \"\"\n", k.Key)
	}
	return []byte(b.String())
}

// Catalog is the loaded input corpus plus the source-language facts.
type Catalog struct {
	// Source is the source (and fallback) language: the first entry of the
	// BIR `locales:` list (§11.3). Empty when the application declares none.
	Source string
	// Locales is the declared language list, in declaration order.
	Locales []string
	// Messages maps locale -> key -> text, for every corpus file that passed
	// the locale checks. The source language never has a file (§11.4).
	Messages map[string]map[string]string
	// Present records the locales a corpus file was found for.
	Present map[string]bool
}

// Report is the missing-key report (RFC-0007 §11.2: generated output, written
// into the product tree, never back into the input directory).
type Report struct {
	Source string `json:"source"`
	// MissingCorpora lists declared locales with no corpus file.
	MissingCorpora []string `json:"missing_corpora,omitempty"`
	// MissingKeys maps a locale to the derived keys its corpus omits.
	MissingKeys map[string][]string `json:"missing_keys,omitempty"`
}

// HasFindings reports whether the report contains anything worth writing.
func (r *Report) HasFindings() bool {
	return r != nil && (len(r.MissingCorpora) != 0 || len(r.MissingKeys) != 0)
}

// ViewID is the stable page coordinate the view-scope keys are built from
// (RFC-0007 §11.1 #6 / #7). The TIR page carries Path and Label but no PS
// view id, so the path is the only stable coordinate a page has: strip the
// leading slash, replace "/" with ".", and drop the ":" of a route parameter.
//
//	/customers        -> customers
//	/customers/create -> customers.create
//	/customers/:id/edit -> customers.id.edit
func ViewID(path string) string {
	p := strings.TrimPrefix(path, "/")
	p = strings.ReplaceAll(p, "/", ".")
	p = strings.ReplaceAll(p, ":", "")
	if p == "" {
		return "root"
	}
	return p
}

// MenuKey is the menu-scope key (RFC-0007 §11.1 #9, D5): "menu." plus the
// path with its leading "/" removed and the remaining "/" replaced by ".".
func MenuKey(path string) string {
	return "menu." + strings.ReplaceAll(strings.TrimPrefix(path, "/"), "/", ".")
}

// Derive returns the closed set of derived keys, in a deterministic order.
// The source text is the value the BIR / PS already carries — the corpus is
// never consulted (§11.4: source text has exactly one authority).
//
// cropped is DP's D2-narrowed crop set (entity -> field -> true), read from
// the one place that classifies it (projection.CroppedSet). A field in that
// set gets NO key at all, which is RFC-0007 §11.5 C9 on the static track:
// "字段被裁 → 原值与全部译文一并裁；授权以字段为单位，不以 locale 为单位".
// Deriving a label key for a field no response can carry would publish the
// field's existence (and its translations) through the catalog, and the
// catalog is rendered once for every reader, so no runtime filter could take
// it back. A nil map means "nothing is cropped".
func Derive(doc *bir.Document, fe *tir.Frontend, cropped map[string]map[string]bool) []tir.I18NKey {
	if doc == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []tir.I18NKey
	add := func(key, group, source string) {
		if key == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, tir.I18NKey{Key: key, Group: group, Source: source})
	}

	// #1 app.title
	add("app.title", tir.I18NGroupApp, doc.App.Title)

	for _, entity := range doc.Entities {
		// #2 <Entity>.label
		add(entity.Name+".label", tir.I18NGroupEntities, entity.Label)
		for _, field := range entity.Fields {
			// C9: a cropped field contributes no key, so no label and no
			// enum-value translation of it can reach a rendered catalog.
			if cropped[entity.Name][field.Name] {
				continue
			}
			label := field.Label
			if strings.TrimSpace(label) == "" {
				// sc-mini's EffectiveLabel: a field with no label displays
				// its own name. The key exists either way, so a translator
				// can supply one without the IR changing.
				label = field.Name
			}
			// #3 <Entity>.fields.<f>.label
			add(fmt.Sprintf("%s.fields.%s.label", entity.Name, field.Name), tir.I18NGroupEntities, label)
			// #4 <Entity>.fields.<f>.values.<v> — source text is the token
			// itself (D6: PS has no per-value label yet).
			for _, value := range field.Values {
				add(fmt.Sprintf("%s.fields.%s.values.%s", entity.Name, field.Name, value), tir.I18NGroupEntities, value)
			}
		}
		// #5 <Entity>.constraints.<name>.message
		for _, c := range entity.Constraints {
			if c.Name == "" || strings.TrimSpace(c.Message) == "" {
				continue
			}
			add(fmt.Sprintf("%s.constraints.%s.message", entity.Name, c.Name), tir.I18NGroupEntities, c.Message)
		}
	}

	if fe == nil {
		return out
	}
	for _, page := range fe.Pages {
		view := ViewID(page.Path)
		// #6 <viewID>.label — source is tir.Page.Label (PS View has no
		// label field; §11.1 #6).
		add(view+".label", tir.I18NGroupViews, page.Label)
		// #7 <viewID>.columns.<col>.label
		for _, col := range page.Columns {
			add(fmt.Sprintf("%s.columns.%s.label", view, col.Name), tir.I18NGroupViews, col.Label)
		}
	}
	for _, menu := range fe.Menus {
		// #9 menu.<path>
		add(MenuKey(menu.Path), tir.I18NGroupMenu, menu.Title)
	}
	return out
}

// rawCorpus is one parsed corpus file.
type rawCorpus struct {
	file   string
	locale string
	inline string
	texts  map[string]string
}

// Load reads <inputDir>/i18n/*.yaml, validates the file-level locale rules
// and pairs the corpus with the derived key set. It never writes to inputDir
// (§11.2: the compile / validate path has no input-side writes).
func Load(inputDir string, doc *bir.Document, keys []tir.I18NKey) (*Catalog, *Report, []diagnostic.Diagnostic) {
	cat := &Catalog{Messages: map[string]map[string]string{}, Present: map[string]bool{}}
	report := &Report{MissingKeys: map[string][]string{}}
	if doc == nil || len(doc.Locales) == 0 {
		return cat, report, nil
	}
	cat.Source = doc.Locales[0]
	cat.Locales = append([]string(nil), doc.Locales...)
	report.Source = cat.Source

	var diags []diagnostic.Diagnostic
	add := func(code string, sev diagnostic.Severity, location, message, file string) {
		diags = append(diags, diagnostic.Diagnostic{
			Code: code, Severity: sev, Location: location, Message: message,
			Source: trace.DocumentElement(filepath.ToSlash(filepath.Join(CorpusDir, file))),
		})
	}

	entries, err := os.ReadDir(filepath.Join(inputDir, CorpusDir))
	if err != nil {
		if !os.IsNotExist(err) {
			add("PROC-005", diagnostic.SeverityError, CorpusDir,
				fmt.Sprintf("cannot read the i18n corpus directory: %v", err), CorpusDir)
		}
		// A missing directory is legal. Every declared non-source locale is
		// then reported by the I18N-002 pass below.
	} else {
		var files []string
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if ext != ".yaml" && ext != ".yml" {
				continue
			}
			files = append(files, e.Name())
		}
		sort.Strings(files)

		for _, name := range files {
			locale := strings.TrimSuffix(name, filepath.Ext(name))
			raw, rerr := readCorpus(filepath.Join(inputDir, CorpusDir, name), locale)
			if rerr != nil {
				add("PROC-004", diagnostic.SeverityError, name, rerr.Error(), name)
				continue
			}
			if raw.inline != "" && raw.inline != raw.locale {
				// §11.4: the FILE NAME is authoritative; the inline locale is
				// an optional redundant assertion. Disagreement is I18N-003.
				add("I18N-003", diagnostic.SeverityError, name,
					fmt.Sprintf("corpus file %q declares locale %q inline; the file name is authoritative and they disagree", name, raw.inline), name)
				continue
			}
			if raw.locale == cat.Source {
				// §11.4: the source language has no corpus file — its text
				// lives in the BIR / PS label and nowhere else.
				add("I18N-004", diagnostic.SeverityError, name,
					fmt.Sprintf("corpus file %q targets the source language %q; source text belongs to the BIR / PS label, not the corpus", name, raw.locale), name)
				continue
			}
			declared := false
			for _, l := range cat.Locales {
				if l == raw.locale {
					declared = true
					break
				}
			}
			if !declared {
				// No code covers "corpus for an undeclared locale" in
				// RFC-0007 §11.9; the gap is recorded in the S6b-B report.
				// The file is read but its messages never reach a rendered
				// catalog, because rendering iterates the declared list.
				continue
			}
			cat.Present[raw.locale] = true
			cat.Messages[raw.locale] = raw.texts
			checkUnknownKeys(raw, keys, add)
		}
	}

	// I18N-002 (warning): a declared non-source locale with no corpus file.
	for _, locale := range cat.Locales[1:] {
		if !cat.Present[locale] {
			report.MissingCorpora = append(report.MissingCorpora, locale)
			add("I18N-002", diagnostic.SeverityWarning, filepath.ToSlash(filepath.Join(CorpusDir, locale+".yaml")),
				fmt.Sprintf("declared locale %q has no corpus file", locale), locale+".yaml")
		}
	}

	// I18N-002 (warning): a corpus omits a derived key.
	for _, locale := range cat.Locales[1:] {
		texts, ok := cat.Messages[locale]
		if !ok {
			continue
		}
		var missing []string
		for _, k := range keys {
			// An empty value is equivalent to an absent key (RFC-0007
			// §11.5 C3): a scaffold placeholder must not pass as a
			// translation, or the catalog would render blank text.
			if text, ok := texts[k.Key]; !ok || strings.TrimSpace(text) == "" {
				missing = append(missing, k.Key)
			}
		}
		if len(missing) == 0 {
			continue
		}
		sort.Strings(missing)
		report.MissingKeys[locale] = missing
		add("I18N-002", diagnostic.SeverityWarning, filepath.ToSlash(filepath.Join(CorpusDir, locale+".yaml")),
			fmt.Sprintf("corpus %q is missing %d derived key(s): %s", locale, len(missing), strings.Join(missing, ", ")), locale+".yaml")
	}
	return cat, report, diags
}

// readCorpus parses one corpus file. The shape is a flat map of key -> text
// with an optional reserved top-level `locale:` entry:
//
//	locale: en
//	app.title: CRM
//	Customer.label: Customer
//
// A non-string message value is a serialization error (PROC-004), never a
// silently dropped translation.
func readCorpus(path, locale string) (*rawCorpus, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(path), err)
	}
	out := &rawCorpus{file: filepath.Base(path), locale: locale, texts: map[string]string{}}
	for k, v := range raw {
		if k == "locale" {
			s, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("%s: the reserved `locale` entry must be a string", filepath.Base(path))
			}
			out.inline = s
			continue
		}
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("%s: message %q must be a string, got %T", filepath.Base(path), k, v)
		}
		out.texts[k] = s
	}
	return out, nil
}

// checkUnknownKeys classifies every key a corpus supplies but the IR does not
// derive (RFC-0007 §11.9 I18N-005 / I18N-006). Chrome prefixes are excluded
// up front: they are the target's own shell vocabulary (§11.1 row 12).
func checkUnknownKeys(raw *rawCorpus, keys []tir.I18NKey, add func(string, diagnostic.Severity, string, string, string)) {
	known := make(map[string]bool, len(keys))
	top := map[string]bool{"app": true, "menu": true}
	for _, k := range keys {
		known[k.Key] = true
		seg, _, _ := strings.Cut(k.Key, ".")
		top[seg] = true
	}
	unknown := make([]string, 0)
	for key := range raw.texts {
		if known[key] || hasChromePrefix(key) {
			continue
		}
		unknown = append(unknown, key)
	}
	sort.Strings(unknown)
	for _, key := range unknown {
		seg, _, _ := strings.Cut(key, ".")
		if top[seg] {
			// The top-level coordinate exists in the IR, so the key is a
			// misspelling / stale member rather than an orphan namespace.
			add("I18N-005", diagnostic.SeverityError, raw.file,
				fmt.Sprintf("corpus key %q is unknown, but its top-level coordinate %q exists in the IR", key, seg), raw.file)
			continue
		}
		add("I18N-006", diagnostic.SeverityWarning, raw.file,
			fmt.Sprintf("corpus key %q has a top-level coordinate %q that is not in the IR", key, seg), raw.file)
	}
}

func hasChromePrefix(key string) bool {
	for _, p := range chromePrefixes {
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}
