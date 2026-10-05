package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// These goldens ship a `message` on all but three of their 45 entries. The three
// omissions are deliberate and are about *dynamic content or defects in the
// implementation*, not about the comparison layer being unable to see the field:
//
//   - PROC-004 in `unknown-field`: the text is `"invalid Business IR
//     serialization: yaml: unmarshal errors:\n  line 5: field unknown_root not
//     found in type bir.Document"`. It embeds a line number (shifts whenever the
//     input file gains a line) and leaks a Go type name, `bir.Document`, plus the
//     YAML library's own error format. Pinning it would freeze both the dynamic
//     part and the defect.
//   - EXPR-TYPE-001 in `expression-wrong-type` and EXPR-REF-001 in
//     `invalid-expression`: both texts are verbatim cel-go output, containing the
//     pseudo-filename `<input>`, a `line:column` position, and the internal
//     overload spelling `'>_>'`. Same reasoning: the position is dynamic and the
//     internal vocabulary should not be enshrined.
//
// Every other entry is pinned, so a regression that empties or drops these
// messages is caught here rather than by a reviewer noticing a green run.
func TestDiagnosticsGoldensPinEveryStableMessage(t *testing.T) {
	suite, err := filepath.Abs("../../conformance")
	if err != nil {
		t.Fatal(err)
	}

	// The three entries whose compiler-side text is not pinnable, keyed by
	// golden path relative to the conformance root plus entry index.
	unpinnable := map[string]int{
		"level-1/negative/unknown-field/expected/diagnostics.json":         0,
		"level-2/negative/expression-wrong-type/expected/diagnostics.json": 0,
		"level-2/negative/invalid-expression/expected/diagnostics.json":    0,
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
			"a count change means goldens were added or removed and the "+
			"pinned/unpinnable split below must be revisited", len(entries))
	}

	pinned := 0
	for _, e := range entries {
		_, isUnpinnable := unpinnable[e.rel]
		if isUnpinnable && e.index == unpinnable[e.rel] {
			if e.message != nil {
				t.Errorf("%s[%d] (%s) pins a message, but this entry's compiler "+
					"text is unpinnable (dynamic position and/or internal "+
					"vocabulary); pinning it would freeze a defect",
					e.rel, e.index, e.code)
			}
			continue
		}
		if e.message == nil {
			t.Errorf("%s[%d] (%s) has no message; every entry whose compiler "+
				"text is stable must pin it, or a wrong message ships undetected",
				e.rel, e.index, e.code)
			continue
		}
		if *e.message == "" {
			t.Errorf("%s[%d] (%s) pins an empty message; the compiler emits "+
				"prose for every diagnostic, so \"\" is a wrong expectation",
				e.rel, e.index, e.code)
		}
		pinned++
	}
	if pinned != 42 {
		t.Errorf("pinned message count = %d, want 42", pinned)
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
