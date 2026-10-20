package lower

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// lowerEntity lowers one schema-emitting entity: the storage columns (the
// migration / model carrier), the response shape (the api_resource carrier),
// the catalog metadata and the soft-delete policy.
func (l *lowering) lowerEntity(ec *capir.EntityCapabilities, in *capir.EntityInput, authz *entityAuthz) (tir.Entity, error) {
	out := tir.Entity{
		Name:   ec.Entity,
		Label:  entityLabel(l.cap, ec.Entity),
		Table:  naming.TableName(ec.Entity),
		Fields: make([]tir.Field, 0, len(in.Fields)+3),
	}

	// The surrogate id and the timestamps are recipe-injected system columns:
	// no BIR field declares them, every v1 table and resource shape carries
	// them (v1 lower.go's table/resource builders).
	out.Fields = append(out.Fields, tir.Field{
		Name: "id", Column: "id", Type: "id", System: true,
	})

	trimmed := map[string]bool{}
	for k := range authz.Cropped {
		trimmed[k] = true
	}
	for i := range in.Fields {
		f := &in.Fields[i]
		// The visibility tiers trim the read closures (S3-0-decisions §3.3):
		// a write_only / sensitive field never reaches a response key, and
		// the trim is recorded so absence is checkable. The storage column is
		// untouched — neither tier changes the schema. Authorization-cropped
		// fields join the same trim set (S3a-3).
		if f.WriteOnly || f.Sensitive {
			trimmed[f.Name] = true
		}
		out.Fields = append(out.Fields, l.storageFields(f, authz)...)
	}
	out.Fields = append(out.Fields,
		tir.Field{Name: "created_at", Column: "created_at", Type: "timestamp", System: true},
		tir.Field{Name: "updated_at", Column: "updated_at", Type: "timestamp", System: true},
	)

	if ec.DeleteSemantics == "soft_delete" {
		out.SoftDelete = true
		out.DeletedAtColumn = "deleted_at"
	}

	// The optimistic-lock gate is declared independently of the delete
	// policy (CapIR OptimisticLock + OptimisticLockField): it names the
	// version field the backend compares on update. The pattern layer
	// conjoins the CEL guard, but the guard string does not tell a target
	// reading this IR which column to compare, so the carrier states it.
	if ec.OptimisticLock {
		out.OptimisticLock = true
		out.OptimisticLockField = ec.OptimisticLockField
	}

	if ec.HasTree {
		out.Tree = l.tree(ec)
	}

	// A declared unique scalar field requires a physical unique constraint
	// (BIR §3.1 / L2-FTS-008). The constraint is a storage fact: a read
	// surface crop (authz.Cropped) trims the response key set, never the
	// schema, so cropped fields keep their constraint. `unique` is gated to
	// the scalar closed set upstream (internal/bir validate.go), so the
	// lowering does not re-derive that rule here.
	unique := map[string]bool{}
	for i := range in.Fields {
		f := &in.Fields[i]
		if !f.Unique {
			continue
		}
		col := columnFor(f)
		out.Indexes = append(out.Indexes, tir.Index{Columns: []string{col}, Unique: true})
		unique[col] = true
	}

	// The keyword-search index, mirroring the v1 table builder
	// (internal/pass lower.go buildTable): one secondary index on the list
	// page's *singular* search column — v1 indexes `page.Search`, never the
	// plural `page.SearchFields`. The column is dropped when it is cropped
	// from every response, exactly as the endpoint's Search is filtered, and
	// no index is emitted when the entity declares no list search field.
	// A column that already carries the unique constraint above needs no
	// second plain index: the unique index serves the same lookups.
	if search, _ := listSearch(ec); search != "" && !authz.Cropped[search] {
		if f := l.field(in, search); f != nil {
			if col := columnFor(f); !unique[col] {
				out.Indexes = append(out.Indexes, tir.Index{Columns: []string{col}})
			}
		}
	}

	shape, err := l.readShape(ec, in, trimmed, authz, l.dp[ec.Entity])
	if err != nil {
		return tir.Entity{}, err
	}
	out.ReadShape = shape

	if ec.CatalogRole != "" {
		meta := &tir.CatalogMeta{
			Role:          ec.CatalogRole,
			DisplayField:  ec.DisplayField,
			SentinelField: ec.SentinelField,
			SortField:     ec.SortField,
			AllowInactive: ec.AllowInactive,
			CodeField:     ec.CodeField,
		}
		if f := l.field(in, ec.DisplayField); f != nil {
			meta.DisplayColumn = columnFor(f)
		}
		out.Catalog = meta
	}

	return out, nil
}

// readShape produces the response key set by joining the DP's L2 key list
// (single source, S3c) against the physical key facts the input contract
// resolves. The DP owns which keys exist and in what order — the form
// baseline, the managed second pass, the page columns' consumption, the
// catalog structural keys all aggregate there; the lowering owns what each
// key physically is (column, type, computed expression) and never decides
// membership. A DP key the contract cannot resolve, or a trim record the two
// halves disagree about, is an error — the drift such a mismatch hides is
// exactly what the single-source rule exists to prevent.
func (l *lowering) readShape(ec *capir.EntityCapabilities, in *capir.EntityInput, trimmed map[string]bool, authz *entityAuthz, dp *projection.EntityProjection) (tir.ReadShape, error) {
	if dp == nil {
		return tir.ReadShape{}, fmt.Errorf("lower: entity %q has no data-projection entry; the DP must derive every schema entity's read contract before lowering", ec.Entity)
	}
	// The physical index: every untrimmed field's wire keys plus the system
	// keys. Membership is the DP's decision; this index only answers "what
	// column, what type" for a key the DP named.
	byName := map[string]tir.ReadKey{
		"id":         {Name: "id", Column: "id", Type: "id"},
		"created_at": {Name: "created_at", Column: "created_at", Type: "timestamp"},
		"updated_at": {Name: "updated_at", Column: "updated_at", Type: "timestamp"},
	}
	for i := range in.Fields {
		f := &in.Fields[i]
		if trimmed[f.Name] {
			continue
		}
		for _, k := range responseKeys(f) {
			byName[k.Name] = k
		}
	}

	joined := make([]tir.ReadKey, 0, len(dp.ListKeys))
	for _, name := range dp.ListKeys {
		k, ok := byName[name]
		if !ok {
			return tir.ReadShape{}, fmt.Errorf("lower: entity %q: DP read key %q is not derivable from the input contract", ec.Entity, name)
		}
		joined = append(joined, k)
	}

	// The entity read (GetKeys) joins the DP's OWN GetKeys, not the list key
	// set. The two were the same key list while the L2 contract was the
	// baseline — S1 recorded that as "GetKeys ≡ ListKeys" — but a PS-driven
	// derivation splits them for the first time: the list read carries the list
	// views' grants plus catalogue lookups, while the entity read carries only
	// the EDIT forms' grants (a create form writes and does not prefill). An
	// edit form may therefore grant a field no list view granted, and aliasing
	// GetKeys to the list set silently dropped it from the entity read — which
	// the wire contract and the renderer then refuse as a key with no physical
	// fact. Both key sets come from the DP, which owns membership; this joins
	// each against the same physical index rather than deriving one from the
	// other.
	joinedGet := make([]tir.ReadKey, 0, len(dp.GetKeys))
	for _, name := range dp.GetKeys {
		k, ok := byName[name]
		if !ok {
			return tir.ReadShape{}, fmt.Errorf("lower: entity %q: DP get key %q is not derivable from the input contract", ec.Entity, name)
		}
		joinedGet = append(joinedGet, k)
	}

	authTrimmed := projection.AuthTrimmedForEntity(trimmed, dp.FieldAuthorizations)
	if !equalStrings(authTrimmed, dp.AuthTrimmed) {
		return tir.ReadShape{}, fmt.Errorf("lower: entity %q: the DP auth trim record (%v) disagrees with the lowering classification (%v)", ec.Entity, dp.AuthTrimmed, authTrimmed)
	}

	return tir.ReadShape{
		ListKeys:            joined,
		GetKeys:             joinedGet,
		AuthTrimmed:         dp.AuthTrimmed,
		FieldAuthorizations: expandedAuthorizations(in, authz.RuntimeFields),
	}, nil
}

// equalStrings compares two string slices as sets in order (both are sorted).
func equalStrings(a, b []string) bool {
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

func (l *lowering) lowerField(f *capir.InputField, authz *entityAuthz) tir.Field {
	out := tir.Field{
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
		Locales:   append([]string(nil), f.Locales...),
		Fallback:  f.Fallback,
		WriteOnly: f.WriteOnly,
		Sensitive: f.Sensitive,
	}
	// The field-level authorization dimensions (S3a-3): the write role set
	// (for restricted and writable-only fields alike) and the declared
	// mask/export/search/when facets ride the storage field.
	if roles := authz.writableOnly[f.Name]; len(roles) != 0 {
		out.WritableBy = roles
	}
	if g := authz.grantsByName[f.Name]; g != nil {
		if len(g.WritableBy) != 0 {
			out.WritableBy = append([]string(nil), g.WritableBy...)
		}
		if g.Mask != nil {
			m := &tir.MaskPolicy{Default: g.Mask.Default}
			for _, r := range g.Mask.Rules {
				mr := tir.MaskRule{
					Roles:    append([]string(nil), r.Roles...),
					Strategy: r.Strategy,
				}
				if r.Reveal != nil {
					mr.Reveal = &tir.Reveal{Mode: r.Reveal.Mode, Count: r.Reveal.Count}
				}
				m.Rules = append(m.Rules, mr)
			}
			out.Mask = m
		}
		out.Exportable = g.Exportable
		if g.Searchable != nil {
			out.Searchable = &tir.SearchablePolicy{Exact: g.Searchable.Exact, Fuzzy: g.Searchable.Fuzzy}
		}
		for _, w := range g.WhenOverrides {
			out.WhenOverrides = append(out.WhenOverrides, tir.WhenOverride{
				States:     append([]string(nil), w.States...),
				ReadableBy: append([]string(nil), w.ReadableBy...),
				WritableBy: append([]string(nil), w.WritableBy...),
			})
		}
	}
	if f.Type == "reference" && f.Reference != nil {
		ref := f.Reference
		out.Ref = &tir.Ref{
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
					out.Display = &tir.Display{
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
