// Package routepath carries the semantic shape of a resource route: the
// collection base, whether the route addresses one member, the logical member
// slot name, and a literal suffix after the member position.
//
// It deliberately carries no route punctuation. ':' / '{' / '}' belong to a
// target's template spelling (A1, DECISION-2026-10-20): the IR states a member
// position and a slot name, and each target's templates choose the characters.
// PortableSpelling is the one function allowed to spell the current portable
// form for artifacts whose wire format still requires a concrete path string.
package routepath

import (
	"fmt"
	"strings"
)

// RecordSlot is the logical member-slot name for a record addressed by its
// primary key. It is not a target spelling: a target binds the slot to its own
// route parameter name (e.g. the endpoint's Parameter).
const RecordSlot = "id"

// RoutePath is one route's semantic shape. Base is the collection path prefix
// exactly as the artifact spells it (with or without a leading slash). Member
// marks the member position; Slot names that position logically; Suffix is the
// literal text after the member position, starting with "/" (e.g. "/edit",
// "/preview", "/run"). Suffix never contains the slot itself.
type RoutePath struct {
	Base   string `yaml:"base,omitempty" json:"base,omitempty"`
	Member bool   `yaml:"member,omitempty" json:"member,omitempty"`
	Slot   string `yaml:"slot,omitempty" json:"slot,omitempty"`
	Suffix string `yaml:"suffix,omitempty" json:"suffix,omitempty"`
}

// Collection returns a collection-level route (no member position).
func Collection(base string) RoutePath {
	return RoutePath{Base: base}
}

// Member returns a route with one member position: base + member(slot) + suffix.
func Member(base, slot, suffix string) RoutePath {
	return RoutePath{Base: base, Member: true, Slot: slot, Suffix: suffix}
}

// IsZero reports an unset carrier. Callers treat a zero carrier on an
// unpunctuated path as a legacy collection route.
func (r RoutePath) IsZero() bool {
	return r == RoutePath{}
}

// PortableSpelling spells the portable form used by artifacts today.
//
// This is the single place the compiler spells member punctuation. The IR and
// the projection never build a member path by concatenating a literal; they
// derive Path from this method (or read the carrier).
func (r RoutePath) PortableSpelling() string {
	if !r.Member {
		return r.Base
	}
	return r.Base + "/:" + r.Slot + r.Suffix
}

// Validate checks the carrier's invariant: no route punctuation in Base or
// Suffix, a member route names a logical slot, and a non-member route carries
// neither slot nor suffix.
func (r RoutePath) Validate() error {
	if err := validateLiteral("base", r.Base); err != nil {
		return err
	}
	if !r.Member {
		if r.Slot != "" {
			return fmt.Errorf("routepath: collection route %q carries member slot %q", r.Base, r.Slot)
		}
		if r.Suffix != "" {
			return fmt.Errorf("routepath: collection route %q carries member suffix %q", r.Base, r.Suffix)
		}
		return nil
	}
	if !isSlotName(r.Slot) {
		return fmt.Errorf("routepath: member route %q carries invalid logical slot %q", r.Base, r.Slot)
	}
	if r.Suffix == "" {
		return nil
	}
	if !strings.HasPrefix(r.Suffix, "/") {
		return fmt.Errorf("routepath: member route %q suffix %q must start with %q", r.Base, r.Suffix, "/")
	}
	return validateLiteral("suffix", r.Suffix)
}

// CheckSpelling pins a route's serialized Path to its semantic carrier. A zero
// carrier is accepted only when the path has no route punctuation: such a path
// is a legacy collection route and lowers as Collection(path). A member or
// otherwise punctuated path must carry its RoutePath.
func (r RoutePath) CheckSpelling(path string) error {
	if r.IsZero() {
		if strings.ContainsAny(path, ":{}") {
			return fmt.Errorf("route path %q carries route punctuation but no RoutePath carrier", path)
		}
		return nil
	}
	if err := r.Validate(); err != nil {
		return err
	}
	if got := r.PortableSpelling(); got != path {
		return fmt.Errorf("route path %q disagrees with RoutePath spelling %q", path, got)
	}
	return nil
}

// validateLiteral rejects route punctuation in a literal path component. Static
// path text may contain slashes and ordinary characters; ':' and braces are
// exactly the spellings a target's templates own.
func validateLiteral(what, s string) error {
	if strings.ContainsAny(s, ":{}") {
		return fmt.Errorf("routepath: %s %q carries route punctuation", what, s)
	}
	return nil
}

// isSlotName reports a logical slot identifier ([A-Za-z_][A-Za-z0-9_]*).
func isSlotName(s string) bool {
	if s == "" {
		return false
	}
	for i, c := range s {
		switch {
		case c == '_':
		case c >= 'a' && c <= 'z':
		case c >= 'A' && c <= 'Z':
		case i > 0 && c >= '0' && c <= '9':
		default:
			return false
		}
	}
	return true
}
