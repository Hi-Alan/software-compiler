// Package v2 is the S3b v2 rendering pipeline: it turns the v2 Target IR
// (internal/tir) into files, driven by a target description (target.yaml)
// plus an overlay registry (overlays/registry.yaml).
//
// The split is the sc-mini design re-grounded on the parent project (D-target,
// D-engine): a *target* is data — vocabulary tables, output paths, templates —
// and the pipeline that walks the IR is Go. The target decides where files go
// and which templates render them; it cannot change what the IR means. The
// generic driver (everything but php.go) names no target and no language: a
// reader asking "where does PHP come from" ends up in
// templates/laravel/, which is the only thing that can answer it.
//
// Two spellings live in Go, and only two:
//
//   - the vocabulary lookups in this file, which resolve a declared type
//     against a target's table — the table is data, the lookup is the same
//     for every target;
//   - the literal escapers php.go, js.go and go.go, the language modules,
//     registered in the report as the package's lexical boundary: a lexical
//     helper that escapes an IR-carried string for safe embedding inside a
//     string literal of the language it names.
//
// Everything this package loads is validated at load time: an overlay whose
// template is missing, a slot that is not declared, or a declared type that is
// missing from a vocabulary table fails the build rather than silently
// emitting nothing.
package v2

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"

	"github.com/Alan/SoftwareCompiler/internal/render"
	"gopkg.in/yaml.v3"
)

type NumericDesc struct {
	Rounding string `yaml:"rounding"`
}

// Target kinds.
const (
	KindBackend  = "backend"
	KindFrontend = "frontend"
)

// manifestName is the target manifest file name inside a target directory.
//
// The S3d cutover renamed the directory and the manifest together: the
// version suffix that once distinguished this manifest from the v1
// "target.yaml" (whose discovery scanned the same root) is gone, because the
// v1 pipeline was deleted.
const manifestName = "target.yaml"

// Target is a loaded v2 target manifest.
type Target struct {
	// Name is the target ID. It comes from the manifest, never from the
	// directory name, so a target directory can be renamed without changing
	// what callers ask for.
	Name string `yaml:"name"`
	Kind string `yaml:"kind"`
	// Driver marks the render recipe. "generic" is the only live value; the
	// driver itself takes no target names.
	Driver string `yaml:"driver"`
	// Root is the output subtree this target owns (backend/ or frontend/), so
	// a backend and a frontend target can share one output tree.
	Root     string `yaml:"root"`
	Skeleton string `yaml:"skeleton"`
	Overlays string `yaml:"overlays"`

	// Language and Storage are the target's own vocabulary: how its language
	// and storage engine spell a declared type. The IR carries the declared
	// type and never the spelling. A type missing from either table is a
	// build failure, not a silent empty string.
	Language LanguageDesc `yaml:"language"`
	Storage  StorageDesc  `yaml:"storage"`
	Numeric  NumericDesc  `yaml:"numeric,omitempty"`
	// Action is the target's vocabulary for the canonical Action gate's
	// runtime registry (RFC-0020 §11). It is a target fact for the same
	// reason Language is: the gate resolves its row through a class this
	// target's framework spells one way, and coerces a CEL variable to a
	// scalar this target's language spells one way. A compiler that spelled
	// either would hand every backend the same language's names.
	Action ActionDesc `yaml:"action,omitempty"`

	// Naming is the target's identifier-recipe vocabulary (A2): the suffixes
	// and client-function recipes that both the generic renderer and this
	// target's templates must agree on. The IR carries the resource/entity
	// name; the spelling around it is the target's.
	Naming NamingDesc `yaml:"naming"`

	// Pagination is the request-envelope vocabulary: the query key names the
	// target reads (list actions) and the option-loader page size (reference
	// controls). The list caps are NOT here: their only source is DP L3
	// (internal/projection/requests.go DeriveRequests), carried in the TIR by
	// the lowering.
	Pagination PaginationDesc `yaml:"pagination"`

	// Transport is how this target mounts HTTP APIs on the wire. The IR and
	// wire contract carry resource paths only; the prefix is applied here at
	// render time (and in gin's generated mount constant).
	Transport TransportDesc `yaml:"transport"`

	// Service is target-specific service rendering vocabulary.
	Service ServiceDesc `yaml:"service,omitempty"`

	// Verify is the target's T1 (target static layer) checks: build and
	// static-inspection commands run against the compiled artifact. The
	// commands name the toolchain, the runner only executes and judges —
	// this is what keeps every toolchain literal out of the compiler.
	Verify []VerifyCheck `yaml:"verify,omitempty"`

	// Runtime is the target's T2 process management (T12a). Declared only
	// by targets that can host behavioral scenarios; its absence tells the
	// runner the target has no executable service to drive.
	Runtime *RuntimeDesc `yaml:"runtime,omitempty"`

	// Paths maps an output slot to a path template, rendered against the
	// render context.
	Paths map[string]string `yaml:"paths"`

	dir string
}

// LanguageDesc is the vocabulary of a target's language.
type LanguageDesc struct {
	// Types maps a declared IR type to the type literal the language spells
	// it with. The consumed use is the model cast spelling; declaring every
	// stored type here is the coverage contract, checked at render time.
	Types map[string]string `yaml:"types"`
}

// ActionDesc is the target's action vocabulary: the canonical Action gate's
// runtime registry (RFC-0020 §11) — the two names the gate itself has to
// spell in the target's language — plus the frontend client's predicate,
// accessor and disjunction spellings (A5).
//
// It is deliberately NOT a reuse of Language.Types. That table is the *model
// cast* — the spelling the persistence layer reads a column back with — while
// these two are the gate's own: the class the gate resolves its row through,
// and the scalar a CEL variable is coerced to before an expression reads it.
// The two disagree in practice (a PHP target casts a reference to int and a
// timestamp to datetime, while the CEL runtime coerces both to string), and
// forcing them to one table would hand the CEL evaluator a cast name it cannot
// coerce with — a silently untyped comparison, which is a wrong answer rather
// than a failed build.
type ActionDesc struct {
	// ModelClass spells the class the gate resolves the target row from, with
	// {entity} standing for the entity's name. Declared per target because
	// the class *is* a framework name: one target's is a namespaced model,
	// another's a bare struct. A template without the placeholder renders
	// one class for every entity, so its absence is a load-time failure
	// rather than a wrong artifact.
	ModelClass string `yaml:"model_class"`
	// CelTypes maps a declared IR type to the scalar the gate coerces a CEL
	// variable of that type to. LoadTarget checks one direction: a coercion
	// spelling no declared type reaches would change no product, so it fails
	// the load. The other direction — a declared type with no coercion — is a
	// use-time failure instead (CelScalar), because requiring a coercion for
	// every declared type at load would make a target that renders no action
	// gate (every frontend target) declare backend vocabulary it can never
	// consume.
	CelTypes map[string]string `yaml:"cel_types"`
	// Accessors maps a frontend predicate's field-accessor kind (row, form)
	// to the expression template that reads a field through it. Placeholder:
	// {field}. The kind set is the frontend's; a kind the render path uses
	// but the target omits fails at use time rather than borrowing another
	// target's spelling.
	Accessors map[string]string `yaml:"accessors,omitempty"`
	// Predicates maps one of the frontend compiler's ten closed-set predicate
	// operators to the target's expression template for it. The operator set
	// is semantic and lives in this compiler (frontPredicateOps); the
	// spelling is this target's data. Placeholders: {read} (the field
	// accessor), {value} (one literal value), {terms} (a one_of term list).
	// A used operator the target omits fails the render; it never falls back.
	Predicates map[string]string `yaml:"predicates,omitempty"`
	// Disjunction joins several predicate atoms into one disabled expression.
	// Placeholder in Wrap: {terms}. Separator carries none. Both are target
	// spelling: the compiler does not own the joining operator.
	Disjunction DisjunctionDesc `yaml:"disjunction,omitempty"`
}

// DisjunctionDesc is how a target joins several disabled predicate atoms.
type DisjunctionDesc struct {
	// Separator is inserted between two compiled atoms.
	Separator string `yaml:"separator"`
	// Wrap encloses the joined atoms; {terms} is the substitution point.
	Wrap string `yaml:"wrap"`
}

// modelEntityPlaceholder is the substitution point ActionDesc.ModelClass must
// carry. It is a plain string rather than a template because the value is a
// class name, not a rendered document: one substitution, one failure mode.
const modelEntityPlaceholder = "{entity}"

// actionPredicatePlaceholders is the closed set a predicate template may
// carry. Anything else fails the load: an unknown placeholder would survive
// substitution and reach the generated guard as dead text.
var actionPredicatePlaceholders = map[string]bool{
	"{read}":  true,
	"{value}": true,
	"{terms}": true,
}

// StorageDesc is the vocabulary of the storage engine behind a target.
type StorageDesc struct {
	// I18N is the target's dynamic-i18n strategy (RFC-0007 §11.6, S6b-B).
	// It is a target fact: whether a JSON column, a translation table or a
	// column per locale can serve the declared semantic contract depends on
	// the engine. The compiler only checks that a declared strategy is in
	// the closed set and can honour the capabilities the application
	// declared (I18N-010 / I18N-011); it never reads a column name.
	I18N I18NStorageDesc `yaml:"i18n,omitempty"`
	// ColumnTypes maps a declared IR type to the engine's column type. The
	// table is the closed set of types this target can store; a field whose
	// type is absent fails the build (the migration fragments that spell the
	// fluent DDL live in the overlay registry, where the column shape —
	// enum values, foreign keys — is decided).
	ColumnTypes map[string]string `yaml:"column_types"`
	// Aggregates maps a declared metric aggregate (the semantic closed set
	// on tir.Metric.Agg) to the engine's spelling. The IR carries the
	// aggregate name and never the SQL; a reporting host whose aggregate is
	// absent from the table fails the build (S4-B, RFC-0018 §8).
	Aggregates map[string]AggregateDesc `yaml:"aggregates,omitempty"`
	// Buckets maps a declared time-bucket granularity (the semantic closed
	// set on tir.Breakdown.Bucket) to the per-dialect spelling of the
	// bucketing expression. A bucket absent from the table fails the build.
	Buckets map[string]DialectSpelling `yaml:"buckets,omitempty"`
	// KeyCast maps "read this grouping value back as text, NULL collapsing
	// to the empty string" onto the per-dialect spelling of the cast that
	// does it. {expr} is the caller's placeholder for the grouped
	// expression. The engines do not agree on the type name (SQLite's TEXT
	// affinity against MySQL's CHAR), so the choice is the target's — a
	// missing arm fails the build rather than reusing the other dialect's
	// spelling.
	KeyCast DialectSpelling `yaml:"key_cast,omitempty"`
	// Link maps a row-relative day-span link kind (the semantic closed set
	// on the analysis track's require.link.kind) onto the per-dialect
	// spelling of the correlated predicate that constrains a require row's
	// date against the query anchor's date. Placeholders: {inner} is the
	// require's date expression, {outer} the anchor's, {days} the declared
	// day span. The span is an integer the validator bounds, so it is the
	// one substitution that is not a bound parameter — hence the placeholder
	// rather than a value. A kind absent from the table, or an arm missing
	// for a dialect, fails the build rather than reusing the other dialect's
	// spelling.
	Link map[string]DialectSpelling `yaml:"link,omitempty"`
	// PerAvg is the analysis track's per-reference average: the whole-query
	// form that reads one mean per distinct value of a reference column and
	// then the mean of those means. It is a query form for the same reason the
	// median is — the inner GROUP BY cannot be written as an expression over
	// an outer FROM clause — so its placeholders are AggregateDesc.Query's
	// ({column}, {table}, {where}) plus {per_column}, the reference column the
	// inner query groups by, and its value is aliased to _v. A target that
	// declares no per_avg query fails the build rather than emitting a
	// single-level average, which is a different number.
	PerAvg AggregateDesc `yaml:"per_avg,omitempty"`
	// DateDiffDays is the analysis track's day-span arithmetic: the number of
	// whole days from {start} to {end}. Placeholders: {start} is the earlier
	// date expression, {end} the later one. It is per-dialect because the two
	// engines spell the arithmetic differently (SQLite has no DATEDIFF and
	// measures with julianday, MySQL has DATEDIFF itself), so an arm missing
	// for a dialect fails the build rather than borrowing the other's word for
	// it.
	DateDiffDays DialectSpelling `yaml:"date_diff_days,omitempty"`
}

// I18NStorageDesc is the target's dynamic-i18n strategy (RFC-0007 §11.6).
//
// The closed set is the one §11.6 compares; which member a target declares is
// its own choice, and the compiler does not default to any of them. A target
// that declares no strategy cannot store a `localized_string` field and the
// build fails with I18N-010 — an explicit refusal, never a string column that
// silently loses the translations.
type I18NStorageDesc struct {
	// Strategy is the physical implementation: entity_json | per_field_json |
	// translation_table | locale_columns.
	Strategy string `yaml:"strategy,omitempty"`
	// Column names the JSON column for the JSON strategies. Empty on
	// translation_table / locale_columns.
	Column string `yaml:"column,omitempty"`
	// ColumnType is the engine's JSON column type for the JSON strategies
	// (e.g. json). Empty on translation_table / locale_columns.
	ColumnType string `yaml:"column_type,omitempty"`
	// Searchable declares whether this strategy can support a locale-aware
	// search over a localized field (RFC-0007 §11.5 C7 / I18N-011). It is a
	// target fact: a JSON column's search support depends on the dialect and
	// the query lowering, while a translation table's join is uniform.
	Searchable bool `yaml:"searchable,omitempty"`
}

// AggregateDesc is one aggregate's spelling. Most aggregates are plain// expressions — spellable over any FROM/WHERE the caller composes — while a
// few (median) need to own their whole query, because a rolling median cannot
// be written as an expression over an outer FROM clause. The two forms never
// mix: a query-form aggregate composes no FROM, a breakdown needs an
// expression form to GROUP BY, and a query-form aggregate asked to group is
// a build failure naming the gap.
type AggregateDesc struct {
	// Expr is the expression form: the aggregate call over {column}, with
	// its NULL/empty coercion baked in. Composable into SELECT … FROM
	// {table} WHERE {where} and into a GROUP BY select.
	Expr string `yaml:"expr,omitempty"`
	// Query is the whole-query form for aggregates no expression can spell.
	// Placeholders: {column}, {table}, {where}. Stats-only; the query must
	// alias its value to _v.
	Query string `yaml:"query,omitempty"`
}

// DialectSpelling is one vocabulary value the storage engine spells
// differently per driver (the PDO driver name is the dialect key). A dialect
// arm missing at use time fails the build.
type DialectSpelling struct {
	SQLite string `yaml:"sqlite"`
	MySQL  string `yaml:"mysql"`
}

// NamingDesc is the target's identifier-recipe vocabulary (A2). These five
// recipes are the only identifier spellings both the generic renderer and a
// target's own templates must know: a backend's controller and service
// contract names, and a frontend's stats / breakdown / related fetch
// functions. Every value is the spelling this target shipped before the
// vocabulary existed, so externalizing it changes no product.
//
// A recipe may carry placeholders ({{ .Entity }}, {{ .Name }}); the suffix
// entries are literal concatenation suffixes. A recipe the render path uses
// but the target does not declare is a build failure — never an empty
// suffix, which would silently name the resource itself as its controller.
type NamingDesc struct {
	// ControllerSuffix is appended to the endpoint's resource name to spell
	// the controller class (RouteView, ControllerView, export and reporting
	// routes).
	ControllerSuffix string `yaml:"controller_suffix"`
	// ServiceContractSuffix is appended to a service's PascalCase class name
	// to spell the generated contract interface.
	ServiceContractSuffix string `yaml:"service_contract_suffix"`
	// StatsFetch spells the frontend API client function that reads an
	// entity's stats summary. Placeholder: {Entity}.
	StatsFetch string `yaml:"stats_fetch"`
	// BreakdownFetch spells the client function per breakdown region.
	// Placeholders: {Entity}, {Name} (the breakdown name, already PascalCase).
	BreakdownFetch string `yaml:"breakdown_fetch"`
	// RelatedFetch spells the client function per related-list relation.
	// Placeholders: {Entity}, {Name} (the relation, already PascalCase).
	RelatedFetch string `yaml:"related_fetch"`
}

// namingKeys is the closed set NamingDesc declares. NamingValue refuses a key
// outside it, so a misspelled recipe cannot fall back to the action name the
// way the old registry lookup did.
var namingKeys = []string{
	"controller_suffix",
	"service_contract_suffix",
	"stats_fetch",
	"breakdown_fetch",
	"related_fetch",
}

// NamingValue resolves one of NamingDesc's literal recipes. A key outside the
// closed set, or a declared-but-empty value, is a build failure: silently
// returning "" would make the controller of `Invoice` the class `Invoice`,
// which no template or route table can tell from a deliberate spelling.
func (t *Target) NamingValue(key string) (string, error) {
	var v string
	switch key {
	case "controller_suffix":
		v = t.Naming.ControllerSuffix
	case "service_contract_suffix":
		v = t.Naming.ServiceContractSuffix
	case "stats_fetch":
		v = t.Naming.StatsFetch
	case "breakdown_fetch":
		v = t.Naming.BreakdownFetch
	case "related_fetch":
		v = t.Naming.RelatedFetch
	default:
		return "", fmt.Errorf("target %s: naming.%s is outside the known set (%s)",
			t.Name, key, strings.Join(namingKeys, ", "))
	}
	if v == "" {
		return "", fmt.Errorf("target %s declares no naming.%s (a used naming fact missing from the manifest is a build failure, never an empty spelling)", t.Name, key)
	}
	return v, nil
}

// NamingRecipe renders one naming recipe against fields. The recipe is a
// text/template with missingkey=error, so a placeholder the caller does not
// supply (or a malformed recipe) fails the build instead of rendering an
// empty or partial identifier.
func (t *Target) NamingRecipe(key string, fields map[string]string) (string, error) {
	raw, err := t.NamingValue(key)
	if err != nil {
		return "", err
	}
	tpl, err := template.New("naming:" + key).Option("missingkey=error").Parse(raw)
	if err != nil {
		return "", fmt.Errorf("target %s naming.%s recipe %q: %w", t.Name, key, raw, err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, fields); err != nil {
		return "", fmt.Errorf("target %s naming.%s recipe %q: %w", t.Name, key, raw, err)
	}
	if buf.Len() == 0 {
		return "", fmt.Errorf("target %s naming.%s recipe %q rendered an empty identifier", t.Name, key, raw)
	}
	return buf.String(), nil
}

// ControllerName spells the controller class for a resource.
func (t *Target) ControllerName(resource string) (string, error) {
	suffix, err := t.NamingValue("controller_suffix")
	if err != nil {
		return "", err
	}
	return resource + suffix, nil
}

// ServiceContractClass spells the generated contract interface for a
// declared service's PascalCase class.
func (t *Target) ServiceContractClass(class string) (string, error) {
	suffix, err := t.NamingValue("service_contract_suffix")
	if err != nil {
		return "", err
	}
	return class + suffix, nil
}

// StatsFetchName spells the client function that reads an entity's stats.
func (t *Target) StatsFetchName(entity string) (string, error) {
	return t.NamingRecipe("stats_fetch", map[string]string{"Entity": entity})
}

// BreakdownFetchName spells the client function for one breakdown region.
// name is the breakdown name already capitalized by pascalIdentifier.
func (t *Target) BreakdownFetchName(entity, name string) (string, error) {
	return t.NamingRecipe("breakdown_fetch", map[string]string{"Entity": entity, "Name": name})
}

// RelatedFetchName spells the client function for one related-list relation.
// name is the relation already capitalized by pascalIdentifier.
func (t *Target) RelatedFetchName(entity, name string) (string, error) {
	return t.NamingRecipe("related_fetch", map[string]string{"Entity": entity, "Name": name})
}

// TransportDesc is the HTTP transport vocabulary for this target.
// ServiceDesc is target-specific declared-service rendering vocabulary.
type ServiceDesc struct {
	// SortRequiredParamsFirst reorders required parameters before optional
	// ones in generated signatures (PHP treats a required parameter after an
	// optional one as implicitly optional).
	SortRequiredParamsFirst bool `yaml:"sort_required_params_first,omitempty"`
}

type TransportDesc struct {
	// APIPrefix is the mount point prepended to every resource path the wire
	// contract names (for example "/api"). Empty when routes are mounted at
	// the server root.
	APIPrefix string `yaml:"api_prefix"`
}

// TransportURL joins this target's API prefix with a wire resource path.
// The path is the contract's spelling (leading slash optional); the result
// is what clients and mount tables use on the wire.
func (t *Target) TransportURL(path string) string {
	if path == "" {
		return strings.TrimSuffix(t.Transport.APIPrefix, "/")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	prefix := strings.TrimSuffix(t.Transport.APIPrefix, "/")
	if prefix == "" {
		return path
	}
	return prefix + path
}

// PaginationDesc is the list-request envelope vocabulary.
type PaginationDesc struct {
	SizeKey string `yaml:"size_key"`
	// PageKey is the page-number query key the target's client sends when
	// its list requests carry an explicit page number (the server side reads
	// its framework's own page parameter). Declared only by targets whose
	// list requests send one; empty = the target sends none.
	PageKey string `yaml:"page_key,omitempty"`
	// OptionsSize is the page size a frontend target's reference-option
	// loader requests from a lookup catalog. It is a separate fact from the
	// list page caps: those are DP L3 facts (projection/requests.go) carried
	// in the TIR, never target vocabulary. Declared only by frontend targets
	// that render reference controls; a reference field under a target
	// without it fails the build rather than guessing a size.
	OptionsSize int64 `yaml:"options_size,omitempty"`
}

// VerifyStep is one shell command of a T1 verification check. It runs in the
// compile output root, with the toolchain the *target* declares — the runner
// hard-codes no language tooling.
type VerifyStep struct {
	Run string `yaml:"run"`
}

// RuntimeStep is one command of a T2 runtime phase. SaveOutput stores the
// command's trimmed stdout under a variable name the scenario runner and the
// auth declarations can substitute (e.g. a minted subject token).
//
// Targets restricts the step to the named backend targets (a target's manifest
// `name`). It is empty by default and an empty list means every target — the
// step then runs exactly as it did before the field existed, which is what
// keeps every already-registered scenario's behavior unchanged.
//
// The field earns its place because a scenario file is target independent by
// construction (it speaks the application's vocabulary, never a toolchain's),
// yet the seeds such a scenario needs are not: a reporting scenario has to
// plant rows whose created_at sits in specific windows, and only direct
// database access can express that. Whichever spelling a sample picks for that
// access (`php artisan tinker` on a PHP target, a sqlite3 statement on a Go
// one) is a *target's* fact, so the step carries the target it belongs to and
// the runner skips the ones that do not apply — instead of failing the whole
// target on a toolchain it never declared.
type RuntimeStep struct {
	Run        string `yaml:"run"`
	SaveOutput string `yaml:"save_output,omitempty"`
	// Targets names the targets this step applies to; empty = all targets.
	Targets []string `yaml:"targets,omitempty"`
}

// AppliesTo reports whether the step is declared for the named target. An
// empty Targets list applies to every target, which is what makes the field
// backward compatible: a step that predates it keeps running everywhere.
func (s RuntimeStep) AppliesTo(targetName string) bool {
	if len(s.Targets) == 0 {
		return true
	}
	for _, name := range s.Targets {
		if name == targetName {
			return true
		}
	}
	return false
}

// RuntimeAuth declares how a scenario's semantic role maps onto the request
// the target's framework authenticates. Roles is a closed set: an as_role a
// scenario names but the target does not declare is a runner error, the same
// fail-closed rule every other vocabulary table follows.
type RuntimeAuth struct {
	// Header is the request header the credential goes into.
	Header string `yaml:"header"`
	// Roles maps a semantic role name to the credential template. The value
	// may reference variables the prepare phase saved ({name}) — a minted
	// token, most commonly.
	Roles map[string]string `yaml:"roles"`
}

// RuntimeDesc is the target's T2 (behavioral layer) process management: how
// to prepare the artifact (migrations, seeds, host wiring), start the
// service, probe readiness, reset the database between scenarios, and stop.
// The runner implements the process mechanics; the commands and URLs come
// from the target. The {{ .Port }} placeholder in Start and ReadyURL is
// substituted with the port the runner allocates.
type RuntimeDesc struct {
	// Image optionally runs every phase in a container (the artifact subtree
	// mounted at /app). Empty = host execution.
	Image string `yaml:"image,omitempty"`
	// Prepare runs once per session, before Start. A prepare step may
	// SaveOutput a value (a token) for later substitution.
	Prepare []RuntimeStep `yaml:"prepare"`
	// Start is the service command; the runner keeps it alive across the
	// scenario session.
	Start string `yaml:"start"`
	// ReadyURL is polled until it answers with any HTTP status (a generated
	// API answers 401 to an unauthenticated probe — any response proves the
	// kernel is up).
	ReadyURL string `yaml:"ready_url"`
	// Reset runs before every scenario, restoring the declared clean state.
	Reset []RuntimeStep `yaml:"reset,omitempty"`
	// Stop is the stop method; the live value is "signal" (SIGTERM to the
	// service process, or the container teardown in image mode).
	Stop string `yaml:"stop,omitempty"`
	// Auth maps the scenario role vocabulary onto the framework's credential.
	Auth *RuntimeAuth `yaml:"auth,omitempty"`
}

// VerifyCheck is one T1 (target static layer) check declared by the target:
// a sequence of commands run against the compiled artifact, each expected to
// exit with a declared code (default 0), the final stdout optionally matched
// against a RE2 regex.
type VerifyCheck struct {
	Name string `yaml:"name"`
	// Image optionally names a container image the commands run in. The
	// output root is mounted read-write at /app and becomes the working
	// directory. Empty = run the commands directly on the host.
	Image string `yaml:"image,omitempty"`
	// Steps are the commands, in order. A check with no steps is a load-time
	// error: a check that runs nothing asserts nothing.
	Steps []VerifyStep `yaml:"steps"`
	// ExpectExit is the exit code the final step must produce (default 0).
	// Intermediate steps must always exit 0.
	ExpectExit int `yaml:"expect_exit,omitempty"`
	// ExpectStdout, when set, is a RE2 regex the final step's stdout must
	// match.
	ExpectStdout string `yaml:"expect_stdout,omitempty"`
	// Required marks the check as mandatory for the S3d cutover gate: a
	// required check that is skipped (toolchain unavailable) must show up in
	// the report as an unresolved gate, never fold into a green count.
	Required bool `yaml:"required,omitempty"`
}

// LoadTarget reads the v2 target manifest from a target directory.
func LoadTarget(dir string) (*Target, error) {
	path := filepath.Join(dir, manifestName)
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var t Target
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	if t.Name == "" {
		return nil, fmt.Errorf("%s: name is required (the target ID comes from the manifest, not the directory)", path)
	}
	if t.Kind != KindBackend && t.Kind != KindFrontend {
		return nil, fmt.Errorf("%s: kind %q is not one of backend|frontend", path, t.Kind)
	}
	if t.Root == "" {
		return nil, fmt.Errorf("%s: root is required (backend/ or frontend/ subtree)", path)
	}
	seenChecks := map[string]bool{}
	for _, check := range t.Verify {
		if check.Name == "" {
			return nil, fmt.Errorf("%s: a verify check is missing its name", path)
		}
		if seenChecks[check.Name] {
			return nil, fmt.Errorf("%s: duplicate verify check %q", path, check.Name)
		}
		seenChecks[check.Name] = true
		if len(check.Steps) == 0 {
			return nil, fmt.Errorf("%s: verify check %q declares no steps (a check that runs nothing asserts nothing)", path, check.Name)
		}
		for i, step := range check.Steps {
			if step.Run == "" {
				return nil, fmt.Errorf("%s: verify check %q step %d declares no command", path, check.Name, i)
			}
		}
	}
	if rt := t.Runtime; rt != nil {
		if len(rt.Prepare) == 0 {
			return nil, fmt.Errorf("%s: runtime declares no prepare (the artifact needs its migrations and seeds before any scenario)", path)
		}
		if rt.Start == "" {
			return nil, fmt.Errorf("%s: runtime declares no start command", path)
		}
		if rt.ReadyURL == "" {
			return nil, fmt.Errorf("%s: runtime declares no ready_url", path)
		}
		for i, step := range rt.Prepare {
			if step.Run == "" {
				return nil, fmt.Errorf("%s: runtime prepare step %d declares no command", path, i)
			}
		}
		for i, step := range rt.Reset {
			if step.Run == "" {
				return nil, fmt.Errorf("%s: runtime reset step %d declares no command", path, i)
			}
		}
		if rt.Stop != "" && rt.Stop != "signal" {
			return nil, fmt.Errorf("%s: runtime stop %q is outside the known set (signal)", path, rt.Stop)
		}
		if rt.Auth != nil && rt.Auth.Header == "" && len(rt.Auth.Roles) > 0 {
			return nil, fmt.Errorf("%s: runtime auth declares roles but no header", path)
		}
	}
	if t.Skeleton == "" {
		t.Skeleton = "skeleton"
	}
	if t.Overlays == "" {
		t.Overlays = "overlays"
	}
	// The action gate's vocabulary is validated in two places, split by what
	// each direction can prove on its own. The shape of a declared
	// model_class is checkable here (a template without the placeholder
	// renders one class for every entity), and a coercion naming a type the
	// language table does not spell is checkable here too — it is a value no
	// field can ever reach. The *other* direction is not: requiring every
	// declared type to carry a coercion at load would make a target that
	// renders no action gate (every frontend target) declare backend
	// vocabulary it can never consume, which is a dead value. So a missing
	// coercion is a use-time failure instead, the same place TypeOf and
	// KeyCastExpr enforce their coverage.
	if t.Action.ModelClass != "" && !strings.Contains(t.Action.ModelClass, modelEntityPlaceholder) {
		return nil, fmt.Errorf("%s: action.model_class %q carries no %s placeholder (every entity would resolve to the same class)",
			path, t.Action.ModelClass, modelEntityPlaceholder)
	}
	for _, ty := range sortedKeys(t.Action.CelTypes) {
		if t.Language.Types[ty] == "" {
			return nil, fmt.Errorf("%s: action.cel_types spells %q, which language.types does not declare (a coercion no declared type reaches changes no product)",
				path, ty)
		}
	}
	// The frontend predicate vocabulary is validated here for the same reason
	// the model class is: the shape of a template is checkable without an
	// application, and a template that cannot be substituted correctly is a
	// wrong artifact rather than a missing one. Which operators are declared
	// remains the target's choice — a target that renders no gated entry owes
	// no spelling — so absence is a use-time failure (PredicateExpr).
	if err := validateActionPredicates(path, &t); err != nil {
		return nil, err
	}
	t.dir = dir
	return &t, nil
}

// validateActionPredicates checks the shape of every frontend predicate and
// accessor template: the operator must be in the compiler's closed set, each
// template must carry the placeholders its operator needs, and no template
// may carry a placeholder outside the declared substitution points.
func validateActionPredicates(path string, t *Target) error {
	for _, op := range sortedKeys(t.Action.Predicates) {
		tpl := t.Action.Predicates[op]
		if !frontPredicateOps[op] {
			return fmt.Errorf("%s: action.predicates spells %q, which is outside the closed predicate set the frontend compiles (an unknown operator would silently admit every row)",
				path, op)
		}
		if !strings.Contains(tpl, "{read}") {
			return fmt.Errorf("%s: action.predicates entry for %q carries no {read} placeholder (the field accessor would be missing from the guard)",
				path, op)
		}
		switch op {
		case "equals", "not_equals", "greater_than", "less_than":
			if !strings.Contains(tpl, "{value}") {
				return fmt.Errorf("%s: action.predicates entry for %q carries no {value} placeholder (the predicate has nothing to compare against)",
					path, op)
			}
		case "one_of":
			if !strings.Contains(tpl, "{terms}") {
				return fmt.Errorf("%s: action.predicates entry for %q carries no {terms} placeholder (the predicate's values would not be listed)",
					path, op)
			}
		}
		for _, ph := range actionTemplatePlaceholders(tpl) {
			if !actionPredicatePlaceholders[ph] {
				return fmt.Errorf("%s: action.predicates entry for %q carries the placeholder %s, which is outside the known set ({read}, {value}, {terms})",
					path, op, ph)
			}
		}
	}
	for _, kind := range sortedKeys(t.Action.Accessors) {
		tpl := t.Action.Accessors[kind]
		if !strings.Contains(tpl, "{field}") {
			return fmt.Errorf("%s: action.accessors entry for %q carries no {field} placeholder (every field would read the same accessor)",
				path, kind)
		}
		for _, ph := range actionTemplatePlaceholders(tpl) {
			if ph != "{field}" {
				return fmt.Errorf("%s: action.accessors entry for %q carries the placeholder %s, which is outside the known set ({field})",
					path, kind, ph)
			}
		}
	}
	if wrap := t.Action.Disjunction.Wrap; wrap != "" {
		if !strings.Contains(wrap, "{terms}") {
			return fmt.Errorf("%s: action.disjunction.wrap %q carries no {terms} placeholder (the joined atoms would be dropped)",
				path, wrap)
		}
		for _, ph := range actionTemplatePlaceholders(wrap) {
			if ph != "{terms}" {
				return fmt.Errorf("%s: action.disjunction.wrap %q carries the placeholder %s, which is outside the known set ({terms})",
					path, wrap, ph)
			}
		}
	}
	for _, ph := range actionTemplatePlaceholders(t.Action.Disjunction.Separator) {
		return fmt.Errorf("%s: action.disjunction.separator %q carries the placeholder %s (the separator joins compiled atoms and has no substitution point)",
			path, t.Action.Disjunction.Separator, ph)
	}
	return nil
}

// actionTemplatePlaceholders returns every {...} token in a template, in
// order. The loader uses it to reject a placeholder no substitution would
// replace.
func actionTemplatePlaceholders(tpl string) []string {
	var out []string
	for i := 0; i < len(tpl); i++ {
		if tpl[i] != '{' {
			continue
		}
		j := strings.IndexByte(tpl[i:], '}')
		if j < 0 {
			break
		}
		out = append(out, tpl[i:i+j+1])
		i += j
	}
	return out
}

// sortedKeys returns a map's keys in a stable order, so a load-time failure
// names the same key on every run.
func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Dir returns the directory the target was loaded from.
func (t *Target) Dir() string { return t.dir }

// SkeletonDir returns the resolved skeleton path.
func (t *Target) SkeletonDir() string { return filepath.Join(t.dir, t.Skeleton) }

// OverlaysDir returns the resolved overlays path.
func (t *Target) OverlaysDir() string { return filepath.Join(t.dir, t.Overlays) }

// HasSlot reports whether a slot is declared.
func (t *Target) HasSlot(name string) bool {
	_, ok := t.Paths[name]
	return ok
}

// Slot renders a declared output slot path against ctx, prefixed with the
// target's output root.
//
// The rendered path is normalized by render.NormalizeOutputPath — the same
// rule the v1 registry's `once` declarations go through — so a `paths` entry
// that expands to an absolute path or escapes the target's root is rejected
// instead of written outside the output tree. v2 carries no literal path
// field, but `paths` is a template expanded against the IR, so a slot is a
// path expression rather than a closed constant: without this check the v2
// format would be a way around a guard v1 already enforces (GAP-009).
func (t *Target) Slot(name string, ctx any) (string, error) {
	raw, ok := t.Paths[name]
	if !ok {
		return "", fmt.Errorf("target %s declares no path for slot %q (declared: %s)",
			t.Name, name, strings.Join(t.slotNames(), ", "))
	}
	tpl, err := template.New("slot:" + name).Option("missingkey=error").Parse(raw)
	if err != nil {
		return "", fmt.Errorf("target %s slot %q: %w", t.Name, name, err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, ctx); err != nil {
		return "", fmt.Errorf("target %s slot %q: %w", t.Name, name, err)
	}
	out, err := render.NormalizeOutputPath(buf.String(), filepath.Join(t.dir, manifestName))
	if err != nil {
		return "", fmt.Errorf("target %s slot %q: %w", t.Name, name, err)
	}
	if t.Root != "" {
		out = filepath.Join(t.Root, out)
	}
	return filepath.ToSlash(out), nil
}

func (t *Target) slotNames() []string {
	out := make([]string, 0, len(t.Paths))
	for k := range t.Paths {
		out = append(out, k)
	}
	return out
}

// TypeOf renders a declared type the way the target language spells it.
// A missing entry is a build failure, never an empty string.
func (t *Target) TypeOf(declaredType string) (string, error) {
	return t.lookup("language.types", t.Language.Types, declaredType)
}

// ActionModelClass spells the class the action gate resolves one entity's row
// from, by substituting the entity into the target's own declaration.
//
// An undeclared model_class is a build failure, never a fallback to some other
// target's convention: the gate's row resolution is the one place a wrong
// class name turns into a runtime error on every request, so a target that
// declares nothing must say so at build time rather than borrow a spelling.
func (t *Target) ActionModelClass(entity string) (string, error) {
	if t.Action.ModelClass == "" {
		return "", fmt.Errorf("target %s declares no action.model_class (the gate's row resolution has no class to name; add action.model_class with an %s placeholder)",
			t.Name, modelEntityPlaceholder)
	}
	return strings.Replace(t.Action.ModelClass, modelEntityPlaceholder, entity, 1), nil
}

// CelScalar spells the scalar the action gate coerces a CEL variable of a
// declared type to. A missing entry is a build failure: coercing to nothing
// would let an expression compare a request string against a number as two
// strings, which is a silent wrong answer rather than a visible failure.
func (t *Target) CelScalar(declaredType string) (string, error) {
	return t.lookup("action.cel_types", t.Action.CelTypes, declaredType)
}

// PredicateExpr resolves the target's expression template for one closed-set
// predicate operator. A missing operator is a build failure, never a fallback:
// the operator's meaning is this compiler's, but the expression that carries it
// is the target's, and no other target's spelling can stand in for it.
func (t *Target) PredicateExpr(op string) (string, error) {
	v, ok := t.Action.Predicates[op]
	if !ok || v == "" {
		return "", fmt.Errorf("target %s declares no action.predicates entry for %q (a used operator's spelling is target data, never a compiler default)",
			t.Name, op)
	}
	return v, nil
}

// AccessorExpr resolves one field-accessor kind's template and substitutes
// the field. A missing kind is a build failure for the same reason a missing
// predicate is: the accessor is target spelling.
func (t *Target) AccessorExpr(kind, field string) (string, error) {
	tpl, ok := t.Action.Accessors[kind]
	if !ok || tpl == "" {
		return "", fmt.Errorf("target %s declares no action.accessors entry for %q (a used accessor's spelling is target data, never a compiler default)",
			t.Name, kind)
	}
	return strings.ReplaceAll(tpl, "{field}", field), nil
}

// ColumnType renders a declared type the way the storage engine spells it.
func (t *Target) ColumnType(declaredType string) (string, error) {
	return t.lookup("storage.column_types", t.Storage.ColumnTypes, declaredType)
}

// AggregateExpr resolves an aggregate's expression form. A missing entry — or
// one that only carries the whole-query form — is a build failure: a caller
// composing an expression-form SELECT cannot spell a query-form aggregate.
func (t *Target) AggregateExpr(agg string) (string, error) {
	d, ok := t.Storage.Aggregates[agg]
	if !ok || d.Expr == "" {
		return "", fmt.Errorf("target %s declares no expression-form storage.aggregates entry for %q", t.Name, agg)
	}
	return d.Expr, nil
}

// AggregateQuery resolves an aggregate's whole-query form. The placeholders
// are documented on AggregateDesc.Query; the caller substitutes them.
func (t *Target) AggregateQuery(agg string) (string, error) {
	d, ok := t.Storage.Aggregates[agg]
	if !ok || d.Query == "" {
		return "", fmt.Errorf("target %s declares no whole-query storage.aggregates entry for %q", t.Name, agg)
	}
	return d.Query, nil
}

// PerAvgQuery resolves a per-reference average's whole-query form. The
// placeholders are AggregateDesc.Query's ({column}, {table}, {where}) plus
// {per_column}, the reference column the inner query groups by; the value is
// aliased to _v. A missing entry is a build failure rather than a fallback:
// emitting a single-level average for a per-reference average would answer a
// different question (row-weighted instead of entity-weighted), silently.
func (t *Target) PerAvgQuery() (string, error) {
	if t.Storage.PerAvg.Query == "" {
		return "", fmt.Errorf("target %s declares no storage.per_avg query form", t.Name)
	}
	return t.Storage.PerAvg.Query, nil
}

// BucketExpr resolves a time-bucket's expression in one dialect (the PDO
// driver name is the dialect key). {col} is the caller's placeholder for the
// grouped column. A missing bucket or dialect arm is a build failure.
func (t *Target) BucketExpr(bucket, dialect string) (string, error) {
	d, ok := t.Storage.Buckets[bucket]
	if !ok {
		return "", fmt.Errorf("target %s declares no storage.buckets entry for %q", t.Name, bucket)
	}
	return t.dialectSpelling(fmt.Sprintf("storage.buckets entry %q", bucket), d, dialect)
}

// KeyCastExpr resolves how this engine reads a grouping value back as text
// with NULL collapsed to the empty string — the reporting zero-fill contract
// (tir reports the semantics; the type name is not portable, so the target
// spells it). {expr} is the caller's placeholder for the grouped expression.
// A missing dialect arm is a build failure: silently reusing the other
// driver's spelling would make one declaration mean two casts.
func (t *Target) KeyCastExpr(dialect string) (string, error) {
	return t.dialectSpelling("storage.key_cast", t.Storage.KeyCast, dialect)
}

// LinkExpr resolves a row-relative day-span link's correlated predicate in one
// dialect (the PDO driver name is the dialect key). {inner} is the require's
// date expression, {outer} the query anchor's, {days} the declared span. A
// missing kind or dialect arm is a build failure: borrowing the other driver's
// spelling here would make one declaration mean two different spans.
func (t *Target) LinkExpr(kind, dialect string) (string, error) {
	d, ok := t.Storage.Link[kind]
	if !ok {
		return "", fmt.Errorf("target %s declares no storage.link entry for %q", t.Name, kind)
	}
	return t.dialectSpelling(fmt.Sprintf("storage.link entry %q", kind), d, dialect)
}

// DateDiffDaysExpr resolves the whole-days arithmetic between two dates in one
// dialect (the PDO driver name is the dialect key). {start} is the earlier date
// expression, {end} the later one. A missing dialect arm is a build failure:
// the two engines do not share a spelling (SQLite measures with julianday,
// MySQL has DATEDIFF), so borrowing one for the other would silently measure a
// different span.
func (t *Target) DateDiffDaysExpr(dialect string) (string, error) {
	return t.dialectSpelling("storage.date_diff_days", t.Storage.DateDiffDays, dialect)
}

// dialectSpelling picks one arm of a per-driver vocabulary entry. The dialect
// keys are the driver names both reporting tables use.
func (t *Target) dialectSpelling(what string, spelling DialectSpelling, dialect string) (string, error) {
	var v string
	switch dialect {
	case "sqlite":
		v = spelling.SQLite
	case "mysql":
		v = spelling.MySQL
	default:
		return "", fmt.Errorf("target %s: storage dialect %q is outside the known set (sqlite|mysql)", t.Name, dialect)
	}
	if v == "" {
		return "", fmt.Errorf("target %s declares no %s spelling for %s", t.Name, dialect, what)
	}
	return v, nil
}

// lookup resolves one entry of a target's declared vocabulary. A missing entry
// means the target cannot express something the specification asked for: a
// silently absent column type produces an artifact that is wrong in a way
// nothing checks, so it fails here instead.
func (t *Target) lookup(what string, table map[string]string, key string) (string, error) {
	v, ok := table[key]
	if !ok || v == "" {
		return "", fmt.Errorf("target %s declares no %s entry for %q", t.Name, what, key)
	}
	return v, nil
}
