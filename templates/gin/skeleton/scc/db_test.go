package scc

import (
	"database/sql"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// The scripts below are the generated shape: a plain CREATE TABLE, which is
// exactly why a second pass over the same database must be skipped rather than
// executed. Each name carries the timestamp index prefix the compiler emits.
const (
	createInvoices = "20000101000000_01_create_invoices.sql"
	createSaved    = "20000101000000_02_create_saved_views_for_invoices.sql"
)

// migrationFS returns a fresh stand-in for the artifact's embedded migrations.
func migrationFS() fstest.MapFS {
	return fstest.MapFS{
		"migrations/" + createInvoices: &fstest.MapFile{
			Data: []byte("CREATE TABLE invoices (id INTEGER PRIMARY KEY, memo TEXT);"),
		},
		"migrations/" + createSaved: &fstest.MapFile{
			Data: []byte("CREATE TABLE invoices_saved_views (id INTEGER PRIMARY KEY);"),
		},
	}
}

func openTempDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatalf("open the test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// ledgerNames reads schema_migrations. It fails when the ledger is absent, so a
// test can tell "recorded nothing" apart from "recorded something".
func ledgerNames(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query("SELECT name FROM schema_migrations ORDER BY name")
	if err != nil {
		t.Fatalf("read schema_migrations: %v", err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan schema_migrations: %v", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read schema_migrations: %v", err)
	}
	return names
}

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var n int
	err := db.QueryRow(
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", name,
	).Scan(&n)
	if err != nil {
		t.Fatalf("look up table %s: %v", name, err)
	}
	return n == 1
}

// TestApplyMigrationsIsIdempotent is the reset recipe's regression: `-check`
// leaves a fully migrated app.db behind, and the start that follows it must
// succeed rather than trip over its own CREATE TABLE.
func TestApplyMigrationsIsIdempotent(t *testing.T) {
	db := openTempDB(t)
	migrations := migrationFS()

	if err := ApplyMigrations(db, migrations); err != nil {
		t.Fatalf("first apply: %v", err)
	}
	if !tableExists(t, db, "invoices") || !tableExists(t, db, "invoices_saved_views") {
		t.Fatal("first apply did not create the declared tables")
	}

	if err := ApplyMigrations(db, migrations); err != nil {
		t.Fatalf("second apply over the same database: %v", err)
	}
	names := ledgerNames(t, db)
	if len(names) != 2 {
		t.Fatalf("ledger after two applies = %v, want both scripts recorded once", names)
	}
	if names[0] != createInvoices || names[1] != createSaved {
		t.Errorf("ledger names = %v, want %v in file-name order", names, []string{createInvoices, createSaved})
	}
}

// TestApplyMigrationsRunsOnlyTheScriptsItHasNotSeen keeps the other half of the
// ledger's job: a build that emits a new migration applies just that one, so an
// existing database grows the schema without replaying what it already holds.
func TestApplyMigrationsRunsOnlyTheScriptsItHasNotSeen(t *testing.T) {
	db := openTempDB(t)
	first := migrationFS()
	delete(first, "migrations/"+createSaved)
	if err := ApplyMigrations(db, first); err != nil {
		t.Fatalf("first apply: %v", err)
	}

	// The next build emits the second script beside the first. Replaying the
	// first would fail on its existing table, so reaching a clean return is
	// itself the proof that it was skipped.
	if err := ApplyMigrations(db, migrationFS()); err != nil {
		t.Fatalf("apply the grown migration set: %v", err)
	}
	if !tableExists(t, db, "invoices_saved_views") {
		t.Fatal("the new script did not run")
	}
	if got := ledgerNames(t, db); len(got) != 2 {
		t.Errorf("ledger = %v, want both scripts recorded once", got)
	}
}

// TestApplyMigrationsRecordsNothingWhenAScriptFails pins the atomicity the
// ledger depends on: a script's statements and its row commit together, so a
// failed migration leaves neither a half-built schema nor a name that would
// make the next attempt skip it.
func TestApplyMigrationsRecordsNothingWhenAScriptFails(t *testing.T) {
	db := openTempDB(t)
	migrations := fstest.MapFS{
		"migrations/" + createInvoices: &fstest.MapFile{
			Data: []byte("CREATE TABLE invoices (id INTEGER PRIMARY KEY);"),
		},
		"migrations/" + createSaved: &fstest.MapFile{
			Data: []byte("CREATE TABLE oops ("),
		},
	}

	if err := ApplyMigrations(db, migrations); err == nil {
		t.Fatal("a malformed script applied cleanly")
	}
	// The ledger table and the scripts share one transaction, so a failed run
	// rolls back the ledger's very existence, let alone a row in it.
	if tableExists(t, db, "schema_migrations") {
		t.Error("a failed run left a ledger behind")
	}
	if tableExists(t, db, "invoices") {
		t.Error("the script ahead of the failure was left half-committed")
	}
}
