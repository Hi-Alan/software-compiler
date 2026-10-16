package analytics

// This file is the slot-list artifact (S7b, D2): the machine-readable form of
// the predicate holes the SQL generator leaves in each statement.
//
// # Why it is a separate file from analytics.json
//
// analytics.json is the result contract a consumer reads to render a number:
// its `params` list is what the executor BINDS. A slot is the opposite kind of
// thing — a position where the host SUBSTITUTES a predicate fragment — so
// putting it in the params list would invite an executor to bind a string
// where a SQL fragment belongs. The two travel in separate files for the same
// reason the dialect ownership line keeps a type name out of Go: one carrier,
// one meaning.
//
// # Why the tokens are named parameters
//
// A token is `:scc_auth_<n>`, the same lexical class as the window's `:from`
// and `:to`. That is not decoration — it is what makes the hole findable by
// the mechanism the executor already has (bind by name), and it is what makes
// the statement refuse to answer unsubstituted: an engine handed the statement
// with no host predicate in place resolves the token to NULL, so the term is
// never true and the statement answers over no rows (a grouped statement then
// returns nothing, a scalar aggregate one row of zeros). A hole a database
// silently ignored would be the fail-open direction.

// authSlotPrefix is the lexical stem of every hole token, without the leading
// colon. It is spelled once: the builder mints tokens from it and the host
// contract documents it, so the two cannot drift.
const authSlotPrefix = "scc_auth_"

// ArtifactSchemaVersion is the version stamped on the host-facing projection
// artifacts (analytics.slots.json, analytics.projection.json). It is a single
// number because it versions the HOST CONTRACT, not the analysis spec: the
// spec's own version travels in analytics.json's spec_version. A host that
// reads either file checks this one integer to know which shape it is holding.
const ArtifactSchemaVersion = 1

// SlotsManifest is the whole analytics.slots.json document.
type SlotsManifest struct {
	App           string       `json:"app"`
	SchemaVersion int          `json:"schema_version"`
	Queries       []QuerySlots `json:"queries"`
}

// QuerySlots is one query's hole list.
type QuerySlots struct {
	QueryID string `json:"query_id"`
	// Dialects are the statements the tokens below appear in. The list is the
	// generator's closed set (sqlgen.go's Dialects), not a second declaration
	// of it: a token is dialect-independent by construction, so the same list
	// applies to every dialect the query was emitted for.
	Dialects []string `json:"dialects"`
	// Slots are this query's holes in the order the statement text mentions
	// them, numbered from 0.
	Slots []Slot `json:"slots"`
}

// Slot is one predicate hole.
type Slot struct {
	// Token is the placeholder as it appears in the statement, leading colon
	// included (`:scc_auth_0`).
	Token string `json:"token"`
	// Entity is the scanned entity the hole gates.
	Entity string `json:"entity"`
	// Alias is the SQL alias the substituted predicate must qualify its
	// columns with: the physical table for the statement's own FROM relation,
	// the require's alias inside an EXISTS.
	Alias string `json:"alias"`
	// Required is true on every hole this batch emits. A hole always has to
	// be filled: an authorization source fills it with the real predicate, and
	// an absent source fills it with `0 = 1` — never with nothing, which would
	// leave the token behind for the engine to read as NULL and silently drop
	// every row.
	Required bool `json:"required"`
}
