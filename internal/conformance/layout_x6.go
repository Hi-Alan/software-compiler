package conformance

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/tir"
	"gopkg.in/yaml.v3"
)

// This file is the layout.x6 extension (S6a batch 2): the `layout` pattern's
// positive and negative coverage.
//
// The POSITIVE half is here rather than in the manifest because the property
// under test is not "this compile passed" — it is "each of the five migrated
// modes reaches the Frontend IR with the geometry its declaration asked for".
// A whole-document golden would technically cover that, and is the wrong shape
// for two reasons:
//
//   - it is ONE comparison. A mode whose tree was silently emptied moves the
//     golden, but the failure says "frontend.ir.yaml drifted" and names neither
//     the mode nor the tree. Five per-mode goldens give five comparisons, each
//     naming one mode, and a reader who sees "side-main drifted" knows which
//     template to look at;
//   - five per-mode goldens let a MUTATION be attributed. The depth-ceiling gate
//     in particular is only meaningful if breaking it turns one specific
//     comparison red; see TestLayoutDepthCeilingGateBearsWeight.
//
// The whole-document golden is still compared (v2GoldenLayoutShowcase), because
// the per-mode goldens deliberately extract a SUBTREE — and a subtree extraction
// that silently stopped matching a page would leave the pages themselves
// unchecked. Both halves are needed: the per-mode ones say WHICH mode, the
// document one says the pages still exist.

// v2GoldenLayoutShowcase covers examples/layout-showcase.
//
// Its name needs no `conformance-` prefix because it is an `examples/`-sourced
// golden and no other golden in this tree claims the name — the disambiguation
// rule (v2GoldenDir) applies to names an `examples/` sample already occupies,
// and this one is that sample.
const v2GoldenLayoutShowcase = "layout-showcase"

// The per-mode and per-non-mode goldens are compared by the eight literal call
// sites in runLayoutModeGoldens rather than from a table, on purpose — see the
// note there. This comment records the three facts a table would otherwise have
// carried, because each was wrong in the first draft and each wrong spelling is
// indistinguishable from a dropped lowering.
//
//   - the page paths are spelled with UNDERSCORES, because that is what the
//     compiler emits: the path is the view's entity name pluralized, so
//     `layout-side-main-end` → `LayoutSideMainEnd` → `/layout_side_main_ends`.
//     Written hyphenated first, every per-mode golden reported "page is absent
//     from the frontend IR". The hyphenated spelling is the shape a reader
//     expects, which is why it survived review: nothing had ever compared it.
//   - `layout-side-main-ends` and `layout-side-main-start` are TWO views sharing
//     one mode. Only the `end` one is pinned; the `start` twin differs solely in
//     `side:`, and the two together are what show `side` reaches the emitted
//     class at all.
//   - the three NON-mode views (legacy synthesis, arrange group, nested
//     template) are pinned alongside the five modes. Without them a mode-table
//     regression could be satisfied by every mode looking like the last one:
//     each of those three carries a property no single-mode golden holds.

// runLayoutX6 executes the layout.x6 extension.
//
// The order is deliberate: the negative cases run FIRST. They assert refusals,
// and a positive golden compared on top of a base sample that no longer compiles
// would report "golden drifted" for what is really a base-sample breakage.
func runLayoutX6(opts Options, recordPass func(string)) error {
	root := filepath.Join(opts.SuiteDir, "extensions", "layout.x6")
	if err := RunNegativePatchCases(
		filepath.Join(root, "manifest.yaml"),
		opts.TemplatesDir,
		"layout.x6.negative_patch",
		recordPass,
	); err != nil {
		return err
	}
	return runLayoutModeGoldens(opts, root, recordPass)
}

// runLayoutModeGoldens compiles the showcase once and compares one golden per
// mode (and one per non-mode view), each recorded under its own check ID.
func runLayoutModeGoldens(opts Options, root string, recordPass func(string)) error {
	sample, err := runV2Sample("examples/layout-showcase", v2GoldenDir(opts, v2GoldenLayoutShowcase))
	if err != nil {
		return confError("layout.x6.golden", err)
	}
	// The whole document first: the per-mode goldens below read SUBTREES out of
	// it, so a lowering that dropped a page would otherwise turn every per-mode
	// comparison into "page not found" — five failures that all mean one thing.
	if err := sample.compare("frontend.ir.yaml"); err != nil {
		return confError("layout.x6.frontend_projection", err)
	}
	recordPass("layout.x6.frontend_projection")

	pages, err := decodeLayoutPages(sample.artifacts["frontend.ir.yaml"])
	if err != nil {
		return confError("layout.x6.golden", err)
	}

	// One comparison, one recorded check, one golden file per mode. The five
	// calls below are deliberately NOT a loop: a loop is one comparison point
	// wearing five hats, and "which modes have their golden read?" is then
	// unanswerable from the source. Writing them out makes the comparison points
	// findable, which is the whole reason this file does not loop.
	sideMain, err := layoutSubtree(pages, "/layout_side_main_ends")
	if err != nil {
		return confError("layout.x6.golden.side-main", err)
	}
	if err := compareLayoutGolden(root, "side-main.layout.yaml", sideMain); err != nil {
		return confError("layout.x6.golden.side-main", err)
	}
	recordPass("layout.x6.golden.side-main")

	dblSide, err := layoutSubtree(pages, "/layout_dbl_sides")
	if err != nil {
		return confError("layout.x6.golden.dbl-side", err)
	}
	if err := compareLayoutGolden(root, "dbl-side.layout.yaml", dblSide); err != nil {
		return confError("layout.x6.golden.dbl-side", err)
	}
	recordPass("layout.x6.golden.dbl-side")

	stack2, err := layoutSubtree(pages, "/layout_stack2s")
	if err != nil {
		return confError("layout.x6.golden.stack-2", err)
	}
	if err := compareLayoutGolden(root, "stack-2.layout.yaml", stack2); err != nil {
		return confError("layout.x6.golden.stack-2", err)
	}
	recordPass("layout.x6.golden.stack-2")

	stack3, err := layoutSubtree(pages, "/layout_stack3s")
	if err != nil {
		return confError("layout.x6.golden.stack-3", err)
	}
	if err := compareLayoutGolden(root, "stack-3.layout.yaml", stack3); err != nil {
		return confError("layout.x6.golden.stack-3", err)
	}
	recordPass("layout.x6.golden.stack-3")

	nsew, err := layoutSubtree(pages, "/layout_nsews")
	if err != nil {
		return confError("layout.x6.golden.nsew", err)
	}
	if err := compareLayoutGolden(root, "nsew.layout.yaml", nsew); err != nil {
		return confError("layout.x6.golden.nsew", err)
	}
	recordPass("layout.x6.golden.nsew")

	legacy, err := layoutSubtree(pages, "/layout_legacies")
	if err != nil {
		return confError("layout.x6.golden.legacy", err)
	}
	if err := compareLayoutGolden(root, "legacy-synthesis.layout.yaml", legacy); err != nil {
		return confError("layout.x6.golden.legacy", err)
	}
	recordPass("layout.x6.golden.legacy")

	arrange, err := layoutSubtree(pages, "/layout_arrange_rows")
	if err != nil {
		return confError("layout.x6.golden.arrange", err)
	}
	if err := compareLayoutGolden(root, "arrange-group.layout.yaml", arrange); err != nil {
		return confError("layout.x6.golden.arrange", err)
	}
	recordPass("layout.x6.golden.arrange")

	nested, err := layoutSubtree(pages, "/layout_nesteds")
	if err != nil {
		return confError("layout.x6.golden.nested", err)
	}
	if err := compareLayoutGolden(root, "nested-template.layout.yaml", nested); err != nil {
		return confError("layout.x6.golden.nested", err)
	}
	recordPass("layout.x6.golden.nested")
	return nil
}

// decodeLayoutPages parses the emitted frontend IR and indexes its pages by path.
func decodeLayoutPages(body string) (map[string]*tir.Page, error) {
	var fe tir.Frontend
	if err := yaml.Unmarshal([]byte(body), &fe); err != nil {
		return nil, fmt.Errorf("parse frontend IR: %w", err)
	}
	out := make(map[string]*tir.Page, len(fe.Pages))
	for i := range fe.Pages {
		out[fe.Pages[i].Path] = &fe.Pages[i]
	}
	return out, nil
}

// layoutSubtree returns one page's layout carrier, and FAILS when the page is
// absent or declares no layout.
//
// Both failures matter. A missing page means the lowering dropped it, and a
// missing layout on a page the sample declares one for means the projection
// dropped the carrier — two different defects that a golden extractor that
// returned an empty struct would report identically, and which a golden that
// was never compared would not report at all.
func layoutSubtree(pages map[string]*tir.Page, path string) (*tir.PageLayout, error) {
	page, ok := pages[path]
	if !ok {
		return nil, fmt.Errorf("page %q is absent from the frontend IR; the showcase declares it", path)
	}
	if page.Layout == nil {
		return nil, fmt.Errorf("page %q carries no layout, but the showcase declares one for it", path)
	}
	return page.Layout, nil
}

// compareLayoutGolden compares one page's layout subtree against its golden.
//
// It marshals both sides rather than reading the golden as a typed struct: a
// typed read would decode the golden through the same code that produced the
// artifact, so a field the struct no longer has would be dropped from BOTH sides
// and the comparison would pass on a golden that describes a field nothing
// emits. Marshalling the golden through `any` keeps it a description of the
// DOCUMENT.
func compareLayoutGolden(root, name string, got *tir.PageLayout) error {
	path := filepath.Join(root, "expected", name)
	gotBody, err := yaml.Marshal(got)
	if err != nil {
		return fmt.Errorf("encode layout for %s: %w", name, err)
	}
	// ⚠️ The regen branch must come BEFORE the read. Reading first made regen
	// unable to create the file it was asked to create, so a golden that did not
	// exist could never be created by the documented command — the first-draft
	// state of all eight, which is why the mistake survived: running regen
	// reported the same "no such file" as running the suite.
	if os.Getenv("SCC_REGEN_LAYOUT") == "1" {
		return os.WriteFile(path, gotBody, 0o644)
	}
	wantBody, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read layout golden %s (run with SCC_REGEN_LAYOUT=1 to create): %w", path, err)
	}
	var want any
	if err := yaml.Unmarshal(wantBody, &want); err != nil {
		return fmt.Errorf("parse layout golden %s: %w", path, err)
	}
	var gotAny any
	if err := yaml.Unmarshal(gotBody, &gotAny); err != nil {
		return fmt.Errorf("parse emitted layout for %s: %w", name, err)
	}
	if !deepEqualYAML(want, gotAny) {
		return fmt.Errorf("layout golden drifted for %s\n--- want ---\n%s\n--- got ---\n%s",
			path, wantBody, gotBody)
	}
	return nil
}

// deepEqualYAML compares two decoded YAML values structurally, with a readable
// path in the failure. reflect.DeepEqual would report only "not equal", which
// over a nested tree is not actionable.
func deepEqualYAML(want, got any) bool {
	return yamlDiff(want, got, "") == ""
}

func yamlDiff(want, got any, path string) string {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return fmt.Sprintf("%s: want a mapping, got %T", at(path), got)
		}
		keys := make([]string, 0, len(w))
		for k := range w {
			keys = append(keys, k)
		}
		for k := range g {
			if _, ok := w[k]; !ok {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			wv, inWant := w[k]
			gv, inGot := g[k]
			switch {
			case inWant && !inGot:
				return fmt.Sprintf("%s.%s: missing from the emitted layout (golden has %v)", at(path), k, wv)
			case !inWant && inGot:
				return fmt.Sprintf("%s.%s: the emitted layout has %v, the golden does not", at(path), k, gv)
			}
			if d := yamlDiff(wv, gv, at(path)+"."+k); d != "" {
				return d
			}
		}
		return ""
	case []any:
		g, ok := got.([]any)
		if !ok {
			return fmt.Sprintf("%s: want a sequence of %d, got %T", at(path), len(w), got)
		}
		if len(g) != len(w) {
			return fmt.Sprintf("%s: want %d entries, got %d", at(path), len(w), len(g))
		}
		for i := range w {
			if d := yamlDiff(w[i], g[i], fmt.Sprintf("%s[%d]", at(path), i)); d != "" {
				return d
			}
		}
		return ""
	default:
		if fmt.Sprint(want) != fmt.Sprint(got) {
			return fmt.Sprintf("%s: want %v, got %v", at(path), want, got)
		}
		return ""
	}
}

func at(path string) string {
	if path == "" {
		return "<root>"
	}
	return strings.TrimPrefix(path, ".")
}
