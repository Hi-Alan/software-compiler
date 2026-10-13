package analytics_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// catalogFixture writes a small app whose fields exercise every authorization
// state, compiles it through the real front half, and returns the snapshot and
// CapIR the catalog is projected from. Going through compile.Check (rather than
// hand-assembling an already-authorized CapIR) is deliberate: the catalog's
// whole job is to speak for the authorization verdict, so a fixture that
// pre-applied the verdict would not test the projection at all.
func catalogFixture(t *testing.T) (*analytics.Snapshot, *capir.Document) {
	t.Helper()
	dir := t.TempDir()
	business := `version: "0.2"
app:
  name: catfix
  title: Catalog fixture
entities:
  - name: Visit
    label: 拜访
    fields:
      - { name: status, type: enum, values: [planned, done] }
      - { name: amount, type: integer }
      - { name: remark, type: string, sensitive: true }
      - { name: internal_token, type: string, write_only: true }
    patterns:
      - crud
      - name: field-security
        params:
          fields:
            - { field: amount, readable_by: [finance] }
`
	if err := os.WriteFile(filepath.Join(dir, "business.ir.yaml"), []byte(business), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	checked, err := compile.Check(dir)
	if err != nil {
		t.Fatalf("compile.Check: %v", err)
	}
	tables := bir.ValidateUnitTables(checked.Business, func(string, diagnostic.Severity, string, string) {})
	checked.Capability.InputContract = pass.BuildInputContract(checked.Business, tables)
	return analytics.NewSnapshotFromCompile(checked.Business, checked.Capability), checked.Capability
}

func catalogFieldNames(cat *analytics.Catalog) map[string]analytics.CatalogField {
	out := map[string]analytics.CatalogField{}
	for _, f := range cat.Fields {
		out[f.Entity+"."+f.Field] = f
	}
	return out
}

// TestCatalogListsOnlyQueryableFieldsForTheSubject is the authorization half.
//
// The catalog must present exactly the fields the subject may read: sensitive
// and write_only fields are absent (names included — a catalog that listed
// them would be the leak the projection exists to avoid), and a role-granted
// field appears for the granting subject and disappears for any other.
func TestCatalogListsOnlyQueryableFieldsForTheSubject(t *testing.T) {
	snap, capDoc := catalogFixture(t)

	finance := catalogFieldNames(analytics.BuildCatalog(snap, capDoc, "finance"))
	for _, leak := range []string{"Visit.remark", "Visit.internal_token"} {
		if _, ok := finance[leak]; ok {
			t.Errorf("%s must not appear in the catalog: a forbidden field's name is itself the leak", leak)
		}
	}
	if f, ok := finance["Visit.status"]; !ok || f.Basis != "unrestricted" {
		t.Errorf("Visit.status = %+v, want a present field with basis %q", f, "unrestricted")
	}
	if f, ok := finance["Visit.amount"]; !ok || f.Basis != "role:finance" {
		t.Errorf("Visit.amount = %+v, want basis %q for its granting subject", f, "role:finance")
	}

	sales := catalogFieldNames(analytics.BuildCatalog(snap, capDoc, "sales"))
	if _, ok := sales["Visit.amount"]; ok {
		t.Error("Visit.amount is readable_by finance but appeared in the sales catalog — " +
			"the catalog is not honouring the subject's grants")
	}
	if _, ok := sales["Visit.status"]; !ok {
		t.Error("Visit.status has no grant and must stay queryable for every subject")
	}
}

// TestCatalogClosedSetsAreTheSharedDefinition pins that the catalog reads the
// single authoritative vocabulary rather than carrying a copy.
//
// The oracle is the shared accessor call itself, because the property under
// test is "the catalog has no second definition". The further link — that the
// accessor reads the reporting track's own variables — is what
// TestReportingVocabularyIsTheSingleAuthority (internal/pattern, S7a-1) proves;
// together the two tests close the chain, whereas a catalog-side test alone
// could not distinguish a copy that happened to match.
func TestCatalogClosedSetsAreTheSharedDefinition(t *testing.T) {
	cat := analytics.BuildCatalog(nil, nil, "finance")
	got := cat.SpecVocabulary

	if !reflect.DeepEqual(got.Agg, pattern.ReportAggs()) {
		t.Errorf("agg = %v, want the shared accessor %v", got.Agg, pattern.ReportAggs())
	}
	if !reflect.DeepEqual(got.Period, pattern.ReportPeriods()) {
		t.Errorf("period = %v, want %v", got.Period, pattern.ReportPeriods())
	}
	if !reflect.DeepEqual(got.RangeKind, pattern.ReportRangeKinds()) {
		t.Errorf("range_kind = %v, want %v", got.RangeKind, pattern.ReportRangeKinds())
	}
	if !reflect.DeepEqual(got.Bucket, pattern.ReportBuckets()) {
		t.Errorf("bucket = %v, want %v", got.Bucket, pattern.ReportBuckets())
	}
	if !reflect.DeepEqual(got.FilterOp, pattern.ReportFilterOps()) {
		t.Errorf("filter_op = %v, want %v", got.FilterOp, pattern.ReportFilterOps())
	}
	if !reflect.DeepEqual(got.NumericFieldTypes, pattern.NumericFieldTypes()) {
		t.Errorf("numeric_field_types = %v, want %v", got.NumericFieldTypes, pattern.NumericFieldTypes())
	}
	if !reflect.DeepEqual(got.TemporalFieldTypes, pattern.TemporalFieldTypes()) {
		t.Errorf("temporal_field_types = %v, want %v", got.TemporalFieldTypes, pattern.TemporalFieldTypes())
	}
	if !reflect.DeepEqual(got.SystemDateFields, pattern.SystemDateFields()) {
		t.Errorf("system_date_fields = %v, want %v", got.SystemDateFields, pattern.SystemDateFields())
	}
	if got.MaxViaDepth != pattern.MaxViaDepth() {
		t.Errorf("max_via_depth = %d, want %d", got.MaxViaDepth, pattern.MaxViaDepth())
	}
	// The analysis-only sets have no reporting counterpart; they must still be
	// the package's single declaration, not a literal re-typed in catalog.go.
	if !reflect.DeepEqual(got.Order, analytics.Orders) {
		t.Errorf("order = %v, want %v", got.Order, analytics.Orders)
	}
	if !reflect.DeepEqual(got.CompareKind, analytics.CompareKinds) {
		t.Errorf("compare_kind = %v, want %v", got.CompareKind, analytics.CompareKinds)
	}
	if !reflect.DeepEqual(got.RequireLinkKind, analytics.RequireLinkKinds) {
		t.Errorf("require_link_kind = %v, want %v", got.RequireLinkKind, analytics.RequireLinkKinds)
	}
	if !reflect.DeepEqual(got.Version, analytics.SupportedVersions) {
		t.Errorf("version = %v, want %v", got.Version, analytics.SupportedVersions)
	}
}

// TestCatalogProjectsMetricsAndDropsUnauthorizedOnes checks the third section:
// a reporting metric whose fields the subject may read is projected, and one
// that reads a forbidden field is dropped — so all three sections of one
// catalog agree about what is available.
func TestCatalogProjectsMetricsAndDropsUnauthorizedOnes(t *testing.T) {
	snap, capDoc := catalogFixture(t)
	capDoc.Entities[0].Reporting = &capir.ReportCapabilities{
		Metrics: []capir.MetricCap{
			{Name: "deal_total", Label: "商机总额", Agg: "sum", Field: "amount"},
			{Name: "leaky", Agg: "sum", Field: "remark"},
		},
		Ranges: []capir.RangeCap{{Name: "this_month", Period: "month"}},
		Dimensions: []capir.DimensionCap{
			{Name: "by_status", Field: "status"},
			{Name: "by_remark", Field: "remark"},
		},
		Breakdowns: []capir.BreakdownCap{
			{Name: "b_ok", Metric: "deal_total", GroupBy: "by_status"},
			{Name: "b_leaky", Metric: "leaky", GroupBy: "by_remark"},
		},
	}

	cat := analytics.BuildCatalog(snap, capDoc, "finance")
	if len(cat.Metrics) != 1 {
		t.Fatalf("metrics groups = %d, want 1", len(cat.Metrics))
	}
	g := cat.Metrics[0]
	if len(g.Metrics) != 1 || g.Metrics[0].Name != "deal_total" {
		t.Errorf("metrics = %+v, want only deal_total (leaky reads a sensitive field)", g.Metrics)
	}
	if len(g.Dimensions) != 1 || g.Dimensions[0].Name != "by_status" {
		t.Errorf("dimensions = %+v, want only by_status", g.Dimensions)
	}
	if len(g.Breakdowns) != 1 || g.Breakdowns[0].Name != "b_ok" {
		t.Errorf("breakdowns = %+v, want only b_ok (b_leaky references dropped entries)", g.Breakdowns)
	}
	if len(g.Ranges) != 1 {
		t.Errorf("ranges = %+v, want the one declared range", g.Ranges)
	}
}

// TestCatalogIsByteDeterministic pins the artifact contract: two projections of
// the same snapshot must marshal to identical bytes, or a golden can never be
// stable and the byte-comparison gate is meaningless.
func TestCatalogIsByteDeterministic(t *testing.T) {
	snap, capDoc := catalogFixture(t)
	first := marshalCatalog(t, analytics.BuildCatalog(snap, capDoc, "finance"))
	second := marshalCatalog(t, analytics.BuildCatalog(snap, capDoc, "finance"))
	if first != second {
		t.Errorf("two projections of one snapshot differ:\n%s\n---\n%s", first, second)
	}
}

func marshalCatalog(t *testing.T, cat *analytics.Catalog) string {
	t.Helper()
	body, err := json.MarshalIndent(cat, "", "  ")
	if err != nil {
		t.Fatalf("marshal catalog: %v", err)
	}
	return string(body)
}
