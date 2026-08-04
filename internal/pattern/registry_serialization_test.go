package pattern

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestPatternRefRejectsUnknownPropertyAndInvalidShape(t *testing.T) {
	for _, body := range []string{
		"name: crud\nunknown: true\n",
		"params: {}\n",
		"- crud\n",
		"42\n",
	} {
		var ref PatternRef
		if err := yaml.Unmarshal([]byte(body), &ref); err == nil {
			t.Fatalf("expected PatternRef to reject %q", body)
		}
	}
}
