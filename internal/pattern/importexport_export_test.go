package pattern_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// S5-B export-projection validation (RFC-0019 §6/§7). Negative-first: every
// CAP code below gets a conformance negative in
// conformance/extensions/service.x6; these unit tests pin the same
// conditions at the pattern-expansion layer.

func importExportHost() pattern.HostEntity {
	return pattern.HostEntityFrom(
		"Visit",
		"拜访",
		[]pattern.HostField{
			{Name: "title", Type: "string"},
			{Name: "state", Type: "enum", Values: []string{"planned", "done"}},
			{Name: "customer", Type: "reference", Target: "Customer"},
			{Name: "visited_on", Type: "datetime"},
		},
		[]string{"title", "state"},
		[]string{"title"},
	)
}

func exportExpand(t *testing.T, params map[string]any) error {
	t.Helper()
	_, err := pattern.ImportExportPattern{}.Expand(pattern.ExpandContext{
		Entity:   importExportHost(),
		Params:   params,
		Patterns: []pattern.PatternRef{{Name: "import-export"}},
	})
	return err
}

func exportParams(mut func(m map[string]any)) map[string]any {
	m := map[string]any{
		"directions": []string{"export"},
		"export": map[string]any{
			"format":  "csv",
			"columns": []string{"title", "state"},
		},
	}
	if mut != nil {
		mut(m)
	}
	return m
}

func TestExportProjectionAcceptsValidDeclaration(t *testing.T) {
	if err := exportExpand(t, exportParams(func(m map[string]any) {
		m["export"] = map[string]any{
			"format":  "csv",
			"columns": []string{"title"},
			"filters": []string{"state"},
			"scope": map[string]any{
				"range": map[string]any{"field": "visited_on", "from": "this_week"},
			},
		}
	})); err != nil {
		t.Fatalf("valid export declaration rejected: %v", err)
	}
}

func TestExportProjectionRejectsUnknownColumn(t *testing.T) {
	err := exportExpand(t, exportParams(func(m map[string]any) {
		m["export"] = map[string]any{"format": "csv", "columns": []string{"ghost"}}
	}))
	errContains(t, err, "CAP-015")
}

func TestExportProjectionRejectsUnknownFilter(t *testing.T) {
	err := exportExpand(t, exportParams(func(m map[string]any) {
		m["export"] = map[string]any{"format": "csv", "filters": []string{"ghost"}}
	}))
	errContains(t, err, "CAP-016")
}

func TestExportProjectionRejectsBadFormat(t *testing.T) {
	err := exportExpand(t, exportParams(func(m map[string]any) {
		m["export"] = map[string]any{"format": "pdf"}
	}))
	errContains(t, err, "CAP-019")
}

func TestExportProjectionRejectsFormatOutsideCeiling(t *testing.T) {
	err := exportExpand(t, exportParams(func(m map[string]any) {
		m["formats_ceiling"] = []string{"document"}
		m["export"] = map[string]any{"format": "csv"}
	}))
	errContains(t, err, "CAP-019")
}

func TestExportProjectionRejectsNonTemporalRangeField(t *testing.T) {
	err := exportExpand(t, exportParams(func(m map[string]any) {
		m["export"] = map[string]any{
			"format": "csv",
			"scope":  map[string]any{"range": map[string]any{"field": "title"}},
		}
	}))
	errContains(t, err, "CAP-019")
}

func TestExportProjectionAcceptsSystemDateAnchor(t *testing.T) {
	// created_at is a managed timestamp the lowering injects on every host
	// — the accepted anchor while BIR 0.3 has no date/datetime type.
	if err := exportExpand(t, exportParams(func(m map[string]any) {
		m["export"] = map[string]any{
			"format": "csv",
			"scope":  map[string]any{"range": map[string]any{"field": "created_at"}},
		}
	})); err != nil {
		t.Fatalf("system date anchor rejected: %v", err)
	}
}

func TestExportProjectionRejectedWithoutExportDirection(t *testing.T) {
	err := exportExpand(t, exportParams(func(m map[string]any) {
		m["directions"] = []string{"import"}
		m["match_on"] = []string{"title"}
	}))
	errContains(t, err, "CAP-019")
}
