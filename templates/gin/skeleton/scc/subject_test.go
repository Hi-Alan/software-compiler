package scc

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// The credential table has two owners the compiler does not hold: target.yaml's
// runtime.prepare writes subjects.json, and the artifact's loadSubjects decodes
// it. This file pins the shape they agree on — a token keyed to `id` and
// `roles`, spelled in JSON and not in Go — because a drift between the two is
// silent at load time: every subject arrives with an empty id, and the only
// place it surfaces is an authorization decision.
//
// The rows below are target.yaml's own table, spelled byte for byte at its
// shape (a subset of the six rows it writes).
const subjectsJSON = `{
  "tok-finance": {"id": "finance", "roles": ["finance"]},
  "tok-sales": {"id": "sales", "roles": ["sales"]},
  "tok-manager": {"id": "manager", "roles": ["manager"]},
  "tok-general_manager": {"id": "general_manager", "roles": ["general_manager"]}
}`

// resolve runs one request through SubjectMiddleware over table and returns
// the subject the handler saw.
func resolve(t *testing.T, table map[string]Named, authorization string) Subject {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(SubjectMiddleware(table))

	var seen Subject
	engine.GET("/probe", func(c *gin.Context) {
		seen = SubjectOf(c)
		c.Status(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/probe", nil)
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	engine.ServeHTTP(httptest.NewRecorder(), request)
	if seen == nil {
		t.Fatal("the handler never ran")
	}
	return seen
}

// TestCredentialTableResolvesIdentities is the regression the JSON tags carry:
// a table in target.yaml's shape must resolve every listed token to the id and
// role set its row declares, recognized.
func TestCredentialTableResolvesIdentities(t *testing.T) {
	var table map[string]Named
	if err := json.Unmarshal([]byte(subjectsJSON), &table); err != nil {
		t.Fatalf("decode the credential table target.yaml writes: %v", err)
	}
	if len(table) == 0 {
		t.Fatal("the credential table decoded empty")
	}

	for token := range table {
		subject := resolve(t, table, "Bearer "+token)
		if !subject.Authenticated() {
			t.Errorf("%s: token from the table resolved unauthenticated", token)
		}
		if got := subject.ID(); got == "" {
			t.Errorf("%s: subject id is empty — the table's `id` did not reach Named.SubjectID", token)
		} else if want := table[token].SubjectID; got != want {
			t.Errorf("%s: subject id = %q, want %q", token, got, want)
		}
		roles := subject.Roles()
		if len(roles) == 0 {
			t.Errorf("%s: role set is empty — the table's `roles` did not reach Named.RoleList", token)
			continue
		}
		if want := table[token].RoleList; len(roles) != len(want) {
			t.Errorf("%s: roles = %v, want %v", token, roles, want)
		}
	}
}

// TestUnlistedCredentialsResolveAnonymous keeps the other half of the
// middleware's contract: the table is the whole truth about who is recognized,
// and everything outside it is anonymous rather than rejected.
func TestUnlistedCredentialsResolveAnonymous(t *testing.T) {
	var table map[string]Named
	if err := json.Unmarshal([]byte(subjectsJSON), &table); err != nil {
		t.Fatalf("decode the credential table: %v", err)
	}

	cases := map[string]string{
		"no header":     "",
		"unknown token": "Bearer tok-nobody",
	}
	for name, authorization := range cases {
		subject := resolve(t, table, authorization)
		if subject.Authenticated() {
			t.Errorf("%s: resolved authenticated", name)
		}
		if got := subject.ID(); got != "" {
			t.Errorf("%s: id = %q, want the empty operand", name, got)
		}
		if roles := subject.Roles(); roles != nil {
			t.Errorf("%s: roles = %v, want nil", name, roles)
		}
	}
}
