// Package diagnostic defines the structured compiler diagnostics shared by
// parsing, validation, passes, and conformance tests.
package diagnostic

import (
	"errors"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// Severity determines whether compilation may continue.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

// Diagnostic is the stable, machine-readable form required by BM Spec.
type Diagnostic struct {
	Code     string           `json:"code" yaml:"code"`
	Severity Severity         `json:"severity" yaml:"severity"`
	Message  string           `json:"message" yaml:"message"`
	Location string           `json:"location,omitempty" yaml:"location,omitempty"`
	Source   *trace.SourceRef `json:"source_ref,omitempty" yaml:"source_ref,omitempty"`
}

// Error groups all diagnostics that caused an operation to fail.
type Error struct {
	Diagnostics []Diagnostic
}

func (e *Error) Error() string {
	if e == nil || len(e.Diagnostics) == 0 {
		return "validation failed"
	}
	var messages []string
	for _, d := range e.Diagnostics {
		if d.Severity != SeverityError {
			continue
		}
		if d.Location != "" {
			messages = append(messages, d.Code+" at "+d.Location+": "+d.Message)
		} else {
			messages = append(messages, d.Code+": "+d.Message)
		}
	}
	if len(messages) == 0 {
		return "validation failed"
	}
	return strings.Join(messages, "; ")
}

// HasErrors reports whether the collection contains a fatal diagnostic.
func HasErrors(diagnostics []Diagnostic) bool {
	for _, d := range diagnostics {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false
}

// FromError extracts structured diagnostics from err.
func FromError(err error) []Diagnostic {
	var diagnosticsError *Error
	if errors.As(err, &diagnosticsError) {
		return append([]Diagnostic(nil), diagnosticsError.Diagnostics...)
	}
	return nil
}
