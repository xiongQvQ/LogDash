package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/xiongQvQ/LogDash/internal/model"
)

func (s *Store) InsertLogs(ctx context.Context, entries []model.LogEntry) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO log_entries (project_id, timestamp, service, level, message, metadata, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	now := time.Now().UTC().Format(time.RFC3339Nano)
	for i := range entries {
		ts := entries[i].Timestamp.UTC().Format(time.RFC3339Nano)
		meta := string(entries[i].Metadata)
		if meta == "" || meta == "null" {
			meta = "{}"
		}
		_, err := stmt.ExecContext(ctx,
			entries[i].ProjectID,
			ts,
			entries[i].Service,
			string(entries[i].Level),
			entries[i].Message,
			meta,
			now,
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) QueryLogs(ctx context.Context, f model.LogFilter) ([]model.LogEntry, bool, error) {
	f.Normalize()
	var conditions []string
	args := []any{f.ProjectID}

	conditions = append(conditions, "project_id = ?")

	if len(f.Levels) > 0 {
		placeholders := make([]string, len(f.Levels))
		for i, l := range f.Levels {
			placeholders[i] = "?"
			args = append(args, string(l))
		}
		conditions = append(conditions, fmt.Sprintf("level IN (%s)", strings.Join(placeholders, ",")))
	}
	if f.Service != "" {
		conditions = append(conditions, "service = ?")
		args = append(args, f.Service)
	}
	if !f.From.IsZero() {
		conditions = append(conditions, "timestamp >= ?")
		args = append(args, f.From.UTC().Format(time.RFC3339Nano))
	}
	if !f.To.IsZero() {
		conditions = append(conditions, "timestamp <= ?")
		args = append(args, f.To.UTC().Format(time.RFC3339Nano))
	}
	if f.Cursor > 0 {
		if f.Sort == "desc" {
			conditions = append(conditions, "id < ?")
		} else {
			conditions = append(conditions, "id > ?")
		}
		args = append(args, f.Cursor)
	}

	order := "DESC"
	if f.Sort == "asc" {
		order = "ASC"
	}

	query := fmt.Sprintf(
		`SELECT id, project_id, timestamp, service, level, message, metadata, created_at
		 FROM log_entries WHERE %s ORDER BY id %s LIMIT ?`,
		strings.Join(conditions, " AND "), order,
	)
	args = append(args, f.Limit+1) // fetch one extra to determine has_more

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	var results []model.LogEntry
	for rows.Next() {
		var e model.LogEntry
		var ts, ca, level, meta string
		if err := rows.Scan(&e.ID, &e.ProjectID, &ts, &e.Service, &level, &e.Message, &meta, &ca); err != nil {
			return nil, false, err
		}
		e.Level = model.LogLevel(level)
		e.Timestamp, _ = time.Parse(time.RFC3339Nano, ts)
		e.CreatedAt, _ = time.Parse(time.RFC3339Nano, ca)
		if meta != "" && meta != "{}" {
			e.Metadata = json.RawMessage(meta)
		} else {
			e.Metadata = json.RawMessage("{}")
		}
		results = append(results, e)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}

	hasMore := len(results) > f.Limit
	if hasMore {
		results = results[:f.Limit]
	}

	return results, hasMore, nil
}

func (s *Store) GetLogByID(ctx context.Context, id int64) (*model.LogEntry, error) {
	var e model.LogEntry
	var ts, ca, level, meta string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, project_id, timestamp, service, level, message, metadata, created_at
		 FROM log_entries WHERE id = ?`, id,
	).Scan(&e.ID, &e.ProjectID, &ts, &e.Service, &level, &e.Message, &meta, &ca)
	if err != nil {
		return nil, err
	}
	e.Level = model.LogLevel(level)
	e.Timestamp, _ = time.Parse(time.RFC3339Nano, ts)
	e.CreatedAt, _ = time.Parse(time.RFC3339Nano, ca)
	if meta != "" && meta != "{}" {
		e.Metadata = json.RawMessage(meta)
	} else {
		e.Metadata = json.RawMessage("{}")
	}
	return &e, nil
}
