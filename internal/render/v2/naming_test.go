package v2

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// naming_test.go — the target-owned identifier recipes (A2). The positive
// half pins that every suffix/function name is read from the target; the
// negative half proves a missing or misspelled recipe is a build failure,
// never a silent Go fallback.

func TestNamingRecipesAreTargetOwned(t *testing.T) {
	tgt := &Target{
		Name: "probe",
		Naming: NamingDesc{
			ControllerSuffix:      "Handler",
			ServiceContractSuffix: "Port",
			StatsFetch:            "stats{{ .Entity }}",
			BreakdownFetch:        "breakdown{{ .Entity }}{{ .Name }}",
			RelatedFetch:          "related{{ .Entity }}{{ .Name }}",
		},
	}
	if got, err := tgt.ControllerName("Invoice"); err != nil || got != "InvoiceHandler" {
		t.Fatalf("ControllerName = %q, err %v; want InvoiceHandler", got, err)
	}
	if got, err := tgt.ServiceContractClass("SyncErp"); err != nil || got != "SyncErpPort" {
		t.Fatalf("ServiceContractClass = %q, err %v; want SyncErpPort", got, err)
	}
	if got, err := tgt.StatsFetchName("Invoice"); err != nil || got != "statsInvoice" {
		t.Fatalf("StatsFetchName = %q, err %v; want statsInvoice", got, err)
	}
	if got, err := tgt.BreakdownFetchName("Invoice", "ByRegion"); err != nil || got != "breakdownInvoiceByRegion" {
		t.Fatalf("BreakdownFetchName = %q, err %v; want breakdownInvoiceByRegion", got, err)
	}
	if got, err := tgt.RelatedFetchName("Invoice", "Customer"); err != nil || got != "relatedInvoiceCustomer" {
		t.Fatalf("RelatedFetchName = %q, err %v; want relatedInvoiceCustomer", got, err)
	}

	// A key outside the closed set is a manifest bug, not a silent empty
	// suffix.
	if _, err := tgt.NamingValue("typo_key"); err == nil || !strings.Contains(err.Error(), "outside the known set") {
		t.Fatalf("NamingValue(typo_key) err = %v; want the closed-set refusal", err)
	}

	// A used-but-undeclared recipe fails instead of returning the bare
	// resource name.
	empty := &Target{Name: "empty"}
	if _, err := empty.ControllerName("Invoice"); err == nil || !strings.Contains(err.Error(), "declares no naming.controller_suffix") {
		t.Fatalf("missing controller_suffix err = %v; want a named build failure", err)
	}
	if _, err := empty.RelatedFetchName("Invoice", "Customer"); err == nil || !strings.Contains(err.Error(), "declares no naming.related_fetch") {
		t.Fatalf("missing related_fetch err = %v; want a named build failure", err)
	}

	// A recipe whose placeholder is not supplied by the caller is a malformed
	// target declaration, not an empty identifier.
	bad := &Target{Name: "bad", Naming: NamingDesc{StatsFetch: "stats{{ .Missing }}"}}
	if _, err := bad.StatsFetchName("Invoice"); err == nil || !strings.Contains(err.Error(), "naming.stats_fetch") {
		t.Fatalf("malformed recipe err = %v; want a naming.stats_fetch failure", err)
	}
}

// TestControllerViewReadsTargetSuffix proves the suffix is consumed through
// the view builder the templates render, not only by the helper.
func TestControllerViewReadsTargetSuffix(t *testing.T) {
	tgt := namingTarget()
	tgt.Naming.ControllerSuffix = "Handler"
	ctx := &EntityContext{Entity: capEntity(), Endpoint: capEndpoint()}
	if err := buildControllerView(tgt, ctx); err != nil {
		t.Fatalf("build controller view: %v", err)
	}
	if ctx.Controller.Name != "WidgetHandler" {
		t.Fatalf("ControllerView.Name = %q, want WidgetHandler (the target's suffix)", ctx.Controller.Name)
	}
}

// TestLoadTargetRejectsUnknownNamingKey is the manifest half: the schema is
// closed and LoadTarget uses KnownFields(true), so a misspelled recipe must
// fail loudly rather than be ignored while the render path falls back.
func TestLoadTargetRejectsUnknownNamingKey(t *testing.T) {
	const base = `name: probe
kind: backend
driver: generic
root: backend
skeleton: skeleton
overlays: overlays
language: {types: {string: string}}
transport: {api_prefix: /api}
paths: {model: "model"}
`
	for _, tc := range []struct {
		name    string
		naming  string
		wantErr string
	}{
		{"unknown key", "naming: {controller_suffix: Controller, typo_key: x}\n", "typo_key"},
		{"valid baseline", "naming: {controller_suffix: Controller, service_contract_suffix: Contract, stats_fetch: f, breakdown_fetch: b, related_fetch: r}\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(base+tc.naming), 0o644); err != nil {
				t.Fatalf("write manifest: %v", err)
			}
			_, err := LoadTarget(dir)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("baseline manifest does not load: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("LoadTarget accepted the unknown naming key %q", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("LoadTarget rejected the manifest but did not name %q: %v", tc.wantErr, err)
			}
		})
	}
}

// TestTargetSchemaNamingMatchesLoader pins the schema's naming key set to
// NamingDesc, so a schema-only edit (adding a key the loader rejects) is red.
func TestTargetSchemaNamingMatchesLoader(t *testing.T) {
	doc := loadTargetSchema(t)
	node, ok := schemaProps(doc)["naming"].(map[string]any)
	if !ok {
		t.Fatal("schema declares no naming object")
	}
	if ap, closed := node["additionalProperties"]; !closed || ap != false {
		t.Fatalf("schema naming must be closed (mirrors KnownFields(true)), got %v", ap)
	}
	want := structYAMLKeys(reflect.TypeOf(NamingDesc{}))
	got := yamlKeys(schemaProps(node))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("schema naming keys drift from NamingDesc\n schema: %v\n struct: %v", got, want)
	}
}
