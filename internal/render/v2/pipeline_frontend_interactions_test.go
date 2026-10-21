package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
)

// This file is the REAL-TEMPLATE axis for the pure-presentation interactions
// (spec/11 §2.3): the four fixed effects a list view declares as client
// behaviour. Each test renders the fixture frontend through the REAL vue and
// vue-cap templates and asserts the emitted page carries the effect — so a
// mutation of either list.vue.jet turns these red.

// pureWhen builds one closed-set predicate shape.
func pureWhen(field, op string, values ...string) wire.PredicateShape {
	return wire.PredicateShape{Field: field, Op: op, Values: values}
}

// interactionWire is fixtureWire plus the /customers list view the renderer
// reads the interactions (and optionally the filter bar) from.
func interactionWire(interactions []wire.PureInteractionShape, filters []*wire.FilterShape, extra func(*wire.Contract)) *wire.Contract {
	c := fixtureWire()
	c.Views = append(c.Views, wire.ViewShape{
		ViewID:       "/customers",
		Kind:         "list",
		Entity:       "Customer",
		Filters:      filters,
		Interactions: interactions,
	})
	if extra != nil {
		extra(c)
	}
	return c
}

// renderRealPage renders the fixture through a real target and returns the
// emitted list page and API client.
func renderRealPage(t *testing.T, target string, w *wire.Contract) (list, api string) {
	t.Helper()
	r := loadFrontendFixture(t, realTemplateDir(target))
	r.SetWire(w)
	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fixtureFrontend(), fixtureFrontendBackend(), out); err != nil {
		t.Fatalf("render through real target %s: %v", target, err)
	}
	listBody, err := os.ReadFile(filepath.Join(out.root, "frontend/src/views/CustomerList.vue"))
	if err != nil {
		t.Fatalf("read list output: %v", err)
	}
	apiBody, err := os.ReadFile(filepath.Join(out.root, "frontend/src/api/customers.ts"))
	if err != nil {
		t.Fatalf("read api output: %v", err)
	}
	return string(listBody), string(apiBody)
}

// TestRenderRealTemplateListFilterLinkage pins the linkage's fixed effect: the
// condition is compiled over the BAR's current values, and the source value is
// merged under the target key before the list request is built.
func TestRenderRealTemplateListFilterLinkage(t *testing.T) {
	bar := &wire.FilterShape{
		BlockID: "filters", Kind: "filter-bar", Source: "list", QueryKey: "filter",
		Fields: []wire.FilterFieldView{{Name: "level", Label: "等级", Type: "enum", Values: []string{"lead", "won"}}},
	}
	w := interactionWire([]wire.PureInteractionShape{{
		Kind: "filter-linkage", Source: "level", Target: "name",
		When: pureWhen("level", "equals", "lead"),
	}}, []*wire.FilterShape{bar}, nil)

	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			list, _ := renderRealPage(t, target, w)
			for _, want := range []string{
				"const filterLinkages = [",
				"{ source: 'level', target: 'name', when: (v: Record<string, unknown>) => String(v['level'] ?? '') === 'lead' },",
				"applyLinkages(active, filterValues.value, filterLinkages)",
			} {
				if !strings.Contains(list, want) {
					t.Fatalf("real %s list.vue.jet must render the filter linkage %q; got:\n%s", target, want, list)
				}
			}
		})
	}
}

// TestRenderRealTemplateListBadgeAndMasterSelection pins the two row-level
// read effects: the badge counts the CURRENT page's rows, and the detail strip
// reads the selected row's target column through a single-select column.
func TestRenderRealTemplateListBadgeAndMasterSelection(t *testing.T) {
	w := interactionWire([]wire.PureInteractionShape{
		{Kind: "badge-count", Target: "level", When: pureWhen("level", "equals", "won")},
		{Kind: "master-selection", Target: "name", When: pureWhen("level", "equals", "won")},
	}, nil, nil)

	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			list, _ := renderRealPage(t, target, w)
			for _, want := range []string{
				"const badgeCounts = [",
				"countRows(rows, b.when) + '（当前页）'",
				"{ colKey: 'row-select', type: 'single', width: 50 },",
				"const masterDetail = computed(() => {",
				`<div v-if="masterDetail.length" class="master-detail">`,
			} {
				if !strings.Contains(list, want) {
					t.Fatalf("real %s list.vue.jet must render %q; got:\n%s", target, want, list)
				}
			}
		})
	}
}

// TestRenderRealTemplateListSelectionActionGate pins the conjunction gate: a
// batch entry is enabled only when every selected row satisfies every declared
// condition, and the batch caller is emitted by BOTH api clients — vue-cap's
// client had no action-contract block until this batch.
func TestRenderRealTemplateListSelectionActionGate(t *testing.T) {
	w := interactionWire(
		[]wire.PureInteractionShape{{
			Kind: "selection-action", Target: "name",
			When: pureWhen("level", "equals", "won"),
		}},
		nil,
		func(c *wire.Contract) {
			c.Actions = append(c.Actions, wire.ActionShape{
				Entity: "Customer", Name: "archive", Kind: "command",
				Method: "POST", Path: "/customers/commands/archive",
				Bindings: []capir.ActionBindingCap{{Param: "rows", From: "selection"}},
			})
		},
	)

	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			list, api := renderRealPage(t, target, w)
			for _, want := range []string{
				"{ colKey: 'row-select', type: 'multiple', width: 50 },",
				"const selectionGuards = [",
				"selectionGuardHolds(rows.value, selectedRowKeys.value, selectionGuards)",
				`:disabled="!selectionAllowed" @click="onCommandCustomerArchive"`,
				"await commandCustomerArchive({ rows: selectedRowKeys.value })",
			} {
				if !strings.Contains(list, want) {
					t.Fatalf("real %s list.vue.jet must render %q; got:\n%s", target, want, list)
				}
			}
			if !strings.Contains(api, "export function commandCustomerArchive(data?: Record<string, unknown>)") {
				t.Fatalf("real %s api.ts.jet must emit the selection-bound command's caller; got:\n%s", target, api)
			}
		})
	}
}

// TestRenderRealTemplateListSelectionActionWithoutBatchEntryIsInert pins the
// other side: a selection-action on a page that mounts no batch entry has no
// control to gate, so no selection column and no gate are emitted — the page
// must not reference a selection ref it does not own.
func TestRenderRealTemplateListSelectionActionWithoutBatchEntryIsInert(t *testing.T) {
	w := interactionWire([]wire.PureInteractionShape{{
		Kind: "selection-action", Target: "name", When: pureWhen("level", "equals", "won"),
	}}, nil, nil)

	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			list, _ := renderRealPage(t, target, w)
			for _, absent := range []string{"row-select", "selectedRowKeys", "selectionAllowed", "selectionGuardHolds"} {
				if strings.Contains(list, absent) {
					t.Fatalf("a page with no batch entry must not emit %q; got:\n%s", absent, list)
				}
			}
		})
	}
}

// TestRenderRealTemplateListInteractionsKeepThePlainPage pins the additive
// case: a list view with no interactions renders exactly the page it rendered
// before this batch — no helper import, no interaction consts.
func TestRenderRealTemplateListInteractionsKeepThePlainPage(t *testing.T) {
	w := interactionWire(nil, nil, nil)
	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			list, _ := renderRealPage(t, target, w)
			for _, absent := range []string{"listInteractions", "badgeCounts", "masterDetail", "filterLinkages"} {
				if strings.Contains(list, absent) {
					t.Fatalf("a page with no interactions must not mention %q; got:\n%s", absent, list)
				}
			}
		})
	}
}
