package store

import (
	"context"
	"fmt"
	"time"
)

type policy struct {
	projectID   string
	maxAgeHours int
	maxSizeMB   int
}

func (s *Store) EnforceRetention(ctx context.Context) error {
	// Collect policies first to avoid holding rows while executing deletes
	rows, err := s.db.QueryContext(ctx,
		`SELECT project_id, max_age_hours, max_size_mb FROM retention_policies WHERE enabled = 1`,
	)
	if err != nil {
		return err
	}

	var policies []policy
	for rows.Next() {
		var p policy
		if err := rows.Scan(&p.projectID, &p.maxAgeHours, &p.maxSizeMB); err != nil {
			rows.Close()
			return err
		}
		policies = append(policies, p)
	}
	rows.Close()

	for _, p := range policies {
		cutoff := time.Now().UTC().Add(-time.Duration(p.maxAgeHours) * time.Hour).Format(time.RFC3339Nano)
		if _, err := s.db.ExecContext(ctx,
			`DELETE FROM log_entries WHERE project_id = ? AND timestamp < ?`,
			p.projectID, cutoff,
		); err != nil {
			return fmt.Errorf("delete by age for %s: %w", p.projectID, err)
		}

		var count int64
		if err := s.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM log_entries WHERE project_id = ?`, p.projectID,
		).Scan(&count); err != nil {
			return err
		}
		estimatedSizeMB := count * 500 / (1024 * 1024)
		if int(estimatedSizeMB) > p.maxSizeMB {
			excess := int(estimatedSizeMB) - p.maxSizeMB
			rowsToDelete := int64(excess) * 1024 * 1024 / 500
			if rowsToDelete > 0 {
				if _, err := s.db.ExecContext(ctx,
					`DELETE FROM log_entries WHERE id IN (
						SELECT id FROM log_entries WHERE project_id = ?
						ORDER BY timestamp ASC LIMIT ?
					)`, p.projectID, rowsToDelete,
				); err != nil {
					return fmt.Errorf("delete by size for %s: %w", p.projectID, err)
				}
			}
		}
	}

	return nil
}

// RunRetention periodically enforces retention policies.
func (s *Store) RunRetention(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = s.EnforceRetention(ctx)
		}
	}
}
