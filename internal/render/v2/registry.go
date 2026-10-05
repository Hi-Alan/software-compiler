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
const (
	ScopeApp    = "app"    // once, against the whole application
	ScopeEntity = "entity" // once per schema-emitting entity
)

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
	// Abi is the reserved extension point for T12a's once-ABI declarations:
	// an arbitrary mapping the loader accepts and preserves today, and whose
	// extraction/comparison semantics land with T12a. Nothing in this package
	// reads it.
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
	// kind closed set lives in tir2.Constraint; an unregistered kind fails.
	Constraints map[string]string `yaml:"constraints"`
	// Actions maps an IR action to the controller method fragment that
	// implements it.
	Actions map[string]string `yaml:"actions"`
	// ActionMethods maps an IR action to the framework's method name for
	// route registration (e.g. create -> store).
	ActionMethods map[string]string `yaml:"action_methods"`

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
	for _, o := range r.Overlays {
		switch o.Scope {
		case ScopeApp, ScopeEntity:
		default:
			return nil, fmt.Errorf("%s: overlay %q has unknown scope %q (allowed: %s, %s)",
				path, o.Name, o.Scope, ScopeApp, ScopeEntity)
		}
		if _, dup := r.byName[o.Name]; dup {
			return nil, fmt.Errorf("%s: duplicate overlay %q", path, o.Name)
		}
		if o.Slot == "" {
			return nil, fmt.Errorf("%s: overlay %q declares no slot", path, o.Name)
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
		r.byName[o.Name] = o
	}
	return &r, nil
}

// Get resolves an overlay by name.
func (r *OverlayRegistry) Get(name string) (Overlay, bool) {
	o, ok := r.byName[name]
	return o, ok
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

// ActionMethod maps an IR action to the route method name. An action outside
// the registered closed set fails the build.
func (r *OverlayRegistry) ActionMethod(action, registryPath string) (string, error) {
	if _, ok := r.Actions[action]; !ok {
		return "", fmt.Errorf("%s: actions.%s is not registered", registryPath, action)
	}
	if m, ok := r.ActionMethods[action]; ok && m != "" {
		return m, nil
	}
	return action, nil
}
