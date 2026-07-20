package pipeline_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/render/pipeline"
)

func TestExpandPath(t *testing.T) {
	got, err := pipeline.ExpandPathForTest("migrations/{{timestamp}}_create_{{table}}_table.php", map[string]string{
		"timestamp": "20260101120000",
		"table":     "customers",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "migrations/20260101120000_create_customers_table.php"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
