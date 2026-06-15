package store

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode"

	"github.com/xiongQvQ/LogDash/internal/model"
)

// sanitizeFTS5Query escapes special FTS5 syntax characters to prevent
// injection and syntax errors. The result is safe for MATCH expressions.
func sanitizeFTS5Query(q string) string {
	var b strings.Builder
	for _, r := range q {
		switch r {
		case '*', '"', '^', '(', ')', '+', '-':
			b.WriteRune(' ')
		default:
			if unicode.IsPrint(r) {
				b.WriteRune(r)
			}
		}
	}
	cleaned := strings.TrimSpace(b.String())
	if cleaned == "" {
		return "*"
	}
	// Wrap entire input in double quotes so FTS5 treats it as a literal phrase
	// rather than interpreting AND/OR/NOT/NEAR as boolean operators.
	// Also escape any internal double-quote characters.
	cleaned = strings.ReplaceAll(cleaned, `"`, `""`)
	return `"` + cleaned + `"`
}

func (s *Store) SearchLogs(ctx context.Context, f model.LogFilter) ([]model.LogEntry, bool, error) {
	f.Normalize()

	ftsQuery := sanitizeFTS5Query(f.Query)

	rows, err := s.db.QueryContext(ctx,
		`SELECT id, project_id, timestamp, service, level, message, metadata, created_at
		 FROM log_entries
		 WHERE id IN (SELECT rowid FROM log_entries_fts WHERE log_entries_fts MATCH ?)
		 AND project_id = ?
		 ORDER BY id DESC
		 LIMIT ?`,
		ftsQuery, f.ProjectID, f.Limit+1,
	)
	if err != nil {
		return s.QueryLogs(ctx, f)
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
