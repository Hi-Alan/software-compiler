package lower

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// lowerEntity lowers one schema-emitting entity: the storage columns (the
// migration / model carrier), the response shape (the api_resource carrier),
// the catalog metadata and the soft-delete policy.
func (l *lowering) lowerEntity(ec *capir.EntityCapabilities, in *capir.EntityInput, authz *entityAuthz) (tir2.Entity, error) {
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

	shape, err := l.readShape(ec, in, trimmed, authz, l.dp[ec.Entity])
	if err != nil {
		return tir2.Entity{}, err
	}
	out.ReadShape = shape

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

	return out, nil
}

// readShape produces the response key set by joining the DP's L2 key list
// (single source, S3c) against the physical key facts the input contract
// resolves: id, the resolved form fields, the managed fields outside the form
// (computed / principal / enum / reference — the v1 buildResource second
// pass), and the timestamps. write_only / sensitive fields are trimmed and
// recorded in AuthTrimmed, and so are the authorization-cropped fields
// (S3a-3); the restricted fields that stay carry their runtime-filter role
// sets in FieldAuthorizations.
//
// The DP owns which keys exist and in what order; the lowering owns what each
// key physically is (column, type, computed expression). A DP key the
// contract cannot resolve, a count mismatch, or a trim record the two halves
// disagree about is an error — the drift such a mismatch hides is exactly
// what the single-source rule exists to prevent.
func (l *lowering) readShape(ec *capir.EntityCapabilities, in *capir.EntityInput, trimmed map[string]bool, authz *entityAuthz, dp *projection.EntityProjection) (tir2.ReadShape, error) {
	if dp == nil {
		return tir2.ReadShape{}, fmt.Errorf("lower: entity %q has no data-projection entry; the DP must derive every schema entity's read contract before lowering", ec.Entity)
	}
	keys := make([]tir2.ReadKey, 0, len(in.Fields)+3)
	add := func(f *capir.InputField) {
		if f == nil || trimmed[f.Name] {
			return
		}
		keys = append(keys, responseKeys(f)...)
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

	if len(dp.ListKeys) != len(keys) {
		return tir2.ReadShape{}, fmt.Errorf("lower: entity %q: the DP read contract carries %d keys but the input contract resolves %d — the two sources disagree", ec.Entity, len(dp.ListKeys), len(keys))
	}
	byName := make(map[string]tir2.ReadKey, len(keys))
	for _, k := range keys {
		byName[k.Name] = k
	}
	joined := make([]tir2.ReadKey, 0, len(dp.ListKeys))
	for _, name := range dp.ListKeys {
		k, ok := byName[name]
		if !ok {
			return tir2.ReadShape{}, fmt.Errorf("lower: entity %q: DP read key %q is not derivable from the input contract", ec.Entity, name)
		}
		joined = append(joined, k)
	}

	authTrimmed := make([]string, 0, len(trimmed))
	for name := range trimmed {
		authTrimmed = append(authTrimmed, name)
	}
	sort.Strings(authTrimmed)
	if !equalStrings(authTrimmed, dp.AuthTrimmed) {
		return tir2.ReadShape{}, fmt.Errorf("lower: entity %q: the DP auth trim record (%v) disagrees with the lowering classification (%v)", ec.Entity, dp.AuthTrimmed, authTrimmed)
	}

	return tir2.ReadShape{
		ListKeys:            joined,
		GetKeys:             append([]tir2.ReadKey(nil), joined...),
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

func (l *lowering) lowerField(f *capir.InputField, authz *entityAuthz) tir2.Field {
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
			m := &tir2.MaskPolicy{Default: g.Mask.Default}
			for _, r := range g.Mask.Rules {
				mr := tir2.MaskRule{
					Roles:    append([]string(nil), r.Roles...),
					Strategy: r.Strategy,
				}
				if r.Reveal != nil {
					mr.Reveal = &tir2.Reveal{Mode: r.Reveal.Mode, Count: r.Reveal.Count}
				}
				m.Rules = append(m.Rules, mr)
			}
			out.Mask = m
		}
		out.Exportable = g.Exportable
		if g.Searchable != nil {
			out.Searchable = &tir2.SearchablePolicy{Exact: g.Searchable.Exact, Fuzzy: g.Searchable.Fuzzy}
		}
		for _, w := range g.WhenOverrides {
			out.WhenOverrides = append(out.WhenOverrides, tir2.WhenOverride{
				States:     append([]string(nil), w.States...),
				ReadableBy: append([]string(nil), w.ReadableBy...),
				WritableBy: append([]string(nil), w.WritableBy...),
			})
		}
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
