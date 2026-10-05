package bir

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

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
	if err != nil {
		return doc, diagnostics, err
	}
	return doc, diagnostics, nil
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
		diagnostics, decodeErr := decodeFailure(err)
		return nil, diagnostics, decodeErr
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			err = errMultipleDocuments
		}
		diagnostics, decodeErr := decodeFailure(err)
		return nil, diagnostics, decodeErr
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

var errMultipleDocuments = errors.New("multiple YAML documents are not allowed")

// decodeFailure packages the PROC-004 that reports a document the strict
// decoder refused. Location stays "$" (the whole document): a document that
// failed to decode has no addressable structure to point at, and this function
// is deliberately given no filesystem path, so no caller's directory layout can
// reach a diagnostic.
func decodeFailure(err error) ([]diagnostic.Diagnostic, error) {
	diagnostics := []diagnostic.Diagnostic{{
		Code:     "PROC-004",
		Severity: diagnostic.SeverityError,
		Message:  describeDecodeError(err),
		Location: "$",
		Source:   trace.DocumentElement(businessIRFile),
	}}
	return diagnostics, &diagnostic.Error{Diagnostics: diagnostics}
}

const businessIRFile = "business.ir.yaml"

// The decoder reports what it rejected using Go type names ("not found in type
// bir.Document", "into []bir.Entity") and its own "yaml:" / "line N:" envelope.
// Those name the compiler's private vocabulary and envelope, not the author's
// document, so each pattern below keeps only the part the author can act on —
// the identifier they wrote, or the line they wrote it on.
var (
	// `line 5: field unknown_root not found in type bir.Document`
	yamlUnknownField = regexp.MustCompile(`^line (\d+): field (\S+) not found in type `)
	// `line 2: mapping key "version" already defined at line 1`
	yamlDuplicateKey = regexp.MustCompile(`^line (\d+): mapping key "([^"]+)" already defined`)
	// `line N: ` — the envelope every entry inside a type error leads with.
	yamlEntryLine = regexp.MustCompile(`^line (\d+): `)
	// `yaml: line 3: found character that cannot start any token`
	yamlSyntax = regexp.MustCompile(`^yaml: line (\d+): (.+)$`)
)

// describeDecodeError restates a decode failure in the author's terms.
//
// Kept: the identifier the author mistyped, where one exists, and the line they
// wrote it on. An identifier is the better locator of the two — it is what the
// author greps for — so branches that have one report it alone and stay stable
// as the file gains lines. A line number appears only in the two branches that
// carry no identifier (a wrong-typed value and a syntax error), where it is the
// sole handle on the offending text and dropping it would leave the diagnostic
// with nothing to point at.
//
// A wording this function does not recognise still yields a message that names
// no decoder vocabulary, so an upgrade cannot leak by default.
func describeDecodeError(err error) string {
	if errors.Is(err, errMultipleDocuments) {
		return fmt.Sprintf("%s must contain exactly one YAML document", businessIRFile)
	}
	var typeErr *yaml.TypeError
	if errors.As(err, &typeErr) {
		var unknown, duplicate, mismatch []string
		for _, e := range typeErr.Errors {
			switch {
			case yamlUnknownField.MatchString(e):
				unknown = append(unknown, quoteField(e))
			case yamlDuplicateKey.MatchString(e):
				duplicate = append(duplicate, quoteField(e))
			default:
				// Value-type mismatches and any wording this package does not
				// recognise land here. Both are reduced to the line: the first
				// because that is all there is to report, the second because
				// forwarding unrecognised prose is how a decoder upgrade would
				// leak vocabulary past every pattern above.
				mismatch = append(mismatch, "line "+entryLine(e))
			}
		}
		var parts []string
		if len(unknown) > 0 {
			parts = append(parts, plural(len(unknown), "unknown field", "unknown fields")+
				" "+strings.Join(unknown, ", "))
		}
		if len(duplicate) > 0 {
			parts = append(parts, plural(len(duplicate), "duplicate key", "duplicate keys")+
				" "+strings.Join(duplicate, ", "))
		}
		if len(mismatch) > 0 {
			parts = append(parts, "value does not match the expected structure ("+
				strings.Join(mismatch, ", ")+")")
		}
		return strings.Join(parts, "; ")
	}
	if m := yamlSyntax.FindStringSubmatch(err.Error()); m != nil {
		return fmt.Sprintf("%s is not valid YAML: %s (line %s)",
			businessIRFile, m[2], m[1])
	}
	return fmt.Sprintf("%s could not be read", businessIRFile)
}

// quoteField extracts the identifier a decoder entry names and renders it as a
// quoted literal. It is called only for entries yamlUnknownField and
// yamlDuplicateKey have already matched, so the identifier is present.
func quoteField(entry string) string {
	if m := yamlUnknownField.FindStringSubmatch(entry); m != nil {
		return fmt.Sprintf("%q", m[2])
	}
	return fmt.Sprintf("%q", yamlDuplicateKey.FindStringSubmatch(entry)[2])
}

// entryLine returns the line number a decoder entry leads with. Entries carry
// exactly two colons-delimited forms -- "line 5: ..." inside a type error and
// "yaml: line 3: ..." for a syntax error -- so both are recognised.
func entryLine(entry string) string {
	if m := yamlSyntax.FindStringSubmatch(entry); m != nil {
		return m[1]
	}
	if m := yamlEntryLine.FindStringSubmatch(entry); m != nil {
		return m[1]
	}
	return "unknown"
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
