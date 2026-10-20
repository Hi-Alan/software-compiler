package pattern_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
	"github.com/Alan/SoftwareCompiler/internal/routepath"
)

// TestCrudRoutesCarryStructure pins the crud producer's route facts: the edit
// page is a member route at the record slot with the literal /edit suffix, and
// every page's serialized Path is exactly its carrier's spelling.
func TestCrudRoutesCarryStructure(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Visit",
			"回访",
			[]pattern.HostField{{Name: "note", Type: "string"}},
			[]string{"note"},
			[]string{"note"},
		),
	}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var edit *capir.PageCap
	for i := range got.Pages {
		page := &got.Pages[i]
		if got := page.Route.PortableSpelling(); got != page.Path {
			t.Fatalf("page %s carrier spells %q, Path is %q", page.Path, got, page.Path)
		}
		if page.Mode == capir.ModeEdit {
			edit = page
		}
	}
	if edit == nil {
		t.Fatal("crud emitted no edit page")
	}
	want := routepath.Member("/visits", routepath.RecordSlot, "/edit")
	if edit.Route != want {
		t.Fatalf("edit route = %+v, want %+v", edit.Route, want)
	}
	if edit.Path != "/visits/:id/edit" {
		t.Fatalf("edit Path = %q, want %q", edit.Path, "/visits/:id/edit")
	}
	for _, ep := range got.Endpoints {
		if got := ep.Route.PortableSpelling(); got != ep.Path {
			t.Fatalf("endpoint %s carrier spells %q, Path is %q", ep.Path, got, ep.Path)
		}
		if ep.Route.Member {
			t.Fatalf("crud resource endpoint %s must be a collection route", ep.Path)
		}
	}
}

// TestAttachmentRoutesCarryStructure pins the attachment producer's member
// endpoints: download is the bare member route, preview is the member route
// with the literal /preview suffix, and upload stays a collection route. The
// endpoint Parameter (the target's binding name) is not the logical slot.
func TestAttachmentRoutesCarryStructure(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Contract",
			"合同",
			[]pattern.HostField{{Name: "file", Type: "string"}},
			[]string{"file"},
			[]string{"file"},
		),
	}
	got, err := pattern.AttachmentPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]routepath.RoutePath{
		"create":       routepath.Collection("/contracts/attachments"),
		"get":          routepath.Member("/contracts/attachments", routepath.RecordSlot, ""),
		"get:/preview": routepath.Member("/contracts/attachments", routepath.RecordSlot, "/preview"),
	}
	seen := map[string]bool{}
	for _, ep := range got.Endpoints {
		key := ep.Actions[0]
		if ep.Route.Suffix != "" {
			key += ":" + ep.Route.Suffix
		}
		seen[key] = true
		if got := ep.Route.PortableSpelling(); got != ep.Path {
			t.Fatalf("endpoint %s carrier spells %q, Path is %q", ep.Path, got, ep.Path)
		}
		if expected, ok := want[key]; ok && ep.Route != expected {
			t.Fatalf("endpoint %s route = %+v, want %+v", ep.Path, ep.Route, expected)
		}
	}
	for key := range want {
		if !seen[key] {
			t.Fatalf("attachment emitted no endpoint for %s", key)
		}
	}
}
