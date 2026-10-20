package v2

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// TestMigrationRendersUniqueConstraint pins the target side of L2-FTS-008: a
// Unique index must render as a physical uniqueness constraint, and a plain
// index must keep its non-unique spelling. Both spellings are per-target
// vocabulary, so the assertion is per-template.
func TestMigrationRendersUniqueConstraint(t *testing.T) {
	ctx := &EntityContext{
		Entity: tir.Entity{
			Name:  "Item",
			Table: "items",
			Indexes: []tir.Index{
				{Columns: []string{"code"}, Unique: true},
				{Columns: []string{"name"}},
			},
		},
		ColumnsBody: "\n            $table->string('code');",
	}

	cases := []struct {
		target, template string
		want             []string
	}{
		{"laravel", "migration.php.jet", []string{
			"$table->unique(['code']);",
			"$table->index(['name']);",
		}},
		{"laravel-cap", "migration.php.jet", []string{
			"$table->unique(['code']);",
			"$table->index(['name']);",
		}},
		{"gin", "migration.sql.jet", []string{
			"CREATE UNIQUE INDEX items_code_unique ON items (code);",
			"CREATE INDEX items_name_index ON items (name);",
		}},
	}

	for _, c := range cases {
		t.Run(c.target, func(t *testing.T) {
			tg, err := LoadTarget("../../../templates/" + c.target)
			if err != nil {
				t.Fatal(err)
			}
			r, err := New(tg)
			if err != nil {
				t.Fatal(err)
			}
			rendered, err := r.execTemplate(c.template, ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range c.want {
				if !strings.Contains(rendered, want) {
					t.Fatalf("missing %q in:\n%s", want, rendered)
				}
			}
		})
	}
}
