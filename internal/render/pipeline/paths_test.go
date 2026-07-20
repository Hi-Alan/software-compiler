package pipeline_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/render/pipeline"
)

func TestRenderPathTimestamp(t *testing.T) {
	got, err := pipeline.RenderPath("migrations/{{ timestamp }}_create_{{ table.name }}_table.php", map[string]any{
		"table": map[string]any{"name": "customers"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) < 20 {
		t.Fatalf("unexpected path: %q", got)
	}
}
