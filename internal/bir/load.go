package bir

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
	"gopkg.in/yaml.v3"
)

// LoadFile loads a Business IR YAML file.
func LoadFile(path string) (*Document, error) {
	doc, _, err := LoadFileWithDiagnostics(path)
	return doc, err
}

// LoadFileWithDiagnostics loads a Business IR YAML file and preserves warnings.
func LoadFileWithDiagnostics(path string) (*Document, []diagnostic.Diagnostic, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read business ir: %w", err)
	}
	doc, diagnostics, err := ParseWithDiagnostics(data)
	for i := range diagnostics {
		if diagnostics[i].Location == "" || diagnostics[i].Location == "$" {
			diagnostics[i].Location = path
		}
	}
	if diagnosticsError, ok := err.(*diagnostic.Error); ok {
		diagnosticsError.Diagnostics = diagnostics
	}
	return doc, diagnostics, err
}

// LoadFromDir loads examples/<name>/business.ir.yaml.
func LoadFromDir(dir string) (*Document, error) {
	doc, _, err := LoadFromDirWithDiagnostics(dir)
	return doc, err
}

// LoadFromDirWithDiagnostics loads business.ir.yaml and preserves warnings.
func LoadFromDirWithDiagnostics(dir string) (*Document, []diagnostic.Diagnostic, error) {
	path := filepath.Join(dir, "business.ir.yaml")
	return LoadFileWithDiagnostics(path)
}

// Parse parses Business IR from YAML bytes.
func Parse(data []byte) (*Document, error) {
	doc, _, err := ParseWithDiagnostics(data)
	return doc, err
}

// ParseWithDiagnostics strictly parses Business IR and returns all diagnostics.
//
// NOTE: schemas/business.ir.schema.yaml is a DESIGN CONTRACT only. Runtime
// validation is enforced entirely by ValidateDiagnostics in this package; this
// parser does not (and should not) load the schema file. See the schema header
// for the rationale.
func ParseWithDiagnostics(data []byte) (*Document, []diagnostic.Diagnostic, error) {
	var doc Document
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&doc); err != nil {
		diagnostics := []diagnostic.Diagnostic{{
			Code:     "PROC-004",
			Severity: diagnostic.SeverityError,
			Message:  "invalid Business IR serialization: " + err.Error(),
			Location: "$",
			Source:   trace.DocumentElement("business.ir.yaml"),
		}}
		return nil, diagnostics, &diagnostic.Error{Diagnostics: diagnostics}
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			err = fmt.Errorf("multiple YAML documents are not allowed")
		}
		diagnostics := []diagnostic.Diagnostic{{
			Code:     "PROC-004",
			Severity: diagnostic.SeverityError,
			Message:  "invalid Business IR serialization: " + err.Error(),
			Location: "$",
			Source:   trace.DocumentElement("business.ir.yaml"),
		}}
		return nil, diagnostics, &diagnostic.Error{Diagnostics: diagnostics}
	}

	diagnostics := ValidateDiagnostics(&doc)
	if diagnostics == nil {
		diagnostics = []diagnostic.Diagnostic{}
	}
	if diagnostic.HasErrors(diagnostics) {
		return nil, diagnostics, &diagnostic.Error{Diagnostics: diagnostics}
	}
	return &doc, diagnostics, nil
}
