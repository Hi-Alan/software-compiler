package pipeline

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

type viewModel struct {
	App            tir.AppMeta
	Tables         []migTable
	Models         []modelVM
	Controllers    []controllerVM
	Routes         []routeVM
	Requests       []formRequestVM
	APIResources   []apiResourceVM
	HasPermissions bool
	// SoftDeletes is the list of entities whose endpoints carry delete_semantics
	// = "soft_delete". Each entry names the DB table and the deleted_at column
	// the renderer must emit as $table->softDeletes() in a dedicated migration.
	SoftDeletes []softDeleteVM
}

type softDeleteVM struct {
	Table      string
	Model      string
	DeletedAt  string
	Timestamps bool
	Index      bool
}

type migTable struct {
	Name        string
	Columns     []migColumn
	Indexes     []tir.Index
	ColumnsBody string
}

type migColumn struct {
	Name       string
	Type       string
	Nullable   bool
	Scale      int
	Max        int
	EnumValues []string
	FKTable    string
	OnDelete   string
}

// constDefaultVM is a system-managed satellite column (money currency /
// quantity unit, RFC-0015): the model fills it on create and it stays out
// of the fillable list.
type constDefaultVM struct {
	Column string
	Value  string
}

type modelVM struct {
	Name      string
	Table     string
	Fillable  []string
	Casts     []castVM
	Defaults  []constDefaultVM
	Relations []modelRelationVM
}

// castVM is one entry of the model's casts() array: the physical column name
// and the PHP cast type.
//
// It is a slice element rather than a map entry because the render templates
// range over it. jet v6 does not sort map keys the way text/template does —
// its map ranger walks reflect.MapIter, i.e. Go's deliberately randomized map
// iteration order — so a map here made the rendered casts() key order differ
// between otherwise identical compiles. toModel emits these in column order.
type castVM struct {
	Column string
	Type   string
}

type modelRelationVM struct {
	Name  string
	Type  string
	Model string
	FK    string
}

type controllerVM struct {
	Name         string
	Model        string
	Parameter    string
	FieldMaps    []fieldMap
	SearchCol    string
	HasSearch    bool
	SearchFields []string
	Columns      []fieldColVM
	// FilterableMap / SortableMap are pre-rendered PHP assoc literals
	// ('logical' => 'physical column') consumed by capability-aligned list
	// templates as whitelists for request filter/sort keys.
	FilterableMap string
	SortableMap   string
	Actions       []string
	MethodsBody   string
	HasList       bool
	HasCreate     bool
	HasGet        bool
	HasUpdate     bool
	HasDelete     bool
	// Sentinel row protection (lookup catalogs). When SentinelCol is set,
	// destroy() rejects sentinel rows and update() rejects renaming
	// ProtectedCol on sentinel rows.
	SentinelCol            string // sentinel column name, empty when not a catalog
	ProtectedCol           string // protected display column name
	Computed               []expressionRuleVM
	Constraints            []expressionRuleVM
	Lifecycle              *lifecycleVM
	Permissions            *permissionVM
	MultiCompany           *multiCompanyVM
	Derives                []deriveVM
	TransitionHooks        []transitionHookVM
	HasDerive              bool
	DeriveImports          []string
	HasRules               bool
	HasValidationException bool
	// HasAuthSubject enables CurrentSubject injection (rbac/ownership or partition).
	HasAuthSubject bool
	// HasPartitionScope enables tenant_id list/create/get partition enforcement.
	HasPartitionScope bool
}

type deriveVM struct {
	Action             string
	TargetModel        string
	TargetParameter    string
	TraceColumn        string
	AllowRederive      string
	RederiveOnce       bool
	SourceGateField    string
	SourceGateState    string
	SourceLineEntity   string
	TargetLineEntity   string
	LineParentFK       string
	LineFieldMap       []lineFieldMapVM
	CopyScalars        []copyScalarVM
	SourceLineFK       string
	TargetInitialState  string
	TargetOwnerField    string
	RequireTargetCreate bool
	CopyPartitionColumn string
}

type copyScalarVM struct {
	Column       string
	SourceColumn string
}

type lineFieldMapVM struct {
	SourceColumn string
	TargetColumn string
}

type transitionHookVM struct {
	Action       string
	Kind         string
	RefColumn    string
	TargetEntity string
	TargetField  string
	AmountColumn string
}

// fieldColVM is a typed column for list-time filter/sort handling. Name is the
// logical (BIR) field name used as the client-facing query key; Column is the
// physical column name used in where/orderBy clauses.
type fieldColVM struct {
	Name   string
	Column string
	Type   string // string | enum | reference | integer | boolean | timestamp
}

type expressionRuleVM struct {
	Field      string
	Expression string
	Type       string
	Params     string
	Message    string
	Key        string
}

// phpParamMap renders the field->scalar-type map as a PHP array literal
// ('name' => 'int', ...) so the generated CelEvaluator call can coerce each
// CEL variable to its declared type before evaluation.
func phpParamMap(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}
	parts := make([]string, 0, len(params))
	for name, typ := range params {
		parts = append(parts, fmt.Sprintf("'%s' => '%s'", name, typ))
	}
	sort.Strings(parts)
	return strings.Join(parts, ", ")
}

type lifecycleVM struct {
	Field       string
	Initial     string
	Transitions []tir.Transition
}

type permissionVM struct {
	OwnershipField   string
	OwnershipActions []string
	Roles            []tir.RoleGrant
}

type multiCompanyVM struct {
	Partitioned            bool
	SharedDefinition       bool
	PrimaryPartitionColumn string
	InjectOnCreate         bool
}

type fieldMap struct {
	From string
	To   string
}

type routeVM struct {
	Path          string
	Controller    string
	Parameter     string
	Only          []string
	HasTransition bool
	HasDerive     bool
}

type formRequestVM struct {
	Name   string
	Entity string
	Action string
	Rules  []validationRuleVM
	// Narrowing holds the money/quantity fields whose incoming decimal value
	// must be narrowed to an integer count of the base scale, and the PHP
	// expression implementing the target's declared rounding mode
	// (numeric.rounding, RFC-0017). Non-empty only for integer-stored fields,
	// which is what makes the declaration observable in the artifact.
	Narrowing []narrowingVM
	// Rounding is the target's declared numeric.rounding, carried into the
	// generated file so the cast is traceable to the manifest that chose it.
	Rounding string
}

// narrowingVM is one field's narrowing cast: the logical field name, the base
// scale its integer counts, and the pre-rendered PHP expression that applies
// value * 10^scale followed by the target's rounding mode.
type narrowingVM struct {
	Field string
	Scale int
	Expr  string
}

type validationRuleVM struct {
	Field     string
	RulesBody string
}

type apiResourceVM struct {
	Name   string
	Fields []apiResourceFieldVM
	// FieldAuthorizations mirrors the resource's authorization metadata: the
	// fields that stay in the response shape but must be dropped for subjects
	// whose roles do not include one of the field's readable_by roles. Empty
	// for a resource with no restricted field, which is the common case and
	// must render exactly as before.
	FieldAuthorizations []apiResourceAuthzVM
}

type apiResourceAuthzVM struct {
	Field      string
	ReadableBy string // PHP array literal, e.g. "['finance']"
}

type apiResourceFieldVM struct {
	JSON string
	Attr string
}

func buildViewModel(backend *tir.BackendIR) *viewModel {
	vm := &viewModel{App: backend.App}
	for _, t := range backend.Schema.Tables {
		vm.Tables = append(vm.Tables, toMigTable(t))
	}
	for _, r := range backend.Resources {
		vm.Models = append(vm.Models, toModel(r))
		vm.APIResources = append(vm.APIResources, toAPIResource(r))
	}
	// Collect soft-delete entities from endpoints.
	softByName := map[string]softDeleteVM{}
	for _, ep := range backend.Endpoints {
		if ep.DeleteSemantics == "soft_delete" {
			res := resourceByName(backend.Resources, ep.Resource)
			if res != "" {
				if _, ok := softByName[res]; !ok {
					sd := softDeleteVM{
						Table:      res,
						Model:      ep.Resource,
						DeletedAt:  ep.DeletedAtColumn,
						Timestamps: true,
						Index:      true,
					}
					softByName[res] = sd
				}
			}
		}
	}
	// Flatten the deduplicated keys in sorted table order. Go randomizes map
	// iteration per range, so appending straight from softByName let the
	// position of an entity inside SoftDeletes — and therefore the migration
	// filename index derived from it — differ between identical compiles.
	softTables := make([]string, 0, len(softByName))
	for table := range softByName {
		softTables = append(softTables, table)
	}
	sort.Strings(softTables)
	for _, table := range softTables {
		vm.SoftDeletes = append(vm.SoftDeletes, softByName[table])
	}
	return vm
}

func resourceByName(resources []tir.Resource, name string) string {
	for _, r := range resources {
		if r.Name == name {
			return r.Table
		}
	}
	return ""
}

func toMigTable(t tir.Table) migTable {
	out := migTable{Name: t.Name, Indexes: t.Indexes}
	for _, c := range t.Columns {
		mc := migColumn{Name: c.Name, Nullable: c.Nullable, EnumValues: c.EnumValues, Scale: c.Scale, Max: c.Max}
		switch c.Type {
		case "id":
			mc.Type = "id"
		case "integer":
			mc.Type = "integer"
		case "bigint":
			mc.Type = "bigint"
		case "decimal":
			mc.Type = "decimal"
		case "reference":
			mc.Type = "foreignId"
			mc.FKTable = c.RefTable
			mc.OnDelete = c.OnDelete
		case "enum":
			mc.Type = "enum"
		case "timestamp":
			mc.Type = "timestamp"
		case "boolean":
			// columns/boolean.php.jet exists and is registered in both backend
			// targets; without this arm boolean columns fell through to the
			// default and rendered as text, so an equality predicate on a flag
			// depended on the engine's implicit conversion. Guarded by
			// TestBackendSchemaColumnTypesHaveMigrationArm.
			mc.Type = "boolean"
		default:
			// Carry the column's declared type through instead of fabricating
			// a `string` column. The default arm is hit by "string" itself
			// (identity: mc.Type = "string" either way) and by any type the
			// switch does not name — most recently the RFC-0023 temporal types
			// `date` / `datetime`, which a blind default would have rendered
			// as a text column with no error anywhere. Keeping the declared
			// name makes an unmapped type fail loudly instead: Preflight
			// ("columns", …) rejects a type with no columns/<type> fragment
			// (crud_backend.go), so a target that has not declared the type
			// stops the build rather than silently degrading the column.
			mc.Type = c.Type
		}
		out.Columns = append(out.Columns, mc)
	}
	return out
}

func toModel(r tir.Resource) modelVM {
	m := modelVM{
		Name:  r.Name,
		Table: r.Table,
	}
	// Casts is collected in a map before being flattened, because two fields of
	// one resource can resolve to the same physical column (ColumnFor falls
	// back to the field name when a field has no declared column) and the map
	// is what keeps that from emitting the same casts() key twice. Sorting
	// happens after, on the deduplicated keys, for the reasons on castVM.
	castTypes := map[string]string{}
	for _, f := range r.Fields {
		if f.Type == "id" || f.Type == "timestamp" {
			continue
		}
		if f.ConstValue != "" {
			m.Defaults = append(m.Defaults, constDefaultVM{Column: f.Column, Value: f.ConstValue})
			continue
		}
		m.Fillable = append(m.Fillable, f.Column)
		if f.Type == "enum" {
			castTypes[f.Column] = "string"
		}
	}
	castColumns := make([]string, 0, len(castTypes))
	for column := range castTypes {
		castColumns = append(castColumns, column)
	}
	sort.Strings(castColumns)
	for _, column := range castColumns {
		m.Casts = append(m.Casts, castVM{Column: column, Type: castTypes[column]})
	}
	for _, rel := range r.Relations {
		switch rel.Kind {
		case "collection":
			m.Relations = append(m.Relations, modelRelationVM{
				Name:  rel.Name,
				Type:  "hasMany",
				Model: rel.Target,
				FK:    rel.FK,
			})
		case "reference":
			m.Relations = append(m.Relations, modelRelationVM{
				Name:  rel.Name,
				Type:  "belongsTo",
				Model: rel.Target,
				FK:    rel.FK,
			})
		}
	}
	return m
}

func toController(ep tir.Endpoint, res tir.Resource) (controllerVM, error) {
	c := controllerVM{
		Name:         ep.Resource + "Controller",
		Model:        ep.Resource,
		Parameter:    ep.Parameter,
		Actions:      append([]string(nil), ep.Actions...),
		SentinelCol:  ep.SentinelColumn,
		ProtectedCol: ep.ProtectedColumn,
	}
	for _, rule := range ep.Computed {
		c.Computed = append(c.Computed, expressionRuleVM{
			Field: rule.Field, Expression: rule.Expression, Type: rule.Type,
			Params: phpParamMap(rule.Params), Key: rule.Field,
		})
	}
	for _, rule := range ep.Constraints {
		key := rule.Field
		if key == "" {
			key = "_invariant"
		}
		c.Constraints = append(c.Constraints, expressionRuleVM{
			Field: rule.Field, Expression: rule.Expression, Type: rule.Type,
			Params: phpParamMap(rule.Params), Message: rule.Message, Key: key,
		})
	}
	if ep.Lifecycle != nil {
		c.Lifecycle = &lifecycleVM{
			Field: ep.Lifecycle.Field, Initial: ep.Lifecycle.Initial,
			Transitions: append([]tir.Transition(nil), ep.Lifecycle.Transitions...),
		}
	}
	if ep.Permissions != nil {
		c.Permissions = &permissionVM{
			OwnershipField:   ep.Permissions.OwnershipField,
			OwnershipActions: append([]string(nil), ep.Permissions.OwnershipActions...),
			Roles:            append([]tir.RoleGrant(nil), ep.Permissions.Roles...),
		}
	}
	if ep.MultiCompany != nil {
		c.MultiCompany = &multiCompanyVM{
			Partitioned:            ep.MultiCompany.Partitioned,
			SharedDefinition:       ep.MultiCompany.SharedDefinition,
			PrimaryPartitionColumn: ep.MultiCompany.PrimaryPartitionColumn,
			InjectOnCreate:         ep.MultiCompany.InjectOnCreate,
		}
	}
	c.HasAuthSubject = c.Permissions != nil || (c.MultiCompany != nil && c.MultiCompany.Partitioned)
	c.HasPartitionScope = c.MultiCompany != nil && c.MultiCompany.Partitioned
	for _, d := range ep.Derives {
		dv := deriveVM{
			Action: d.Action, TargetModel: d.TargetModel, TargetParameter: d.TargetParameter,
			TraceColumn: d.TraceColumn, AllowRederive: d.AllowRederive,
			SourceGateField: d.SourceGateField, SourceGateState: d.SourceGateState,
			SourceLineEntity: d.SourceLineEntity, TargetLineEntity: d.TargetLineEntity,
			LineParentFK: d.LineParentFK, SourceLineFK: d.SourceLineFKColumn,
			TargetInitialState: d.TargetInitialState, TargetOwnerField: d.TargetOwnerField,
			RederiveOnce:       d.AllowRederive == "once" || d.AllowRederive == "",
		}
		for _, sc := range d.CopyScalarColumns {
			dv.CopyScalars = append(dv.CopyScalars, copyScalarVM{
				Column: sc.TargetColumn, SourceColumn: sc.SourceColumn,
			})
		}
		for _, lf := range d.LineFieldColumns {
			dv.LineFieldMap = append(dv.LineFieldMap, lineFieldMapVM{
				SourceColumn: lf.SourceColumn, TargetColumn: lf.TargetColumn,
			})
		}
		if c.Permissions != nil {
			dv.RequireTargetCreate = true
		}
		if c.MultiCompany != nil && c.MultiCompany.InjectOnCreate {
			dv.CopyPartitionColumn = c.MultiCompany.PrimaryPartitionColumn
		}
		c.Derives = append(c.Derives, dv)
	}
	c.HasDerive = len(c.Derives) > 0
	if c.HasDerive {
		seen := map[string]bool{c.Model: true}
		for _, d := range c.Derives {
			for _, name := range []string{d.TargetModel, d.SourceLineEntity, d.TargetLineEntity} {
				if name != "" && !seen[name] {
					seen[name] = true
					c.DeriveImports = append(c.DeriveImports, name)
				}
			}
		}
	}
	for _, h := range ep.TransitionHooks {
		c.TransitionHooks = append(c.TransitionHooks, transitionHookVM{
			Action: h.Action, Kind: h.Kind, RefColumn: h.RefColumn,
			TargetEntity: h.TargetEntity, TargetField: h.TargetField, AmountColumn: h.AmountColumn,
		})
	}
	c.HasRules = len(c.Computed) != 0 || len(c.Constraints) != 0
	c.HasValidationException = c.HasRules || c.Lifecycle != nil || c.HasDerive
	for _, a := range ep.Actions {
		switch a {
		case "list":
			c.HasList = true
		case "create":
			c.HasCreate = true
		case "get":
			c.HasGet = true
		case "update":
			c.HasUpdate = true
		case "delete":
			c.HasDelete = true
		}
	}
	// FieldMaps translate logical (BIR) field names to physical columns on
	// create/update input. Base set comes from the resource fields projected
	// from the form surface (res.Fields); a second pass then covers reference
	// relations that the validation write set (ep.Validation.Create) accepts
	// but FormFields omits — e.g. the master parent of a master-detail line,
	// which the caller supplies rather than picks in a form. Without it,
	// validated input for such fields can never reach its column and the
	// insert dies on a NOT NULL violation (write-surface self-consistency).
	writable := map[string]bool{}
	for _, fc := range ep.Validation.Create {
		writable[fc.Field] = true
	}
	mapped := map[string]bool{}
	for _, f := range res.Fields {
		if f.Name != f.Column {
			c.FieldMaps = append(c.FieldMaps, fieldMap{From: f.Name, To: f.Column})
			mapped[f.Name] = true
		}
		if f.Name == ep.Search {
			c.SearchCol = f.Column
			c.HasSearch = true
		}
		if !f.Computed {
			if colType := fieldColType(f); colType != "" {
				c.Columns = append(c.Columns, fieldColVM{Name: f.Name, Column: f.Column, Type: colType})
			}
		}
	}
	for _, rel := range res.Relations {
		if rel.Kind != "reference" || rel.Name == rel.FK || !writable[rel.Name] || mapped[rel.Name] {
			continue
		}
		c.FieldMaps = append(c.FieldMaps, fieldMap{From: rel.Name, To: rel.FK})
		mapped[rel.Name] = true
	}
	// A declared search column the response shape does not carry is a
	// promise the generated controller never kept. It is reported, never
	// dropped in silence (G4): the whitelist must either resolve or the
	// build fails.
	for _, sf := range ep.SearchFields {
		f, ok := findResField(res, sf)
		if !ok {
			return c, fmt.Errorf("endpoint %s declares search field %q which the entity %q response shape does not carry", ep.Path, sf, ep.Resource)
		}
		c.SearchFields = append(c.SearchFields, f.Column)
	}
	if len(c.SearchFields) == 0 && c.SearchCol != "" {
		c.SearchFields = []string{c.SearchCol}
	}
	c.HasSearch = len(c.SearchFields) > 0
	c.FilterableMap = phpAssocMap(pairsOf(c.Columns))
	c.SortableMap = phpAssocMap(pairsOf(c.Columns))
	return c, nil
}

// pairsOf flattens typed columns to logical=>physical pairs.
func pairsOf(cols []fieldColVM) [][2]string {
	pairs := make([][2]string, 0, len(cols))
	for _, col := range cols {
		pairs = append(pairs, [2]string{col.Name, col.Column})
	}
	return pairs
}

// phpAssocMap renders an ordered literal "'a' => 'b', 'c' => 'd'" with stable
// ordering for deterministic output.
func phpAssocMap(pairs [][2]string) string {
	if len(pairs) == 0 {
		return ""
	}
	sorted := make([][2]string, len(pairs))
	copy(sorted, pairs)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i][0] < sorted[j][0] })
	var sb strings.Builder
	for i, p := range sorted {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString("'")
		sb.WriteString(p[0])
		sb.WriteString("' => '")
		sb.WriteString(p[1])
		sb.WriteString("'")
	}
	return sb.String()
}

// fieldColType maps a TIR resource field type to its list query semantics.
// Non-filterable/sortable field types return "".
func fieldColType(f tir.ResourceField) string {
	switch f.Type {
	case "string", "enum", "reference", "integer", "boolean":
		return f.Type
	case "id":
		return ""
	default:
		return f.Type
	}
}

func findResField(r tir.Resource, name string) (tir.ResourceField, bool) {
	for _, f := range r.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return tir.ResourceField{}, false
}

func toFormRequest(ep tir.Endpoint, action string, fields []tir.FieldConstraints) formRequestVM {
	prefix := "Store"
	if action == "update" {
		prefix = "Update"
	}
	return formRequestVM{
		Name:   prefix + ep.Resource + "Request",
		Entity: ep.Resource,
		Action: action,
	}
}

// phpRoundingExpr renders the PHP expression narrowing a scaled decimal to an
// integer under one rounding mode, given the already-multiplied value.
//
// The seven modes name semantics only; this is where a PHP target binds them to
// its own facilities. All of these were measured on PHP 8.4 (see the batch 2
// report); the three round() modes are the native ones, and the remaining four
// are expressed with floor/ceil because PHP has no single primitive for them.
//
//	toward_zero  (int) cast — verified to truncate toward zero on both signs.
//	floor/ceil   direct primitives.
//	away_from_zero has no primitive; sign-selecting floor/ceil reproduces it
//	              (floor for negatives, ceil for positives).
func phpRoundingExpr(mode, scaled string) string {
	switch mode {
	case "half_up":
		return fmt.Sprintf("(int) round(%s, 0, PHP_ROUND_HALF_UP)", scaled)
	case "half_even":
		return fmt.Sprintf("(int) round(%s, 0, PHP_ROUND_HALF_EVEN)", scaled)
	case "half_down":
		return fmt.Sprintf("(int) round(%s, 0, PHP_ROUND_HALF_DOWN)", scaled)
	case "toward_zero":
		return fmt.Sprintf("(int) %s", scaled)
	case "away_from_zero":
		return fmt.Sprintf("(int) (%s < 0 ? floor(%s) : ceil(%s))", scaled, scaled, scaled)
	case "floor":
		return fmt.Sprintf("(int) floor(%s)", scaled)
	case "ceiling":
		return fmt.Sprintf("(int) ceil(%s)", scaled)
	default:
		// Unreachable: LoadManifest rejects any other value before rendering.
		// Failing loudly beats silently emitting a truncating cast.
		return fmt.Sprintf("(int) round(%s, 0, PHP_ROUND_HALF_UP) /* unknown rounding %q */", scaled, mode)
	}
}

// narrowingCasts builds the per-field narrowing casts for one FormRequest.
// A scale of 0 needs no multiplication, so the expression reads as a plain cast
// rather than a multiply by 1.
func narrowingCasts(fields []tir.FieldConstraints, rounding string) []narrowingVM {
	var out []narrowingVM
	for _, fc := range fields {
		if fc.Numeric == nil {
			continue
		}
		scaled := fmt.Sprintf("((float) $this->input('%s'))", fc.Field)
		if fc.Numeric.Scale != 0 {
			scaled = fmt.Sprintf("(%s * %d)", scaled, pow10(fc.Numeric.Scale))
		}
		out = append(out, narrowingVM{
			Field: fc.Field,
			Scale: fc.Numeric.Scale,
			Expr:  phpRoundingExpr(rounding, scaled),
		})
	}
	return out
}

func pow10(n int) int {
	out := 1
	for i := 0; i < n; i++ {
		out *= 10
	}
	return out
}

func toAPIResource(r tir.Resource) apiResourceVM {
	out := apiResourceVM{Name: r.Name + "Resource"}
	for _, f := range r.Fields {
		out.Fields = append(out.Fields, apiResourceFieldVM{JSON: f.Name, Attr: f.Column})
	}
	for _, fa := range r.FieldAuthorizations {
		out.FieldAuthorizations = append(out.FieldAuthorizations, apiResourceAuthzVM{
			Field:      fa.Field,
			ReadableBy: phpStrList(fa.ReadableBy),
		})
	}
	return out
}

// phpStrList renders a role list as a PHP array literal. Values go through
// phpStr because a role name reaches here from a document, and an unescaped
// quote in it would close the literal and become code. quoteList is not reused
// because it does not escape.
func phpStrList(items []string) string {
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = "'" + phpStr(s) + "'"
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

func hasAction(actions []string, want string) bool {
	for _, a := range actions {
		if a == want {
			return true
		}
	}
	return false
}

func findModelVM(vm *viewModel, name string) *modelVM {
	for i := range vm.Models {
		if vm.Models[i].Name == name {
			return &vm.Models[i]
		}
	}
	return nil
}

func columnTypes(cols []migColumn) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = c.Type
	}
	return out
}

func constraintKinds(fields []tir.FieldConstraints) []string {
	var out []string
	seen := map[string]bool{}
	for _, f := range fields {
		for _, c := range f.Constraints {
			if !seen[c.Kind] {
				seen[c.Kind] = true
				out = append(out, c.Kind)
			}
		}
	}
	return out
}
