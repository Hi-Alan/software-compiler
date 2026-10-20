package capir

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/routepath"
)

// TestValidateRoutesPinsPathToCarrier is the single-source-of-truth guard:
// Path stays the only serialized spelling, and it must equal the carrier's
// portable spelling. A producer that edits one without the other is refused
// before the IR is lowered.
func TestValidateRoutesPinsPathToCarrier(t *testing.T) {
	ec := EntityCapabilities{
		Entity: "Visit",
		Endpoints: []EndpointCap{{
			Path:  "visits/:id/preview",
			Route: routepath.Member("visits", routepath.RecordSlot, "/preview"),
		}},
		Pages: []PageCap{
			{Path: "/visits", Route: routepath.Collection("/visits")},
			{Path: "/visits/:id/edit", Route: routepath.Member("/visits", routepath.RecordSlot, "/edit")},
		},
	}
	if err := ec.ValidateRoutes(); err != nil {
		t.Fatalf("well-formed carriers rejected: %v", err)
	}

	ec.Pages[1].Path = "/visits/:id"
	err := ec.ValidateRoutes()
	if err == nil {
		t.Fatal("a Path disagreeing with its carrier was accepted")
	}
	if !strings.Contains(err.Error(), "disagrees with RoutePath spelling") {
		t.Fatalf("error = %v, want the spelling disagreement", err)
	}
}

// TestValidateRoutesRejectsPunctuationWithoutCarrier: a punctuated path with
// no carrier is exactly the pre-carrier shape this batch removes; the IR
// refuses to lower it rather than letting a consumer re-read the punctuation.
func TestValidateRoutesRejectsPunctuationWithoutCarrier(t *testing.T) {
	ec := EntityCapabilities{
		Entity:    "Visit",
		Endpoints: []EndpointCap{{Path: "visits/:id/edit"}},
	}
	err := ec.ValidateRoutes()
	if err == nil {
		t.Fatal("a punctuated path with no RoutePath carrier was accepted")
	}
	if !strings.Contains(err.Error(), "no RoutePath carrier") {
		t.Fatalf("error = %v, want the missing carrier", err)
	}
}
