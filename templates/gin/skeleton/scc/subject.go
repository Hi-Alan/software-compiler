package scc

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// The authorization face.
//
// The compiler emits the policy facts — the role grants, the ownership column,
// the guarded actions — and this file supplies the mechanism that resolves a
// request onto a subject and asks the policy its two questions ("may this role
// do this action at all" and "may this subject do it to this record"). The
// credential that identifies the subject is host-assembled, exactly as the SRA
// wiring is on the PHP side: the artifact asks, the host answers.
//
// A request with no recognizable credential is an unauthenticated subject, not
// an error: whether that subject may act is the policy's verdict, and 401 is
// one of the answers it can give.

// Subject is the caller a request resolves to.
type Subject interface {
	// Authenticated reports whether a credential was recognized.
	Authenticated() bool
	// ID is the subject's principal id (the ownership comparison's operand).
	ID() string
	// Roles is the subject's role set.
	Roles() []string
}

// anonymous is the subject of a request that carried no credential.
type anonymous struct{}

func (anonymous) Authenticated() bool { return false }
func (anonymous) ID() string          { return "" }
func (anonymous) Roles() []string     { return nil }

// Named is a recognized subject: one id and its role set.
//
// The JSON names are the host credential table's — target.yaml's
// runtime.prepare writes subjects.json as a token keyed to {"id", "roles"} —
// and they are not the Go field names, so the tags are the whole contract
// between that file and this struct.
//
// Recognized is not the file's to claim. It is the middleware's act when a
// token matches a row, which is why the tag keeps it out of the decode: a
// credential table names principals, it does not authenticate them.
type Named struct {
	SubjectID  string   `json:"id"`
	RoleList   []string `json:"roles"`
	Recognized bool     `json:"-"`
}

// Authenticated implements Subject.
func (n Named) Authenticated() bool { return n.Recognized }

// ID implements Subject.
func (n Named) ID() string { return n.SubjectID }

// Roles implements Subject.
func (n Named) Roles() []string { return n.RoleList }

// Anonymous is the subject every unrecognized request resolves to.
var Anonymous Subject = anonymous{}

// SubjectKey is the context key the middleware stores the subject under.
const SubjectKey = "scc.subject"

// SubjectMiddleware resolves the request's credential through the host's token
// table and stores the resulting subject. A token the table does not carry
// yields the anonymous subject rather than a rejection: the policy — not the
// transport — decides whether anonymous may act.
func SubjectMiddleware(tokens map[string]Named) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if token == "" {
			c.Set(SubjectKey, Anonymous)
			c.Next()
			return
		}
		if named, ok := tokens[token]; ok {
			named.Recognized = true
			c.Set(SubjectKey, Subject(named))
			c.Next()
			return
		}
		c.Set(SubjectKey, Anonymous)
		c.Next()
	}
}

// SubjectOf reads the request's subject; a request that never passed the
// middleware is anonymous.
func SubjectOf(c *gin.Context) Subject {
	value, ok := c.Get(SubjectKey)
	if !ok {
		return Anonymous
	}
	subject, ok := value.(Subject)
	if !ok {
		return Anonymous
	}
	return subject
}

// Holds reports whether any of the subject's roles is in the granted set —
// the closure rule the role grants declare, evaluated once per request.
func Holds(subject Subject, roles []string) bool {
	for _, role := range subject.Roles() {
		for _, want := range roles {
			if role == want {
				return true
			}
		}
	}
	return false
}
