package analytics

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// Load reads an analysis spec from disk.
//
// A missing or unreadable file is returned as a plain Go error rather than a
// diagnostic, and that is a deliberate asymmetry with the decode failures below.
// The spec "cannot be read" has its own code upstream (PROC-005, per the S2a
// mapping of sc-mini's SCM-003), and that code is **not yet registered** in
// internal/diagnostic — writing the literal here would turn the repository's
// code-registry lockstep test red for every other package. So the condition is
// reported as an error the caller must translate, and the diagnostic lands when
// the code is registered. TODO(S7a-2): raise PROC-005 here once registered.
//
// The distinction matters: an unreadable file is an environment fault, not a
// malformed spec, and folding it into PROC-004 would claim the author's YAML is
// broken when it was never read.
func Load(path string) (*Document, []diagnostic.Diagnostic, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot read analysis spec %s: %w", path, err)
	}
	doc, diags := Decode(raw, path)
	return doc, diags, nil
}

// Decode strictly decodes an analysis spec.
//
// Strictness is the whole point (PROC-004): a key the schema does not know is
// far more likely to be a typo'd `metirc:` than a forward-compatible extension,
// and a spec whose real queries silently vanished because the author misspelled
// a key is the worst possible failure mode for a file an LLM wrote.
func Decode(raw []byte, path string) (*Document, []diagnostic.Diagnostic) {
	var doc Document
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil {
		if strings.Contains(err.Error(), "not found in type") {
			return nil, []diagnostic.Diagnostic{proc("PROC-004", path,
				fmt.Sprintf("unknown key in analysis spec: %v — a key that is not understood must fail rather than be ignored",
					firstLine(err)))}
		}
		return nil, []diagnostic.Diagnostic{proc("PROC-004", path,
			fmt.Sprintf("cannot decode analysis spec: %v", err))}
	}
	if !slices.Contains(SupportedVersions, doc.Version) {
		return nil, []diagnostic.Diagnostic{proc("PROC-001", path+"#version",
			fmt.Sprintf("analysis spec version %q is not supported (supported: %s)",
				doc.Version, strings.Join(SupportedVersions, ", ")))}
	}
	return &doc, nil
}

// proc builds a processing-namespace diagnostic. The severity is looked up from
// the registry rather than hardcoded so a code's declared severity stays the one
// place that decides it.
func proc(code, location, message string) diagnostic.Diagnostic {
	severity := diagnostic.SeverityError
	if def, ok := diagnostic.Lookup(code); ok {
		severity = def.Severity
	}
	return diagnostic.Diagnostic{
		Code:     code,
		Severity: severity,
		Message:  message,
		Location: location,
	}
}

// firstLine trims yaml.v3's multi-line unmarshal error down to its first
// offending line — the whole block is one problem, and quoting all of it buries
// the part the author needs.
func firstLine(err error) string {
	text := strings.TrimPrefix(err.Error(), "yaml: unmarshal errors:\n")
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		text = text[:i]
	}
	return strings.TrimSpace(text)
}
