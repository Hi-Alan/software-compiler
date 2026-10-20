package v2

import (
	"sort"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// onceabi_test.go pins the abi.service_signature declaration introduced by
// the target-genericity remediation: the once entry declares the service
// selector, the method and the return type, so the extractor reads them
// instead of hardcoding the execute/array pair. The declaration's shape is
// validated at registry load; extraction is proved against a small TIR.

// serviceSignatureRegistry is a minimal fixture registry whose only overlay
// is a once app-scope entry carrying the given abi.service_signature value.
func serviceSignatureRegistry(abi string) string {
	return `overlays:
  - {name: routes, template: routes.php.jet, scope: app, slot: routes, once: true, abi: {service_signature: ` + abi + `}}
`
}

// TestLoadRegistryValidatesServiceSignatureDeclaration pins the object form:
// the legacy bare service name is rejected, as are a missing key and an
// unknown key.
func TestLoadRegistryValidatesServiceSignatureDeclaration(t *testing.T) {
	for _, tc := range []struct {
		name string
		abi  string
		want string
	}{
		{"legacy bare string", `"*"`, "{services, method, returns}"},
		{"missing method", `{services: "*", returns: array}`, "abi.service_signature.method"},
		{"unknown key", `{services: "*", method: execute, returns: array, retry: true}`, "retry"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeFixtureTarget(t, fixtureManifest, serviceSignatureRegistry(tc.abi),
				map[string]string{"routes.php.jet": "r"})
			_, err := loadTargetAndRegistry(dir)
			if err == nil {
				t.Fatal("declaration must be rejected")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error should name %q: %v", tc.want, err)
			}
		})
	}
}

// TestServiceSignatureExtractionUsesDeclaration proves the extracted
// signature's Method/Returns come from the declaration, and that services "*"
// still expands over every declared service in sorted order.
func TestServiceSignatureExtractionUsesDeclaration(t *testing.T) {
	be := &tir.Backend{Services: []tir.Service{
		{
			Name:   "sync_erp_order",
			Inputs: []tir.ServiceParam{{Name: "order", Type: "reference", Required: true}},
			Errors: []tir.ServiceError{{Code: "ERP_UNAVAILABLE"}},
		},
		{Name: "audit_log"},
	}}
	for _, tc := range []struct {
		name string
		abi  string
		want []string
	}{
		{"named service", `{services: sync_erp_order, method: run, returns: object}`, []string{"sync_erp_order"}},
		{"wildcard expands sorted", `{services: "*", method: run, returns: object}`, []string{"audit_log", "sync_erp_order"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeFixtureTarget(t, fixtureManifest, serviceSignatureRegistry(tc.abi),
				map[string]string{"routes.php.jet": "r"})
			reg, err := loadTargetAndRegistry(dir)
			if err != nil {
				t.Fatal(err)
			}
			entries, err := ExtractOnceAbi(be, reg)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != len(tc.want) {
				t.Fatalf("extracted %d entries, want %d: %+v", len(entries), len(tc.want), entries)
			}
			got := make([]string, 0, len(entries))
			for _, entry := range entries {
				got = append(got, entry.Service)
				if entry.Kind != AbiServiceSignature {
					t.Errorf("entry %s has kind %q, want %q", entry.Service, entry.Kind, AbiServiceSignature)
				}
				if entry.Signature == nil {
					t.Fatalf("entry %s carries no signature", entry.Service)
				}
				if entry.Signature.Method != "run" {
					t.Errorf("entry %s method = %q, want %q (from the declaration)", entry.Service, entry.Signature.Method, "run")
				}
				if entry.Signature.Returns != "object" {
					t.Errorf("entry %s returns = %q, want %q (from the declaration)", entry.Service, entry.Signature.Returns, "object")
				}
			}
			sort.Strings(got)
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("services = %v, want %v", got, tc.want)
				}
			}
		})
	}
}
