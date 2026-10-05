package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// These goldens ship a `message` and a `location` on all 45 of their entries.
//
// Three entries were once unpinnable and are the reason this test exists in this
// shape. Their compiler-side text used to be library output:
//
//   - PROC-004 in `unknown-field` embedded a line number, the Go type name
//     `bir.Document`, and the YAML library's own error envelope.
//   - EXPR-TYPE-001 in `expression-wrong-type` and EXPR-REF-001 in
//     `invalid-expression` were verbatim cel-go output, containing the
//     pseudo-filename `<input>`, a `line:column`, the internal overload
//     spelling `'>_>'`, and an empty-container note.
//
// internal/bir and internal/expression now restate each of these in the
// compiler's own words, keeping the identifier the author typed and dropping
// the libraries' private vocabulary, so all three are pinned like any other.
//
// `location` is pinned for the three entries above because PROC-004's used to
// be overwritten with the caller's filesystem path, leaking whatever directory
// layout the caller happened to use. The other 42 entries come from validation
// and pattern passes, which already emit structural paths, and are outside the
// scope of the diagnostic-rewriting work; they keep pinning only `message`.
var locationPinned = map[string]bool{
	"level-1/negative/unknown-field/expected/diagnostics.json":         true,
	"level-2/negative/expression-wrong-type/expected/diagnostics.json": true,
	"level-2/negative/invalid-expression/expected/diagnostics.json":    true,
}

func TestDiagnosticsGoldensPinEveryStableMessage(t *testing.T) {
	suite, err := filepath.Abs("../../conformance")
	if err != nil {
		t.Fatal(err)
	}

	type entry struct {
		rel     string
		index   int
		code    string
		message *string
		loc     *string
	}

	var entries []entry
	err = filepath.Walk(suite, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || info.Name() != "diagnostics.json" {
			return nil
		}
		rel, err := filepath.Rel(suite, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var decoded []map[string]any
		if err := json.Unmarshal(body, &decoded); err != nil {
			return err
		}
		for i, item := range decoded {
			e := entry{rel: rel, index: i}
			if code, ok := item["code"].(string); ok {
				e.code = code
			}
			if m, ok := item["message"].(string); ok {
				e.message = &m
			}
			if l, ok := item["location"].(string); ok {
				e.loc = &l
			}
			entries = append(entries, e)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 45 {
		t.Fatalf("golden entry count = %d, want 45; "+
			"a count change means goldens were added or removed", len(entries))
	}

	pinned := 0
	for _, e := range entries {
		if e.message == nil {
			t.Errorf("%s[%d] (%s) has no message; every entry's compiler "+
				"text is stable, so an absent message is an unpinned regression",
				e.rel, e.index, e.code)
			continue
		}
		if *e.message == "" {
			t.Errorf("%s[%d] (%s) pins an empty message; the compiler emits "+
				"prose for every diagnostic, so \"\" is a wrong expectation",
				e.rel, e.index, e.code)
			continue
		}
		if e.loc != nil && filepath.IsAbs(*e.loc) {
			t.Errorf("%s[%d] (%s) pins an absolute location %q, which makes the "+
				"golden machine-dependent", e.rel, e.index, e.code, *e.loc)
			continue
		}
		if locationPinned[e.rel] && e.loc == nil {
			t.Errorf("%s[%d] (%s) has no pinned location; this entry's location "+
				"was once a caller-supplied filesystem path, so leaving it "+
				"unpinned lets that leak back in unnoticed",
				e.rel, e.index, e.code)
			continue
		}
		pinned++
	}
	if pinned != 45 {
		t.Errorf("pinned message count = %d, want 45", pinned)
	}
}

// The comparison must run on decoded values, not raw bytes: 26 of the 45 messages
// contain a double quote, which JSON stores escaped. A byte-wise comparison
// would fail on the escaping alone and force the goldens to double-escape, so
// this test pins the decoded-value contract in both directions.
func TestDiagnosticsGoldenComparesDecodedMessageNotRawBytes(t *testing.T) {
	// `he said \"hi\"` on the wire decodes to: he said "hi"
	const onTheWire = `[{"code":"KERN-010","severity":"error","message":"he said \"hi\""}]`
	path := writeGolden(t, onTheWire)

	var decoded []expectedDiagnostic
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded[0].Message == nil {
		t.Fatal("message key present in JSON but nil after decode")
	}
	if got := *decoded[0].Message; got != `he said "hi"` {
		t.Fatalf("decoded message = %q, want %q", got, `he said "hi"`)
	}
	if strings.Contains(*decoded[0].Message, `\"`) {
		t.Error("decoded message still carries the JSON escape; the golden " +
			"would have to double-escape to satisfy a byte-wise comparison")
	}

	// The golden's escaped spelling must satisfy an unescaped actual...
	if err := compareDiagnosticsFile(path, []diagnostic.Diagnostic{{
		Code:     "KERN-010",
		Severity: diagnostic.SeverityError,
		Message:  `he said "hi"`,
	}}); err != nil {
		t.Errorf("escaped golden must match the unescaped actual: %v", err)
	}
	// ...and a different unescaped actual must still fail, so the agreement
	// above is a real comparison rather than both sides being ignored.
	if err := compareDiagnosticsFile(path, []diagnostic.Diagnostic{{
		Code:     "KERN-010",
		Severity: diagnostic.SeverityError,
		Message:  `he said "bye"`,
	}}); err == nil {
		t.Error("a differing message differing only after unescaping must fail")
	}
}
