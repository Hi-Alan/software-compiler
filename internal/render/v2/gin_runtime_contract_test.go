package v2

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"

	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// The gin target declares a *runtime recipe* in target.yaml: `prepare` writes
// subjects.json, and the skeleton's middleware reads it. The two are in
// different languages (a shell heredoc and a Go struct) and nothing in the
// type system connects them, so the connection is this file.
//
// impl-59's defect was exactly that gap: the table carried `id`/`roles`, the
// struct had none of those names, and `encoding/json` reported success while
// every subject decoded empty — an authenticated caller with no identity
// (closeout cap-audit-impl-59 §1). A test that only asserted "the JSON parses"
// stayed green throughout. These assertions therefore read the *skeleton's*
// tags rather than a copy of them: delete `json:"id"` from subject.go and this
// file goes red.

// ginNamedContract is the decode face of scc.Named as the target's own table
// writes it. Its tags are not free-standing: they are asserted equal to
// subject.go's (see skeletonStructTags), so this struct cannot drift from the
// skeleton it stands in for. It exists because templates/gin/skeleton is a
// nested Go module the repository root cannot import.
type ginNamedContract struct {
	SubjectID  string   `json:"id"`
	RoleList   []string `json:"roles"`
	Recognized bool     `json:"-"`
}

func ginSkeletonPath(t *testing.T, rel string) string {
	t.Helper()
	return filepath.Join(repoTemplatesRoot(t), "gin", "skeleton", filepath.FromSlash(rel))
}

// skeletonStructTags returns field name → json tag name ("-" kept as "-") for
// one struct type in a skeleton source file, read from the file the compiler
// actually ships rather than from a transcription of it.
func skeletonStructTags(t *testing.T, file, typeName string) map[string]string {
	t.Helper()
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	for _, decl := range parsed.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != typeName {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				t.Fatalf("%s: %s is not a struct", file, typeName)
			}
			tags := make(map[string]string, len(st.Fields.List))
			for _, field := range st.Fields.List {
				if field.Tag == nil || len(field.Names) == 0 {
					continue
				}
				raw, err := strconv.Unquote(field.Tag.Value)
				if err != nil {
					t.Fatalf("%s: %s.%s has an unreadable tag: %v", file, typeName, field.Names[0].Name, err)
				}
				name := strings.Split(reflect.StructTag(raw).Get("json"), ",")[0]
				if name == "" {
					continue // no json tag: the default field-name match, invisible to the table
				}
				tags[field.Names[0].Name] = name
			}
			return tags
		}
	}
	t.Fatalf("%s declares no type %s; the contract has no second party", file, typeName)
	return nil
}

// subjectTableFromTarget returns the JSON body target.yaml's `runtime.prepare`
// writes to subjects.json, extracted from the declared heredoc. Reading the
// manifest — not a fixture — is what makes a renamed key or a changed value
// shape fail here instead of in an acceptance run.
func subjectTableFromTarget(t *testing.T, target *Target) string {
	t.Helper()
	if target.Runtime == nil {
		t.Fatalf("gin declares no runtime; there is no credential table to check")
	}
	for _, step := range target.Runtime.Prepare {
		if !strings.Contains(step.Run, "subjects.json") {
			continue
		}
		script := strings.Split(step.Run, "\n")
		body := make([]string, 0, len(script))
		marker := ""
		for _, line := range script {
			trimmed := strings.TrimSpace(line)
			if marker == "" {
				if closed := strings.Index(trimmed, "<<'"); closed >= 0 {
					rest := trimmed[closed+3:]
					if end := strings.Index(rest, "'"); end > 0 {
						marker = rest[:end]
					}
				}
				continue
			}
			if trimmed == marker {
				break
			}
			body = append(body, line)
		}
		if marker == "" {
			t.Fatalf("the subjects.json prepare step writes no heredoc; this test cannot read the table:\n%s", step.Run)
		}
		if len(bytes.TrimSpace([]byte(strings.Join(body, "\n")))) == 0 {
			t.Fatalf("the subjects.json heredoc is empty; every token would resolve anonymous")
		}
		return strings.Join(body, "\n")
	}
	t.Fatalf("no runtime.prepare step writes subjects.json; the middleware's credential table has no producer")
	return ""
}

// TestGinSubjectTableMatchesSkeletonNamed pins the credential table against
// the struct that decodes it: same key names, same value shapes, and a
// non-empty identity + role set for every declared token. A table that decodes
// into empty fields is the failure mode this test exists for — it is silent in
// production, so it must be loud here.
func TestGinSubjectTableMatchesSkeletonNamed(t *testing.T) {
	target, err := LoadTarget(filepath.Join(repoTemplatesRoot(t), "gin"))
	if err != nil {
		t.Fatalf("load gin target: %v", err)
	}
	skeleton := ginSkeletonPath(t, "scc/subject.go")

	// 1. The stand-in struct and the shipped struct agree on the whole decode
	// face, in both directions: a tag removed from subject.go breaks decoding
	// just as surely as one renamed, and a tag *added* there would ask the
	// table for a key this test does not check.
	want := skeletonStructTags(t, skeleton, "Named")
	got := map[string]string{}
	contractType := reflect.TypeOf(ginNamedContract{})
	for i := 0; i < contractType.NumField(); i++ {
		field := contractType.Field(i)
		got[field.Name] = strings.Split(field.Tag.Get("json"), ",")[0]
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("scc.Named's json tags drifted from the table's decode contract\n"+
			" subject.go: %v\n test:       %v\n"+
			"the table target.yaml writes must reach these fields", want, got)
	}
	for _, required := range []struct{ field, key string }{{"SubjectID", "id"}, {"RoleList", "roles"}} {
		if want[required.field] != required.key {
			t.Fatalf("scc.Named.%s must decode %q (the table's key), got tag %q", required.field, required.key, want[required.field])
		}
	}
	if want["Recognized"] != "-" {
		t.Fatalf("scc.Named.Recognized must not decode from the file (tag %q): a credential table names principals, it does not authenticate them", want["Recognized"])
	}

	// 2. The declared table decodes into that struct with an identity and a
	// role set for every token. DisallowUnknownFields turns a key the struct
	// would silently drop into an error here.
	body := subjectTableFromTarget(t, target)
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.DisallowUnknownFields()
	var table map[string]ginNamedContract
	if err := decoder.Decode(&table); err != nil {
		t.Fatalf("the declared subject table does not decode into scc.Named's shape: %v\n%s", err, body)
	}
	if len(table) == 0 {
		t.Fatalf("the declared subject table carries no tokens; every scenario would run anonymous")
	}
	for token, subject := range table {
		if subject.SubjectID == "" {
			t.Errorf("%s: the table's `id` did not reach the subject id — the token would authenticate as nobody", token)
		}
		if len(subject.RoleList) == 0 {
			t.Errorf("%s: the table's `roles` did not reach the role set — the subject would hold no role", token)
		}
		if subject.Recognized {
			t.Errorf("%s: the file claimed recognition; Recognized is the middleware's act, not the table's", token)
		}
	}

	// 3. The negative half of the same property: a row that *tries* to
	// authenticate itself is ignored, so the tag cannot be "helpfully" restored
	// without this failing.
	var forged ginNamedContract
	if err := json.Unmarshal([]byte(`{"id":"finance","roles":["finance"],"recognized":true}`), &forged); err != nil {
		t.Fatalf("decode a forged row: %v", err)
	}
	if forged.Recognized {
		t.Fatal("scc.Named decodes `recognized` from the file: a table row can authenticate itself")
	}
}

// TestGinMigrationListIsNotEmpty is the other half of the runtime contract the
// skeleton's ApplyMigrations depends on: the ledger is only worth anything if
// the artifact it embeds carries scripts. A recipe that renders no migration
// leaves `//go:embed migrations/*.sql` unsatisfied and the ledger vacuous, and
// both failures surface far from here (artifact build / first start).
func TestGinMigrationListIsNotEmpty(t *testing.T) {
	target, err := LoadTarget(filepath.Join(repoTemplatesRoot(t), "gin"))
	if err != nil {
		t.Fatalf("load gin target: %v", err)
	}
	r, err := New(target)
	if err != nil {
		t.Fatalf("new renderer: %v", err)
	}
	ctx := &EntityContext{
		Entity:      tir.Entity{Name: "Invoice", Table: "invoices"},
		ColumnsBody: ",\n  amount INTEGER NOT NULL",
	}
	overlay, ok := r.Registry.Get("migration")
	if !ok {
		t.Fatal("gin declares no migration overlay; the artifact would embed an empty set")
	}
	rendered, err := r.execTemplate(overlay.Template, ctx)
	if err != nil {
		t.Fatalf("render migration: %v", err)
	}
	if !strings.Contains(rendered, "CREATE TABLE invoices") {
		t.Fatalf("the built-in migration must create the entity's table, got:\n%s", rendered)
	}
	slot, err := target.Slot("migration", ctx)
	if err != nil {
		t.Fatalf("resolve the migration slot: %v", err)
	}
	if want := target.Root + "/migrations/"; !strings.HasPrefix(slot, want) || !strings.HasSuffix(slot, ".sql") {
		t.Fatalf("the migration slot must land in %s*.sql (the set the artifact embeds), got %q", want, slot)
	}
}
