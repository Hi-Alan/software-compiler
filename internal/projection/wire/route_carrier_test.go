package wire

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/routepath"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// TestRouteMatchesReadsCarrier pins the cross-check to the semantic carrier.
// A member route with a literal suffix (/preview) and a member route with a
// logical slot other than id (viewId) are both structural facts the old
// spelling search could not see: it looked for a trailing member marker, so a
// suffixed route read as a collection route and never matched. If routeMatches
// regresses to suffix matching, the two member cases below go red while the
// collection case stays green.
func TestRouteMatchesReadsCarrier(t *testing.T) {
	backend := &tir.Backend{Endpoints: []tir.Endpoint{
		{
			Resource: "Attachment",
			Path:     "attachments",
			Route:    routepath.Collection("attachments"),
			Actions:  []string{"list", "create"},
		},
		{
			Resource: "Attachment",
			Path:     "attachments/:id",
			Route:    routepath.Member("attachments", routepath.RecordSlot, ""),
			Actions:  []string{"get"},
		},
		{
			Resource: "Attachment",
			Path:     "attachments/:id/preview",
			Route:    routepath.Member("attachments", routepath.RecordSlot, "/preview"),
			Actions:  []string{"get"},
		},
		{
			Resource: "LineItem",
			Path:     "line-items/:viewId",
			Route:    routepath.Member("line-items", "viewId", ""),
			Actions:  []string{"get"},
		},
	}}

	preview := routepath.Member("/attachments", routepath.RecordSlot, "/preview")
	if got := preview.PortableSpelling(); got != "/attachments/:id/preview" {
		t.Fatalf("PortableSpelling() = %q, want %q", got, "/attachments/:id/preview")
	}

	cases := []struct {
		name     string
		src      Source
		want     bool
		carrier  routepath.RoutePath
		pathWant string
	}{
		{
			name:     "collection source",
			carrier:  routepath.Collection("/attachments"),
			pathWant: "/attachments",
			src:      Source{Method: "GET", Name: "list"},
			want:     true,
		},
		{
			name:     "bare member source",
			carrier:  routepath.Member("/attachments", routepath.RecordSlot, ""),
			pathWant: "/attachments/:id",
			src:      Source{Method: "GET", Name: "detail"},
			want:     true,
		},
		{
			name:     "suffixed member source",
			carrier:  routepath.Member("/attachments", routepath.RecordSlot, "/preview"),
			pathWant: "/attachments/:id/preview",
			src:      Source{Method: "GET", Name: "preview"},
			want:     true,
		},
		{
			name:     "named logical slot",
			carrier:  routepath.Member("/line-items", "viewId", ""),
			pathWant: "/line-items/:viewId",
			src:      Source{Method: "GET", Name: "view"},
			want:     true,
		},
		{
			name:     "suffix names no declared sub-route",
			carrier:  routepath.Member("/attachments", routepath.RecordSlot, "/edit"),
			pathWant: "/attachments/:id/edit",
			src:      Source{Method: "GET", Name: "edit"},
			want:     false,
		},
		{
			name:     "slot disagrees with the member endpoint",
			carrier:  routepath.Member("/attachments", "viewId", ""),
			pathWant: "/attachments/:viewId",
			src:      Source{Method: "GET", Name: "wrong-slot"},
			want:     false,
		},
		{
			name:     "collection source addresses no member",
			carrier:  routepath.Collection("/line-items"),
			pathWant: "/line-items",
			src:      Source{Method: "GET", Name: "lines"},
			want:     false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := tc.src
			src.Route = tc.carrier
			src.Path = tc.pathWant
			if got := routeMatches(backend, src); got != tc.want {
				t.Fatalf("routeMatches(%s %s) = %v, want %v", src.Method, src.Path, got, tc.want)
			}
		})
	}
}

// TestRouteMatchesLegacyCollectionSource covers the one source that predates
// the carrier: a related-list read is composed from an API base, so its Route
// is zero. The fallback treats the unpunctuated Path as a collection route;
// the spelling search and the carrier then agree on the structure.
func TestRouteMatchesLegacyCollectionSource(t *testing.T) {
	backend := &tir.Backend{Endpoints: []tir.Endpoint{{
		Path:    "visits",
		Route:   routepath.Collection("visits"),
		Actions: []string{"list"},
	}}}
	src := Source{Name: "related_visits", Method: "GET", Path: "/visits"}
	if !routeMatches(backend, src) {
		t.Fatal("a related-list collection source must match its backend list route")
	}
}
