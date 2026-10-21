package diagnostic

import "fmt"

// Failf is the structured way to raise one diagnostic. The code travels in the
// Code field, never as trailing text in the message: a code that exists only in
// prose cannot be checked by the status gate, which is how message-only codes
// passed it before.
func Failf(code, format string, args ...any) error {
	return FailfAt("", code, format, args...)
}

// FailfAt is Failf with a source location (a JSON/YAML path or file:line). An
// empty location is the same as Failf.
func FailfAt(location, code, format string, args ...any) error {
	return &Error{Diagnostics: []Diagnostic{{
		Code:     code,
		Severity: SeverityError,
		Message:  fmt.Sprintf(format, args...),
		Location: location,
	}}}
}

// Wrapf raises one diagnostic that carries a cause's text. It is for sites that
// used fmt.Errorf("%w ... (CODE)") before codes became structured; the cause is
// folded into the message because a diagnostic Error's public contract is a
// list of diagnostics, not an unwrap chain.
func Wrapf(code string, cause error, format string, args ...any) error {
	message := fmt.Sprintf(format, args...)
	if cause != nil {
		if message == "" {
			message = cause.Error()
		} else {
			message += ": " + cause.Error()
		}
	}
	return &Error{Diagnostics: []Diagnostic{{
		Code:     code,
		Severity: SeverityError,
		Message:  message,
	}}}
}
