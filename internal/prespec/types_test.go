package prespec

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func decodeSlot(t *testing.T, body string) (LayoutSlot, error) {
	t.Helper()
	var s LayoutSlot
	err := yaml.Unmarshal([]byte(body), &s)
	return s, err
}

// TestSlotMapDeclaresExactlyOneShape: the four slot shapes are
// indistinguishable by type, so the discriminator is the keys present. A map
// carrying keys from two shapes previously matched the first branch in a switch
// and silently discarded the other declaration — which shape won was the
// reader's guess. It must be refused instead.
func TestSlotMapDeclaresExactlyOneShape(t *testing.T) {
	cases := map[string]string{
		"main + arrange":  `{main: true, arrange: stack}`,
		"main + template": `{main: true, mode: stack-2}`,
		"arrange + mode":  `{arrange: stack, mode: stack-2}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := decodeSlot(t, body)
			if err == nil || !strings.Contains(err.Error(), "exactly one shape") {
				t.Fatalf("want the exactly-one-shape refusal, got %v", err)
			}
		})
	}
}

// TestSlotMapRejectsUnknownKeys: an unknown key is a misspelling of a key the
// shape does use (`column` for `columns`), and a decoder that ignores it renders
// the default instead of refusing the typo.
func TestSlotMapRejectsUnknownKeys(t *testing.T) {
	cases := map[string]string{
		"main":     `{main: true, typo: 1}`,
		"arrange":  `{arrange: stack, items: [], column: 2}`,
		"template": `{mode: stack-2, slot: {}}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := decodeSlot(t, body)
			if err == nil || !strings.Contains(err.Error(), "unknown key") {
				t.Fatalf("want the unknown-key refusal, got %v", err)
			}
		})
	}
}

// TestSlotMapStillDecodesEachLegalShape keeps the refusals above from being
// satisfied by a decoder that rejects everything: one positive case per shape.
func TestSlotMapStillDecodesEachLegalShape(t *testing.T) {
	main, err := decodeSlot(t, `{main: true}`)
	if err != nil || !main.IsMain {
		t.Fatalf("the $main map shape did not decode: %+v, %v", main, err)
	}
	arr, err := decodeSlot(t, `{arrange: stack, columns: 2, items: ["$main"]}`)
	if err != nil || arr.Arrange == nil || arr.Arrange.Arrange != "stack" || arr.Arrange.Columns != 2 {
		t.Fatalf("the arrange shape did not decode: %+v, %v", arr, err)
	}
	nested, err := decodeSlot(t, `{mode: side-main, side: start, slots: {main: "$main"}}`)
	if err != nil || nested.Nested == nil || nested.Nested.Mode != "side-main" || nested.Nested.Side != "start" {
		t.Fatalf("the nested-template shape did not decode: %+v, %v", nested, err)
	}
}
