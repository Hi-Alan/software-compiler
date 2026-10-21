// Package lower is the v2 lowering (S3a): it turns the Capability IR — the
// input contract plus the capability sections — into the v2 Target IR
// (internal/tir). It is the sc-mini lowering design re-grounded on the parent
// project's input contract (S3-0 report §7.1.2): where v1's internal/pass
// lower reads the Business IR directly, this package reads only the CapIR
// document and the Data Projection (S3c: the DP's L2 read contracts and L3
// request surfaces are derived once, by internal/projection, and consumed
// here — the lowering re-derives neither). The hard architectural gate (task
// S3a constraint 3, S3a-0 §2.1 decision B) is that this package must never
// depend on internal/bir or internal/projection/wire; the v2 goldens and
// `go list -deps` verify it.
//
// Inputs (task S3a constraint 3, extended by S3c and S4-B): the
// capir.Document plus the derived Data Projection. The DP's L4 wire contract
// joined in S3c and the reporting pattern (metrics/ranges/dimensions/
// breakdowns) in S4-B; their absence at an earlier stage is registered as
// explicit pending entries on the produced IR, never as silent omission.
//
// Physical names: table / column / FK names are derived here from the
// cross-target naming conventions (internal/naming) — the same conventions v1's
// Enrichment applies. They are structural facts once derived, which is why
// tir carries them while CapIR must not (S3-0 §7.1.2 hard constraint).
//
// Batch scope (S3-0 §7.4.3, S3a-2 row): crud, lookup, lifecycle — completed
// with the terminal-state deny guard and the field-rule write narrowing
// (GAP-006's v2 closure) — the soft-delete part of crud-behaviors, and the
// relation batch: master-detail (parent/line-order projections, the
// cascade/restrict delete policy) and tree (the self hierarchy and its
// delete policy). Products the tir output carries: migration / model /
// form_request / api_resource / controller / routes / policy /
// current_subject (marker) / soft_delete / the nine frontend field controls'
// facts / the pagination envelope. Anything else an input declares is listed
// in Pending.
package lower

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// batchPatterns lists the patterns whose capabilities this batch lowers.
// Anything an entity declares beyond this set (plus the per-facility gaps
// tracked below) lands in Pending.
var batchPatterns = map[string]bool{
	"document-flow":  true,
	"crud":           true,
	"lookup":         true,
	"lifecycle":      true,
	"crud-behaviors": true,
	"master-detail":  true,
	"tree":           true,
	// S3a-3: the authorization and partition face.
	"rbac":           true,
	"ownership":      true,
	"field-security": true,
	"org-scope":      true,
	"sharing":        true,
	"multi-company":  true,
	// S4-B: the reporting face (metrics / ranges / breakdowns).
	"reporting": true,
	// S5-B: the export half of import-export lowers (RFC-0019 §6); the
	// import half stays pending until its carrier batch.
	"import-export": true,
}

// Lower turns one CapIR document plus its Data Projection into the v2 backend
// and frontend Target IRs. The document must carry its input contract
// (capir.Document.InputContract) and the caller must have derived the DP
// (projection.DeriveV2) — the DP is the single source of the read key sets
// (L2) and the request surfaces (L3), and a missing projection is an error
// rather than a silent re-derivation: two derivations of one contract are how
// the shape and the request surface drift apart (S3c).
func Lower(cap *capir.Document, proj *projection.Projection) (*tir.Backend, *tir.Frontend, error) {
	if cap == nil {
		return nil, nil, fmt.Errorf("lower: capability IR is required")
	}
	if cap.InputContract == nil {
		return nil, nil, fmt.Errorf("lower: capability IR carries no input contract; the v2 pipeline must build it (pass.BuildInputContract) before lowering")
	}
	if proj == nil {
		return nil, nil, fmt.Errorf("lower: the data projection is required; the v2 pipeline must derive it (projection.DeriveV2) before lowering")
	}

	l := &lowering{
		cap:    cap,
		byName: contractByName(cap.InputContract),
		dp:     dpByName(proj),
		authz:  map[string]*entityAuthz{},
		pend:   map[string]bool{},
	}

	backend := &tir.Backend{
		App:      tir.App{Name: cap.App.Name, Title: cap.App.Title},
		Entities: make([]tir.Entity, 0, len(cap.Entities)),
	}
	frontend := &tir.Frontend{
		App: tir.App{Name: cap.App.Name, Title: cap.App.Title},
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
		// The entity's authorization context (S3a-3): the D1/D2 classification
		// of its field grants and its record-level row grants. One
		// classification per entity, consumed by the entity lowering, the
		// endpoint lowering (row grants, write-rejected validation fields)
		// and the page lowering (cropped columns/fields).
		authz, err := l.entityAuthz(ec, in)
		if err != nil {
			return nil, nil, err
		}
		l.authz[ec.Entity] = authz
		l.collectPending(ec)
		if ec.EmitSchema {
			entity, err := l.lowerEntity(ec, in, authz)
			if err != nil {
				return nil, nil, err
			}
			backend.Entities = append(backend.Entities, entity)
			// The reporting face lowers against the just-lowered storage
			// (S4-B): the metric table is the entity's own. A reporting host
			// without storage has no table to aggregate — explicit pending,
			// never silent absence.
			if ec.Reporting != nil {
				rep, err := l.lowerReporting(ec, in, entity.Table)
				if err != nil {
					return nil, nil, err
				}
				backend.Reporting = append(backend.Reporting, *rep)
			}
		} else if ec.Reporting != nil {
			l.pend["reporting:storage"] = true
		}
		endpoints, err := l.lowerEndpoint(ec, in, authz)
		if err != nil {
			return nil, nil, err
		}
		backend.Endpoints = append(backend.Endpoints, endpoints...)
		l.lowerRelations(ec, in)
		if lc := ec.Lifecycle; lc != nil {
			backend.Transitions = append(backend.Transitions, lowerTransition(ec.Entity, lc))
		}
		lowerFrontend(l, frontend, ec, in)
	}

	if err := l.lowerDocumentFlows(backend, frontend); err != nil {
		return nil, nil, err
	}
	backend.Relations = l.relations
	// The application-level Declared Service registry (S5-B, RFC-0019 §3).
	backend.Services = lowerServices(cap)
	backend.Pending = pendingList(l.pend)
	frontend.Pending = pendingList(l.pend)
	// The PS overlay stages are frontend-side pending. Every entry below is a
	// fact the PS states about how a page is PRESENTED, and none of them is a
	// fact about what the API returns — which is the half the R12 L2 wiring
	// (compile.runV2 → projection.DeriveV2FromPS) actually connects. That is
	// why this list is unchanged by that wiring, and the measurement behind
	// that claim is recorded below rather than asserted.
	//
	// The list is per-capability rather than one `ps:` entry because the
	// capabilities do not share a fix. Each name below was measured against a
	// PS-bearing input (conformance/extensions/presentation.x6/input, whose
	// spec declares a compose column, two emphasis overrides, a form group and
	// a form field order) compiled through the v2 pipeline; the value in
	// brackets is what the v2 frontend IR actually carries for that fact:
	//
	//   ps:overlay      — the pre-existing registration, kept.
	//   ps:interaction  — the pre-existing registration, kept.
	//
	// The entries removed by R50 slices A/B/C and R53 slice D, recorded so their
	// absence is a statement rather than a silent drop:
	//
	//   ps:label        — DROPPED. PageCol.Label exists and is now overwritten
	//                     from the view's ColSpec.Label by presentation.ProjectV2
	//                     (compile.runV2, after Lower). A PS that renames a
	//                     column now reaches frontend.ir.yaml.
	//   ps:form-order   — DROPPED. Page.Fields is reordered to the view's
	//                     EffectiveFormFields order by presentation.ProjectV2.
	//
	//   ps:emphasis     — DROPPED by R50 slice B. PageCol.Emphasis now exists
	//                     and is overwritten from the view's ColSpec.Emphasis by
	//                     presentation.ProjectV2, so a PS column emphasis
	//                     reaches frontend.ir.yaml (the target renders it as
	//                     the `em-<emphasis>` class).
	//
	//   ps:blocks       — DROPPED by R50 slice C. Page.Blocks now exists
	//                     (tir.PageBlock, same shape as v1's tir.PageBlock) and
	//                     presentation.ProjectV2 overwrites it from the view's
	//                     MaterializeBlocks (the same source v1's projectForm
	//                     used), so a PS field-group now reaches
	//                     frontend.ir.yaml.
	//
	//   ps:compose      — DROPPED by R53 slice D. PageCol now carries
	//                     Format/Parts/CellExpr (the same three fields and yaml
	//                     tags as v1's tir.PageCol) and presentation.ProjectV2
	//                     appends a compose column with cellExpr(cs.Format,
	//                     cs.Parts) — so a PS composed column reaches
	//                     frontend.ir.yaml with its format/parts/emphasis/
	//                     cell_expr. Its Parts are cross-checked against the
	//                     entity's fields (PRES-002, mirroring v1 spec.go:391-396)
	//                     and the DP derives its list-row keys from Parts
	//                     (wire.listRowFields, the same rule the L2 derivation
	//                     uses: a compose column grants its Parts, not its name);
	//                     both targets render the cell_expr as TDesign's `cell:`
	//                     function.
	//
	// 🔴 R12-L2-WIRING re-measured all seven after the wiring landed and
	// removed NONE, because none of them became wired. The evidence is the
	// frontend IR itself, not an inference from the code: compiling both
	// PS-bearing inputs in the tree (examples/crm and
	// conformance/extensions/presentation.x6/input) through the wired v2
	// pipeline leaves frontend.ir.yaml BYTE-IDENTICAL to the pre-wiring
	// golden on both. The wiring moved data.projection.yaml's L2 key sets and
	// the backend read shape that joins them; it moved no frontend byte. A
	// pending entry may only be dropped when the IR starts carrying the fact,
	// so all seven stood — until R50 slice A wired the label override and the
	// form order and re-measured those two against the same two inputs (x6's
	// `name` column label and both form page orders moved; crm's PS happens to
	// restate its BIR labels/order, so only the pending list moved there).
	// R50 slices B/C then re-measured emphasis and blocks the same way and
	// dropped those two, and R53 slice D did the same for compose: x6's
	// `identity` composed column (format/parts/emphasis/cell_expr) now reaches
	// frontend.ir.yaml, which is the measurement that retires this entry.
	//
	// ⚠️ None of these may be dropped from this list to make a golden match.
	// They are the only machine-readable statement that the PS projection is
	// unwired; removing one turns a registered gap into a silent absence,
	// which is the failure this project's closed-set tests exist to prevent.
	//
	// ⚠️ The backend IR must NOT carry these: they are frontend-side, and
	// internal/conformance/v2_conformance_golden_test.go asserts their absence
	// there.
	//
	// The backend's own PS-shaped gap — the L2 read shape being the input
	// contract baseline instead of the PS-granted union — was the one entry
	// this package deliberately did NOT register, because it is a Data
	// Projection semantic rather than a lowering capability (it is recorded in
	// gap.md as GAP-012). The R12 wiring closes it at the DP: runV2 now calls
	// DeriveV2FromPS when an input carries a presentation.yaml, so the L2 key
	// sets are the union of what the views grant, with the baseline kept as
	// the no-consumer / no-PS fallback. That closure is a DP fact and stays
	// out of this list; nothing here is discharged by it.
	frontend.Pending = append(frontend.Pending,
		"ps:interaction",
		"ps:overlay",
	)
	sort.Strings(frontend.Pending)

	return backend, frontend, nil
}

type lowering struct {
	cap       *capir.Document
	byName    map[string]*capir.EntityInput
	relations []tir.Relation
	// dp indexes the Data Projection's per-entity entries (S3c): the L2 read
	// key sets the read shape joins against and the L3 request surfaces the
	// endpoints carry. Never nil — Lower rejects a missing projection.
	dp map[string]*projection.EntityProjection
	// authz holds one classification per entity (S3a-3), keyed by entity
	// name; endpoint and page lowering read the same classification so the
	// read shape, the pages and the write contract cannot disagree about
	// which fields are cropped.
	authz map[string]*entityAuthz
	pend  map[string]bool
}

// dpByName indexes the DP's entity entries by entity name.
func dpByName(proj *projection.Projection) map[string]*projection.EntityProjection {
	out := make(map[string]*projection.EntityProjection, len(proj.Entities))
	for i := range proj.Entities {
		out[proj.Entities[i].Entity] = &proj.Entities[i]
	}
	return out
}

// entityAuthz is one entity's authorization classification (S3a-3):
//   - Cropped fields are out of every read surface (no declared role may read
//     them, or no role table exists to judge against) and, by the
//     write-rejection rule, out of the write contract's field list.
//   - RuntimeFields stay in the read shapes, filtered per subject by the
//     roles listed.
//   - WritableOnly are fields with a write-grant dimension but no read
//     restriction; their role sets ride the storage field.
//   - RowGrants are the record-level filters the endpoint serves under.
type entityAuthz struct {
	Cropped       map[string]bool
	RuntimeFields []tir.FieldAuthorization
	RowGrants     []tir.RowGrant
	// grantsByName indexes the raw field-level grants by field name for the
	// per-field dimension projection (mask/exportable/searchable/when).
	grantsByName map[string]*capir.FieldGrant
	// writableOnly are the fields carrying a write-grant dimension without a
	// read restriction, mapped to the role sets.
	writableOnly map[string][]string
}

func contractByName(in *capir.InputContract) map[string]*capir.EntityInput {
	out := make(map[string]*capir.EntityInput, len(in.Entities))
	for i := range in.Entities {
		out[in.Entities[i].Entity] = &in.Entities[i]
	}
	return out
}

// The relation-fact closed sets (RFC-0005 strength, the on_delete clause set).
// The declaration surface judges a BIR document's edges (bir
// validateEdgeVocabulary); the lowering's input is CapIR, which can also arrive
// from a pattern expansion, so it re-checks membership itself: the v2 artifacts
// must never carry a strength or delete clause outside these sets
// (README §4 discipline 5, negative half).
//
// The on_delete set is the four values BIR admits (spec/02-kernel.md §2.5.1
// KERN-REL-006: restrict|set_null|cascade|reparent). `reparent` is runtime-only
// on a self-reference — no FK clause is expressible — but it is legal
// declaration-surface vocabulary, so the back-half guard must not narrow it
// (impl-45; the projection side is the target's).
var (
	strengthClosedSet = map[string]bool{"lookup": true, "master_detail": true}
	onDeleteClosedSet = map[string]bool{"": true, "restrict": true, "set_null": true, "cascade": true, "reparent": true}
)

// validateRelationFacts rejects relation facts outside their closed sets
// (KERN-008: the relation member is unsupported). Runs before any lowering,
// so a bad declaration fails the v2 pipeline instead of flowing into the
// artifacts.
func validateRelationFacts(entity string, in *capir.EntityInput) error {
	for _, r := range in.Relations {
		if !strengthClosedSet[r.Strength] {
			return diagnostic.Failf("KERN-008", "lower: entity %q relation %q declares strength %q outside the closed set (lookup|master_detail)",
				entity, r.Name, r.Strength)
		}
		if !onDeleteClosedSet[r.OnDelete] {
			return diagnostic.Failf("KERN-008", "lower: entity %q relation %q declares on_delete %q outside the closed set (restrict|set_null|cascade|reparent)",
				entity, r.Name, r.OnDelete)
		}
	}
	for _, f := range in.Fields {
		if f.Type != "reference" || f.Reference == nil {
			continue
		}
		if !strengthClosedSet[f.Reference.Strength] {
			return diagnostic.Failf("KERN-008", "lower: entity %q field %q declares strength %q outside the closed set (lookup|master_detail)",
				entity, f.Name, f.Reference.Strength)
		}
		if !onDeleteClosedSet[f.Reference.OnDelete] {
			return diagnostic.Failf("KERN-008", "lower: entity %q field %q declares on_delete %q outside the closed set (restrict|set_null|cascade|reparent)",
				entity, f.Name, f.Reference.OnDelete)
		}
	}
	return nil
}

// collectPending registers the capabilities this entity declares that the
// batch does not lower.
func (l *lowering) collectPending(ec *capir.EntityCapabilities) {
	for _, p := range ec.Patterns {
		if p == "validation" {
			// The validation pattern is not one pending block (S3a-5 §4
			// item 2): its constraints are carried (v2 Endpoint.Constraints
			// consumes them and the form-request rules render), so the
			// pattern itself no longer pends. What pends is the legacy
			// five-expression family (is unique / => / matchesRegex —
			// pseudo-CEL left over on a rule that carries no structured
			// predicate). The pattern now emits the structured form
			// (CONF-REL-04), so a declaration with no legacy expressions
			// pends nothing here.
			if hasLegacyValidationExpressions(ec.Constraints) {
				l.pend["validation:legacy-expressions"] = true
			}
			continue
		}
		if !batchPatterns[p] {
			l.pend["pattern:"+p] = true
		}
	}
	// The two crud-behaviors capabilities are gated on their own declarations,
	// not on the delete policy. OptimisticLock is carried on the entity IR
	// (OptimisticLock/OptimisticLockField, lowerEntity) and SystemFields stays
	// a CapIR declaration, but neither has a runtime consumer: no target emits
	// a compare-and-swap update, and no target attributes created_by/
	// updated_by (the lowering always emits created_at/updated_at columns and
	// never the attribution pair). Gating the pending entry on soft_delete made
	// the gap invisible exactly where it was most likely — a host declaring
	// optimistic_lock with hard_delete used to compile with no pending entry at
	// all, so a completion claim could not see the missing behavior.
	if ec.OptimisticLock {
		l.pend["crud-behaviors:optimistic_lock"] = true
	}
	if len(ec.SystemFields) != 0 {
		l.pend["crud-behaviors:system_fields"] = true
	}
	// Pagination: the per-host caps (Paginated as the total gate, the
	// per-context page-size overrides) have no consumer, while their
	// siblings — DefaultPageSize / MaxPageSize / CursorSupport /
	// StableSortColumn — are read by the L3 request projection
	// (projection/requests.go). The producer is the search pattern, whose
	// registry entry is still proposal-draft, so no Expand sets these today
	// and the target vocabulary's declared baseline applies.
	//
	// This is registered as explicit pending rather than wired: a consumer
	// that read `Paginated=false` as "suppress pagination" would change
	// every entity's behavior on the strength of a capability no pattern can
	// yet declare. The pending entry states that the caps are declared in the
	// IR and the request surface does not honor them, so they are visible as
	// unimplemented instead of silently absent. It lifts the moment the
	// search pattern is accepted and starts projecting them.
	if ec.Paginated || len(ec.PerContextPageSizeOverrides) != 0 {
		l.pend["pagination:host_caps"] = true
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
	// field-security's read/write role sets, mask, exportable, searchable and
	// when-overrides are lowered (S3a-3); the two dimensions outside that
	// face stay explicit pending.
	for _, g := range ec.FieldGrants {
		if g.Storage != nil {
			l.pend["field-security:storage"] = true
		}
		if g.ProfileName != "" {
			l.pend["field-security:profile"] = true
		}
	}
	// The ownership decision (required_owner / ownership_target) is declared
	// by the ownership pattern, carried across the pattern merge
	// (internal/pattern/merge.go's Permissions merge, inside the
	// OwnershipField block) and projected by permissionPolicy. It is no
	// longer an explicit pending: the absence that used to be reported here
	// is gone, and rbac-only policies still omit the decision rather than
	// borrowing a default, which is a specified projection and not a gap.
	// multi-company's cross_partition axis: none is the only value with
	// specified semantics (partition injection + read scoping); read_all /
	// declared_pairs are declared-but-unspecified and must not silently lower
	// as if they were none.
	if mc := ec.MultiCompany; mc != nil && mc.CrossPartition != "" && mc.CrossPartition != "none" {
		l.pend["multi-company:cross_partition"] = true
	}
	// import-export lowers only its export half (S5-B); the import
	// half (match-on upsert transport) has no v2 carrier yet.
	if ec.ImportExport != nil && len(ec.ImportExport.Directions) > 0 {
		hasImport := false
		for _, d := range ec.ImportExport.Directions {
			if d == "import" {
				hasImport = true
			}
		}
		if hasImport {
			l.pend["import-export:import"] = true
		}
	}
	// DP stages this batch does not consume: L1 write projections (the write
	// contracts still lower from the input contract, S3a-1) and L4 wire
	// (lands with the WireContract batch). L2 and L3 are consumed since S3c.
	l.pend["dp:l1"] = true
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

// hasLegacyValidationExpressions reports whether the entity's constraints
// carry the validation pattern's legacy five-expression family. The pattern
// used to synthesize pseudo-CEL ("is unique", "=>", "matchesRegex") that no
// CEL checker had validated; BIR-declared constraints pass expression.Check
// and use the author's own kind, so only Kind=="validation" rules are in
// scope.
//
// Rules in the structured predicate form (CONF-REL-04) carry the semantics in
// Params and leave Expression empty; they are not legacy by construction. A
// rule that carries both a predicate and pseudo-CEL text is contradictory and
// stays legacy (and pending), so the repair remains visible rather than being
// hidden by the presence of a Params key.
func hasLegacyValidationExpressions(rules []capir.ExpressionRule) bool {
	for _, r := range rules {
		if r.Kind != "validation" {
			continue
		}
		if r.Expression == "" && r.Params["predicate"] != "" {
			continue
		}
		if strings.Contains(r.Expression, "is unique") ||
			strings.Contains(r.Expression, "matchesRegex") ||
			strings.Contains(r.Expression, "=>") {
			return true
		}
	}
	return false
}

// DeclaredButUnexecuted reports the declared-but-unexecuted strong semantics
// (S3a-5 §4 item 3): declarations whose parameters name a runtime behavior
// the compiler validates and carries on the capability IR, but the v2
// pipeline does not execute. The criterion is parameter-level: the author
// declared a specific runtime expectation (freeze rules, storage encryption,
// file limits), as opposed to a whole pattern being pending (which the
// pending list already registers). Each finding is a KERN-017 warning — the
// declaration is legal, the behavior is simply not delivered, and a
// completion claim must not gloss over it.
func DeclaredButUnexecuted(cap *capir.Document) []diagnostic.Diagnostic {
	if cap == nil {
		return nil
	}
	var out []diagnostic.Diagnostic
	for i := range cap.Entities {
		ec := &cap.Entities[i]
		entity := ec.Entity
		add := func(message string) {
			out = append(out, diagnostic.Diagnostic{
				Code:     "KERN-017",
				Severity: diagnostic.SeverityWarning,
				Message:  message,
				Location: "entities/" + entity,
				Source:   trace.EntityElement(entity),
			})
		}
		// Approval freeze rules: the pattern projects state → frozen-field
		// sets and the interaction phase injects the freeze guard, but the
		// v2 lowering does not consume the guard — declared freezes do not
		// execute.
		if ap := ec.Approval; ap != nil && len(ap.FreezeRules) != 0 {
			add(fmt.Sprintf("entity %s: approval freeze_rules are declared and carried, but the v2 pipeline executes no field freezing", entity))
		}
		// Field-security storage: encrypt_at_rest declares a storage
		// policy; no v2 consumer exists and a UI mask is not storage
		// encryption (S3a-5 §3, field-security:storage).
		for _, g := range ec.FieldGrants {
			if g.Storage != nil && g.Storage.EncryptAtRest {
				add(fmt.Sprintf("entity %s: field %s declares storage encrypt_at_rest, but the v2 pipeline executes no storage encryption", entity, g.Field))
			}
		}
		// Attachment file limits: the storage-side configuration now reaches
		// the capability IR; no file behavior exists (pattern:attachment
		// pends), so declared limits have no enforcement point.
		if at := ec.Attachment; at != nil {
			add(fmt.Sprintf("entity %s: attachment file configuration (storage_backend=%s, max_file_size_bytes=%d, %d file types) is declared and carried, but the v2 pipeline implements no file behavior",
				entity, at.StorageBackend, at.MaxFileSizeBytes, len(at.FileTypes)))
		}
	}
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

// entityAuthzOf classifies one entity's field grants (S3a-3, authz.go).
func (l *lowering) entityAuthz(ec *capir.EntityCapabilities, in *capir.EntityInput) (*entityAuthz, error) {
	auths, writableOnly, rows, err := l.classifyFieldGrants(ec, in)
	if err != nil {
		return nil, err
	}
	reachable, cropped := verdicts(auths, ec.Permissions)
	grantsByName := make(map[string]*capir.FieldGrant, len(ec.FieldGrants))
	for i := range ec.FieldGrants {
		g := &ec.FieldGrants[i]
		if g.Field == "" {
			continue
		}
		grantsByName[g.Field] = g
	}
	return &entityAuthz{
		Cropped:       cropped,
		RuntimeFields: reachable,
		RowGrants:     rows,
		grantsByName:  grantsByName,
		// writableOnly rides along for the field dimension projection.
		writableOnly: writableOnly,
	}, nil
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
		out := tir.Relation{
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
func (l *lowering) tree(ec *capir.EntityCapabilities) *tir.Tree {
	out := &tir.Tree{
		RootMode:         ec.RootMode,
		OnDeleteChildren: ec.OnDeleteChildren,
		MaxDepth:         ec.MaxDepth,
		QueryIntents:     append([]string(nil), ec.QueryIntents...),
		ValidationKinds:  append([]string(nil), ec.ValidationKinds...),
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
func lowerTransition(entity string, lc *capir.Lifecycle) tir.Transition {
	out := tir.Transition{
		Entity:     entity,
		Field:      lc.Field,
		Initial:    lc.Initial,
		States:     append([]string(nil), lc.States...),
		Terminal:   append([]string(nil), lc.TerminalStates...),
		FieldRules: map[string]tir.LifecycleStateFieldRules{},
	}
	if len(lc.FieldRules) != 0 {
		for state, rules := range lc.FieldRules {
			out.FieldRules[state] = tir.LifecycleStateFieldRules{
				Editable: append([]string(nil), rules.Editable...),
				Required: append([]string(nil), rules.Required...),
			}
		}
	} else {
		out.FieldRules = nil
	}
	for _, tr := range lc.Transitions {
		out.Rules = append(out.Rules, tir.TransitionRule{
			From: tr.From, To: tr.To, Action: tr.Action,
		})
	}
	return out
}
