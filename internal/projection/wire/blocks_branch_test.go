package wire_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file is the BRANCH-IDENTITY gate for PRES-032 and PRES-058 (S6a batch
// 3). The conformance cases in conformance/extensions/wire.x6 prove each
// rejection HAPPENS; they cannot prove which rejection fired, because every
// branch in both functions raises the same code.
//
// That ambiguity is not academic. It was measured: mutating the host-edge check
// at blocks.go:347 to `if !ok && false` left `edge` zero-valued, so
// `edge.To` fell through to the NEXT check and THAT raised PRES-058 with
// `reads entity ""`. Same code, same severity, same location — and the
// conformance case stayed green (exit 0). A gate that cannot tell "the right
// check refused" from "a neighbouring check refused by accident" is not a gate
// on the rule it names.
//
// So these tests assert the MESSAGE, which is where the branches differ, and
// they do it on states only that one branch can produce:
//
//   - an unknown relation makes `edge` zero-valued, so the no-API check cannot
//     produce its own message — only the host-edge check can name the relation
//     and list what the host DOES declare;
//   - a relation the host owns but whose target has no API entry makes the
//     host-edge check pass, so only the no-API check can fire.
//
// Each is therefore unreachable from the other's input, which is what makes the
// message assertion a branch assertion rather than a string coincidence.

// blocksFixture is fixture() plus the collection edges and the list page's
// layout carrier the blocks-region contracts read.
func blocksFixture() (*projection.Projection, *tir.Backend, *tir.Frontend) {
	dp, backend, frontend := fixture()
	backend.Relations = []tir.Relation{
		// The host's OWN edge.
		{Name: "notes", From: "Ticket", To: "Category", Kind: "collection"},
		// Another entity's edge: it exists in the document, on a different host.
		// A check that asked "does some relation by this name exist?" would
		// accept it, which is exactly what makes it the right negative.
		{Name: "tickets", From: "Category", To: "Ticket", Kind: "collection"},
	}
	frontend.Pages[0].Layout = &tir.PageLayout{
		Type: "template",
		Mode: "stack-3",
		Blocks: []tir.PageLayoutBlock{
			{ID: "filter-bar", Kind: "filter-bar"},
			{ID: "related-list", Kind: "related-list", Related: "notes"},
		},
	}
	return dp, backend, frontend
}

// firstDiag returns the single diagnostic the compile raised for code, or fails.
func firstDiag(t *testing.T, diags []diagnostic.Diagnostic, code string) diagnostic.Diagnostic {
	t.Helper()
	var found []diagnostic.Diagnostic
	for _, d := range diags {
		if d.Code == code {
			found = append(found, d)
		}
	}
	if len(found) != 1 {
		t.Fatalf("want exactly one %s, got %d (all: %s)", code, len(found), summarize(diags))
	}
	return found[0]
}

func summarize(diags []diagnostic.Diagnostic) string {
	if len(diags) == 0 {
		return "none"
	}
	parts := make([]string, 0, len(diags))
	for _, d := range diags {
		parts = append(parts, d.Code)
	}
	return strings.Join(parts, ", ")
}

// TestPres058UnknownRelationIsRefusedByTheHostEdgeCheck pins the FIRST
// PRES-058 branch: the relation is not one of the host's own collection edges.
//
// The assertion is on the message's distinctive content — it names the
// offending relation AND enumerates what the host actually declares. A zero
// `edge` falling through to the no-API check produces `reads entity ""`, which
// contains neither, so this fails under that mutation.
func TestPres058UnknownRelationIsRefusedByTheHostEdgeCheck(t *testing.T) {
	dp, backend, frontend := blocksFixture()
	// `tickets` IS a collection edge in this document — on Category.
	frontend.Pages[0].Layout.Blocks[1].Related = "tickets"

	_, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	d := firstDiag(t, diags, "PRES-058")
	// The message must name the relation the author wrote...
	if !strings.Contains(d.Message, `names relation "tickets"`) {
		t.Fatalf("the host-edge refusal must name the offending relation; got: %s", d.Message)
	}
	// ...and enumerate the host's OWN edges, which is the fact that makes the
	// refusal actionable (00-decisions: the author needs the legal set).
	if !strings.Contains(d.Message, "notes") {
		t.Fatalf("the host-edge refusal must list the host's declared edges; got: %s", d.Message)
	}
	// The fall-through message cannot satisfy either: it reads `reads entity ""`.
	if strings.Contains(d.Message, `reads entity ""`) {
		t.Fatalf("the no-API branch fired on a zero edge — the host-edge check was bypassed; got: %s", d.Message)
	}
}

// TestPres058TargetWithoutAPIIsRefusedByTheCrossCheck pins the SECOND
// PRES-058 branch: the relation is the host's own, but its far side declares no
// frontend API entry, so there is no endpoint to read.
//
// The relation is legal here, so the host-edge check passes and only the
// cross-check can fire. The assertion is on `reads entity "Category"` — the
// target's NAME. A host-edge refusal would instead say `names relation`, so the
// two cannot be confused.
func TestPres058TargetWithoutAPIIsRefusedByTheCrossCheck(t *testing.T) {
	dp, backend, frontend := blocksFixture()
	// Drop the API entry for the edge's target. No frontend API declares
	// Category any more, so baseByEntity has no entry for it.
	kept := frontend.APIs[:0]
	for _, api := range frontend.APIs {
		if api.Entity != "Category" {
			kept = append(kept, api)
		}
	}
	frontend.APIs = kept

	_, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	// The form page's lookup source also loses its catalog, so WIRE-001 is
	// expected alongside; this test is about WHICH PRES-058 branch fired.
	var pres []diagnostic.Diagnostic
	for _, d := range diags {
		if d.Code == "PRES-058" {
			pres = append(pres, d)
		}
	}
	if len(pres) != 1 {
		t.Fatalf("want exactly one PRES-058, got %d (all: %s)", len(pres), summarize(diags))
	}
	d := pres[0]
	if !strings.Contains(d.Message, `reads entity "Category"`) {
		t.Fatalf("the no-API refusal must name the target entity; got: %s", d.Message)
	}
	if strings.Contains(d.Message, "names relation") {
		t.Fatalf("the host-edge branch fired on a relation the host DOES own — the cross-check was bypassed; got: %s", d.Message)
	}
}

// TestPres032FieldOutsideTheClosedSetIsRefusedByTheMembershipCheck pins the
// FIRST PRES-032 branch: the bar names a field outside the entity's L3 closed
// set.
//
// It is asserted on the message because the same code is also raised by the
// duplicate-field branch and the two query-key branches. The distinctive content
// is the enumeration of the legal closed set — which is also the part that makes
// the refusal actionable, so asserting it is asserting the rule's purpose
// rather than an incidental string.
func TestPres032FieldOutsideTheClosedSetIsRefusedByTheMembershipCheck(t *testing.T) {
	dp, backend, frontend := blocksFixture()
	frontend.Pages[0].Layout.Blocks[0].Filter = []string{"title", "nope"}

	_, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	d := firstDiag(t, diags, "PRES-032")
	if !strings.Contains(d.Message, `names field "nope"`) {
		t.Fatalf("the closed-set refusal must name the offending field; got: %s", d.Message)
	}
	// The legal set is spelled out, which is the L3 closed set the rule is
	// named after. The duplicate-field message has no such enumeration.
	for _, key := range []string{"created_at", "title", "updated_at"} {
		if !strings.Contains(d.Message, key) {
			t.Fatalf("the closed-set refusal must enumerate L3's legal set (missing %q); got: %s", key, d.Message)
		}
	}
	if strings.Contains(d.Message, "twice") {
		t.Fatalf("the duplicate-field branch fired on a distinct field list — the membership check was bypassed; got: %s", d.Message)
	}
}

// TestPres032DuplicateFieldIsRefusedByTheDuplicateCheck pins the SECOND
// PRES-032 branch: every name is inside L3's closed set, so only the
// one-control-per-field rule can refuse.
//
// The word `twice` is the discriminator — the membership message never contains
// it, and it is the only branch that fires when every name is legal.
func TestPres032DuplicateFieldIsRefusedByTheDuplicateCheck(t *testing.T) {
	dp, backend, frontend := blocksFixture()
	frontend.Pages[0].Layout.Blocks[0].Filter = []string{"title", "title"}

	_, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	d := firstDiag(t, diags, "PRES-032")
	if !strings.Contains(d.Message, "twice") {
		t.Fatalf("the duplicate refusal must say the field is named twice; got: %s", d.Message)
	}
	if !strings.Contains(d.Message, `names field "title"`) {
		t.Fatalf("the duplicate refusal must name the repeated field; got: %s", d.Message)
	}
}

// TestPres032BothFilterBranchesAreReachableStates is the "these are two gates,
// not one" claim, asserted as a fact about the INPUT rather than about the
// code: the two negative cases above differ only in whether the field list
// repeats a legal name, and each state must be accepted by the OTHER branch's
// precondition.
//
// A single gate could satisfy both messages if it checked membership and
// duplicates in one pass. What makes them separate is that a legal distinct list
// produces NO diagnostic at all — asserted here — so neither refusal is
// vacuously firing.
func TestPres032BothFilterBranchesAreReachableStates(t *testing.T) {
	dp, backend, frontend := blocksFixture()
	frontend.Pages[0].Layout.Blocks[0].Filter = []string{"title", "created_at"}

	contract, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	for _, d := range diags {
		if d.Code == "PRES-032" {
			t.Fatalf("a bar over legal distinct fields must not be refused; got: %s", d.Message)
		}
	}
	// And it composes a shape, so the pass is not "silently dropped".
	var found *wire.FilterShape
	for i := range contract.Views {
		for _, f := range contract.Views[i].Filters {
			if f.BlockID == "filter-bar" {
				found = f
			}
		}
	}
	if found == nil {
		t.Fatal("a legal bar must still compose a filter shape")
	}
	if len(found.Fields) != 2 || found.Fields[0].Name != "title" || found.Fields[1].Name != "created_at" {
		t.Fatalf("the legal bar must carry exactly the narrowed set in declaration order; got %+v", found.Fields)
	}
}
