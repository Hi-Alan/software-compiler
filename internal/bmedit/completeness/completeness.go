package completeness

import (
	"github.com/Alan/SoftwareCompiler/internal/bir"
)

// Finding is a non-blocking completeness hint for the author.
type Finding struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	Entity   string `json:"entity,omitempty"`
}

// Analyze returns heuristic completeness findings (never errors).
func Analyze(doc *bir.Document) []Finding {
	if doc == nil {
		return nil
	}
	var out []Finding
	for _, e := range doc.Entities {
		if len(e.Patterns) == 0 {
			out = append(out, Finding{
				Code: "COMP-NO-PATTERN", Severity: "warn",
				Message: "entity has no patterns", Entity: e.Name,
			})
		}
		if len(e.ListCols) == 0 && len(e.Fields) > 0 {
			out = append(out, Finding{
				Code: "COMP-NO-LIST-COLS", Severity: "warn",
				Message: "list_columns hint empty", Entity: e.Name,
			})
		}
		if len(e.FormFields) == 0 && len(e.Fields) > 0 {
			out = append(out, Finding{
				Code: "COMP-NO-FORM-FIELDS", Severity: "warn",
				Message: "form_fields hint empty", Entity: e.Name,
			})
		}
		if len(e.Fields) == 0 {
			out = append(out, Finding{
				Code: "COMP-NO-FIELDS", Severity: "warn",
				Message: "entity has no fields", Entity: e.Name,
			})
		}
	}
	return out
}
