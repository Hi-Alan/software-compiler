// Package lower is the v2 lowering (S3a): it turns the Capability IR — the
// input contract plus the capability sections — into the v2 Target IR
// (internal/tir2). It is the sc-mini lowering design re-grounded on the parent
// project's input contract (S3-0 report §7.1.2): where v1's internal/pass
// lower reads the Business IR directly, this package reads only the CapIR
// document. The hard architectural gate (task S3a constraint 3, S3a-0 §2.1
// decision B) is that this package must never depend on internal/bir or
// internal/projection/wire; the v2 goldens and `go list -deps` verify it.
//
// Inputs (task S3a constraint 3): capir.Document only, for this batch. The DP
// (L1–L3) and PS inputs join in later batches; their absence is registered as
// explicit pending entries on the produced IR, never as silent omission.
//
// Physical names: table / column / FK names are derived here from the
// cross-target naming conventions (internal/naming) — the same conventions v1's
// Enrichment applies. They are structural facts once derived, which is why
// tir2 carries them while CapIR must not (S3-0 §7.1.2 hard constraint).
//
// Batch scope (S3-0 §7.4.3, S3a-2 row): crud, lookup, lifecycle — completed
// with the terminal-state deny guard and the field-rule write narrowing
// (GAP-006's v2 closure) — the soft-delete part of crud-behaviors, and the
// relation batch: master-detail (parent/line-order projections, the
// cascade/restrict delete policy) and tree (the self hierarchy and its
// delete policy). Products the tir2 output carries: migration / model /
// form_request / api_resource / controller / routes / policy /
// current_subject (marker) / soft_delete / the nine frontend field controls'
// facts / the pagination envelope. Anything else an input declares is listed
// in Pending.
package lower

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// batchPatterns lists the patterns whose capabilities this batch lowers.
// Anything an entity declares beyond this set (plus the per-facility gaps
// tracked below) lands in Pending.
var batchPatterns = map[string]bool{
	"crud":           true,
	"lookup":         true,
	"lifecycle":      true,
	"crud-behaviors": true,
	"master-detail":  true,
	"tree":           true,
}

// Lower turns one CapIR document into the v2 backend and frontend Target IRs.
// The document must carry its input contract (capir.Document.InputContract);
// the v2 pipeline builds it before lowering, and a missing contract is an
// error rather than a silent re-derivation — the contract is the only
// sanctioned field/relation source (S3-0 §7.1.2).
func Lower(cap *capir.Document) (*tir2.Backend, *tir2.Frontend, error) {
	if cap == nil {
		return nil, nil, fmt.Errorf("lower: capability IR is required")
	}
	if cap.InputContract == nil {
		return nil, nil, fmt.Errorf("lower: capability IR carries no input contract; the v2 pipeline must build it (pass.BuildInputContract) before lowering")
	}

	l := &lowering{
		cap:    cap,
		byName: contractByName(cap.InputContract),
		pend:   map[string]bool{},
	}

	backend := &tir2.Backend{
		App:      tir2.App{Name: cap.App.Name, Title: cap.App.Title},
		Entities: make([]tir2.Entity, 0, len(cap.Entities)),
	}
	frontend := &tir2.Frontend{
		App: tir2.App{Name: cap.App.Name, Title: cap.App.Title},
	}

	for i := range cap.Entities {
		ec := &cap.Entities[i]
		in := l.byName[ec.Entity]
		if in == nil {
			return nil, nil, fmt.Errorf("lower: capability IR entity %q has no input-contract entry", ec.Entity)
		}
		if err := validateRelationFacts(ec.Entity, in); err != nil {
			return nil, nil, err
		}
		l.collectPending(ec)
		if ec.EmitSchema {
			backend.Entities = append(backend.Entities, l.lowerEntity(ec, in))
		}
		backend.Endpoints = append(backend.Endpoints, l.lowerEndpoint(ec, in)...)
		l.lowerRelations(ec, in)
		if lc := ec.Lifecycle; lc != nil {
			backend.Transitions = append(backend.Transitions, lowerTransition(ec.Entity, lc))
		}
		lowerFrontend(l, frontend, ec, in)
	}

	backend.Relations = l.relations
	backend.Pending = pendingList(l.pend)
	frontend.Pending = pendingList(l.pend)
	// The PS overlay stages are frontend-side pending: the v2 pipeline does
	// not consume the Presentation Spec yet, and no v1-equivalent frontend
	// fact that depends on it is claimed.
	frontend.Pending = append(frontend.Pending, "ps:overlay", "ps:interaction")
	sort.Strings(frontend.Pending)

	return backend, frontend, nil
}

type lowering struct {
	cap       *capir.Document
	byName    map[string]*capir.EntityInput
	relations []tir2.Relation
	pend      map[string]bool
}

func contractByName(in *capir.InputContract) map[string]*capir.EntityInput {
	out := make(map[string]*capir.EntityInput, len(in.Entities))
	for i := range in.Entities {
		out[in.Entities[i].Entity] = &in.Entities[i]
	}
	return out
}

// The relation-fact closed sets (RFC-0005 strength, the on_delete clause set).
// The declaration surface (bir validate) checks strength/on_delete pair
// legality but not closed-set membership — an unknown strength reaches the
// contract verbatim — so the lowering enforces membership itself: the v2
// artifacts must never carry a strength or delete clause outside these sets
// (README §4 discipline 5, negative half; reported as a front-half gap).
var (
	strengthClosedSet = map[string]bool{"lookup": true, "master_detail": true}
	onDeleteClosedSet = map[string]bool{"": true, "restrict": true, "set_null": true, "cascade": true}
)

// validateRelationFacts rejects relation facts outside their closed sets
// (KERN-008: the relation member is unsupported). Runs before any lowering,
// so a bad declaration fails the v2 pipeline instead of flowing into the
// artifacts.
func validateRelationFacts(entity string, in *capir.EntityInput) error {
	for _, r := range in.Relations {
		if !strengthClosedSet[r.Strength] {
			return fmt.Errorf("lower: entity %q relation %q declares strength %q outside the closed set (lookup|master_detail) (KERN-008)",
				entity, r.Name, r.Strength)
		}
		if !onDeleteClosedSet[r.OnDelete] {
			return fmt.Errorf("lower: entity %q relation %q declares on_delete %q outside the closed set (restrict|set_null|cascade) (KERN-008)",
				entity, r.Name, r.OnDelete)
		}
	}
	for _, f := range in.Fields {
		if f.Type != "reference" || f.Reference == nil {
			continue
		}
		if !strengthClosedSet[f.Reference.Strength] {
			return fmt.Errorf("lower: entity %q field %q declares strength %q outside the closed set (lookup|master_detail) (KERN-008)",
				entity, f.Name, f.Reference.Strength)
		}
		if !onDeleteClosedSet[f.Reference.OnDelete] {
			return fmt.Errorf("lower: entity %q field %q declares on_delete %q outside the closed set (restrict|set_null|cascade) (KERN-008)",
				entity, f.Name, f.Reference.OnDelete)
		}
	}
	return nil
}

// collectPending registers the capabilities this entity declares that the
// batch does not lower.
func (l *lowering) collectPending(ec *capir.EntityCapabilities) {
	for _, p := range ec.Patterns {
		if !batchPatterns[p] {
			l.pend["pattern:"+p] = true
		}
	}
	if ec.DeleteSemantics == "soft_delete" && (ec.OptimisticLock || len(ec.SystemFields) != 0) {
		if ec.OptimisticLock {
			l.pend["crud-behaviors:optimistic_lock"] = true
		}
		if len(ec.SystemFields) != 0 {
			l.pend["crud-behaviors:system_fields"] = true
		}
	}
	if lc := ec.Lifecycle; lc != nil {
		// Terminal rejection and field rules are S3a-2 semantics: the guard
		// and the state rules are projected, so they no longer pend. The CEL
		// transition guards remain pending (single-runtime rules, D1).
		for _, tr := range lc.Transitions {
			if tr.Guard != "" {
				l.pend["lifecycle:transition-guards"] = true
				break
			}
		}
	}
	if len(ec.FieldGrants) != 0 {
		l.pend["pattern:field-security"] = true
	}
	// DP stages this batch does not consume: L1 write projections / L2
	// read shapes (read shape derives from the contract instead) / L3
	// request limiting / L4 wire.
	l.pend["dp:l1"] = true
	l.pend["dp:l2"] = true
	l.pend["dp:l3"] = true
	l.pend["dp:l4"] = true
}

func pendingList(pend map[string]bool) []string {
	out := make([]string, 0, len(pend))
	for p := range pend {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// columnFor derives the physical column of a logical field: reference fields
// are their foreign key column (naming.FKName of the target), everything else
// keeps the declared name (v1 Enrichment rule, unchanged).
func columnFor(f *capir.InputField) string {
	if f.Type == "reference" && f.Reference != nil {
		return naming.FKName(f.Reference.Target)
	}
	return f.Name
}

// lowerEntity lowers one schema-emitting entity: the storage columns (the
// migration / model carrier), the response shape (the api_resource carrier),
// the catalog metadata and the soft-delete policy.
func (l *lowering) lowerEntity(ec *capir.EntityCapabilities, in *capir.EntityInput) tir2.Entity {
	out := tir2.Entity{
		Name:   ec.Entity,
		Label:  entityLabel(l.cap, ec.Entity),
		Table:  naming.TableName(ec.Entity),
		Fields: make([]tir2.Field, 0, len(in.Fields)+3),
	}

	// The surrogate id and the timestamps are recipe-injected system columns:
	// no BIR field declares them, every v1 table and resource shape carries
	// them (v1 lower.go's table/resource builders).
	out.Fields = append(out.Fields, tir2.Field{
		Name: "id", Column: "id", Type: "id", System: true,
	})

	trimmed := map[string]bool{}
	for i := range in.Fields {
		f := &in.Fields[i]
		// The visibility tiers trim the read closures (S3-0-decisions §3.3):
		// a write_only / sensitive field never reaches a response key, and
		// the trim is recorded so absence is checkable. The storage column is
		// untouched — neither tier changes the schema.
		if f.WriteOnly || f.Sensitive {
			trimmed[f.Name] = true
		}
		out.Fields = append(out.Fields, l.lowerField(f))
	}
	out.Fields = append(out.Fields,
		tir2.Field{Name: "created_at", Column: "created_at", Type: "timestamp", System: true},
		tir2.Field{Name: "updated_at", Column: "updated_at", Type: "timestamp", System: true},
	)

	if ec.DeleteSemantics == "soft_delete" {
		out.SoftDelete = true
		out.DeletedAtColumn = "deleted_at"
	}

	if ec.HasTree {
		out.Tree = l.tree(ec)
	}

	out.ReadShape = l.readShape(ec, in, trimmed)

	if ec.CatalogRole != "" {
		meta := &tir2.CatalogMeta{
			Role:          ec.CatalogRole,
			DisplayField:  ec.DisplayField,
			SentinelField: ec.SentinelField,
			SortField:     ec.SortField,
			AllowInactive: ec.AllowInactive,
		}
		if f := l.field(in, ec.DisplayField); f != nil {
			meta.DisplayColumn = columnFor(f)
		}
		out.Catalog = meta
	}

	return out
}

// readShape derives the response key set: id, the resolved form fields, the
// managed fields outside the form (computed / principal / enum / reference —
// the v1 buildResource second pass), and the timestamps. write_only /
// sensitive fields are trimmed and recorded in AuthTrimmed.
func (l *lowering) readShape(ec *capir.EntityCapabilities, in *capir.EntityInput, trimmed map[string]bool) tir2.ReadShape {
	keys := make([]tir2.ReadKey, 0, len(in.Fields)+3)
	add := func(f *capir.InputField) {
		if f == nil || trimmed[f.Name] {
			return
		}
		keys = append(keys, tir2.ReadKey{
			Name:       f.Name,
			Column:     columnFor(f),
			Type:       f.Type,
			Computed:   f.Computed != "",
			Expression: f.Computed,
		})
	}
	keys = append(keys, tir2.ReadKey{Name: "id", Column: "id", Type: "id"})

	added := map[string]bool{"id": true}
	// First pass: the resolved form fields, in resolution order.
	for _, name := range in.FormFields {
		f := l.field(in, name)
		if f == nil || added[f.Name] {
			continue
		}
		added[f.Name] = true
		add(f)
	}
	// Second pass (v1 buildResource): fields outside the form surface are
	// projected when they are managed (computed, principal), carry declared
	// state (enum), or are writable references the form omits.
	for i := range in.Fields {
		f := &in.Fields[i]
		if added[f.Name] {
			continue
		}
		if f.Computed == "" && f.Type != "principal" && f.Type != "enum" && f.Type != "reference" {
			continue
		}
		added[f.Name] = true
		add(f)
	}
	keys = append(keys,
		tir2.ReadKey{Name: "created_at", Column: "created_at", Type: "timestamp"},
		tir2.ReadKey{Name: "updated_at", Column: "updated_at", Type: "timestamp"},
	)

	authTrimmed := make([]string, 0, len(trimmed))
	for name := range trimmed {
		authTrimmed = append(authTrimmed, name)
	}
	sort.Strings(authTrimmed)

	return tir2.ReadShape{
		ListKeys:    keys,
		GetKeys:     append([]tir2.ReadKey(nil), keys...),
		AuthTrimmed: authTrimmed,
	}
}

func (l *lowering) lowerField(f *capir.InputField) tir2.Field {
	out := tir2.Field{
		Name:      f.Name,
		Column:    columnFor(f),
		Type:      f.Type,
		Label:     f.Label,
		Required:  f.Required,
		Unique:    f.Unique,
		Enum:      append([]string(nil), f.Values...),
		Scale:     f.Scale,
		Currency:  f.Currency,
		Unit:      f.Unit,
		WriteOnly: f.WriteOnly,
		Sensitive: f.Sensitive,
	}
	if f.Type == "reference" && f.Reference != nil {
		ref := f.Reference
		out.Ref = &tir2.Ref{
			Entity:      ref.Target,
			Table:       naming.TableName(ref.Target),
			Column:      naming.FKName(ref.Target),
			Strength:    ref.Strength,
			OnDelete:    ref.EffectiveOnDelete(),
			RevealField: ref.RevealField,
		}
		// The catalog display column: a joined label the backend exposes so
		// the client never resolves the foreign key itself. Only catalog
		// targets declare one (CapIR DisplayField); its physical column is
		// the display field's own column on the catalog table.
		if target := l.byName[ref.Target]; target != nil {
			if tec := l.capEntity(ref.Target); tec != nil && tec.CatalogRole != "" {
				if df := l.field(target, tec.DisplayField); df != nil {
					out.Display = &tir2.Display{
						Column:         columnFor(df),
						Source:         tec.DisplayField,
						SentinelColumn: tec.SentinelField,
					}
				}
			}
		}
	}
	return out
}

func (l *lowering) field(in *capir.EntityInput, name string) *capir.InputField {
	for i := range in.Fields {
		if in.Fields[i].Name == name {
			return &in.Fields[i]
		}
	}
	return nil
}

func (l *lowering) capEntity(name string) *capir.EntityCapabilities {
	for i := range l.cap.Entities {
		if l.cap.Entities[i].Entity == name {
			return &l.cap.Entities[i]
		}
	}
	return nil
}

func entityLabel(cap *capir.Document, name string) string {
	// The label is a BIR-declared fact that traveled into the pages; the
	// contract does not carry entity labels, so derive from the page label
	// (the crud pattern stamps the entity label on every page).
	for i := range cap.Entities {
		if cap.Entities[i].Entity != name {
			continue
		}
		for _, p := range cap.Entities[i].Pages {
			if p.Label != "" {
				return p.Label
			}
		}
	}
	return name
}

// lowerRelations flattens the declared relation table (collection edges plus
// reference fields) into the backend's resolved edge list, then overlays the
// pattern projections (S3a-2): master-detail's parent_field / line_order_field
// and delete policy, tree's self hierarchy. An explicit BIR on_delete still
// wins over a pattern projection (the v1 edgeOnDelete precedence); the pattern
// policy applies where the author declared none.
func (l *lowering) lowerRelations(ec *capir.EntityCapabilities, in *capir.EntityInput) {
	projected := make(map[string]*capir.EntityRelation, len(ec.Relations))
	for i := range ec.Relations {
		pr := &ec.Relations[i]
		projected[pr.Kind+"/"+pr.Name] = pr
	}
	// The tree host's hierarchy facts: the parent field the self collection
	// hangs from and the intermediate-node delete policy.
	treeParentField, treeDelete := "", ""
	for i := range ec.Relations {
		if ec.Relations[i].SelfTree {
			treeParentField = ec.Relations[i].ParentField
			treeDelete = ec.Relations[i].DeleteBehavior
		}
	}

	for _, r := range in.Relations {
		col := naming.FKName(in.Entity)
		if r.Kind == "reference" {
			col = naming.FKName(r.Target)
		}
		out := tir2.Relation{
			Name:     r.Name,
			From:     in.Entity,
			To:       r.Target,
			Column:   col,
			Kind:     r.Kind,
			Strength: r.Strength,
			OnDelete: r.EffectiveOnDelete(),
		}
		if pr := projected[r.Kind+"/"+r.Name]; pr != nil {
			out.ParentField = pr.ParentField
			out.LineOrderField = pr.LineOrderField
			out.SelfTree = pr.SelfTree
			out.DeleteBehavior = pr.DeleteBehavior
			if r.OnDelete == "" && pr.OnDelete != "" {
				out.OnDelete = pr.OnDelete
			}
		}
		// The tree parent self-reference carries the mapped FK clause of the
		// hierarchy's delete policy: restrict and cascade are database
		// expressible; reparent is runtime-only and leaves the FK clause at
		// the database default (DeleteBehavior carries the declared policy).
		if r.Kind == "reference" && r.Name == treeParentField && r.OnDelete == "" &&
			(treeDelete == "restrict" || treeDelete == "cascade") {
			out.OnDelete = treeDelete
		}
		l.relations = append(l.relations, out)
	}
}

// tree derives the entity's hierarchy carrier from the tree pattern's
// projection (S3a-2).
func (l *lowering) tree(ec *capir.EntityCapabilities) *tir2.Tree {
	out := &tir2.Tree{
		RootMode:         ec.RootMode,
		OnDeleteChildren: ec.OnDeleteChildren,
		MaxDepth:         ec.MaxDepth,
		QueryIntents:     append([]string(nil), ec.QueryIntents...),
	}
	for i := range ec.Relations {
		if ec.Relations[i].SelfTree {
			out.ParentField = ec.Relations[i].ParentField
			break
		}
	}
	return out
}

// lowerTransition lowers one entity's state machine. The machine facts ride
// from CapIR; the enforcement side lands on the serving endpoint — the
// terminal-state deny guard and the per-state write rules (lowerEndpoint).
func lowerTransition(entity string, lc *capir.Lifecycle) tir2.Transition {
	out := tir2.Transition{
		Entity:     entity,
		Field:      lc.Field,
		Initial:    lc.Initial,
		States:     append([]string(nil), lc.States...),
		Terminal:   append([]string(nil), lc.TerminalStates...),
		FieldRules: map[string]tir2.LifecycleStateFieldRules{},
	}
	if len(lc.FieldRules) != 0 {
		for state, rules := range lc.FieldRules {
			out.FieldRules[state] = tir2.LifecycleStateFieldRules{
				Editable: append([]string(nil), rules.Editable...),
				Required: append([]string(nil), rules.Required...),
			}
		}
	} else {
		out.FieldRules = nil
	}
	for _, tr := range lc.Transitions {
		out.Rules = append(out.Rules, tir2.TransitionRule{
			From: tr.From, To: tr.To, Action: tr.Action,
		})
	}
	return out
}
