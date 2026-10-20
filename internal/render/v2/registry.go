package v2

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Overlay scopes decide how often a template renders and against what.
// The live set is the set the generic driver implements; a scope lands here
// with the batch that walks it (README §4 discipline 5: no dead values).
// page and api are the frontend scopes (S3b vue batch): page renders once
// per v2 page (tir.Page), api once per frontend API client entry
// (tir.API).
const (
	ScopeApp    = "app"    // once, against the whole application
	ScopeEntity = "entity" // once per schema-emitting entity
	ScopePage   = "page"   // once per frontend page
	ScopeAPI    = "api"    // once per frontend API client entry
	// ScopeService (S5-B) renders once per declared service
	// (tir.Backend.Services): the contract (regenerated every build) and
	// the once implementation are per-service products (RFC-0019 §5).
	ScopeService = "service"
	// ScopeI18N (S6b-B) renders once per produced catalog: per declared
	// locale on a frontend target, per (locale, group) on a backend target.
	// It is generated output, never once (RFC-0007 §11.2: an input corpus is
	// seeded by `scc i18n scaffold`, not by the render).
	ScopeI18N = "i18n"
)

// AbiKinds is the closed set of once-ABI declaration kinds a registry entry
// may carry (T12a). `read_shape` names an entity whose response key set is
// the once file's ABI: the generated code reads columns the ReadShape names,
// so a silent key-set change would strand the hand-written file against a
// schema it was never written for. `service_signature` (S5-B) declares the
// contract signature shape — service selector, method, return type — of a
// Declared Service, so the once file's ABI lock covers the execute surface
// the hand-written implementation was written against; a signature change is
// exactly the "contract changed, hand-written implementation left behind"
// break RFC-0019 §5 charges the ABI lock with catching. A new kind lands here
// with the batch that implements its extraction.
var AbiKinds = []string{"read_shape", "service_signature"}

// ActionMountPoints is the closed set of action entry mount points a
// target's templates may provide (S6a). `collection` is the list header's
// command/export button row; `row` is the per-row command entry in the
// operations column. Which of them a target provides is a target fact like
// its icon spellings: it is declared here and read by the generic
// derivation, which is what keeps a target that mounts no entry from owing
// vocabulary for one it never renders — the export label every target had
// to declare before this set existed.
//
// Every value changes the product: removing `collection` drops the header
// buttons and removing `row` drops the per-row command links, so a value
// nobody declares would be a dead one.
var ActionMountPoints = []string{"collection", "row"}

// AbiReadShape is the abi kind whose value names an entity.
const AbiReadShape = "read_shape"

// AbiServiceSignature is the abi kind whose value declares the contract
// signature shape of a declared service: an object {services, method,
// returns}, where services names one service or "*" for every service the
// registry's service-scope once overlay renders (the registry is static; the
// service set is authored input).
const AbiServiceSignature = "service_signature"

// serviceSignatureKeys is the closed key set of the abi.service_signature
// declaration. A key outside it is a load error, so a typo cannot silently
// leave one of the extracted facts at its zero value.
var serviceSignatureKeys = []string{"services", "method", "returns"}

// Overlay is one entry of a v2 overlay registry.
type Overlay struct {
	Name     string `yaml:"name"`
	Template string `yaml:"template"`
	Scope    string `yaml:"scope"`
	// Slot names the output path in the target's paths table. Empty means the
	// overlay renders no file of its own.
	Slot string `yaml:"slot"`
	// Once marks an overlay whose output the compiler seeds and then never
	// rewrites: on the next build the developer's bytes win (S2b).
	Once bool `yaml:"once"`
	// Optional overlays are skipped when the template renders nothing for the
	// current context (e.g. a subject contract with no permission-bearing
	// endpoint). A non-optional overlay that renders empty is a build error.
	Optional bool `yaml:"optional"`
	// PageKind narrows a page-scope overlay to one page kind (tir.Page.Kind:
	// list | form — the crud recipe's live set). A page-scope overlay without
	// it renders against every page; a page_kind on any other scope is a
	// load-time error.
	PageKind string `yaml:"page_kind,omitempty"`
	// Abi is the once-ABI declaration (T12a): the TIR subset this once file
	// depends on, so a change to that subset is a build-visible ABI break
	// rather than a silent stranding of the hand-written file. Validated
	// against AbiKinds at load time; extraction and golden comparison live
	// with the conformance target layer.
	Abi map[string]any `yaml:"abi,omitempty"`
}

// OverlayRegistry is a loaded overlays/registry.yaml.
type OverlayRegistry struct {
	// Version is the registry format version (declared in the file; no
	// reader branches on it yet).
	Version int `yaml:"version"`

	// Overlays are the file-emitting overlays, in declaration order.
	Overlays []Overlay `yaml:"overlays"`

	// Columns maps a declared field type to the migration column fragment
	// that spells it. It is the closed set of column shapes this target
	// emits; a type absent from it fails the build.
	Columns map[string]string `yaml:"columns"`
	// Constraints maps a validation constraint kind to its rule fragment. The
	// kind closed set lives in tir.Constraint; an unregistered kind fails.
	Constraints map[string]string `yaml:"constraints"`
	// Actions maps an IR action to the controller method fragment that
	// implements it.
	Actions map[string]string `yaml:"actions"`
	// ActionMethods maps an IR action to the framework's method name for
	// route registration (e.g. create -> store).
	ActionMethods map[string]string `yaml:"action_methods"`
	// Reporting maps the reporting region kinds (S4-B) to their method
	// fragments: `stats` serves the range × metric matrix, `breakdown`
	// serves one grouping region. The closed set is the fragment keys; a
	// reporting host with no entries fails the build.
	Reporting map[string]string `yaml:"reporting"`
	// Export maps the export formats (S5-B, RFC-0019 §6) to their method
	// fragments. A declared export format the target does not handle fails
	// the build (closed-set discipline).
	Export map[string]string `yaml:"export"`
	// Helpers maps a shared method fragment to its template. A helper is not
	// an action: it renders once per host that declares the facts it reads,
	// and the fragments that share it call it by name. `collection_query` is
	// the collection predicate body the search endpoint and a saved view's
	// replay both run — one body, so the two entry points cannot return
	// different row sets for the same definition (impl-58).
	Helpers map[string]string `yaml:"helpers"`

	// The frontend fragment tables (S3b vue batch). Each is a closed set:
	// a declared type or icon key absent from its table fails the build.
	// Widgets maps a form field's declared type to the control fragment;
	// FieldInit / FieldSetup / FieldMount map it to the reactive-state
	// initializer, the per-field setup block, and the onMounted block
	// respectively (the v1 four-table widget split, unchanged in shape).
	Widgets    map[string]string `yaml:"widgets"`
	FieldInit  map[string]string `yaml:"field_init"`
	FieldSetup map[string]string `yaml:"field_setup"`
	FieldMount map[string]string `yaml:"field_mount"`
	// Icons maps the IR's abstract menu icon key to the target's icon name.
	Icons map[string]string `yaml:"icons"`
	// Labels maps an action entry whose text no IR fact can name (the
	// role-only kinds — export has no business-declared action name) to
	// this target's spelling of it (S5b-B B-5). It is a closed set like the
	// icon table: a role absent from it fails the build — but only where the
	// target actually mounts such an entry (S6a), see ActionMounts.
	Labels map[string]string `yaml:"labels"`
	// ActionMounts is the set of action entry mount points this target's
	// templates provide (S6a), validated against ActionMountPoints. Empty
	// means the target mounts no action entry at all.
	ActionMounts []string `yaml:"action_mounts"`

	byName map[string]Overlay
}

// LoadRegistry reads and validates the overlay registry of a target.
//
// Load-time validation is the point of this loader: an overlay naming a
// template that does not exist, or a slot the target does not declare, fails
// the build here — before any output exists to be silently wrong.
func LoadRegistry(t *Target) (*OverlayRegistry, error) {
	path := filepath.Join(t.OverlaysDir(), "registry.yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var r OverlayRegistry
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	if len(r.Overlays) == 0 {
		return nil, fmt.Errorf("%s declares no overlays", path)
	}
	r.byName = make(map[string]Overlay, len(r.Overlays))
	for _, point := range r.ActionMounts {
		if !contains(ActionMountPoints, point) {
			return nil, fmt.Errorf("%s: action_mounts entry %q is outside the known set %s",
				path, point, strings.Join(ActionMountPoints, ", "))
		}
	}
	for _, o := range r.Overlays {
		switch o.Scope {
		case ScopeApp, ScopeEntity, ScopePage, ScopeAPI, ScopeService, ScopeI18N:
		default:
			return nil, fmt.Errorf("%s: overlay %q has unknown scope %q (allowed: %s, %s, %s, %s, %s, %s)",
				path, o.Name, o.Scope, ScopeApp, ScopeEntity, ScopePage, ScopeAPI, ScopeService, ScopeI18N)
		}
		if o.PageKind != "" {
			if o.Scope != ScopePage {
				return nil, fmt.Errorf("%s: overlay %q declares page_kind %q but is not a page-scope overlay",
					path, o.Name, o.PageKind)
			}
			if o.PageKind != "list" && o.PageKind != "form" {
				return nil, fmt.Errorf("%s: overlay %q has page_kind %q outside the known page kinds (list|form)",
					path, o.Name, o.PageKind)
			}
		}
		if _, dup := r.byName[o.Name]; dup {
			return nil, fmt.Errorf("%s: duplicate overlay %q", path, o.Name)
		}
		if o.Slot == "" {
			return nil, fmt.Errorf("%s: overlay %q declares no slot", path, o.Name)
		}
		// i18n catalogs are generated every build (RFC-0007 §11.2). A once
		// declaration here would freeze one build's translations into the
		// output tree and silently stop tracking the corpus.
		if o.Once && o.Scope == ScopeI18N {
			return nil, fmt.Errorf("%s: overlay %q is an i18n catalog and must not be once (catalogs are generated; the input corpus is seeded by `scc i18n scaffold`)", path, o.Name)
		}
		// Validation 1: the template file must exist.
		if _, err := os.Stat(filepath.Join(t.OverlaysDir(), o.Template)); err != nil {
			return nil, fmt.Errorf("%s: overlay %q names template %q, which does not exist",
				path, o.Name, o.Template)
		}
		// Validation 2: the slot must be declared in the target's paths.
		if !t.HasSlot(o.Slot) {
			return nil, fmt.Errorf("%s: overlay %q names slot %q, which target %s does not declare",
				path, o.Name, o.Slot, t.Name)
		}
		// Validation 3: the once-ABI declaration is a closed set, only on a
		// once entry (an ABI claim over regenerated output is meaningless —
		// the file is rewritten every build).
		if len(o.Abi) > 0 && !o.Once {
			return nil, fmt.Errorf("%s: overlay %q declares abi but is not once — an ABI claim is only meaningful over developer-owned output",
				path, o.Name)
		}
		abiKinds := make([]string, 0, len(AbiKinds))
		abiKinds = append(abiKinds, AbiKinds...)
		sort.Strings(abiKinds)
		for kind, value := range o.Abi {
			if !contains(abiKinds, kind) {
				return nil, fmt.Errorf("%s: overlay %q abi kind %q is outside the known set %s",
					path, o.Name, kind, strings.Join(abiKinds, ", "))
			}
			if kind == AbiReadShape {
				entity, ok := value.(string)
				if !ok || entity == "" {
					return nil, fmt.Errorf("%s: overlay %q abi.%s must name an entity (a non-empty string)",
						path, o.Name, kind)
				}
			}
			if kind == AbiServiceSignature {
				if err := validateServiceSignatureAbi(path, o.Name, value); err != nil {
					return nil, err
				}
			}
		}
		r.byName[o.Name] = o
	}
	return &r, nil
}

// validateServiceSignatureAbi enforces the object form of the
// abi.service_signature declaration. The legacy bare service name is
// rejected: it left the method and return type to the extractor, which is
// exactly the target-genericity leak the object closes.
func validateServiceSignatureAbi(path, overlay string, value any) error {
	decl, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("%s: overlay %q abi.%s must be an object {services, method, returns}; a bare service name is not accepted",
			path, overlay, AbiServiceSignature)
	}
	for key := range decl {
		if !contains(serviceSignatureKeys, key) {
			return fmt.Errorf("%s: overlay %q abi.%s has unknown key %q (allowed: services, method, returns)",
				path, overlay, AbiServiceSignature, key)
		}
	}
	for _, key := range serviceSignatureKeys {
		s, ok := decl[key].(string)
		if !ok || s == "" {
			return fmt.Errorf("%s: overlay %q abi.%s.%s must be a non-empty string",
				path, overlay, AbiServiceSignature, key)
		}
	}
	return nil
}

// Mounts reports whether this target's templates provide the named action
// entry mount point. The generic derivation asks before it mounts, and —
// more importantly — before it demands the vocabulary an entry needs: a
// target that mounts no collection entry never resolves the role-only
// label table, so it owes no `labels:` declaration for text it cannot
// render.
func (r *OverlayRegistry) Mounts(point string) bool {
	return contains(r.ActionMounts, point)
}

// Get resolves an overlay by name.
func (r *OverlayRegistry) Get(name string) (Overlay, bool) {
	o, ok := r.byName[name]
	return o, ok
}

func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// resolveFragment looks up kind.key in a fragment table and verifies the file
// exists. It is the closed-set resolver for the target's fragment vocabularies
// (columns / constraints / actions): a value the target does not handle fails
// the build here, which is what keeps a newly added IR closed-set value from
// silently rendering as nothing.
func (r *OverlayRegistry) resolveFragment(kind, key, registryPath string) (string, error) {
	var table map[string]string
	switch kind {
	case "columns":
		table = r.Columns
	case "constraints":
		table = r.Constraints
	case "actions":
		table = r.Actions
	case "reporting":
		table = r.Reporting
	case "export":
		table = r.Export
	case "helpers":
		table = r.Helpers
	case "widgets":
		table = r.Widgets
	case "field_init":
		table = r.FieldInit
	case "field_setup":
		table = r.FieldSetup
	case "field_mount":
		table = r.FieldMount
	case "icons":
		table = r.Icons
	case "labels":
		table = r.Labels
	default:
		return "", fmt.Errorf("unknown fragment kind %q", kind)
	}
	rel, ok := table[key]
	if !ok || rel == "" {
		known := make([]string, 0, len(table))
		for k := range table {
			known = append(known, k)
		}
		sort.Strings(known)
		return "", fmt.Errorf("%s: %s.%s is not registered; add a %s.%s entry (registered: %s)",
			registryPath, kind, key, kind, key, strings.Join(known, ", "))
	}
	return rel, nil
}

// ActionMethod maps an IR action to the route method name. The declared
// action_methods table is authoritative; the actions fragment table is the
// closed-set fallback (an action with a fragment but no method entry spells
// its own name — `derive`, whose fragment is mounted by no route table). An
// action in neither table fails the build.
//
// The order matters for frontend targets: vue/vue-cap declare action_methods
// for the six search verbs (the client caller prefixes) and no fragments at
// all, so requiring a fragment first would reject every search caller.
func (r *OverlayRegistry) ActionMethod(action, registryPath string) (string, error) {
	if m, ok := r.ActionMethods[action]; ok && m != "" {
		return m, nil
	}
	if _, ok := r.Actions[action]; ok {
		return action, nil
	}
	return "", fmt.Errorf("%s: action %s is not registered (neither action_methods nor actions)", registryPath, action)
}
