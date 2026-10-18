package analytics

import (
	"fmt"
	"slices"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// This file is the SESSION entry point of the analysis track: one spec in, one
// statement out (D-36 #1, reopened by the P2-analytics slice).
//
// # Why it is a separate function and not a flag on Compile
//
// Compile answers "what does this document mean"; it is a pure lowering over a
// snapshot and it is what the build path calls. A session compile answers a
// narrower question — "what statement answers THIS one question, for THIS
// subject, spelled for THIS engine" — and adds the three things a request-time
// caller needs that a build-time caller does not: a protocol version, exactly
// one query, and the SQL plus its hole list travelling together.
//
// Keeping it separate is also what keeps the build path honest. cmd/scc's
// artifact writer must keep walking every query in a document (a build emits a
// corpus); if the request path were a mode of that writer, the "exactly one
// query" rule and the "one statement" rule would have to live in a branch
// inside it, and the two callers would drift the moment either grew a rule.
//
// # What it does NOT do
//
// It does not execute anything, does not fill a predicate hole, and does not
// touch a database. The SQL it returns still carries its `:scc_auth_<n>` tokens
// and its `:from` / `:to` window parameters; filling the holes from the host's
// authorization source and binding the window are the host's job (D-36 #1, #3),
// because those are the only two steps that depend on facts the compiler does
// not have: who is asking, and what "now" is.
//
// Nor does it re-derive anything the compile already resolved. The statement is
// GenerateArtifacts' output — the same bytes the build writes to
// sql/<id>.<dialect>.sql — and the manifest entry is the same record
// analytics.json carries, so a session answer and a build answer to the same
// question cannot disagree.

// SessionProtocolVersion is the version of the HOST↔COMPILER contract, not of
// the analysis spec.
//
// Two versions travel through one request on purpose, because they answer
// different questions and fail differently:
//
//   - the spec's `version` says which declaration vocabulary the document is
//     written in, and it is checked by Decode's existing PROC-001 arm;
//   - this one says which request/response shape the host and the program
//     agree on. A host speaking protocol 1 to a program that speaks 2 would
//     otherwise have its unknown fields silently ignored, which is the
//     "deployment runs a compiler that never saw the request" failure this
//     constant exists to make impossible.
//
// It is bumped when the request or response SHAPE changes, not when the spec
// vocabulary does.
const SessionProtocolVersion = "1"

// Session refusal codes. They are stable tokens because the host maps them to
// HTTP statuses and a client branches on them; the wording of Message may
// change, the code may not.
const (
	// SessionCodeInvalidRequest is a malformed request: no spec, no dialect,
	// or a body that is not the request shape at all.
	SessionCodeInvalidRequest = "invalid_request"
	// SessionCodeProtocolVersion is a host/program version skew. It is a
	// deployment fault, never the caller's: the request may be perfectly
	// well-formed for the protocol it declares.
	SessionCodeProtocolVersion = "protocol_version_mismatch"
	// SessionCodeSpecVersion is an analysis spec version this program cannot
	// compile. It mirrors Decode's PROC-001 refusal rather than inventing a
	// second verdict for the same input.
	SessionCodeSpecVersion = "spec_version_unsupported"
	// SessionCodeAppMismatch is a spec written for one application being
	// compiled against another. Silently answering would answer a question
	// about the wrong schema.
	SessionCodeAppMismatch = "app_mismatch"
	// SessionCodeMultiQuery is a session spec carrying more than one query.
	// A session answers one question; a document with several is the build
	// path's input and must be compiled by `scc analytics`, where every query
	// is lowered and published together.
	SessionCodeMultiQuery = "session_multi_query"
	// SessionCodeCompare is a session spec declaring `compare`. A compare is
	// lowered into a SIBLING query, so a session answer for it would be two
	// statements — a shape the run endpoint does not answer and the committed
	// golden does not cover. It is refused rather than executed partially
	// (D-36 #5).
	SessionCodeCompare = "session_compare_unsupported"
	// SessionCodeDialect is a dialect outside the stage closure. It matches
	// the host's own code for the same refusal so a client sees one token.
	SessionCodeDialect = "dialect_not_supported"
	// SessionCodeSpecInvalid is a declaration the compiler refused with a
	// registered diagnostic: an unknown field, an unresolvable chain, a via
	// grouping (PRES-047), a broken window, and so on. The diagnostics travel
	// with the refusal so the caller can name the offending line.
	SessionCodeSpecInvalid = "spec_invalid"
	// SessionCodeUnauthorized is a field the subject may not read. It carries
	// the same Rejection records the build path publishes, because "which
	// field and why" is the whole value of this refusal.
	SessionCodeUnauthorized = "unauthorized_field"
	// SessionCodeGenerate is a statement the vocabulary could not spell. It is
	// a build-side fault (a target missing an aggregate arm), surfaced rather
	// than swallowed.
	SessionCodeGenerate = "sql_generation_failed"
	// SessionCodeApp is an application that does not compile. The request may
	// be perfect; the deployment's business IR is not, so this is a
	// server-side fault rather than a 4xx.
	SessionCodeApp = "app_compile_failed"
)

// SessionRequest is the request shape: one analysis document plus the two
// axes the document does not carry — who is asking, and which engine answers.
//
//	{
//	  "version": "1",
//	  "subject": "finance",
//	  "dialect": "mysql",
//	  "spec": { "version": "0.1", "app": "crm", "queries": [ … ] }
//	}
//
// `spec` is the SAME document shape analysis.yaml has — the session spec is
// not a second declaration language. It is decoded with Decode's strict rules
// by the caller (a program reading stdin) so an unknown key refuses here
// exactly as it refuses at build time.
type SessionRequest struct {
	// Version is SessionProtocolVersion. Empty is accepted and treated as the
	// current protocol: a host that omits it is not asserting a mismatch, and
	// the alternative (refusing every older host) would make the version
	// unaddable rather than diagnostic.
	Version string `json:"version"`
	// Subject is the role the compile is authorized for. It is a string
	// because the compile-time authorization model is role-based
	// (Snapshot.QueryableFields); resolving a request's user to a role is the
	// host's job, not the compiler's.
	Subject string `json:"subject"`
	// Dialect is the engine the statement is spelled for: mysql or sqlite in
	// this stage. It is required — a statement emitted for "whatever the
	// default is" is how a sqlite deployment ends up running MySQL's CAST.
	Dialect string `json:"dialect"`
	// Spec is the session document.
	Spec *Document `json:"spec"`
}

// SessionScanTable names one relation the statement gates with a predicate
// hole, and the physical table that relation lives on.
//
// The host needs it to build the probe query the row-visibility predicate is
// extracted from: the hole names an ENTITY and an ALIAS, and turning that into
// "query this table" requires the physical name. The committed projection
// carries that mapping only for entities the build's own queries scanned, so a
// session spec that reaches an entity no committed query touched would otherwise
// compile here and be refused by the host at slot-fill time — a refusal about
// the host's inventory wearing the clothes of a bad query.
//
// Emitting it is not a leak: this record travels in the host's answer, and the
// host already holds the projection's physical names. catalog.json — the
// authoring surface — is untouched and still names no table and no column.
type SessionScanTable struct {
	Entity string `json:"entity"`
	Table  string `json:"table"`
}

// SessionStatement is one compiled answer: the statement, the record that
// describes its result shape, and the holes it still carries.
type SessionStatement struct {
	// Query is the manifest entry the build path publishes in analytics.json
	// for this query — the same Columns / Params / Rows / Order the host reads
	// there. Its File and Files members are EMPTY: a session statement is not
	// written to a path, and a manifest record naming a file that does not
	// exist is a lie a host would eventually act on.
	Query SQLQuery `json:"query"`
	// SQL is the statement, banner and terminating semicolon included, with
	// its `:scc_auth_<n>` holes and `:from` / `:to` parameters intact.
	SQL string `json:"sql"`
	// Slots are the predicate holes SQL carries, in the order the statement
	// mentions them.
	Slots []Slot `json:"slots"`
	// ScanTables maps every holed relation to its physical table, so the host
	// can build the probe query without consulting an artifact that may never
	// have mentioned this entity.
	ScanTables []SessionScanTable `json:"scan_tables,omitempty"`
}

// SessionResult is the successful response.
type SessionResult struct {
	ProtocolVersion string `json:"protocol_version"`
	// App, SpecVersion and Subject echo what the statement was compiled
	// against, so a caller can log one record and tell two deployments apart.
	App         string           `json:"app"`
	SpecVersion string           `json:"spec_version"`
	Subject     string           `json:"subject"`
	Dialect     string           `json:"dialect"`
	Statement   SessionStatement `json:"statement"`
}

// SessionRefusal is the failure response. It is a Go error so a caller can
// return it, and a JSON document so the host can branch on Code without
// parsing prose.
type SessionRefusal struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// Diagnostics are the compiler's own registered diagnostics for
	// SessionCodeSpecInvalid, verbatim. They are the reason this refusal is
	// actionable: the caller learns the offending path, not just "invalid".
	Diagnostics []diagnostic.Diagnostic `json:"diagnostics,omitempty"`
	// Rejected is the authorization verdict for SessionCodeUnauthorized, in
	// the same tokens analytics.json publishes.
	Rejected []Rejection `json:"rejected,omitempty"`
}

// Error renders the refusal as an error string. The code leads because it is
// the stable half.
func (r *SessionRefusal) Error() string {
	if r == nil {
		return ""
	}
	return r.Code + ": " + r.Message
}

// CompileSession turns one session spec into one statement for one dialect.
//
// The snapshot and the vocabulary are arguments rather than lookups for the
// same reason Compile takes them: the caller owns how an application's world is
// loaded (a program reading a directory, a test building a fixture), and a
// function that loaded its own would answer a different question than the one
// the caller's app declares.
//
// The order of the checks is the order a caller can act on them:
//
//  1. the request shape and the protocol version (deployment faults);
//  2. the dialect (a stage-closure refusal, before any work);
//  3. the document's identity — spec version, app, one query, no compare;
//  4. the compile itself, whose diagnostics and rejections ARE the verdict;
//  5. the artifact generation, which can only fail on a vocabulary gap.
//
// Nothing after step 4 can change what the query means, and nothing before it
// can produce a statement — so a refusal at any step leaves no half-answer
// behind.
func CompileSession(req *SessionRequest, snap *Snapshot, vocab SQLVocabulary) (*SessionResult, *SessionRefusal) {
	if req == nil || req.Spec == nil {
		return nil, &SessionRefusal{
			Code:    SessionCodeInvalidRequest,
			Message: "the request must carry a session spec under `spec`",
		}
	}
	if req.Version != "" && req.Version != SessionProtocolVersion {
		return nil, &SessionRefusal{
			Code: SessionCodeProtocolVersion,
			Message: fmt.Sprintf("this compiler speaks session protocol %s, the request declared %q",
				SessionProtocolVersion, req.Version),
		}
	}
	if snap == nil || vocab == nil {
		// A programming error rather than a request fault: the caller forgot
		// the world to compile against. Fail closed with the request code so
		// the host reports a refusal instead of a panic.
		return nil, &SessionRefusal{
			Code:    SessionCodeInvalidRequest,
			Message: "the compiler was invoked without an application snapshot or a storage vocabulary",
		}
	}

	dialect := req.Dialect
	if dialect == "" {
		return nil, &SessionRefusal{
			Code:    SessionCodeInvalidRequest,
			Message: `the request must name a dialect ("mysql" or "sqlite")`,
		}
	}
	if !slices.Contains(Dialects, dialect) {
		return nil, &SessionRefusal{
			Code:    SessionCodeDialect,
			Message: fmt.Sprintf("dialect %q is outside the stage closure (%v)", dialect, Dialects),
		}
	}

	doc := *req.Spec
	if !slices.Contains(SupportedVersions, doc.Version) {
		return nil, &SessionRefusal{
			Code:    SessionCodeSpecVersion,
			Message: fmt.Sprintf("analysis spec version %q is not supported (supported: %v)", doc.Version, SupportedVersions),
		}
	}
	if doc.App != "" && doc.App != snap.App {
		return nil, &SessionRefusal{
			Code: SessionCodeAppMismatch,
			Message: fmt.Sprintf("the session spec is for app %q but the compiled application is %q",
				doc.App, snap.App),
		}
	}
	if len(doc.Queries) != 1 {
		return nil, &SessionRefusal{
			Code: SessionCodeMultiQuery,
			Message: fmt.Sprintf("a session spec must carry exactly one query, this one carries %d; "+
				"a multi-query document is the build path's input (`scc analytics`)", len(doc.Queries)),
		}
	}
	if doc.Queries[0].Compare != nil {
		return nil, &SessionRefusal{
			Code: SessionCodeCompare,
			Message: "a session spec may not declare `compare`: a baseline is lowered into a sibling " +
				"query, so the answer would be two statements rather than this endpoint's one",
		}
	}

	res := Compile(&doc, snap, req.Subject)
	if len(res.Rejected) > 0 || diagnostic.HasErrors(res.Diagnostics) {
		return nil, &SessionRefusal{
			Code:        sessionCompileCode(res),
			Message:     sessionCompileMessage(res),
			Diagnostics: res.Diagnostics,
			Rejected:    res.Rejected,
		}
	}

	files, man, slots, err := GenerateArtifacts(res, vocab)
	if err != nil {
		return nil, &SessionRefusal{
			Code:    SessionCodeGenerate,
			Message: err.Error(),
		}
	}
	if len(res.IR.Queries) != 1 {
		// Unreachable: no compare means no twin, and a query whose entity the
		// snapshot lacks was already refused above as a rejection. Guarded
		// rather than assumed, because the alternative is indexing a slice on
		// a belief.
		return nil, &SessionRefusal{
			Code:    SessionCodeGenerate,
			Message: fmt.Sprintf("the compile produced %d queries for a single-query session spec", len(res.IR.Queries)),
		}
	}
	q := res.IR.Queries[0]

	statement := SQLFile{}
	for _, f := range files {
		if f.QueryID == q.ID && f.Dialect == dialect {
			statement = f
			break
		}
	}
	if statement.SQL == "" {
		return nil, &SessionRefusal{
			Code:    SessionCodeGenerate,
			Message: fmt.Sprintf("no %s statement was generated for query %s", dialect, q.ID),
		}
	}

	entry := SQLQuery{}
	for _, e := range man.Queries {
		if e.ID == q.ID {
			entry = e
			break
		}
	}
	// A session statement lives in a response, not at a path. Clearing the
	// artifact names keeps the record honest without inventing a second
	// manifest shape the host would have to learn.
	entry.File = ""
	entry.Files = nil

	var querySlots []Slot
	for _, s := range slots.Queries {
		if s.QueryID == q.ID {
			querySlots = s.Slots
			break
		}
	}
	if querySlots == nil {
		querySlots = []Slot{}
	}

	return &SessionResult{
		ProtocolVersion: SessionProtocolVersion,
		App:             res.IR.App,
		SpecVersion:     res.IR.Version,
		Subject:         req.Subject,
		Dialect:         dialect,
		Statement: SessionStatement{
			Query:      entry,
			SQL:        statement.SQL,
			Slots:      querySlots,
			ScanTables: scanTablesOf(&q),
		},
	}, nil
}

// scanTablesOf enumerates the relations this statement's holes gate, in the
// order the statement scans them: its own FROM relation first, then each
// correlated EXISTS in declaration order.
//
// Deduplicated by entity because two requires over the same entity share one
// table — the host's map is keyed by entity, and a duplicate entry would only
// make the answer longer.
func scanTablesOf(q *QueryIR) []SessionScanTable {
	out := make([]SessionScanTable, 0, 1+len(q.Requires))
	seen := map[string]bool{}
	add := func(entity, table string) {
		if entity == "" || table == "" || seen[entity] {
			return
		}
		seen[entity] = true
		out = append(out, SessionScanTable{Entity: entity, Table: table})
	}
	add(q.Entity, q.Table)
	for i := range q.Requires {
		add(q.Requires[i].Entity, q.Requires[i].Table)
	}
	return out
}

// sessionCompileCode picks the refusal code for a failed compile.
//
// An authorization refusal outranks a diagnostic because it is the more
// specific answer: a query naming a forbidden field is refused FOR that field,
// and reporting it as a generic "invalid spec" would send the author looking at
// their syntax. When only diagnostics failed the compile, the declaration
// itself is what is wrong and SessionCodeSpecInvalid says so.
func sessionCompileCode(res *CompileResult) string {
	if len(res.Rejected) > 0 {
		return SessionCodeUnauthorized
	}
	return SessionCodeSpecInvalid
}

// sessionCompileMessage summarizes a failed compile in one line. The detail
// travels in Diagnostics / Rejected; this is the sentence a log line shows.
func sessionCompileMessage(res *CompileResult) string {
	if len(res.Rejected) > 0 {
		return fmt.Sprintf("the compile was refused for %d field(s) this subject may not read", len(res.Rejected))
	}
	return fmt.Sprintf("the session spec did not compile: %d diagnostic(s)", len(res.Diagnostics))
}
