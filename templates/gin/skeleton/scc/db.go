// Package scc is the gin target's runtime support library.
//
// It is static content: the compiler copies it into every artifact unchanged,
// and the generated code beside it calls it. Everything here is *mechanism* —
// how a request is paginated, how a decimal is narrowed, how a window bound is
// computed — while every *convention* (which files exist, where they go, which
// route a resource sits on, how a column is spelled) stays in the target's own
// data. A reader asking "why is the list envelope shaped like this" ends up in
// templates/gin, not here.
package scc

import (
	"database/sql"
	"fmt"
	"io/fs"
	"sort"

	// The engine. It is a pure-Go SQLite: no cgo, so the artifact builds
	// anywhere the Go toolchain runs and links into one binary.
	_ "modernc.org/sqlite"
)

// Open opens the artifact's SQLite database.
//
// SQLite is the declared engine of this target, and one connection is the
// honest configuration for a file-backed database: a pool would let two
// writers race for the same file lock. The pragmas are set on that single
// connection, which is also why they hold for every statement the process
// runs.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", path, err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return nil, err
	}
	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping sqlite %s: %w", path, err)
	}
	return db, nil
}

// schemaMigrationsDDL is the ledger that makes ApplyMigrations idempotent: one
// row per script that ran to completion, keyed by the script's file name.
const schemaMigrationsDDL = `CREATE TABLE IF NOT EXISTS schema_migrations (
	name       TEXT PRIMARY KEY,
	applied_at TEXT NOT NULL DEFAULT (datetime('now'))
)`

// ApplyMigrations executes the migration scripts the compiler emitted that this
// database has not seen yet, in file-name order, inside one transaction. The
// scripts are embedded in the binary (the artifact's own migrations
// directory), so starting the service needs no source tree beside it.
//
// Idempotence is the ledger's, not the scripts': the generated DDL is a plain
// CREATE TABLE and would fail on a second pass. Skipping a name already in
// schema_migrations is what lets `-check`, a first start, a second start and a
// reset that re-applies migrations all run against the same app.db.
//
// Each script is executed as a whole: a migration may hold several statements,
// and splitting them on semicolons would break on any literal that contains
// one. Its statements and its ledger row commit together, so a script that
// fails leaves neither half behind.
func ApplyMigrations(db *sql.DB, migrations fs.FS) error {
	entries, err := fs.ReadDir(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	// Rollback after a successful Commit is a no-op, so this one defer covers
	// every early return below.
	defer tx.Rollback()

	if _, err := tx.Exec(schemaMigrationsDDL); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	applied, err := appliedMigrations(tx)
	if err != nil {
		return err
	}
	for _, name := range names {
		if applied[name] {
			continue
		}
		body, err := fs.ReadFile(migrations, "migrations/"+name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		if _, err := tx.Exec(string(body)); err != nil {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
		if _, err := tx.Exec("INSERT INTO schema_migrations (name) VALUES (?)", name); err != nil {
			return fmt.Errorf("record migration %s: %w", name, err)
		}
	}
	return tx.Commit()
}

// appliedMigrations reads the ledger into the set of file names it records.
func appliedMigrations(tx *sql.Tx) (map[string]bool, error) {
	rows, err := tx.Query("SELECT name FROM schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("read schema_migrations: %w", err)
	}
	defer rows.Close()

	applied := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("read schema_migrations: %w", err)
		}
		applied[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read schema_migrations: %w", err)
	}
	return applied, nil
}
