package bir

import (
	"testing"
)

// negative-case-first discipline (README §4): each CAP code below has a
// conformance negative in conformance/extensions/service.x6; these unit
// tests pin the same conditions at the loader layer so the negative-patch
// suite and the validator cannot drift apart silently.

func TestCapabilitiesAcceptsAValidService(t *testing.T) {
	doc := validCapabilitiesDoc()
	diags := ValidateDiagnostics(doc)
	for _, d := range diags {
		if d.Severity == "error" {
			t.Fatalf("valid capabilities doc rejected: %s %s", d.Code, d.Message)
		}
	}
	if len(doc.Capabilities) != 1 {
		t.Fatalf("capability not loaded: %+v", doc.Capabilities)
	}
	if doc.Capabilities[0].Inputs[0].Type != "reference" {
		t.Fatalf("input param not carried: %+v", doc.Capabilities[0].Inputs)
	}
}

func validCapabilitiesDoc() *Document {
	docs, err := Parse([]byte(`version: "0.2"
app:
  name: svcprobe
  title: Svc Probe
capabilities:
  - kind: service
    name: sync_erp_order
    title: 同步 ERP 订单
    usable_in: [action_effect]
    inputs:
      - { name: order, type: reference, target: SalesOrder, required: true }
      - { name: note, type: string }
    outputs: []
    errors:
      - { code: ERP_UNAVAILABLE, retryable: true }
entities:
  - name: SalesOrder
    label: 订单
    patterns: [crud]
    fields:
      - { name: title, type: string, required: true }
`))
	if err != nil {
		panic(err)
	}
	return docs
}

func TestCapabilitiesRejectsBadName(t *testing.T) {
	doc := validCapabilitiesDoc()
	doc.Capabilities[0].Name = "SyncErp"
	codes := codesOf(t, doc)
	if !containsCode(codes, "CAP-011") {
		t.Fatalf("CAP-011 not raised; got %v", codes)
	}
}

func TestCapabilitiesRejectsDuplicateName(t *testing.T) {
	doc := validCapabilitiesDoc()
	doc.Capabilities = append(doc.Capabilities, doc.Capabilities[0])
	codes := codesOf(t, doc)
	if !containsCode(codes, "CAP-012") {
		t.Fatalf("CAP-012 not raised; got %v", codes)
	}
}

func TestCapabilitiesRejectsUnknownKind(t *testing.T) {
	doc := validCapabilitiesDoc()
	doc.Capabilities[0].Kind = "function"
	codes := codesOf(t, doc)
	if !containsCode(codes, "CAP-013") {
		t.Fatalf("CAP-013 not raised; got %v", codes)
	}
}

func TestCapabilitiesRejectsUndeclaredReferenceTarget(t *testing.T) {
	doc := validCapabilitiesDoc()
	doc.Capabilities[0].Inputs[0].Target = "Ghost"
	codes := codesOf(t, doc)
	if !containsCode(codes, "CAP-014") {
		t.Fatalf("CAP-014 not raised; got %v", codes)
	}
}

func TestCapabilitiesRejectsImplementationField(t *testing.T) {
	// The trap: `implementation:` must reach the validator as CAP-017, not
	// die in the strict decoder as PROC-004.
	_, diags, err := ParseWithDiagnostics([]byte(`version: "0.2"
app:
  name: svcprobe
  title: Svc Probe
capabilities:
  - kind: service
    name: sync_erp_order
    title: 同步 ERP 订单
    usable_in: [action_effect]
    implementation: App\Services\SyncErpOrder
entities:
  - name: SalesOrder
    label: 订单
    patterns: [crud]
    fields:
      - { name: title, type: string, required: true }
`))
	// The compile must fail — on CAP-017, never on a generic decode error.
	if err == nil {
		t.Fatalf("an implementation binding must fail the compile")
	}
	found := false
	for _, d := range diags {
		if d.Code == "CAP-017" {
			found = true
		}
		if d.Code == "PROC-004" {
			t.Fatalf("implementation field must not surface as PROC-004: %s", d.Message)
		}
	}
	if !found {
		t.Fatalf("CAP-017 not raised; got %v", diags)
	}
}

func TestCapabilitiesRejectsParamTypeOutsideClosedSet(t *testing.T) {
	doc := validCapabilitiesDoc()
	// `datetime` was the probe here until RFC-0023 admitted date/datetime into
	// the field-type closed set (BIR 0.5); the probe must stay outside the set.
	doc.Capabilities[0].Inputs[0].Type = "tensor"
	codes := codesOf(t, doc)
	if !containsCode(codes, "CAP-019") {
		t.Fatalf("CAP-019 not raised; got %v", codes)
	}
}

func TestCapabilitiesRejectsDuplicateParamName(t *testing.T) {
	doc := validCapabilitiesDoc()
	doc.Capabilities[0].Inputs[1].Name = "order"
	codes := codesOf(t, doc)
	if !containsCode(codes, "CAP-020") {
		t.Fatalf("CAP-020 not raised; got %v", codes)
	}
}

func TestCapabilitiesRejectsUsableInOutsideClosedSet(t *testing.T) {
	doc := validCapabilitiesDoc()
	doc.Capabilities[0].UsableIn = []string{"action_effect", "computed"}
	codes := codesOf(t, doc)
	if !containsCode(codes, "CAP-021") {
		t.Fatalf("CAP-021 not raised; got %v", codes)
	}
}

func TestCapabilitiesRejectsReferenceParamWithoutTarget(t *testing.T) {
	doc := validCapabilitiesDoc()
	doc.Capabilities[0].Inputs[0].Target = ""
	codes := codesOf(t, doc)
	if !containsCode(codes, "CAP-019") {
		t.Fatalf("CAP-019 not raised; got %v", codes)
	}
}

func TestCapabilitiesRejectsBadParamName(t *testing.T) {
	// Param names are spelled into target method signatures; a free-form
	// string would be an injection surface (CAP-019's shape clause).
	doc := validCapabilitiesDoc()
	doc.Capabilities[0].Inputs[0].Name = "Bad Name"
	codes := codesOf(t, doc)
	if !containsCode(codes, "CAP-019") {
		t.Fatalf("CAP-019 not raised; got %v", codes)
	}
}

func TestCapabilitiesRejectsBadErrorCodeShape(t *testing.T) {
	doc := validCapabilitiesDoc()
	doc.Capabilities[0].Errors[0].Code = "erp-unavailable"
	codes := codesOf(t, doc)
	if !containsCode(codes, "CAP-019") {
		t.Fatalf("CAP-019 not raised; got %v", codes)
	}
}

func codesOf(t *testing.T, doc *Document) []string {
	t.Helper()
	diags := ValidateDiagnostics(doc)
	var out []string
	for _, d := range diags {
		out = append(out, d.Code)
	}
	return out
}

func containsCode(codes []string, want string) bool {
	for _, c := range codes {
		if c == want {
			return true
		}
	}
	return false
}
