package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

var migrations = []string{
	`PRAGMA journal_mode=WAL`,
	`PRAGMA synchronous=NORMAL`,
	`PRAGMA cache_size=-64000`,
	`PRAGMA busy_timeout=5000`,
	`PRAGMA foreign_keys=ON`,

	`CREATE TABLE IF NOT EXISTS projects (
		id          TEXT PRIMARY KEY,
		name        TEXT NOT NULL UNIQUE,
		api_key     TEXT NOT NULL UNIQUE,
		description TEXT NOT NULL DEFAULT '',
		created_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		updated_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	)`,

	`CREATE UNIQUE INDEX IF NOT EXISTS idx_projects_api_key ON projects(api_key)`,

	`CREATE TABLE IF NOT EXISTS log_entries (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
		timestamp   TEXT NOT NULL,
		service     TEXT NOT NULL DEFAULT 'default',
		level       TEXT NOT NULL DEFAULT 'INFO'
			CHECK (level IN ('DEBUG','INFO','WARN','ERROR','FATAL')),
		message     TEXT NOT NULL,
		metadata    TEXT NOT NULL DEFAULT '{}',
		created_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	)`,

	`CREATE INDEX IF NOT EXISTS idx_logs_project_ts ON log_entries(project_id, timestamp DESC)`,

	`CREATE INDEX IF NOT EXISTS idx_logs_errors ON log_entries(project_id, timestamp)
		WHERE level IN ('ERROR', 'FATAL')`,

	`CREATE INDEX IF NOT EXISTS idx_logs_service ON log_entries(project_id, service)`,

	`CREATE VIRTUAL TABLE IF NOT EXISTS log_entries_fts USING fts5(
		message,
		service,
		metadata,
		content='log_entries',
		content_rowid='id',
		tokenize='porter unicode61'
	)`,

	`CREATE TRIGGER IF NOT EXISTS log_entries_ai AFTER INSERT ON log_entries BEGIN
		INSERT INTO log_entries_fts(rowid, message, service, metadata)
		VALUES (new.id, new.message, new.service, new.metadata);
	END`,

	`CREATE TRIGGER IF NOT EXISTS log_entries_ad AFTER DELETE ON log_entries BEGIN
		INSERT INTO log_entries_fts(log_entries_fts, rowid, message, service, metadata)
		VALUES ('delete', old.id, old.message, old.service, old.metadata);
	END`,

	`CREATE TABLE IF NOT EXISTS retention_policies (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id      TEXT NOT NULL UNIQUE REFERENCES projects(id) ON DELETE CASCADE,
		max_age_hours   INTEGER NOT NULL DEFAULT 168,
		max_size_mb     INTEGER NOT NULL DEFAULT 500,
		enabled         INTEGER NOT NULL DEFAULT 1,
		created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	)`,

	`CREATE TABLE IF NOT EXISTS alerts (
		id                          TEXT PRIMARY KEY,
		project_id                  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
		name                        TEXT NOT NULL,
		channel_type                TEXT NOT NULL CHECK (channel_type IN ('email','slack','discord','telegram','webhook')),
		channel_config              TEXT NOT NULL DEFAULT '{}',
		query                       TEXT NOT NULL DEFAULT '',
		level_filter                TEXT NOT NULL DEFAULT 'ERROR,FATAL',
		threshold_count             INTEGER NOT NULL DEFAULT 5,
		threshold_window_seconds    INTEGER NOT NULL DEFAULT 60,
		cooldown_seconds            INTEGER NOT NULL DEFAULT 300,
		enabled                     INTEGER NOT NULL DEFAULT 1,
		last_fired_at               TEXT,
		created_at                  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		updated_at                  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	)`,

	`CREATE INDEX IF NOT EXISTS idx_alerts_project ON alerts(project_id)`,
}

func OpenDB(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_journal_mode=WAL&_synchronous=NORMAL&_busy_timeout=5000&_foreign_keys=ON&_cache_size=-64000")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	db.SetMaxOpenConns(1)

	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			db.Close()
			return nil, fmt.Errorf("migration: %w", err)
		}
	}

	return &Store{db: db}, nil
}

func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) Close() error { return s.db.Close() }
