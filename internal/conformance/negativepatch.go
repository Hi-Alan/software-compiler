package conformance

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"gopkg.in/yaml.v3"
)

// Test type names declared by an extension manifest. Only the patch types are
// executed by this package; the remaining names document checks that the
// runner asserts directly against goldens.
const (
	testTypeGeneratedTarget = "generated_target"
	testTypeNegative        = "negative"
	testTypeNegativePatch   = "negative_patch"
	testTypePositivePatch   = "positive_patch"
)

// Patch op values. The set is closed: an unknown op is a manifest error, never
// a silently ignored no-op.
const (
	patchOpAdd     = "add"
	patchOpReplace = "replace"
	patchOpRemove  = "remove"
)

// manifestTest is the subset of an extension manifest entry this package reads.
// Entries of any other type decode into the same struct; the Type field routes
// them.
type manifestTest struct {
	ID              string   `yaml:"id"`
	Type            string   `yaml:"type"`
	Status          string   `yaml:"status"`
	Base            string   `yaml:"base"`
	Patches         []Patch  `yaml:"patches"`
	ExpectCodes     []string `yaml:"expect_codes"`
	ExpectNoPublish bool     `yaml:"expect_no_publish"`
	// AbsentCodes are diagnostics that must NOT appear. A positive case needs
	// this: asserting only that a warning is present passes an implementation
	// that warns about everything.
	AbsentCodes []string `yaml:"absent_codes"`
	// ExactlyCodes pins how many times each named code must appear, counted at
	// error severity (the same code space expect_codes and absent_codes speak).
	// It is a map because presence-only assertions cannot distinguish "one
	// violation" from "the same violation raised twice" — a grain the
	// expect_codes/absent_codes pair cannot express.
	ExactlyCodes map[string]int `yaml:"exactly_codes"`
	// Pipeline selects the compile pipeline for the case (empty = v1;
	// "v2" = the sc-mini-style pipeline). A diagnostic the v1 pipeline cannot
	// raise — the DP L4 wire codes, for one — needs the v2 runner.
	Pipeline string `yaml:"pipeline"`
	// ExpectResourceFields maps a resource name to field names that must appear
	// in its Backend IR shape. This is the assertion that distinguishes "the
	// compile succeeded" from "the compile produced the right shape" — the
	// failure this suite exists to catch is a gate that goes green while the
	// artifact is wrong.
	ExpectResourceFields map[string][]string `yaml:"expect_resource_fields"`
	// AbsentResourceFields is its mirror: fields that must NOT reach the shape.
	AbsentResourceFields map[string][]string `yaml:"absent_resource_fields"`
	// ExpectFieldAuthorizations maps a resource name to the field names that
	// must carry readable_by metadata, so the runtime filter has something to
	// filter on.
	ExpectFieldAuthorizations map[string][]string `yaml:"expect_field_authorizations"`
	// AbsentFieldAuthorizations is its mirror: fields that must reach the shape
	// with no readable_by metadata. A writable-only grant belongs here — the
	// field is readable by everyone, so attaching a role list to it would make
	// the runtime hide it from everyone but that role.
	AbsentFieldAuthorizations map[string][]string `yaml:"absent_field_authorizations"`
	// ExpectPageColumns maps an entity to field names that must remain in its
	// Frontend IR page columns and search fields. Without this mirror,
	// absent_page_columns is satisfied by an implementation that empties every
	// page — the "crop everything" defect wearing a green gate.
	ExpectPageColumns map[string][]string `yaml:"expect_page_columns"`
	// AbsentPageColumns maps an entity to field names that must NOT appear in
	// its page columns or search fields. A statically cropped field is in no
	// response, so a column bound to it renders empty forever and a search
	// control over it probes a column the subject may not read.
	AbsentPageColumns map[string][]string `yaml:"absent_page_columns"`
	// AbsentFrontendMentions lists field names that must not appear anywhere in
	// the generated frontend output. This is the assertion that looks at the
	// product rather than the IR: a golden can be satisfied while the rendered
	// Vue view still binds a column the API never returns, and only reading the
	// emitted file rules that out.
	AbsentFrontendMentions []string `yaml:"absent_frontend_mentions"`
	// ExpectBackendArtifactContains lists strings that must appear somewhere in
	// the compiled backend artifact, and AbsentBackendArtifactContains the ones
	// that must appear nowhere in it.
	//
	// These are the backend's twin of AbsentFrontendMentions, and they exist
	// for the same reason: the IR-shape assertions above read what the compiler
	// *decided*, while these read what it *emitted*. A reporting region can
	// lower into a well-formed IR and still compose a query no engine will
	// execute — an unqualified column under a LEFT JOIN is a 500 at request
	// time (S7c §6.1), and neither the IR nor the diagnostics say a word about
	// it. Only the artifact's own text can.
	ExpectBackendArtifactContains []string `yaml:"expect_backend_artifact_contains"`
	AbsentBackendArtifactContains []string `yaml:"absent_backend_artifact_contains"`
	// ExpectEntityReadKeys maps an entity to the closed read key set its L2
	// aggregate must carry on BOTH ListKeys and GetKeys. Asserting the value
	// rather than the equality is what keeps the GetKeys ≡ ListKeys invariant
	// from being satisfied by two empty slices.
	ExpectEntityReadKeys map[string][]string `yaml:"expect_entity_read_keys"`
	// ExpectProjectionViewModes maps a view id to the mode its ProjectedView
	// must record. An empty mode would drop the view out of both S3a key sets.
	ExpectProjectionViewModes map[string]string `yaml:"expect_projection_view_modes"`
	// ExpectWriteRejectedFields maps an entity to the field names whose write
	// validation must carry the `prohibited` rule.
	//
	// It exists because the read half of authorization has its own assertions
	// and the write half had none: a field cropped out of the resource shape
	// was still accepted by validation, so a POST carrying it returned success
	// and the value never reached a column. Nothing asserted the write rule, so
	// nothing noticed.
	//
	// It is stated per entity rather than per resource because that is the level
	// authorization is judged at — the same level AbsentResourceFields uses, so
	// a case can assert both halves of one field from one declaration.
	ExpectWriteRejectedFields map[string][]string `yaml:"expect_write_rejected_fields"`
	// AbsentWriteRejectedFields is its mirror: fields whose write validation must
	// NOT be prohibited. Without it, a compiler that prohibited every field
	// would satisfy the assertion above while making the API unusable — the
	// over-reach that a fail-closed fix invites.
	AbsentWriteRejectedFields map[string][]string `yaml:"absent_write_rejected_fields"`
}

type extensionManifest struct {
	Extension string         `yaml:"extension"`
	Tests     []manifestTest `yaml:"tests"`
}

// Patch is one in-memory mutation of a base sample file, located by JSON
// Pointer (RFC 6901). It replaces the sed expressions used by sc-mini's
// run.sh: the target is addressed structurally, so a patch survives edits to
// the surrounding fixture.
type Patch struct {
	File  string `yaml:"file"`
	Op    string `yaml:"op"`
	Path  string `yaml:"path"`
	Value any    `yaml:"value,omitempty"`
}

// negativePatchCase is a manifest entry of type negative_patch: a base sample
// plus the patches that make it invalid.
type negativePatchCase struct {
	id              string
	baseDir         string
	patches         []Patch
	expectCodes     []string
	absentCodes     []string
	exactlyCodes    map[string]int
	expectNoPublish bool
	// pipeline selects the compile pipeline (empty = v1). The v2 cases
	// compile against internal/lower and the DP — a v2-only diagnostic such
	// as WIRE-001 cannot be exercised through the v1 pipeline.
	pipeline string
}

// positivePatchCase is a manifest entry of type positive_patch: a base sample
// plus the patches that make it legal, and the shape it must produce.
//
// It exists because the interesting authorization outcomes are not all failures.
// "The compile passed" is not the property under test — "the compile passed and
// the field is in the response shape, carrying the role list the runtime needs"
// is. A negative-only suite would let a compiler that crops every restricted
// field, or one that keeps them all, satisfy every case it declares.
type positivePatchCase struct {
	id                        string
	baseDir                   string
	patches                   []Patch
	expectCodes               []string
	absentCodes               []string
	expectResourceFields      map[string][]string
	absentResourceFields      map[string][]string
	expectFieldAuthorizations map[string][]string
	absentFieldAuthorizations map[string][]string
	expectPageColumns         map[string][]string
	absentPageColumns         map[string][]string
	absentFrontendMentions    []string
	expectEntityReadKeys      map[string][]string
	expectViewModes           map[string]string
	expectWriteRejectedFields map[string][]string
	absentWriteRejectedFields map[string][]string
	expectBackendContains     []string
	absentBackendContains     []string
	// pipeline selects the compile pipeline for the case, exactly as it does
	// on a negative case (empty = v1). A v2-only surface — reporting, wire —
	// has nothing to assert on a v1 compile, so without this the positive
	// runner could never reach it.
	pipeline string
}

// RunPositivePatchCases executes every `positive_patch` entry in the manifest at
// manifestPath. Each case copies the base sample into a temporary directory,
// applies its patches in memory, and asserts the compile succeeds, the expected
// diagnostics are present, the forbidden ones are absent, and the emitted Target
// IR carries the shape the case declares.
func RunPositivePatchCases(manifestPath, templatesDir, checkPrefix string, recordPass func(string)) error {
	cases, err := loadPositivePatchCases(manifestPath)
	if err != nil {
		return confError(checkPrefix, err)
	}
	for _, tc := range cases {
		check := checkPrefix + "." + tc.id
		if err := runPositivePatchCase(tc, templatesDir); err != nil {
			return confError(check, err)
		}
		recordPass(check)
	}
	return nil
}

func loadPositivePatchCases(manifestPath string) ([]positivePatchCase, error) {
	body, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, err
	}
	var manifest extensionManifest
	if err := yaml.Unmarshal(body, &manifest); err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(manifestPath), err)
	}
	baseRoot := filepath.Dir(manifestPath)
	cases := make([]positivePatchCase, 0, len(manifest.Tests))
	for _, entry := range manifest.Tests {
		if entry.Type != testTypePositivePatch {
			continue
		}
		if entry.ID == "" {
			return nil, fmt.Errorf("positive_patch entry is missing an id")
		}
		if entry.Base == "" {
			return nil, fmt.Errorf("positive_patch %q is missing base", entry.ID)
		}
		if len(entry.Patches) == 0 {
			return nil, fmt.Errorf("positive_patch %q declares no patches", entry.ID)
		}
		// A case with neither an expected code nor a shape assertion would pass
		// on any compile that does not error, which is not a test.
		if len(entry.ExpectCodes) == 0 && len(entry.AbsentCodes) == 0 &&
			len(entry.ExpectResourceFields) == 0 && len(entry.AbsentResourceFields) == 0 &&
			len(entry.ExpectFieldAuthorizations) == 0 && len(entry.AbsentFieldAuthorizations) == 0 &&
			len(entry.ExpectPageColumns) == 0 && len(entry.AbsentPageColumns) == 0 &&
			len(entry.AbsentFrontendMentions) == 0 && len(entry.ExpectEntityReadKeys) == 0 &&
			len(entry.ExpectProjectionViewModes) == 0 &&
			len(entry.ExpectWriteRejectedFields) == 0 &&
			len(entry.AbsentWriteRejectedFields) == 0 &&
			len(entry.ExpectBackendArtifactContains) == 0 &&
			len(entry.AbsentBackendArtifactContains) == 0 {
			return nil, fmt.Errorf("positive_patch %q declares no assertion", entry.ID)
		}
		cases = append(cases, positivePatchCase{
			id:                        entry.ID,
			baseDir:                   filepath.Join(baseRoot, filepath.FromSlash(entry.Base)),
			patches:                   entry.Patches,
			expectCodes:               entry.ExpectCodes,
			absentCodes:               entry.AbsentCodes,
			expectResourceFields:      entry.ExpectResourceFields,
			absentResourceFields:      entry.AbsentResourceFields,
			expectFieldAuthorizations: entry.ExpectFieldAuthorizations,
			absentFieldAuthorizations: entry.AbsentFieldAuthorizations,
			expectPageColumns:         entry.ExpectPageColumns,
			absentPageColumns:         entry.AbsentPageColumns,
			absentFrontendMentions:    entry.AbsentFrontendMentions,
			expectEntityReadKeys:      entry.ExpectEntityReadKeys,
			expectViewModes:           entry.ExpectProjectionViewModes,
			expectWriteRejectedFields: entry.ExpectWriteRejectedFields,
			absentWriteRejectedFields: entry.AbsentWriteRejectedFields,
			expectBackendContains:     entry.ExpectBackendArtifactContains,
			absentBackendContains:     entry.AbsentBackendArtifactContains,
			pipeline:                  entry.Pipeline,
		})
	}
	return cases, nil
}

func runPositivePatchCase(tc positivePatchCase, templatesDir string) error {
	inputDir, cleanup, err := materializePatchedSample(negativePatchCase{
		baseDir: tc.baseDir,
		patches: tc.patches,
	})
	if err != nil {
		return err
	}
	defer cleanup()

	root, err := os.MkdirTemp("", "scc-positive-patch-out-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	outputDir := filepath.Join(root, "output")

	result, compileErr := compile.Run(compile.Options{
		InputDir:       inputDir,
		OutputDir:      outputDir,
		TemplatesDir:   templatesDir,
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
		Pipeline:       tc.pipeline,
	})
	diagnostics := compileDiagnostics(result, compileErr)
	if compileErr != nil {
		return fmt.Errorf("positive case failed to compile: %s", summarizeCodes(diagnostics))
	}
	for _, code := range tc.expectCodes {
		if !hasDiagnostic(diagnostics, code) {
			return fmt.Errorf("expected %s, got %s", code, summarizeCodes(diagnostics))
		}
	}
	for _, code := range tc.absentCodes {
		if hasDiagnostic(diagnostics, code) {
			return fmt.Errorf("expected no %s, got %s", code, summarizeCodes(diagnostics))
		}
	}
	// The v2 pipeline lowers into its own carriers and renders real files; the
	// v1 shape assertions below read carriers it never populates, so a v2 case
	// asserts on the artifact it produced instead.
	if tc.pipeline == compile.PipelineV2 {
		if result == nil || result.BackendV2 == nil {
			return fmt.Errorf("positive case produced no v2 Backend IR")
		}
		return assertBackendArtifact(tc, filepath.Join(outputDir, "backend"))
	}
	if result == nil || result.Backend == nil {
		return fmt.Errorf("positive case produced no Backend IR")
	}
	if result.Frontend == nil {
		return fmt.Errorf("positive case produced no Frontend IR")
	}
	if result.Projection == nil {
		return fmt.Errorf("positive case produced no Data Projection")
	}
	if err := assertResourceShape(tc, result.Backend); err != nil {
		return err
	}
	if err := assertWriteRejection(tc, result.Backend); err != nil {
		return err
	}
	if err := assertPageSurface(tc, result.Frontend); err != nil {
		return err
	}
	if err := assertEntityReadKeys(tc, result.Projection); err != nil {
		return err
	}
	if err := assertViewModes(tc, result.Projection); err != nil {
		return err
	}
	if err := assertFrontendOutputOmits(tc, filepath.Join(outputDir, "frontend")); err != nil {
		return err
	}
	return assertBackendArtifact(tc, filepath.Join(outputDir, "backend"))
}

// backendArtifactExtensions are the file kinds the backend-artifact
// assertions read. Deliberately narrow, and for the same reason the frontend
// helper's is: a dependency's own source (vendor/, node_modules/) is not
// something this compiler emitted, and a match inside it would be a match on
// someone else's text.
var backendArtifactExtensions = map[string]bool{
	".php": true,
	".go":  true,
	".sql": true,
}

// assertBackendArtifact reads the compiled backend artifact's own files and
// asserts which strings appear in them, and which must not.
//
// It is the assertion that looks at the product rather than at the IR or the
// diagnostics, and it exists because a whole class of defect is invisible to
// both: the compile succeeds, the IR is well-formed, no diagnostic fires, and
// the emitted artifact is still wrong in a way only an engine can discover —
// at request time, as a 500. S7c §6.1 is that class exactly: a reporting
// breakdown whose dimension traverses a via chain composes a query over two
// relations and wrote its base-table columns bare, so `created_at` named two
// columns. Nothing short of the artifact's text (or executing it) sees that.
//
// Searching the text rather than parsing the language is deliberate here, as
// it is on the frontend side: the claim is about what the emitted bytes say,
// and an emitted query is a string the target's engine will read verbatim.
func assertBackendArtifact(tc positivePatchCase, backendDir string) error {
	if len(tc.expectBackendContains) == 0 && len(tc.absentBackendContains) == 0 {
		return nil
	}
	type found struct {
		rel string
		hit string
	}
	var offenders []string
	present := map[string]found{}
	err := filepath.WalkDir(backendDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == "vendor" || name == "node_modules" || name == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		if !backendArtifactExtensions[filepath.Ext(path)] {
			return nil
		}
		body, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		rel, _ := filepath.Rel(backendDir, path)
		text := string(body)
		for _, want := range tc.expectBackendContains {
			if _, seen := present[want]; !seen && strings.Contains(text, want) {
				present[want] = found{rel: rel, hit: want}
			}
		}
		for _, forbid := range tc.absentBackendContains {
			if strings.Contains(text, forbid) {
				offenders = append(offenders, fmt.Sprintf("%s still contains %q", rel, forbid))
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("backend artifact: %w", err)
	}
	for _, want := range tc.expectBackendContains {
		if _, seen := present[want]; !seen {
			return fmt.Errorf("expect_backend_artifact_contains: no generated backend file contains %q", want)
		}
	}
	if len(offenders) > 0 {
		sort.Strings(offenders)
		return fmt.Errorf("absent_backend_artifact_contains: %v", offenders)
	}
	return nil
}

// assertPageSurface checks that the Frontend IR's page columns and search
// fields carry the fields the case declares, and omit the cropped ones.
//
// Columns and search fields are asserted together because they are the same
// claim about the same field: each names a value in a response. A page column
// over a field the API never returns renders an empty cell forever; a search
// field over one probes a column the subject is not entitled to read.
func assertPageSurface(tc positivePatchCase, frontend *tir.FrontendIR) error {
	columns := map[string]map[string]bool{}
	search := map[string]map[string]bool{}
	for _, page := range frontend.Pages {
		if columns[page.Entity] == nil {
			columns[page.Entity] = map[string]bool{}
			search[page.Entity] = map[string]bool{}
		}
		for _, c := range page.Columns {
			columns[page.Entity][c.Name] = true
		}
		for _, f := range page.Fields {
			columns[page.Entity][f.Name] = true
		}
		search[page.Entity][page.Search] = true
		for _, sf := range page.SearchFields {
			search[page.Entity][sf] = true
		}
	}
	resolve := func(entity string) error {
		if columns[entity] == nil {
			return fmt.Errorf("entity %q has no page in the Frontend IR at all", entity)
		}
		return nil
	}
	for _, entity := range sortedNames(tc.expectPageColumns) {
		if err := resolve(entity); err != nil {
			return fmt.Errorf("expect_page_columns: %w", err)
		}
		for _, field := range tc.expectPageColumns[entity] {
			if !columns[entity][field] {
				return fmt.Errorf("expect_page_columns: entity %q page surface is missing field %q (columns %v, search %v)",
					entity, field, sortedNames(columns[entity]), sortedNames(search[entity]))
			}
		}
	}
	for _, entity := range sortedNames(tc.absentPageColumns) {
		if err := resolve(entity); err != nil {
			return fmt.Errorf("absent_page_columns: %w", err)
		}
		for _, field := range tc.absentPageColumns[entity] {
			if columns[entity][field] {
				return fmt.Errorf("absent_page_columns: entity %q page still shows cropped field %q as a column",
					entity, field)
			}
			if search[entity][field] {
				return fmt.Errorf("absent_page_columns: entity %q search surface still offers cropped field %q",
					entity, field)
			}
		}
	}
	return nil
}

// assertEntityReadKeys pins the L2 aggregate's value on both key sets. The
// S1 invariant is GetKeys ≡ ListKeys; asserting the shared value is what makes
// that invariant mean something — an equality between two empty slices is
// satisfied by an implementation that populates neither, and would let a
// compiler that forgot the aggregate entirely pass.
func assertEntityReadKeys(tc positivePatchCase, proj *projection.Projection) error {
	byEntity := map[string]projection.EntityProjection{}
	for _, ep := range proj.Entities {
		byEntity[ep.Entity] = ep
	}
	for _, entity := range sortedNames(tc.expectEntityReadKeys) {
		ep, ok := byEntity[entity]
		if !ok {
			return fmt.Errorf("expect_entity_read_keys: entity %q is not in the projection's entities section (has %v)",
				entity, entityNames(proj))
		}
		want := tc.expectEntityReadKeys[entity]
		if len(want) == 0 {
			return fmt.Errorf("expect_entity_read_keys: entity %q declares an empty key set, which asserts nothing", entity)
		}
		for _, side := range []struct {
			name string
			got  []string
		}{{"list_keys", ep.ListKeys}, {"get_keys", ep.GetKeys}} {
			if len(side.got) != len(want) {
				return fmt.Errorf("expect_entity_read_keys: entity %q %s = %v, want %v",
					entity, side.name, side.got, want)
			}
			for i := range want {
				if side.got[i] != want[i] {
					return fmt.Errorf("expect_entity_read_keys: entity %q %s = %v, want %v",
						entity, side.name, side.got, want)
				}
			}
		}
	}
	return nil
}

// assertViewModes pins the read contract each view records. An empty mode is
// not a cosmetic gap: S3a partitions the key sets by it, so a view with no mode
// falls out of both.
func assertViewModes(tc positivePatchCase, proj *projection.Projection) error {
	if len(tc.expectViewModes) == 0 {
		return nil
	}
	byID := map[string]projection.ProjectedView{}
	for _, v := range proj.Views {
		byID[v.ID] = v
	}
	ids := make([]string, 0, len(tc.expectViewModes))
	for id := range tc.expectViewModes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		v, ok := byID[id]
		if !ok {
			return fmt.Errorf("expect_projection_view_modes: view %q is not in the projection (has %v)",
				id, viewIDs(proj))
		}
		if v.Mode != tc.expectViewModes[id] {
			return fmt.Errorf("expect_projection_view_modes: view %q mode = %q, want %q",
				id, v.Mode, tc.expectViewModes[id])
		}
	}
	return nil
}

func viewIDs(proj *projection.Projection) []string {
	out := make([]string, 0, len(proj.Views))
	for _, v := range proj.Views {
		out = append(out, v.ID)
	}
	sort.Strings(out)
	return out
}

func entityNames(proj *projection.Projection) []string {
	out := make([]string, 0, len(proj.Entities))
	for _, ep := range proj.Entities {
		out = append(out, ep.Entity)
	}
	sort.Strings(out)
	return out
}

// assertFrontendOutputOmits reads the rendered frontend files and fails if a
// name the case forbids appears anywhere in them.
//
// This is the assertion that looks at the product rather than the IR. A golden
// comparison can be satisfied while the emitted Vue view still binds a column
// the API never returns, because the golden is the IR the renderer read — if
// the renderer has its own idea of which fields exist, only the emitted file
// shows it. Searching the text rather than parsing the Vue is deliberate: the
// claim is "this name reaches the reader's screen", and any occurrence at all
// — column, label, search placeholder, type — is a mention.
func assertFrontendOutputOmits(tc positivePatchCase, frontendDir string) error {
	if len(tc.absentFrontendMentions) == 0 {
		return nil
	}
	// Extension filter, not a substring test over the whole tree: node_modules
	// and lockfiles are not compiler output and a dependency's variable name
	// is not a column this compiler emitted.
	var offenders []string
	err := filepath.WalkDir(frontendDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == "node_modules" || name == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		switch filepath.Ext(path) {
		case ".vue", ".ts", ".js", ".tsx", ".jsx":
		default:
			return nil
		}
		body, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		for _, name := range tc.absentFrontendMentions {
			if strings.Contains(string(body), name) {
				rel, _ := filepath.Rel(frontendDir, path)
				offenders = append(offenders, fmt.Sprintf("%s mentions %q", rel, name))
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("absent_frontend_mentions: reading generated frontend: %w", err)
	}
	if len(offenders) > 0 {
		sort.Strings(offenders)
		return fmt.Errorf("absent_frontend_mentions: generated frontend still names a statically cropped field: %v", offenders)
	}
	return nil
}

// assertResourceShape checks the declared resource shape against the emitted
// Backend IR. A missing resource is an error rather than an empty comparison:
// "the resource vanished" and "the resource is empty" would otherwise both
// satisfy a field-absence assertion.
//
// expectResourceFields and expectFieldAuthorizations are separate assertions
// because they are separate properties. A readable_by field is in the shape AND
// carries its role list; a writable-only field is in the shape and carries
// nothing. Asserting both through one key would force the second case to demand
// authorization metadata for a field that must not have any.
func assertResourceShape(tc positivePatchCase, backend *tir.BackendIR) error {
	byName := map[string]tir.Resource{}
	for _, res := range backend.Resources {
		byName[res.Name] = res
	}
	resolve := func(label, name string) (tir.Resource, error) {
		res, ok := byName[name]
		if !ok {
			return res, fmt.Errorf("%s: resource %q is not in the Backend IR at all", label, name)
		}
		return res, nil
	}

	for _, name := range sortedNames(tc.expectResourceFields) {
		res, err := resolve("expect_resource_fields", name)
		if err != nil {
			return err
		}
		for _, field := range tc.expectResourceFields[name] {
			if !hasResourceField(res, field) {
				return fmt.Errorf("expect_resource_fields: resource %q is missing field %q (has %v)",
					name, field, shapeFields(res))
			}
		}
	}
	for _, name := range sortedNames(tc.absentResourceFields) {
		res, err := resolve("absent_resource_fields", name)
		if err != nil {
			return err
		}
		for _, field := range tc.absentResourceFields[name] {
			if hasResourceField(res, field) {
				return fmt.Errorf("absent_resource_fields: resource %q must not carry field %q", name, field)
			}
		}
	}
	for _, name := range sortedNames(tc.expectFieldAuthorizations) {
		res, err := resolve("expect_field_authorizations", name)
		if err != nil {
			return err
		}
		granted := map[string]bool{}
		for _, fa := range res.FieldAuthorizations {
			granted[fa.Field] = true
		}
		for _, field := range tc.expectFieldAuthorizations[name] {
			if !hasResourceField(res, field) {
				return fmt.Errorf("expect_field_authorizations: resource %q is missing field %q (has %v)",
					name, field, shapeFields(res))
			}
			if !granted[field] {
				return fmt.Errorf("expect_field_authorizations: resource %q field %q carries no readable_by metadata (%v)",
					name, field, authorizationFields(res))
			}
		}
	}
	for _, name := range sortedNames(tc.absentFieldAuthorizations) {
		res, err := resolve("absent_field_authorizations", name)
		if err != nil {
			return err
		}
		granted := map[string]bool{}
		for _, fa := range res.FieldAuthorizations {
			granted[fa.Field] = true
		}
		for _, field := range tc.absentFieldAuthorizations[name] {
			if granted[field] {
				return fmt.Errorf("absent_field_authorizations: resource %q field %q must carry no readable_by metadata (%v)",
					name, field, authorizationFields(res))
			}
		}
	}
	return nil
}

// sortedNames returns a map's keys in sorted order, so an assertion failure
// names the entities in a fixed sequence rather than whatever order the
// runtime happened to iterate them in.
func sortedNames[V any](m map[string]V) []string {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// assertWriteRejection checks the write half of authorization: a field the
// declaration does not admit must carry `prohibited` in every write rule set,
// and a field it does admit must not.
//
// Both directions are required, and neither is implied by the read-side
// assertions. "Cropped out of the resource shape" is asserted elsewhere and
// says nothing about what validation accepts — which is exactly the gap: the
// shape said no, the rule said yes, the request succeeded, and the value was
// dropped at insert. Conversely, a compiler that prohibited every restricted
// field would satisfy a presence-only check and leave the authorized role unable
// to write a field it is entitled to, so the mirror stops the fix from
// over-reaching into an unusable API.
//
// It reads the create and update rule sets of every endpoint of the entity. An
// entity with no endpoint carrying a given action has no rule set to assert on,
// which is reported rather than skipped: an assertion that silently passes
// because there was nothing to look at is the vacuous pass this suite keeps
// running into.
func assertWriteRejection(tc positivePatchCase, backend *tir.BackendIR) error {
	if len(tc.expectWriteRejectedFields) == 0 && len(tc.absentWriteRejectedFields) == 0 {
		return nil
	}
	// prohibited per entity per action, so a field prohibited on create but not
	// on update is distinguishable from one prohibited on neither.
	prohibited := map[string]map[string]map[string]bool{}
	endpoints := map[string]map[string]bool{}
	for _, ep := range backend.Endpoints {
		entity := endpointEntity(ep)
		if entity == "" {
			continue
		}
		if endpoints[entity] == nil {
			endpoints[entity] = map[string]bool{}
			prohibited[entity] = map[string]map[string]bool{}
		}
		// An endpoint carries every action's rules at once, so presence is per
		// action rather than per endpoint.
		for _, action := range ep.Actions {
			endpoints[entity][action] = true
		}
		for action, rules := range map[string][]tir.FieldConstraints{
			"create": ep.Validation.Create,
			"update": ep.Validation.Update,
		} {
			if prohibited[entity][action] == nil {
				prohibited[entity][action] = map[string]bool{}
			}
			for _, fc := range rules {
				for _, c := range fc.Constraints {
					if c.Kind == "prohibited" {
						prohibited[entity][action][fc.Field] = true
					}
				}
			}
		}
	}
	for _, entity := range sortedNames(tc.expectWriteRejectedFields) {
		if len(endpoints[entity]) == 0 {
			return fmt.Errorf("expect_write_rejected_fields: entity %q has no endpoint to assert on", entity)
		}
		for _, action := range []string{"create", "update"} {
			if !endpoints[entity][action] {
				return fmt.Errorf("expect_write_rejected_fields: entity %q has no %s endpoint to assert on", entity, action)
			}
			for _, field := range tc.expectWriteRejectedFields[entity] {
				if !prohibited[entity][action][field] {
					return fmt.Errorf("expect_write_rejected_fields: %s.%s must be prohibited on %s (prohibited: %v)",
						entity, field, action, sortedNames(prohibited[entity][action]))
				}
			}
		}
	}
	for _, entity := range sortedNames(tc.absentWriteRejectedFields) {
		if len(endpoints[entity]) == 0 {
			return fmt.Errorf("absent_write_rejected_fields: entity %q has no endpoint to assert on", entity)
		}
		for _, field := range tc.absentWriteRejectedFields[entity] {
			for action := range prohibited[entity] {
				if prohibited[entity][action][field] {
					return fmt.Errorf("absent_write_rejected_fields: %s.%s must stay writable but is prohibited on %s",
						entity, field, action)
				}
			}
		}
	}
	return nil
}

// endpointEntity recovers the entity an endpoint was lowered from. It reads the
// provenance reference rather than guessing from Resource or Path, because
// neither is guaranteed to be the entity name — a pattern may name its endpoints
// differently — and a lookup that silently found nothing would turn every
// assertion above into a no-op.
func endpointEntity(ep tir.Endpoint) string {
	if ep.Source == nil {
		return ""
	}
	return strings.TrimPrefix(ep.Source.Element, "Entity.")
}

func hasResourceField(res tir.Resource, field string) bool {
	for _, f := range res.Fields {
		if f.Name == field {
			return true
		}
	}
	return false
}

func shapeFields(res tir.Resource) []string {
	out := make([]string, 0, len(res.Fields))
	for _, f := range res.Fields {
		out = append(out, f.Name)
	}
	return out
}

func authorizationFields(res tir.Resource) []string {
	out := make([]string, 0, len(res.FieldAuthorizations))
	for _, fa := range res.FieldAuthorizations {
		out = append(out, fa.Field)
	}
	return out
}

// RunNegativePatchCases executes every `negative_patch` entry in the manifest
// at manifestPath. Each case copies the base sample into a temporary directory,
// applies its patches in memory, and asserts the compile fails with the
// expected diagnostic codes.
//
// checkPrefix namespaces the recorded check IDs; recordPass receives one ID per
// case that passed.
func RunNegativePatchCases(manifestPath, templatesDir, checkPrefix string, recordPass func(string)) error {
	cases, err := loadNegativePatchCases(manifestPath)
	if err != nil {
		return confError(checkPrefix, err)
	}
	for _, tc := range cases {
		check := checkPrefix + "." + tc.id
		if err := runNegativePatchCase(tc, templatesDir); err != nil {
			return confError(check, err)
		}
		recordPass(check)
	}
	return nil
}

func loadNegativePatchCases(manifestPath string) ([]negativePatchCase, error) {
	body, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, err
	}
	var manifest extensionManifest
	if err := yaml.Unmarshal(body, &manifest); err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(manifestPath), err)
	}
	baseRoot := filepath.Dir(manifestPath)
	cases := make([]negativePatchCase, 0, len(manifest.Tests))
	for _, entry := range manifest.Tests {
		if entry.Type != testTypeNegativePatch {
			continue
		}
		if entry.ID == "" {
			return nil, fmt.Errorf("negative_patch entry is missing an id")
		}
		if entry.Base == "" {
			return nil, fmt.Errorf("negative_patch %q is missing base", entry.ID)
		}
		if len(entry.Patches) == 0 {
			return nil, fmt.Errorf("negative_patch %q declares no patches", entry.ID)
		}
		if len(entry.ExpectCodes) == 0 {
			return nil, fmt.Errorf("negative_patch %q declares no expect_codes", entry.ID)
		}
		cases = append(cases, negativePatchCase{
			id:              entry.ID,
			baseDir:         filepath.Join(baseRoot, filepath.FromSlash(entry.Base)),
			patches:         entry.Patches,
			expectCodes:     entry.ExpectCodes,
			absentCodes:     entry.AbsentCodes,
			exactlyCodes:    entry.ExactlyCodes,
			expectNoPublish: entry.ExpectNoPublish,
			pipeline:        entry.Pipeline,
		})
	}
	return cases, nil
}

func runNegativePatchCase(tc negativePatchCase, templatesDir string) error {
	inputDir, cleanup, err := materializePatchedSample(tc)
	if err != nil {
		return err
	}
	defer cleanup()

	// The output must not sit inside the patched sample: compile.Run rejects an
	// output directory that overlaps its input, which would mask the diagnostic
	// under test behind a safety error.
	outputDir, err := os.MkdirTemp("", "scc-negative-patch-out-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(outputDir)
	outputDir = filepath.Join(outputDir, "output")

	result, compileErr := compile.Run(compile.Options{
		InputDir:       inputDir,
		OutputDir:      outputDir,
		TemplatesDir:   templatesDir,
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
		Pipeline:       tc.pipeline,
	})
	if compileErr == nil {
		return fmt.Errorf("negative case unexpectedly compiled")
	}
	diagnostics := compileDiagnostics(result, compileErr)
	for _, code := range tc.expectCodes {
		if !hasDiagnosticCode(diagnostics, code) {
			return fmt.Errorf("expected %s, got %s", code, summarizeCodes(diagnostics))
		}
	}
	// absentCodes asserts the mirror of expectCodes above: the named code must
	// NOT appear. See assertDiagnosticCodesAbsent for why the predicate is
	// hasDiagnosticCode here and hasDiagnostic on the positive side.
	if err := assertDiagnosticCodesAbsent(diagnostics, tc.absentCodes); err != nil {
		return err
	}
	// exactlyCodes pins the count of the codes it names, so a case can tell one
	// violation from the same violation raised twice — see
	// assertDiagnosticCodesExact.
	if err := assertDiagnosticCodesExact(diagnostics, tc.exactlyCodes); err != nil {
		return err
	}
	if tc.expectNoPublish {
		if _, err := os.Stat(outputDir); !os.IsNotExist(err) {
			return fmt.Errorf("negative case published an output directory")
		}
	}
	return nil
}

// compileDiagnostics merges the diagnostics attached to a failed compile with
// those parsed off the error, because the two stages report through different
// channels.
func compileDiagnostics(result *compile.Result, compileErr error) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	if result != nil {
		diagnostics = append(diagnostics, result.Diagnostics...)
	}
	seen := map[string]bool{}
	for _, d := range diagnostics {
		seen[d.Code+"/"+string(d.Severity)] = true
	}
	for _, d := range diagnostic.FromError(compileErr) {
		if seen[d.Code+"/"+string(d.Severity)] {
			continue
		}
		seen[d.Code+"/"+string(d.Severity)] = true
		diagnostics = append(diagnostics, d)
	}
	return diagnostics
}

func summarizeCodes(diagnostics []diagnostic.Diagnostic) string {
	if len(diagnostics) == 0 {
		return "no diagnostics"
	}
	codes := make([]string, 0, len(diagnostics))
	for _, d := range diagnostics {
		codes = append(codes, d.Code)
	}
	return strings.Join(codes, ", ")
}

// assertDiagnosticCodesAbsent fails when any of the named codes is present. It
// is the negative_patch mirror of the expect_codes check: expectCodes demands a
// code, absentCodes forbids one.
//
// # The predicate is hasDiagnosticCode (error severity), not hasDiagnostic
//
// The choice is symmetry with the expectCodes half of the same runner, and it
// is easy to get wrong because the positive runner's absent_codes loop uses
// hasDiagnostic. Both halves of a negative case must speak the same code space:
// expectCodes is judged with hasDiagnosticCode so that the error the case names
// — not a warning that happens to share the code — is what satisfies it (see
// runner.go). If absentCodes used the any-severity hasDiagnostic instead, the
// two halves would disagree: absentCodes would forbid a code the expectCodes
// half never counted, so a manifest could declare expect_codes: [PRES-044] and
// absent_codes: [PRES-044] and pass whenever the only PRES-044 was a warning.
// Same severity, same code space, same predicate.
//
// The positive runner differs on purpose. There a warning IS the expected
// outcome (e.g. a hint), so requiring SeverityError would make its expectCodes
// assertion unsatisfiable, and both of its loops therefore use the any-severity
// hasDiagnostic.
func assertDiagnosticCodesAbsent(diags []diagnostic.Diagnostic, codes []string) error {
	for _, code := range codes {
		if hasDiagnosticCode(diags, code) {
			return fmt.Errorf("expected no %s, got %s", code, summarizeCodes(diags))
		}
	}
	return nil
}

// assertDiagnosticCodesExact fails unless every named code appears exactly the
// declared number of times. It is the counting sibling of the two assertions
// around it: expect_codes demands "at least one", absent_codes demands "none",
// and this pins the count — the grain neither of the other two can express.
//
// # It counts at error severity, the same code space as its siblings
//
// hasDiagnosticCode (error severity), not hasDiagnostic (any severity), is the
// predicate the negative runners use for both expect_codes and absent_codes
// (see assertDiagnosticCodesAbsent). This assertion must speak that same space:
// a warning sharing a code is not the code expect_codes counted, so it must not
// be counted here either. An exactly_codes declaration and an expect_codes or
// absent_codes declaration on the same manifest therefore count the same set of
// diagnostics and can never disagree about what "present" means.
//
// # exactly_codes: {X: 0} is exactly absent_codes: [X]
//
// Counting zero occurrences and forbidding all occurrences are the same claim.
// The two spellings are deliberately both kept: a manifest that groups its
// expectations under exactly_codes may state the zero case without splitting
// the code across another key, and the equivalence is asserted by a unit test
// rather than left to chance.
//
// # It does not replace expect_codes
//
// exactly_codes implies existence for the codes it names — {X: 1} fails when X
// is absent. It says nothing about any code it does not name, so a case still
// needs expect_codes for the codes whose presence it wants to require without
// pinning a count. The overlap for a code declared in both is intended and
// harmless: the two assertions agree by construction, since both count the same
// error-severity diagnostics. (This is why neg.pres-044-bad-bucket carries both
// expect_codes: [PRES-044] and exactly_codes: {PRES-044: 1}.)
func assertDiagnosticCodesExact(diags []diagnostic.Diagnostic, want map[string]int) error {
	if len(want) == 0 {
		return nil
	}
	counts := map[string]int{}
	for _, diag := range diags {
		if diag.Severity == diagnostic.SeverityError {
			counts[diag.Code]++
		}
	}
	for _, code := range sortedNames(want) {
		if got := counts[code]; got != want[code] {
			return fmt.Errorf("expected %s: want %d, got %d (all: %s)",
				code, want[code], got, summarizeCodes(diags))
		}
	}
	return nil
}

// materializePatchedSample copies the base sample into a temporary directory
// and applies the case patches to the copy. The returned cleanup removes it.
func materializePatchedSample(tc negativePatchCase) (string, func(), error) {
	noop := func() {}
	root, err := os.MkdirTemp("", "scc-negative-patch-")
	if err != nil {
		return "", noop, err
	}
	cleanup := func() { _ = os.RemoveAll(root) }
	inputDir := filepath.Join(root, "input")
	if err := copyTree(tc.baseDir, inputDir); err != nil {
		cleanup()
		return "", noop, fmt.Errorf("copy base sample: %w", err)
	}
	// Group patches per file so each file is parsed and written once, in
	// declaration order.
	order := make([]string, 0, len(tc.patches))
	byFile := map[string][]Patch{}
	for _, p := range tc.patches {
		if p.File == "" {
			cleanup()
			return "", noop, fmt.Errorf("patch is missing file")
		}
		if _, seen := byFile[p.File]; !seen {
			order = append(order, p.File)
		}
		byFile[p.File] = append(byFile[p.File], p)
	}
	for _, file := range order {
		path := filepath.Join(inputDir, filepath.FromSlash(file))
		if err := patchFileInPlace(path, byFile[file]); err != nil {
			cleanup()
			return "", noop, err
		}
	}
	return inputDir, cleanup, nil
}

// patchFileInPlace applies patches to one YAML file, preserving everything the
// patches do not touch, including comments and key order.
func patchFileInPlace(path string, patches []Patch) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read patch target %s: %w", filepath.Base(path), err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(body, &doc); err != nil {
		return fmt.Errorf("parse patch target %s: %w", filepath.Base(path), err)
	}
	for _, p := range patches {
		if err := applyPatch(&doc, p); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
	}
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(&doc); err != nil {
		return fmt.Errorf("encode patched %s: %w", filepath.Base(path), err)
	}
	if err := encoder.Close(); err != nil {
		return fmt.Errorf("encode patched %s: %w", filepath.Base(path), err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write patched %s: %w", filepath.Base(path), err)
	}
	return nil
}

// applyPatch applies one patch to a parsed YAML document.
func applyPatch(doc *yaml.Node, p Patch) error {
	switch p.Op {
	case patchOpAdd, patchOpReplace, patchOpRemove:
	default:
		return fmt.Errorf("patch %q has unknown op %q (want add, replace, or remove)", p.Path, p.Op)
	}
	tokens, err := parsePointer(p.Path)
	if err != nil {
		return err
	}
	if len(tokens) == 0 {
		return applyDocumentOp(doc, p)
	}
	root, err := documentRoot(doc, p.Path)
	if err != nil {
		return err
	}
	parent, key, err := resolvePointerParent(root, tokens, p.Path)
	if err != nil {
		return err
	}
	switch parent.Kind {
	case yaml.MappingNode:
		return applyMappingOp(parent, key, p)
	case yaml.SequenceNode:
		return applySequenceOp(parent, key, p)
	default:
		return fmt.Errorf("patch path %q: cannot address a %s node", p.Path, nodeKind(parent.Kind))
	}
}

// applyDocumentOp handles the empty JSON Pointer, which addresses the document
// itself. Only add and replace can supply a new root; removing the root would
// leave nothing to compile.
func applyDocumentOp(doc *yaml.Node, p Patch) error {
	if p.Op == patchOpRemove {
		return fmt.Errorf("patch path %q: refusing to remove the document root", p.Path)
	}
	value, err := valueNode(p.Value)
	if err != nil {
		return err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return fmt.Errorf("patch path %q: document root is not a single-content node", p.Path)
	}
	doc.Content[0] = value
	return nil
}

func applyMappingOp(parent *yaml.Node, key string, p Patch) error {
	index := mappingIndex(parent, key)
	switch p.Op {
	case patchOpAdd:
		value, err := valueNode(p.Value)
		if err != nil {
			return err
		}
		if index >= 0 {
			parent.Content[index+1] = value
			return nil
		}
		parent.Content = append(parent.Content, scalarNode(key), value)
		return nil
	case patchOpReplace:
		if index < 0 {
			return fmt.Errorf("patch path %q: key %q does not exist", p.Path, key)
		}
		value, err := valueNode(p.Value)
		if err != nil {
			return err
		}
		parent.Content[index+1] = value
		return nil
	default: // remove
		if index < 0 {
			return fmt.Errorf("patch path %q: key %q does not exist", p.Path, key)
		}
		parent.Content = append(parent.Content[:index], parent.Content[index+2:]...)
		return nil
	}
}

func applySequenceOp(parent *yaml.Node, key string, p Patch) error {
	if key == "-" {
		if p.Op != patchOpAdd {
			return fmt.Errorf("patch path %q: %q is only valid for add", p.Path, key)
		}
		value, err := valueNode(p.Value)
		if err != nil {
			return err
		}
		parent.Content = append(parent.Content, value)
		return nil
	}
	index, err := strconv.Atoi(key)
	if err != nil {
		return fmt.Errorf("patch path %q: %q is not a sequence index", p.Path, key)
	}
	if index < 0 || index >= len(parent.Content) {
		return fmt.Errorf("patch path %q: index %d is out of range [0,%d)", p.Path, index, len(parent.Content))
	}
	switch p.Op {
	case patchOpAdd:
		value, err := valueNode(p.Value)
		if err != nil {
			return err
		}
		parent.Content = append(parent.Content, nil)
		copy(parent.Content[index+1:], parent.Content[index:])
		parent.Content[index] = value
		return nil
	case patchOpReplace:
		value, err := valueNode(p.Value)
		if err != nil {
			return err
		}
		parent.Content[index] = value
		return nil
	default: // remove
		parent.Content = append(parent.Content[:index], parent.Content[index+1:]...)
		return nil
	}
}

// parsePointer splits an RFC 6901 JSON Pointer into its decoded tokens. The
// empty pointer addresses the whole document and yields no tokens.
func parsePointer(pointer string) ([]string, error) {
	if pointer == "" {
		return nil, nil
	}
	if !strings.HasPrefix(pointer, "/") {
		return nil, fmt.Errorf("patch path %q must start with %q", pointer, "/")
	}
	raw := strings.Split(pointer[1:], "/")
	tokens := make([]string, len(raw))
	for i, token := range raw {
		// Order matters: ~1 must be expanded before ~0 so that a literal "~1"
		// in the document is not decoded twice.
		tokens[i] = strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
	}
	return tokens, nil
}

func documentRoot(doc *yaml.Node, pointer string) (*yaml.Node, error) {
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return nil, fmt.Errorf("patch path %q: document root is not a single-content node", pointer)
	}
	return doc.Content[0], nil
}

// resolvePointerParent walks all but the last token and returns the node that
// holds the target together with the final key.
func resolvePointerParent(root *yaml.Node, tokens []string, pointer string) (*yaml.Node, string, error) {
	node := root
	for i, token := range tokens {
		last := i == len(tokens)-1
		switch node.Kind {
		case yaml.MappingNode:
			if last {
				return node, token, nil
			}
			index := mappingIndex(node, token)
			if index < 0 {
				return nil, "", fmt.Errorf("patch path %q: key %q does not exist", pointer, token)
			}
			node = node.Content[index+1]
		case yaml.SequenceNode:
			if last {
				return node, token, nil
			}
			index, err := sequenceIndex(node, token, pointer, len(tokens))
			if err != nil {
				return nil, "", err
			}
			node = node.Content[index]
		default:
			return nil, "", fmt.Errorf("patch path %q: cannot descend into a %s node at %q",
				pointer, nodeKind(node.Kind), token)
		}
	}
	return nil, "", fmt.Errorf("patch path %q resolves to no target", pointer)
}

func sequenceIndex(node *yaml.Node, token, pointer string, tokenCount int) (int, error) {
	if token == "-" {
		// "-" appends, so it can only be the final token.
		return 0, fmt.Errorf("patch path %q: %q is only valid as the last token", pointer, token)
	}
	index, err := strconv.Atoi(token)
	if err != nil {
		return 0, fmt.Errorf("patch path %q: %q is not a sequence index", pointer, token)
	}
	if index < 0 || index >= len(node.Content) {
		return 0, fmt.Errorf("patch path %q: index %d is out of range [0,%d) of %d tokens",
			pointer, index, len(node.Content), tokenCount)
	}
	return index, nil
}

func mappingIndex(node *yaml.Node, key string) int {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return i
		}
	}
	return -1
}

// valueNode converts a manifest-supplied value into a YAML node. Round-tripping
// through the encoder keeps one representation for values that arrive from a
// manifest and values that arrive from Go code.
func valueNode(value any) (*yaml.Node, error) {
	if node, ok := value.(*yaml.Node); ok {
		return node, nil
	}
	if value == nil {
		return scalarNode(""), nil
	}
	body, err := yaml.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode patch value: %w", err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("decode patch value: %w", err)
	}
	return documentRoot(&doc, "<value>")
}

func scalarNode(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

func nodeKind(kind yaml.Kind) string {
	switch kind {
	case yaml.DocumentNode:
		return "document"
	case yaml.MappingNode:
		return "mapping"
	case yaml.SequenceNode:
		return "sequence"
	case yaml.ScalarNode:
		return "scalar"
	case yaml.AliasNode:
		return "alias"
	default:
		return "unknown"
	}
}

// copyTree copies a directory tree, creating the destination. Used to isolate a
// base sample before patching it, so the checked-in fixture is never mutated.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
