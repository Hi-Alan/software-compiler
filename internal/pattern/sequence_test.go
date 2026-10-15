package pattern

import (
	"reflect"
	"testing"
)

func TestSequenceCapIRProjection(t *testing.T) {
	p := SequencePattern{}
	ctx := ExpandContext{
		Entity: HostEntity{
			Name: "Invoice",
			Fields: []HostField{
				{Name: "seq_number", Type: "string"},
			},
		},
		Params: map[string]any{
			"field":         "seq_number",
			"mask":          "{YYYY}-{MM}-INV-{SEQ}",
			"reset":         "monthly",
			"gap_tolerance": "gaps_allowed",
			"admin":         "overlay",
			"allocate_on":   map[string]any{"kind": "action", "name": "submit"},
		},
		Patterns: []PatternRef{
			{Name: "lifecycle", Params: map[string]any{
				"field":  "state",
				"states": []string{"draft", "submitted", "approved"},
				"transitions": []map[string]string{
					{"action": "submit", "from": "draft", "to": "submitted"},
					{"action": "approve", "from": "submitted", "to": "approved"},
				},
			}},
		},
	}

	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}

	// Verify EntityCapabilities.Sequence is non-nil
	if caps.Sequence == nil {
		t.Fatal("SequenceCapabilities is nil, want non-nil projection")
	}

	// Verify Field
	if caps.Sequence.Field != "seq_number" {
		t.Errorf("Sequence.Field = %q, want %q", caps.Sequence.Field, "seq_number")
	}

	// Verify Mask
	if caps.Sequence.Mask != "{YYYY}-{MM}-INV-{SEQ}" {
		t.Errorf("Sequence.Mask = %q, want %q", caps.Sequence.Mask, "{YYYY}-{MM}-INV-{SEQ}")
	}

	// Verify Reset resolved correctly
	if caps.Sequence.Reset != "monthly" {
		t.Errorf("Sequence.Reset = %q, want %q", caps.Sequence.Reset, "monthly")
	}

	// Verify AllocateOn resolved correctly
	if caps.Sequence.AllocateOn == nil {
		t.Fatal("Sequence.AllocateOn is nil, want non-nil pin")
	}
	if caps.Sequence.AllocateOn.Kind != "action" {
		t.Errorf("Sequence.AllocateOn.Kind = %q, want %q", caps.Sequence.AllocateOn.Kind, "action")
	}
	if caps.Sequence.AllocateOn.Name != "submit" {
		t.Errorf("Sequence.AllocateOn.Name = %q, want %q", caps.Sequence.AllocateOn.Name, "submit")
	}

	// Verify GapTolerance
	if caps.Sequence.GapTolerance != "gaps_allowed" {
		t.Errorf("Sequence.GapTolerance = %q, want %q", caps.Sequence.GapTolerance, "gaps_allowed")
	}

	// Verify Admin
	if caps.Sequence.Admin != "overlay" {
		t.Errorf("Sequence.Admin = %q, want %q", caps.Sequence.Admin, "overlay")
	}

	// Verify FloorPresent/CeilingPresent (not set in params)
	if caps.Sequence.FloorPresent {
		t.Error("Sequence.FloorPresent = true, want false (no floor config)")
	}
	if caps.Sequence.CeilingPresent {
		t.Error("Sequence.CeilingPresent = true, want false (no ceiling config)")
	}

	// Verify Patterns and EmitSchema
	if !reflect.DeepEqual(caps.Patterns, []string{"sequence"}) {
		t.Errorf("Patterns = %v, want [%q]", caps.Patterns, "sequence")
	}
	if !caps.EmitSchema {
		t.Error("EmitSchema = false, want true")
	}
}

func TestSequenceCapIRProjectionDefaultAllocateOn(t *testing.T) {
	p := SequencePattern{}
	ctx := ExpandContext{
		Entity: HostEntity{
			Name: "Order",
			Fields: []HostField{
				{Name: "seq", Type: "string"},
			},
		},
		Params: map[string]any{
			"field": "seq",
			"mask":  "{YYYY}-ORD-{SEQ}",
		},
		Patterns: []PatternRef{},
	}

	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}

	if caps.Sequence == nil {
		t.Fatal("SequenceCapabilities is nil")
	}
	if caps.Sequence.Reset != "never" {
		t.Errorf("Sequence.Reset = %q, want %q (default)", caps.Sequence.Reset, "never")
	}
	if caps.Sequence.AllocateOn.Kind != "action" || caps.Sequence.AllocateOn.Name != "create" {
		t.Errorf("Sequence.AllocateOn = {%s, %s}, want {action, create}",
			caps.Sequence.AllocateOn.Kind, caps.Sequence.AllocateOn.Name)
	}
}
