package alert

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
)

type Alert struct {
	ID                     string
	ProjectID              string
	Name                   string
	ChannelType            string // email, slack, discord, webhook
	ChannelConfig          string // JSON config
	Query                  string
	LevelFilter            string
	ThresholdCount         int
	ThresholdWindowSeconds int
	CooldownSeconds        int
	Enabled                bool
	LastFiredAt            *time.Time
}

type Engine struct {
	db         *sql.DB
	notifiers  map[string]Notifier
	mu         sync.Mutex
}

type Notifier interface {
	Send(ctx context.Context, alert Alert, count int64, sampleLogs []string) error
}

func NewEngine(db *sql.DB) *Engine {
	e := &Engine{
		db:        db,
		notifiers: make(map[string]Notifier),
	}
	e.notifiers["slack"] = &SlackNotifier{}
	e.notifiers["discord"] = &DiscordNotifier{}
	e.notifiers["email"] = &EmailNotifier{}
	e.notifiers["webhook"] = &WebhookNotifier{}
	return e
}

func (e *Engine) Run(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	log.Printf("[alert] engine started (checking every 60s)")
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.checkAlerts(ctx)
		}
	}
}

func (e *Engine) checkAlerts(ctx context.Context) {
	alerts, err := e.loadAlerts(ctx)
	if err != nil {
		log.Printf("[alert] load: %v", err)
		return
	}

	for _, a := range alerts {
		if !a.Enabled {
			continue
		}
		if a.LastFiredAt != nil && time.Since(*a.LastFiredAt) < time.Duration(a.CooldownSeconds)*time.Second {
			continue
		}

		count, sampleLogs, err := e.countMatching(ctx, a)
		if err != nil {
			log.Printf("[alert] %s: count: %v", a.Name, err)
			continue
		}

		if count < int64(a.ThresholdCount) {
			continue
		}

		notifier, ok := e.notifiers[a.ChannelType]
		if !ok {
			log.Printf("[alert] %s: unknown channel %s", a.Name, a.ChannelType)
			continue
		}

		log.Printf("[alert] %s: firing (%d logs matched, threshold=%d)", a.Name, count, a.ThresholdCount)
		if err := notifier.Send(ctx, a, count, sampleLogs); err != nil {
			log.Printf("[alert] %s: send: %v", a.Name, err)
			continue
		}

		e.recordFired(ctx, a.ID)
	}
}

func (e *Engine) loadAlerts(ctx context.Context) ([]Alert, error) {
	rows, err := e.db.QueryContext(ctx,
		`SELECT id, project_id, name, channel_type, channel_config, query, level_filter,
		        threshold_count, threshold_window_seconds, cooldown_seconds, enabled, last_fired_at
		 FROM alerts WHERE enabled = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []Alert
	for rows.Next() {
		var a Alert
		var lastFired sql.NullString
		if err := rows.Scan(&a.ID, &a.ProjectID, &a.Name, &a.ChannelType, &a.ChannelConfig,
			&a.Query, &a.LevelFilter, &a.ThresholdCount, &a.ThresholdWindowSeconds,
			&a.CooldownSeconds, &a.Enabled, &lastFired); err != nil {
			return nil, err
		}
		if lastFired.Valid {
			t, _ := time.Parse(time.RFC3339Nano, lastFired.String)
			a.LastFiredAt = &t
		}
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

func (e *Engine) countMatching(ctx context.Context, a Alert) (int64, []string, error) {
	conditions := []string{"project_id = ?"}
	args := []any{a.ProjectID}

	if a.LevelFilter != "" {
		levels := strings.Split(a.LevelFilter, ",")
		placeholders := make([]string, len(levels))
		for i, l := range levels {
			placeholders[i] = "?"
			args = append(args, strings.TrimSpace(l))
		}
		conditions = append(conditions, fmt.Sprintf("level IN (%s)", strings.Join(placeholders, ",")))
	}

	windowStart := time.Now().UTC().Add(-time.Duration(a.ThresholdWindowSeconds) * time.Second).Format(time.RFC3339Nano)
	conditions = append(conditions, "timestamp >= ?")
	args = append(args, windowStart)

	if a.Query != "" {
		conditions = append(conditions,
			`id IN (SELECT rowid FROM log_entries_fts WHERE log_entries_fts MATCH ?)`)
		args = append(args, a.Query)
	}

	whereClause := strings.Join(conditions, " AND ")
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM log_entries WHERE %s`, whereClause)
	sampleQuery := fmt.Sprintf(`SELECT service, level, message FROM log_entries WHERE %s ORDER BY timestamp DESC LIMIT 5`, whereClause)

	var count int64
	if err := e.db.QueryRowContext(ctx, countQuery, args...).Scan(&count); err != nil {
		return 0, nil, err
	}

	rows, err := e.db.QueryContext(ctx, sampleQuery, args...)
	if err != nil {
		return count, nil, nil
	}
	defer rows.Close()

	var samples []string
	for rows.Next() {
		var svc, level, msg string
		if err := rows.Scan(&svc, &level, &msg); err != nil {
			continue
		}
		samples = append(samples, fmt.Sprintf("[%s] [%s] %s", svc, level, msg))
	}

	return count, samples, rows.Err()
}

func (e *Engine) recordFired(ctx context.Context, alertID string) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, _ = e.db.ExecContext(ctx, `UPDATE alerts SET last_fired_at = ? WHERE id = ?`, now, alertID)
}
