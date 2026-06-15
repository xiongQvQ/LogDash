package store

import (
	"context"
	"fmt"
	"time"

	"github.com/xiongQvQ/LogDash/internal/model"
)

func (s *Store) GetStats(ctx context.Context, projectID string, from, to time.Time) (*model.StatsResponse, error) {
	resp := &model.StatsResponse{}

	var conditions []string
	args := []any{projectID}
	conditions = append(conditions, "project_id = ?")

	if !from.IsZero() {
		conditions = append(conditions, "timestamp >= ?")
		args = append(args, from.UTC().Format(time.RFC3339Nano))
	}
	if !to.IsZero() {
		conditions = append(conditions, "timestamp <= ?")
		args = append(args, to.UTC().Format(time.RFC3339Nano))
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + conditions[0]
		for _, c := range conditions[1:] {
			whereClause += " AND " + c
		}
	}

	// Total logs
	row := s.db.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT COUNT(*) FROM log_entries %s`, whereClause), args...)
	if err := row.Scan(&resp.TotalLogs); err != nil {
		return nil, err
	}

	// Error count
	errArgs := append([]any{}, args...)
	row = s.db.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT COUNT(*) FROM log_entries %s AND level = 'ERROR'`, whereClause), errArgs...)
	if err := row.Scan(&resp.ErrorCount); err != nil {
		return nil, err
	}

	// Warn count
	warnArgs := append([]any{}, args...)
	row = s.db.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT COUNT(*) FROM log_entries %s AND level = 'WARN'`, whereClause), warnArgs...)
	if err := row.Scan(&resp.WarnCount); err != nil {
		return nil, err
	}

	// Log rate per minute (last 5 minutes of the time range)
	rateArgs := []any{projectID}
	if !from.IsZero() && !to.IsZero() {
		rateArgs = append(rateArgs, to.UTC().Format(time.RFC3339Nano))
		row = s.db.QueryRowContext(ctx,
			`SELECT COUNT(*) / 5.0 FROM log_entries WHERE project_id = ? AND timestamp >= datetime(?, '-5 minutes')`,
			rateArgs...)
	} else {
		row = s.db.QueryRowContext(ctx,
			`SELECT COUNT(*) / 5.0 FROM log_entries WHERE project_id = ? AND timestamp >= datetime('now', '-5 minutes')`,
			projectID)
	}
	var rate float64
	if err := row.Scan(&rate); err != nil {
		return nil, err
	}
	resp.LogRatePerMin = rate

	// Level distribution
	distRows, err := s.db.QueryContext(ctx,
		fmt.Sprintf(`SELECT level, COUNT(*) as cnt FROM log_entries %s GROUP BY level ORDER BY cnt DESC`, whereClause),
		args...)
	if err != nil {
		return nil, err
	}
	defer distRows.Close()
	for distRows.Next() {
		var lc model.LevelCount
		if err := distRows.Scan(&lc.Level, &lc.Count); err != nil {
			return nil, err
		}
		resp.LevelDistribution = append(resp.LevelDistribution, lc)
	}

	// Top 5 services
	svcRows, err := s.db.QueryContext(ctx,
		fmt.Sprintf(`SELECT service, COUNT(*) as cnt FROM log_entries %s GROUP BY service ORDER BY cnt DESC LIMIT 5`, whereClause),
		args...)
	if err != nil {
		return nil, err
	}
	defer svcRows.Close()
	for svcRows.Next() {
		var sc model.ServiceCount
		if err := svcRows.Scan(&sc.Service, &sc.Count); err != nil {
			return nil, err
		}
		resp.TopServices = append(resp.TopServices, sc)
	}

	return resp, nil
}

func (s *Store) GetTimeSeries(ctx context.Context, projectID string, from, to time.Time, intervalMinutes int) ([]model.TimeBucket, error) {
	if intervalMinutes <= 0 {
		intervalMinutes = 5
	}
	if from.IsZero() {
		from = time.Now().UTC().Add(-1 * time.Hour)
	}
	if to.IsZero() {
		to = time.Now().UTC()
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT
			strftime('%Y-%m-%dT%H:%M:00Z', timestamp) AS bucket,
			level,
			COUNT(*) AS cnt
		FROM log_entries
		WHERE project_id = ? AND timestamp BETWEEN ? AND ?
		GROUP BY bucket, level
		ORDER BY bucket ASC`,
		projectID,
		from.UTC().Format(time.RFC3339Nano),
		to.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bucketMap := map[string]*model.TimeBucket{}
	for rows.Next() {
		var bucket, level string
		var cnt int64
		if err := rows.Scan(&bucket, &level, &cnt); err != nil {
			continue
		}
		if _, ok := bucketMap[bucket]; !ok {
			bucketMap[bucket] = &model.TimeBucket{Time: bucket, Levels: map[string]int64{}}
		}
		bucketMap[bucket].Levels[level] += cnt
		bucketMap[bucket].Total += cnt
	}

	var result []model.TimeBucket
	for _, b := range bucketMap {
		result = append(result, *b)
	}
	return result, rows.Err()
}

func (s *Store) GetDistinctServices(ctx context.Context, projectID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT DISTINCT service FROM log_entries WHERE project_id = ? ORDER BY service`,
		projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []string
	for rows.Next() {
		var svc string
		if err := rows.Scan(&svc); err != nil {
			return nil, err
		}
		services = append(services, svc)
	}
	return services, rows.Err()
}
