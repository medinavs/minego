// Package store is the persistence layer: a SQLite database (pure-Go driver)
// with repositories implementing the core repository interfaces.
package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // pure-Go driver, registered as "sqlite"
)

// Open opens (creating if needed) the SQLite database at path and applies the
// schema. Pass ":memory:" for tests.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // sqlite: serialize writers, simplest correct default
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA busy_timeout=5000",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("%s: %w", pragma, err)
		}
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// ponytail: plain CREATE-IF-NOT-EXISTS, no migration framework. When the schema
// needs to change destructively, add a user_version pragma + versioned steps.
func migrate(db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS servers (
	id         TEXT PRIMARY KEY,
	name       TEXT NOT NULL,
	dir        TEXT NOT NULL,
	type       TEXT NOT NULL,
	mc_version TEXT NOT NULL,
	memory_mb  INTEGER NOT NULL,
	java_path   TEXT NOT NULL,
	jar_name    TEXT NOT NULL,
	launch_args TEXT NOT NULL DEFAULT '[]',
	created_at  INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS schedules (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	server_id TEXT NOT NULL,
	cron      TEXT NOT NULL,
	action    TEXT NOT NULL,
	command   TEXT NOT NULL DEFAULT '',
	enabled   INTEGER NOT NULL DEFAULT 1
);`
	_, err := db.Exec(schema)
	return err
}
