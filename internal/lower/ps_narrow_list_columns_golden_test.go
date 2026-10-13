// This file is the CI-level (artifact) evidence for the R16 rule "a v2 list
// page's columns are derived from the entity's L2 read contract, not from the
// BIR list_columns". R16 shipped that rule with unit tests only
// (ps_list_columns_test.go), and registered the gap itself: every shipped
// fixture's PS grants cover their BIR list columns exactly, so the narrowing is
// an IDENTITY transform on all of them and no golden could tell it apart from
// "columns come from BIR".
//
// This file closes that gap with a fixture built to be the counter-example:
// `Order` declares list_columns [code, note, channel] in BIR while the PS grants
// only [code, note]. `channel` is the discriminator — absent from the page when
// the gate is on, and its presence (plus the wire cross-check refusing it) is
// what the gate's removal produces.
//
// It lives in package lower_test, not lower, because driving the real compiler
// needs internal/compile, which imports internal/lower: an in-package test
// would be an import cycle. Go permits the external test package to import a
// package that depends on the package under test.
package lower_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"gopkg.in/yaml.v3"
)

const psNarrowFixture = "testdata/ps-narrow-list-columns"

// psNarrowArtifacts are the three artifacts TestV2IRGolden compares for every
// other sample; the same three are compared here so the evidence chain reads
// the same way as the rest of the suite.
var psNarrowArtifacts = []string{"backend.ir.v2.yaml", "frontend.ir.v2.yaml", "data.projection.yaml"}

// compilePSNarrow compiles the fixture through the REAL v2 pipeline (the same
// entry point `scc compile --pipeline v2` takes) and returns the three
// artifacts by file name.
func compilePSNarrow(t *testing.T) map[string]string {
	t.Helper()
	outputDir := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:  filepath.Join(psNarrowFixture, "input"),
		OutputDir: outputDir,
		Pipeline:  compile.PipelineV2,
	}); err != nil {
		t.Fatalf("v2 compile of %s: %v", psNarrowFixture, err)
	}
	out := make(map[string]string, len(psNarrowArtifacts))
	for _, artifact := range psNarrowArtifacts {
		body, err := os.ReadFile(filepath.Join(outputDir, "ir", artifact))
		if err != nil {
			t.Fatalf("read %s: %v", artifact, err)
		}
		out[artifact] = string(body)
	}
	return out
}

// TestPSNarrowListColumnsGolden is the byte-level gate.
//
// Two properties are load-bearing, not belt-and-braces: a byte golden asserts
// nothing unless the same input serializes identically every time, so a
// nondeterministic lowering must fail here rather than be blessed by a refresh.
//
// Set R17_REGEN_PS_NARROW=1 to regenerate after an attributed lowering change
// (never blind-refresh: diff and attribute every line first).
func TestPSNarrowListColumnsGolden(t *testing.T) {
	regen := os.Getenv("R17_REGEN_PS_NARROW") == "1"
	first := compilePSNarrow(t)
	second := compilePSNarrow(t)

	for _, artifact := range psNarrowArtifacts {
		if first[artifact] != second[artifact] {
			t.Fatalf("v2 lowering is not deterministic for %s: %s differs between runs", psNarrowFixture, artifact)
		}
		goldenPath := filepath.Join(psNarrowFixture, "golden", artifact)
		if regen {
			if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			if err := os.WriteFile(goldenPath, []byte(first[artifact]), 0o644); err != nil {
				t.Fatalf("write golden: %v", err)
			}
			continue
		}
		want, err := os.ReadFile(goldenPath)
		if err != nil {
			t.Fatalf("read golden (run with R17_REGEN_PS_NARROW=1 to create): %v", err)
		}
		if string(want) != first[artifact] {
			t.Fatalf("v2 IR golden drifted for %s/%s\n--- want ---\n%s\n--- got ---\n%s",
				psNarrowFixture, artifact, want, first[artifact])
		}
	}
}

// pageColumnsDoc / frontendDoc are a deliberately minimal reader for the
// emitted frontend artifact. The byte golden above is the authoritative
// assertion; this reader exists so a failure can name the column that moved
// instead of dumping two documents and leaving the reader to diff them.
type pageColumnsDoc struct {
	Kind    string `yaml:"kind"`
	Entity  string `yaml:"entity"`
	Columns []struct {
		Name string `yaml:"name"`
	} `yaml:"columns"`
}

type frontendDoc struct {
	Pages []pageColumnsDoc `yaml:"pages"`
}

// listColumnsOf returns the list page columns the compiler emitted for one
// entity, in emission order.
func listColumnsOf(t *testing.T, body, entity string) []string {
	t.Helper()
	var doc frontendDoc
	if err := yaml.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("parse frontend artifact: %v", err)
	}
	for _, p := range doc.Pages {
		if p.Kind == "list" && p.Entity == entity {
			names := make([]string, 0, len(p.Columns))
			for _, c := range p.Columns {
				names = append(names, c.Name)
			}
			return names
		}
	}
	t.Fatalf("no list page for entity %q in the frontend artifact", entity)
	return nil
}

// birListColumnsDoc reads the fixture's own BIR list_columns, so the
// discriminating test below compares the page against the INPUT and not against
// a number restated here (which would drift with the fixture and stop being an
// assertion).
type birListColumnsDoc struct {
	Entities []struct {
		Name        string   `yaml:"name"`
		ListColumns []string `yaml:"list_columns"`
	} `yaml:"entities"`
}

func birListColumnsOf(t *testing.T, entity string) []string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(psNarrowFixture, "input", "business.ir.yaml"))
	if err != nil {
		t.Fatalf("read fixture business.ir.yaml: %v", err)
	}
	var doc birListColumnsDoc
	if err := yaml.Unmarshal(body, &doc); err != nil {
		t.Fatalf("parse fixture business.ir.yaml: %v", err)
	}
	for _, e := range doc.Entities {
		if e.Name == entity {
			return e.ListColumns
		}
	}
	t.Fatalf("entity %q is not declared in the fixture", entity)
	return nil
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestPSNarrowListColumnsAreDerivedFromL2 names the rule in one assertion, so
// the gate's subject is legible when it goes red: the Order list page carries
// exactly the keys the PS granted, and `channel` — which BIR declared as a list
// column and the PS never granted — is not among them.
//
// The control entity pins the other half in the same artifact: Customer's page
// keeps every BIR column, because the PS granted them all. Without it, an
// implementation that dropped every column would satisfy the Order half.
func TestPSNarrowListColumnsAreDerivedFromL2(t *testing.T) {
	frontend := compilePSNarrow(t)["frontend.ir.v2.yaml"]

	order := listColumnsOf(t, frontend, "Order")
	if want := []string{"code", "note"}; !equalStringSlices(order, want) {
		t.Fatalf("Order list page columns = %v, want %v: the page must carry exactly the PS-granted keys", order, want)
	}
	customer := listColumnsOf(t, frontend, "Customer")
	if want := []string{"name", "phone"}; !equalStringSlices(customer, want) {
		t.Fatalf("Customer list page columns = %v, want %v: narrowing must not over-apply", customer, want)
	}
}

// TestPSNarrowFixtureStaysDiscriminating guards the FIXTURE, not the compiler.
//
// This is the failure mode that would silently re-arm the empty gate: someone
// widens the PS until it grants `channel` too, the narrowing becomes the
// identity on this fixture as well, every golden stays green, and "columns come
// from L2" is once again unfalsifiable at CI level. A golden that cannot fail is
// worse than no golden, so the fixture asserts its own sensitivity: the
// discriminating entity must keep at least one BIR list column the PS did not
// grant.
//
// The check is computed from the fixture's own BIR declaration and the compiled
// page, never from a constant restated here — a hardcoded expected set would
// drift with the fixture and stop being an assertion at all.
func TestPSNarrowFixtureStaysDiscriminating(t *testing.T) {
	frontend := compilePSNarrow(t)["frontend.ir.v2.yaml"]

	discriminating, identity := 0, 0
	for _, entity := range []string{"Order", "Customer"} {
		bir := birListColumnsOf(t, entity)
		if len(bir) == 0 {
			t.Fatalf("entity %q declares no BIR list_columns, so there is nothing to narrow", entity)
		}
		page := listColumnsOf(t, frontend, entity)
		onPage := make(map[string]bool, len(page))
		for _, name := range page {
			onPage[name] = true
		}
		var dropped []string
		for _, name := range bir {
			if !onPage[name] {
				dropped = append(dropped, name)
			}
		}
		if len(dropped) > 0 {
			discriminating++
		} else {
			identity++
		}
		t.Logf("entity %q: BIR list_columns %v → page columns %v (dropped by the PS-derived narrowing: %v)",
			entity, bir, page, dropped)
	}

	// At least one entity must discriminate, or the whole fixture has gone back
	// to being insensitive. And at least one must not, or the fixture no longer
	// pins the other half — an implementation that dropped every column would
	// satisfy a fixture where every entity discriminates.
	if discriminating == 0 {
		t.Fatal("no entity in the fixture discriminates: every BIR list column reaches its " +
			"page, so the L2 narrowing is the identity everywhere and the golden cannot " +
			"tell it from BIR-driven columns — narrow a PS view's grants back")
	}
	if identity == 0 {
		t.Fatal("no entity in the fixture is a control: every entity discriminates, so an " +
			"implementation that dropped every column would satisfy this fixture — restore " +
			"an entity whose PS grants cover its BIR list columns")
	}
}
