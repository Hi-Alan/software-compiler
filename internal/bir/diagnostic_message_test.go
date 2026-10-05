package bir

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// forbiddenInDiagnostics are substrings that must never reach a user's
// diagnostic. Each entry is a library's private vocabulary: the yaml decoder's
// error envelope, its Go type names (the compiler's own struct names), and its
// "line N:" prefix. A diagnostic carrying one of these is leaking an
// implementation detail the author cannot act on.
//
// `business.ir.yaml` is deliberately absent: it is the document's contract
// name, not a leak. `line` is matched only in the yaml "line N:" shape so that
// legitimate prose mentioning a line is not flagged.
var forbiddenInDiagnostics = []string{
	"yaml:",
	"unmarshal errors",
	"not found in type",
	"bir.Document",
	"bir.Entity",
	"bir.Field",
	"bir.Relation",
	"cannot unmarshal",
	"mapping key",
}

// TestDiagnosticsCarryNoLibraryVocabulary drives every decode-failure shape
// through the real parser and asserts none of them leaks. It walks real inputs
// rather than calling the formatter directly, so a change in how the decoder
// reports -- a new yaml version, a new code path -- is caught here.
//
// Each case asserts on a shape the decoder actually produces (verified against
// yaml.v3 v0.30.0); an empty shape would make the assertion vacuous, so the
// test also requires that the document really did fail to parse.
func TestDiagnosticsCarryNoLibraryVocabulary(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"unknown-top-level-field", "version: \"0.1\"\napp:\n  name: a\n  title: t\nunknown_root: true\nentities: []\n"},
		{"unknown-nested-field", "version: \"0.1\"\napp:\n  name: a\n  title: t\nentities:\n  - name: E\n    label: E\n    patterns: [crud]\n    fields:\n      - { name: n, type: string, bogus: 1 }\n"},
		{"several-unknown-fields", "version: \"0.1\"\napp:\n  name: a\n  title: t\nfoo: 1\nbar: 2\nentities: []\n"},
		{"wrong-value-type", "version: \"0.1\"\napp:\n  name: a\n  title: t\nentities: \"notalist\"\n"},
		{"duplicate-mapping-key", "version: \"0.1\"\nversion: \"0.2\"\napp:\n  name: a\n  title: t\n"},
		{"yaml-syntax-error", "version: \"0.1\"\napp:\n\tname: a\n"},
		{"unclosed-flow-mapping", "version: \"0.1\"\napp: {name: a\n"},
		{"multiple-documents", "version: \"0.1\"\napp:\n  name: a\n  title: t\n---\nversion: \"0.2\"\n"},
		{"empty-document", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, diagnostics, err := ParseWithDiagnostics([]byte(c.src))
			if err == nil {
				t.Fatalf("input was expected to be rejected; a document that " +
					"parses proves nothing about error text")
			}
			if len(diagnostics) == 0 {
				t.Fatal("rejected document produced no diagnostics")
			}
			d := diagnostics[0]
			if d.Code != "PROC-004" {
				t.Errorf("code = %q, want PROC-004", d.Code)
			}
			// A leaked path would also make the value machine-dependent, so
			// Location must stay the document-root marker.
			if d.Location != "$" {
				t.Errorf("location = %q, want %q; a filesystem path here would "+
					"leak the caller's directory layout", d.Location, "$")
			}
			if strings.Contains(d.Message, "line ") && !strings.Contains(d.Message, "(line ") {
				t.Errorf("message %q carries a bare 'line N' outside a parenthesised "+
					"locator, which is the yaml envelope shape", d.Message)
			}
			for _, bad := range forbiddenInDiagnostics {
				if strings.Contains(d.Message, bad) {
					t.Errorf("message %q leaks library vocabulary %q", d.Message, bad)
				}
			}
		})
	}
}

// TestDescribeDecodeErrorNamesTheAuthorsIdentifier pins the half of the job that
// is about being useful rather than about being quiet: the message must still
// say *what* to fix. Dropping the identifier to avoid a library's wording would
// satisfy every assertion in the test above while making the diagnostic
// useless, and no mutation against library text would catch that.
func TestDescribeDecodeErrorNamesTheAuthorsIdentifier(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []string
	}{
		{"unknown-field", "version: \"0.1\"\napp:\n  name: a\n  title: t\nunknown_root: true\nentities: []\n",
			[]string{"unknown_root"}},
		{"several-unknown-fields", "version: \"0.1\"\napp:\n  name: a\n  title: t\nfoo: 1\nbar: 2\nentities: []\n",
			[]string{"foo", "bar"}},
		{"duplicate-key", "version: \"0.1\"\nversion: \"0.2\"\napp:\n  name: a\n  title: t\n",
			[]string{"version"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, diagnostics, err := ParseWithDiagnostics([]byte(c.src))
			if err == nil {
				t.Fatal("expected rejection")
			}
			for _, want := range c.want {
				if !strings.Contains(diagnostics[0].Message, want) {
					t.Errorf("message %q does not name the author's identifier %q, "+
						"so the author has nothing to search for",
						diagnostics[0].Message, want)
				}
			}
		})
	}
}

// TestDecodeFailureMessageIsIndependentOfCallerPath is the regression guard for
// the path leak: ParseWithDiagnostics takes no path at all, so there is nothing
// for a caller's directory layout to reach the diagnostic through. Asserting it
// at the parser boundary means a future caller cannot reintroduce the leak by
// decorating the diagnostic after the fact, because the value is already final.
func TestDecodeFailureMessageIsIndependentOfCallerPath(t *testing.T) {
	src := "version: \"0.1\"\napp:\n  name: a\n  title: t\nunknown_root: true\nentities: []\n"
	_, first, err := ParseWithDiagnostics([]byte(src))
	if err == nil {
		t.Fatal("expected rejection")
	}
	if strings.Contains(first[0].Message, "/") {
		t.Errorf("message %q contains a path separator", first[0].Message)
	}
	if first[0].Location != "$" {
		t.Errorf("location = %q, want %q", first[0].Location, "$")
	}
}

// TestDescribeDecodeErrorFallsBackWithoutVocabulary covers the branch taken when
// the decoder reports something this package does not recognise. The guarantee is
// not that the message is accurate -- we cannot know what an unknown wording
// means -- but that it is quiet: an unrecognised library message must not be
// forwarded verbatim.
func TestDescribeDecodeErrorFallsBackWithoutVocabulary(t *testing.T) {
	msg := describeDecodeError(&yaml.TypeError{Errors: []string{
		"line 7: some entirely new decoder complaint nobody anticipated",
	}})
	for _, bad := range forbiddenInDiagnostics {
		if strings.Contains(msg, bad) {
			t.Errorf("fallback message %q leaks library vocabulary %q", msg, bad)
		}
	}
	if msg == "" {
		t.Error("fallback message is empty; a rejected document must say something")
	}
}
