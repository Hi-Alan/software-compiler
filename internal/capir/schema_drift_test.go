package capir

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCapabilityIRSchemaHasNoPHPField guards against reintroducing a target
// language field on the portable expression_rule definition.
func TestCapabilityIRSchemaHasNoPHPField(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "schemas", "capability.ir.schema.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Contains(text, "php:") {
		t.Fatal("capability.ir.schema.yaml must not declare a php property on expression rules")
	}
	if strings.Contains(text, "required: [kind, expression, php]") {
		t.Fatal("capability.ir.schema.yaml must not require php on expression rules")
	}
}
