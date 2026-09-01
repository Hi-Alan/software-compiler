package pattern_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// TestFieldSecurityGDPRProjection is the GDPR compliance baseline from the
// Phase 1 plan (M2): PII fields marked with field-security mask/exportable
// must project into CapIR FieldGrants. Runtime enforcement (actually masking
// values in responses) is Phase 2 SRA scope; here we assert the compiler
// emits the projection the runtime will consume.
func TestFieldSecurityGDPRProjection(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Customer",
		"客户",
		[]pattern.HostField{
			{Name: "name", Type: "string"},
			{Name: "phone", Type: "string"},
			{Name: "id_number", Type: "string"},
		},
		[]string{"name"},
		[]string{"name"},
	)

	caps, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "crud"},
		{Name: "field-security", Params: map[string]any{
			"fields": []any{
				map[string]any{
					"field":  "phone",
					"mask":   map[string]any{"default": "null_mask",
						"rules": []any{map[string]any{"roles": []any{"sales"}, "strategy": "partial"}}},
					"exportable": "false",
				},
				map[string]any{
					"field":       "id_number",
					"readable_by": []any{"admin", "support"},
					"mask":        map[string]any{"default": "error",
						"rules": []any{map[string]any{"roles": []any{"sales"}, "strategy": "full_placeholder"}}},
					"exportable": "false",
				},
			},
		}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	phone, ok := grantFor(t, caps, "phone")
	if !ok {
		t.Fatal("expected field grant for phone")
	}
	if phone.Mask == nil || phone.Mask.Default != "null_mask" {
		t.Fatalf("phone mask default = %+v, want null_mask", phone.Mask)
	}
	if len(phone.Mask.Rules) != 1 || phone.Mask.Rules[0].Strategy != "partial" {
		t.Fatalf("phone mask rules = %+v, want one partial rule", phone.Mask.Rules)
	}
	if phone.Exportable != "false" {
		t.Fatalf("phone exportable = %q, want false (PII must not leave the system)", phone.Exportable)
	}

	idNum, ok := grantFor(t, caps, "id_number")
	if !ok {
		t.Fatal("expected field grant for id_number")
	}
	if idNum.Mask == nil || idNum.Mask.Default != "error" {
		t.Fatalf("id_number mask default = %+v, want error", idNum.Mask)
	}
	if len(idNum.WritableBy) != 0 {
		t.Fatalf("id_number WritableBy = %v, want empty (never writable)", idNum.WritableBy)
	}
}

func grantFor(t *testing.T, caps *capir.EntityCapabilities, field string) (*capir.FieldGrant, bool) {
	t.Helper()
	for i := range caps.FieldGrants {
		if caps.FieldGrants[i].Field == field {
			return &caps.FieldGrants[i], true
		}
	}
	return nil, false
}
