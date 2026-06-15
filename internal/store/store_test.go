package store

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/xiongQvQ/LogDash/internal/model"
)

func openTestDB(t *testing.T) *Store {
	t.Helper()
	st, err := OpenDB(":memory:")
	if err != nil {
		t.Fatalf("OpenDB: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func TestCreateProject(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()

	p, err := st.CreateProject(ctx, "myapp", "test project")
	if err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if p.ID == "" {
		t.Error("expected non-empty ID")
	}
	if p.APIKey == "" {
		t.Error("expected non-empty API key")
	}
	if p.Name != "myapp" {
		t.Errorf("expected name 'myapp', got %q", p.Name)
	}
	if len(p.APIKey) != 32 {
		t.Errorf("expected 32-char hex API key, got %d chars", len(p.APIKey))
	}
}

func TestGetProjectByAPIKey(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()

	created, _ := st.CreateProject(ctx, "myapp", "")
	found, err := st.GetProjectByAPIKey(ctx, created.APIKey)
	if err != nil {
		t.Fatalf("GetProjectByAPIKey: %v", err)
	}
	if found == nil {
		t.Fatal("expected project, got nil")
	}
	if found.ID != created.ID {
		t.Errorf("expected ID %q, got %q", created.ID, found.ID)
	}
}

func TestGetProjectByAPIKeyNotFound(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()

	found, err := st.GetProjectByAPIKey(ctx, "nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found != nil {
		t.Error("expected nil for nonexistent key")
	}
}

func TestListProjects(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()

	if _, err := st.CreateProject(ctx, "a", ""); err != nil {
		t.Fatalf("CreateProject a: %v", err)
	}
	if _, err := st.CreateProject(ctx, "b", ""); err != nil {
		t.Fatalf("CreateProject b: %v", err)
	}

	list, err := st.ListProjects(ctx)
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("expected 2 projects, got %d", len(list))
	}
}

func TestDeleteProject(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()

	p, _ := st.CreateProject(ctx, "tmp", "")
	if err := st.DeleteProject(ctx, p.ID); err != nil {
		t.Fatalf("DeleteProject: %v", err)
	}
	found, _ := st.GetProject(ctx, p.ID)
	if found != nil {
		t.Error("expected nil after delete")
	}
}

func TestInsertAndQueryLogs(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()

	p, _ := st.CreateProject(ctx, "test", "")
	now := time.Now().UTC()

	entries := []model.LogEntry{
		{ProjectID: p.ID, Timestamp: now, Service: "api", Level: model.LevelInfo, Message: "server started", Metadata: json.RawMessage(`{}`)},
		{ProjectID: p.ID, Timestamp: now.Add(time.Second), Service: "api", Level: model.LevelError, Message: "connection refused", Metadata: json.RawMessage(`{"port":5432}`)},
		{ProjectID: p.ID, Timestamp: now.Add(2 * time.Second), Service: "worker", Level: model.LevelWarn, Message: "queue depth high", Metadata: json.RawMessage(`{}`)},
	}

	if err := st.InsertLogs(ctx, entries); err != nil {
		t.Fatalf("InsertLogs: %v", err)
	}

	// Query all
	results, hasMore, err := st.QueryLogs(ctx, model.LogFilter{ProjectID: p.ID, Limit: 50})
	if err != nil {
		t.Fatalf("QueryLogs: %v", err)
	}
	if len(results) != 3 {
		t.Errorf("expected 3 logs, got %d", len(results))
	}
	if hasMore {
		t.Error("expected hasMore false")
	}

	// Query by level
	results, _, err = st.QueryLogs(ctx, model.LogFilter{ProjectID: p.ID, Levels: []model.LogLevel{model.LevelError}, Limit: 50})
	if err != nil {
		t.Fatalf("QueryLogs by level: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 error log, got %d", len(results))
	}

	// Query by service
	results, _, err = st.QueryLogs(ctx, model.LogFilter{ProjectID: p.ID, Service: "worker", Limit: 50})
	if err != nil {
		t.Fatalf("QueryLogs by service: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 worker log, got %d", len(results))
	}
}

func TestQueryLogsPagination(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()
	p, _ := st.CreateProject(ctx, "test", "")
	now := time.Now().UTC()

	// Insert 5 entries
	var entries []model.LogEntry
	for i := 0; i < 5; i++ {
		entries = append(entries, model.LogEntry{
			ProjectID: p.ID, Timestamp: now.Add(time.Duration(i) * time.Second),
			Service: "s", Level: model.LevelInfo, Message: "msg", Metadata: json.RawMessage(`{}`),
		})
	}
	st.InsertLogs(ctx, entries)

	// First page (limit 2)
	page1, hasMore, err := st.QueryLogs(ctx, model.LogFilter{ProjectID: p.ID, Limit: 2})
	if err != nil {
		t.Fatalf("page1: %v", err)
	}
	if len(page1) != 2 || !hasMore {
		t.Errorf("page1: expected 2 items + hasMore, got %d, %v", len(page1), hasMore)
	}

	// Second page (cursor from last item)
	cursor := page1[len(page1)-1].ID
	page2, _, err := st.QueryLogs(ctx, model.LogFilter{ProjectID: p.ID, Limit: 2, Cursor: cursor})
	if err != nil {
		t.Fatalf("page2: %v", err)
	}
	if len(page2) != 2 {
		t.Errorf("page2: expected 2 items, got %d", len(page2))
	}
}

func TestFTS5Search(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()
	p, _ := st.CreateProject(ctx, "test", "")
	now := time.Now().UTC()

	entries := []model.LogEntry{
		{ProjectID: p.ID, Timestamp: now, Service: "api", Level: model.LevelError, Message: "database connection timeout after 30s", Metadata: json.RawMessage(`{}`)},
		{ProjectID: p.ID, Timestamp: now, Service: "web", Level: model.LevelInfo, Message: "user login successful", Metadata: json.RawMessage(`{}`)},
	}
	st.InsertLogs(ctx, entries)

	results, _, err := st.SearchLogs(ctx, model.LogFilter{ProjectID: p.ID, Query: "connection", Limit: 50})
	if err != nil {
		t.Fatalf("SearchLogs: %v", err)
	}
	if len(results) < 1 {
		t.Error("expected at least 1 result for 'connection' search")
	}

	results, _, err = st.SearchLogs(ctx, model.LogFilter{ProjectID: p.ID, Query: "login", Limit: 50})
	if err != nil {
		t.Fatalf("SearchLogs login: %v", err)
	}
	if len(results) < 1 {
		t.Error("expected at least 1 result for 'login' search")
	}
}

func TestGetStats(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()
	p, _ := st.CreateProject(ctx, "test", "")
	now := time.Now().UTC()

	entries := []model.LogEntry{
		{ProjectID: p.ID, Timestamp: now, Service: "api", Level: model.LevelInfo, Message: "m1", Metadata: json.RawMessage(`{}`)},
		{ProjectID: p.ID, Timestamp: now, Service: "api", Level: model.LevelError, Message: "m2", Metadata: json.RawMessage(`{}`)},
		{ProjectID: p.ID, Timestamp: now, Service: "web", Level: model.LevelWarn, Message: "m3", Metadata: json.RawMessage(`{}`)},
	}
	st.InsertLogs(ctx, entries)

	stats, err := st.GetStats(ctx, p.ID, time.Time{}, time.Time{})
	if err != nil {
		t.Fatalf("GetStats: %v", err)
	}
	if stats.TotalLogs != 3 {
		t.Errorf("expected 3 total, got %d", stats.TotalLogs)
	}
	if stats.ErrorCount != 1 {
		t.Errorf("expected 1 error, got %d", stats.ErrorCount)
	}
	if stats.WarnCount != 1 {
		t.Errorf("expected 1 warn, got %d", stats.WarnCount)
	}
}

func TestRetention(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()
	p, _ := st.CreateProject(ctx, "test", "")
	now := time.Now().UTC()

	// Insert old log
	old := model.LogEntry{
		ProjectID: p.ID, Timestamp: now.Add(-200 * time.Hour),
		Service: "old", Level: model.LevelInfo, Message: "old log", Metadata: json.RawMessage(`{}`),
	}
	st.InsertLogs(ctx, []model.LogEntry{old})

	// Create retention policy (168h default, this log is 200h old)
	st.db.ExecContext(ctx, `INSERT INTO retention_policies (project_id, max_age_hours, max_size_mb) VALUES (?, 168, 500)`, p.ID)

	// Enforce
	if err := st.EnforceRetention(ctx); err != nil {
		t.Fatalf("EnforceRetention: %v", err)
	}

	// Old log should be deleted
	results, _, _ := st.QueryLogs(ctx, model.LogFilter{ProjectID: p.ID, Limit: 10})
	if len(results) != 0 {
		t.Errorf("expected 0 logs after retention, got %d", len(results))
	}
}

func TestDistinctServices(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()
	p, _ := st.CreateProject(ctx, "test", "")
	now := time.Now().UTC()

	entries := []model.LogEntry{
		{ProjectID: p.ID, Timestamp: now, Service: "api", Level: model.LevelInfo, Message: "m", Metadata: json.RawMessage(`{}`)},
		{ProjectID: p.ID, Timestamp: now, Service: "worker", Level: model.LevelInfo, Message: "m", Metadata: json.RawMessage(`{}`)},
		{ProjectID: p.ID, Timestamp: now, Service: "api", Level: model.LevelInfo, Message: "m", Metadata: json.RawMessage(`{}`)},
	}
	st.InsertLogs(ctx, entries)

	services, err := st.GetDistinctServices(ctx, p.ID)
	if err != nil {
		t.Fatalf("GetDistinctServices: %v", err)
	}
	if len(services) != 2 {
		t.Errorf("expected 2 distinct services, got %d: %v", len(services), services)
	}
}
