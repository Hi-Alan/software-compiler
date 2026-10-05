package pipeline_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/render/pipeline"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// bigintBackendIR builds the smallest BackendIR that carries a bigint column:
// one resource "Ledger" whose table has a non-nullable bigint (money in minor
// units, per RFC-0017 batch 2) plus a nullable bigint.
//
// The type is injected straight into tir.Column because no BIR field type
// lowers to it yet (internal/pass/field_expand.go still expands money/quantity
// to decimal). This test guards the render layer's ability to *carry* bigint,
// which is the gap that blocked the D2 money-as-integer decision.
func bigintBackendIR() *tir.BackendIR {
	return &tir.BackendIR{
		Version: "1",
		Target:  "laravel",
		App:     tir.AppMeta{Name: "ledger", Title: "Ledger"},
		Schema: tir.Schema{Tables: []tir.Table{{
			Name: "ledger_entries",
			Columns: []tir.Column{
				{Name: "id", Type: "id"},
				{Name: "amount_minor", Type: "bigint"},
				{Name: "fx_minor", Type: "bigint", Nullable: true},
				{Name: "memo", Type: "string", Max: 255},
			},
		}}},
		Resources: []tir.Resource{{
			Name:  "LedgerEntry",
			Table: "ledger_entries",
			Fields: []tir.ResourceField{
				{Name: "amount_minor", Column: "amount_minor", Type: "bigint"},
				{Name: "fx_minor", Column: "fx_minor", Type: "bigint"},
			},
		}},
		Endpoints: []tir.Endpoint{{
			Resource:  "LedgerEntry",
			Style:     "rest_resource",
			Path:      "/ledger-entries",
			Parameter: "ledgerEntry",
			Actions:   []string{"list", "create", "get", "update", "delete"},
		}},
	}
}

// Every official backend target must render a tir.Column of Type "bigint" as a
// real 64-bit migration column.
//
// This is the emit-path guard for the silent-degradation hazard: toMigTable's
// switch has a `default: mc.Type = "string"` arm, so a target that forgot the
// `case "bigint"` arm — or a registry missing the columns.bigint fragment —
// emits a perfectly plausible `$table->string('amount_minor', 255)` with no
// error anywhere. money-as-integer tops out at 2147483647 minor units
// (~21.47M of any currency) under INT, which is exactly the ceiling bigint
// exists to avoid; a silent varchar would be worse still, since it would not
// even be a number.
//
// Asserting on rendered output (rather than on the switch statement) is what
// makes this a real end-to-end check: it covers the toMigTable mapping, the
// registry key, and the fragment body in one assertion.
func TestOfficialBackendTargetsRenderBigintColumn(t *testing.T) {
	root := repoTemplatesRoot(t)
	targets, err := filepath.Glob(filepath.Join(root, "*", "target.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) == 0 {
		t.Fatalf("no backend target manifests under %s", root)
	}

	for _, manifestPath := range targets {
		dir := filepath.Dir(manifestPath)
		m, err := pipeline.LoadManifest(dir)
		if err != nil {
			t.Fatalf("%s: %v", manifestPath, err)
		}
		if m.Kind != pipeline.KindBackend {
			continue
		}
		t.Run(m.Name, func(t *testing.T) {
			out := t.TempDir()
			if err := pipeline.RunBackend(m, bigintBackendIR(), out); err != nil {
				t.Fatalf("RunBackend(%s) with bigint column: %v", m.Name, err)
			}
			rel := "database/migrations/20000101000000_01_create_ledger_entries_table.php"
			got, err := os.ReadFile(filepath.Join(out, rel))
			if err != nil {
				t.Fatalf("%s target did not emit %s: %v", m.Name, rel, err)
			}
			body := string(got)
			for _, want := range []string{
				"$table->bigInteger('amount_minor')",
				"$table->bigInteger('fx_minor')->nullable()",
			} {
				if !strings.Contains(body, want) {
					t.Errorf("%s: emitted %s missing %q:\n%s", m.Name, rel, want, body)
				}
			}
			// Guard the exact failure this task exists to prevent: the
			// toMigTable default arm silently turning bigint into varchar.
			for _, unwanted := range []string{
				"$table->string('amount_minor'",
				"$table->integer('amount_minor'",
			} {
				if strings.Contains(body, unwanted) {
					t.Errorf("%s: emitted %s contains %q — bigint was downgraded:\n%s",
						m.Name, rel, unwanted, body)
				}
			}
		})
	}
}
