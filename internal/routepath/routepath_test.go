package routepath_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/routepath"
)

// TestPortableSpelling pins the one spelling the artifacts keep: the carrier
// itself never stores punctuation, but its portable form must reproduce the
// checked-in path strings byte for byte.
func TestPortableSpelling(t *testing.T) {
	cases := []struct {
		name string
		in   routepath.RoutePath
		want string
	}{
		{"collection without leading slash", routepath.Collection("customers"), "customers"},
		{"collection with leading slash", routepath.Collection("/customers"), "/customers"},
		{"bare member", routepath.Member("/customers", "id", ""), "/customers/:id"},
		{"edit page", routepath.Member("/customers", "id", "/edit"), "/customers/:id/edit"},
		{"preview", routepath.Member("/customers/attachments", "id", "/preview"), "/customers/attachments/:id/preview"},
		{"run saved view", routepath.Member("/invoices/search/saved-views", "id", "/run"), "/invoices/search/saved-views/:id/run"},
		{"named slot", routepath.Member("/invoices/search", "viewId", ""), "/invoices/search/:viewId"},
	}
	for _, tc := range cases {
		if got := tc.in.PortableSpelling(); got != tc.want {
			t.Errorf("%s: PortableSpelling() = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestValidateAcceptsWellFormedCarriers is the positive half of the package's
// contract.
func TestValidateAcceptsWellFormedCarriers(t *testing.T) {
	cases := []routepath.RoutePath{
		routepath.Collection("customers"),
		routepath.Collection("/customers/search"),
		routepath.Member("customers", "id", ""),
		routepath.Member("/customers", "id", "/edit"),
		routepath.Member("/customers/attachments", "id", "/preview"),
	}
	for _, r := range cases {
		if err := r.Validate(); err != nil {
			t.Errorf("Validate(%+v): %v", r, err)
		}
	}
}

// TestValidateRejectsGarbage is the package's negative half: every way a
// caller could smuggle route syntax into the carrier fails loud.
func TestValidateRejectsGarbage(t *testing.T) {
	cases := []struct {
		name string
		in   routepath.RoutePath
		want string
	}{
		{"colon in base", routepath.Collection("/customers/:id"), "punctuation"},
		{"brace in base", routepath.Collection("/customers/{id}"), "punctuation"},
		{"colon in suffix", routepath.Member("/customers", "id", "/:id/edit"), "punctuation"},
		{"member without slot", routepath.Member("/customers", "", ""), "invalid logical slot"},
		{"slot with punct", routepath.Member("/customers", ":id", ""), "invalid logical slot"},
		{"suffix without slash", routepath.Member("/customers", "id", "edit"), "must start"},
		{"collection with slot", routepath.RoutePath{Base: "/customers", Slot: "id"}, "collection route"},
		{"collection with suffix", routepath.RoutePath{Base: "/customers", Suffix: "/edit"}, "collection route"},
	}
	for _, tc := range cases {
		err := tc.in.Validate()
		if err == nil {
			t.Errorf("%s: Validate(%+v) = nil, want %q", tc.name, tc.in, tc.want)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %q does not contain %q", tc.name, err, tc.want)
		}
	}
}

// TestCheckSpelling pins Path to the carrier: a mismatch is a second truth and
// must fail. A zero carrier is accepted only for a path with no punctuation.
func TestCheckSpelling(t *testing.T) {
	route := routepath.Member("/customers", "id", "/edit")
	if err := route.CheckSpelling("/customers/:id/edit"); err != nil {
		t.Fatalf("matching spelling rejected: %v", err)
	}
	if err := route.CheckSpelling("/customers/edit"); err == nil || !strings.Contains(err.Error(), "disagrees") {
		t.Fatalf("mismatched spelling accepted: %v", err)
	}
	if err := routepath.Collection("/customers").CheckSpelling("/customers"); err != nil {
		t.Fatalf("collection spelling rejected: %v", err)
	}
	if err := (routepath.RoutePath{}).CheckSpelling("/customers"); err != nil {
		t.Fatalf("legacy collection path rejected: %v", err)
	}
	if err := (routepath.RoutePath{}).CheckSpelling("/customers/:id/edit"); err == nil || !strings.Contains(err.Error(), "no RoutePath carrier") {
		t.Fatalf("punctuated path without carrier accepted: %v", err)
	}
}
