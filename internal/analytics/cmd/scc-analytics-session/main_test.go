package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
)

// This file drives the WHOLE program — flags, application loading, target
// discovery, the compile, the JSON envelope and the exit status — through
// run(). It exists because the program is the seam a deployed host talks to:
// internal/analytics/session_test.go proves the lowering, and this proves the
// thing that actually gets released.
//
// The oracle is the committed golden. The corpus input is compiled to a
// statement and compared byte for byte with the sql/<id>.<dialect>.sql that
// `scc conformance analytics.x6` already pins, so "the session path and the
// build path answer identically" is checked against the build's own output
// rather than against a second transcription of it.

const (
	corpusInput   = "../../../../conformance/extensions/analytics.x6/input"
	corpusGolden  = "../../../../conformance/extensions/analytics.x6/expected"
	corpusSubject = "finance"
)

// corpusRequest loads the corpus document and keeps `keep` queries from it.
//
// Reading the corpus's own analysis.yaml (rather than a copy pasted here) keeps
// this test honest about what the build compiles: if the corpus query changes,
// the golden changes with it and this test follows both.
func corpusRequest(t *testing.T, keep int) analytics.SessionRequest {
	t.Helper()

	doc, diags, err := analytics.Load(filepath.Join(corpusInput, analytics.DefaultFilename))
	if err != nil {
		t.Fatalf("load corpus spec: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("corpus spec did not decode: %v", diags)
	}
	if len(doc.Queries) < keep {
		t.Fatalf("corpus spec carries %d queries, the test needs %d", len(doc.Queries), keep)
	}

	return analytics.SessionRequest{
		Version: analytics.SessionProtocolVersion,
		Subject: corpusSubject,
		Dialect: analytics.DialectSQLite,
		Spec: &analytics.Document{
			Version: doc.Version,
			App:     doc.App,
			Queries: append([]analytics.Query(nil), doc.Queries[:keep]...),
		},
	}
}

// invoke runs the program with the given request and returns its exit status
// and streams.
func invoke(t *testing.T, req analytics.SessionRequest) (int, string, string) {
	t.Helper()

	body, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("encode request: %v", err)
	}

	return invokeBody(t, body)
}

// invokeBody runs the program with exactly the bytes given, so a test can send
// a request the typed struct could not express (an unknown key, a wrong type).
func invokeBody(t *testing.T, body []byte) (int, string, string) {
	t.Helper()

	var stdout, stderr bytes.Buffer
	code := run(
		[]string{"-app=" + corpusInput, "-templates=../../../../templates", "-backend=laravel"},
		bytes.NewReader(body),
		&stdout,
		&stderr,
	)
	return code, stdout.String(), stderr.String()
}

// TestRunCompilesTheCorpusQueryToTheCommittedStatement is the release gate:
// the program's answer is the build's statement.
func TestRunCompilesTheCorpusQueryToTheCommittedStatement(t *testing.T) {
	code, stdout, stderr := invoke(t, corpusRequest(t, 1))
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr:\n%s", code, stderr)
	}

	var result analytics.SessionResult
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("the answer is not a session result: %v\n%s", err, stdout)
	}

	golden, err := os.ReadFile(filepath.Join(corpusGolden, "sql", "visits_by_status.sqlite.sql"))
	if err != nil {
		t.Fatalf("read golden statement: %v", err)
	}

	if result.Statement.SQL != string(golden) {
		t.Errorf("the session statement differs from the committed one:\nsession:\n%s\ngolden:\n%s",
			result.Statement.SQL, golden)
	}
	if result.Dialect != analytics.DialectSQLite {
		t.Errorf("dialect = %q, want sqlite", result.Dialect)
	}
	if len(result.Statement.Slots) == 0 {
		t.Error("the corpus query scans a relation with a row-visibility hole; the answer must describe it")
	}
	if len(result.Statement.Query.Columns) == 0 {
		t.Error("the answer carries no column list; the host zero-fills and projects from it")
	}
}

// TestRunRefusesWithAnEnvelopeAndAFailedStatus pins the failure contract: a
// refusal is a JSON document on stdout with an error code, and a non-zero exit.
//
// The host reads the envelope, not the exit status, so an envelope missing on a
// refusal would surface as a 500 transport fault instead of the actionable
// `session_multi_query`.
func TestRunRefusesWithAnEnvelopeAndAFailedStatus(t *testing.T) {
	code, stdout, stderr := invoke(t, corpusRequest(t, 2))
	if code == 0 {
		t.Fatalf("a two-query session spec must not exit 0; stdout:\n%s", stdout)
	}

	var envelope struct {
		Error *analytics.SessionRefusal `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("the refusal is not JSON: %v\n%s", err, stdout)
	}
	if envelope.Error == nil {
		t.Fatalf("the refusal carries no error member:\n%s", stdout)
	}
	if envelope.Error.Code != analytics.SessionCodeMultiQuery {
		t.Errorf("code = %q, want %q", envelope.Error.Code, analytics.SessionCodeMultiQuery)
	}
	if stderr == "" {
		t.Error("a refusal must also tell the operator on stderr")
	}
}

// TestRunDecodesTheSpecStrictly is the PROC-004 arm of the session contract.
//
// The envelope arrives as JSON, and json.Unmarshal ignores keys it does not
// know. If the program decoded the spec that way, a spec misspelling
// `measures` as `metircs` would compile to a query with no measure — the
// silently-different-question failure the build path's strict decoder exists to
// prevent. The program therefore hands the spec's own bytes to
// analytics.Decode, and this is what proves it.
func TestRunDecodesTheSpecStrictly(t *testing.T) {
	body := []byte(`{
	  "version": "1",
	  "subject": "finance",
	  "dialect": "sqlite",
	  "spec": {
	    "version": "0.1",
	    "app": "analytics_x6",
	    "queries": [{"id": "q", "entity": "Visit", "metircs": [{"name": "n", "agg": "count"}]}]
	  }
	}`)

	code, stdout, _ := invokeBody(t, body)
	if code == 0 {
		t.Fatalf("an unknown spec key must be refused; stdout:\n%s", stdout)
	}

	var envelope struct {
		Error *analytics.SessionRefusal `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil || envelope.Error == nil {
		t.Fatalf("the refusal is not a session envelope: %v\n%s", err, stdout)
	}
	if envelope.Error.Code != analytics.SessionCodeSpecInvalid {
		t.Errorf("code = %q, want %q", envelope.Error.Code, analytics.SessionCodeSpecInvalid)
	}
	codes := make([]string, 0, len(envelope.Error.Diagnostics))
	for _, d := range envelope.Error.Diagnostics {
		codes = append(codes, d.Code)
	}
	if len(codes) != 1 || codes[0] != "PROC-004" {
		t.Errorf("diagnostics = %v, want exactly PROC-004", codes)
	}
}
