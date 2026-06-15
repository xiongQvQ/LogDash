package ingest

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/xiongQvQ/LogDash/internal/broadcast"
	"github.com/xiongQvQ/LogDash/internal/model"
	"github.com/xiongQvQ/LogDash/internal/store"
)

func setupTestPipeline(t *testing.T) (*Pipeline, *store.Store, *broadcast.Hub) {
	t.Helper()
	st, err := store.OpenDB(":memory:")
	if err != nil {
		t.Fatalf("OpenDB: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	// Create a test project
	_, err = st.CreateProject(context.Background(), "test", "")
	if err != nil {
		t.Fatalf("CreateProject: %v", err)
	}

	hub := broadcast.NewHub()
	limiter := NewTokenBucketStore(1000, 500)
	pipeline := NewPipeline(st, hub, limiter)

	return pipeline, st, hub
}

func getTestProject(t *testing.T, st *store.Store) string {
	t.Helper()
	projects, err := st.ListProjects(context.Background())
	if err != nil || len(projects) == 0 {
		t.Fatal("no test project")
	}
	return projects[0].ID
}

func TestParseJSONSingle(t *testing.T) {
	body := `{"service":"api","level":"INFO","message":"hello"}`
	payloads, err := ParseJSON(strings.NewReader(body))
	if err != nil {
		t.Fatalf("ParseJSON: %v", err)
	}
	if len(payloads) != 1 {
		t.Errorf("expected 1 payload, got %d", len(payloads))
	}
	if payloads[0].Message != "hello" {
		t.Errorf("expected 'hello', got %q", payloads[0].Message)
	}
}

func TestParseJSONArray(t *testing.T) {
	body := `[{"service":"api","level":"INFO","message":"a"},{"service":"api","level":"ERROR","message":"b"}]`
	payloads, err := ParseJSON(strings.NewReader(body))
	if err != nil {
		t.Fatalf("ParseJSON array: %v", err)
	}
	if len(payloads) != 2 {
		t.Errorf("expected 2 payloads, got %d", len(payloads))
	}
}

func TestParseTextPlain(t *testing.T) {
	body := "disk usage at 92%"
	headers := http.Header{}
	headers.Set("X-Log-Service", "monitor")
	headers.Set("X-Log-Level", "WARN")

	payloads, err := ParseText(strings.NewReader(body), headers)
	if err != nil {
		t.Fatalf("ParseText: %v", err)
	}
	if len(payloads) != 1 {
		t.Errorf("expected 1 payload, got %d", len(payloads))
	}
	if payloads[0].Service != "monitor" {
		t.Errorf("expected service 'monitor', got %q", payloads[0].Service)
	}
	if payloads[0].Level != "WARN" {
		t.Errorf("expected level WARN, got %q", payloads[0].Level)
	}
}

func TestRateLimiter(t *testing.T) {
	limiter := NewTokenBucketStore(3, 10) // burst 3, 10/sec sustained

	// First 3 should pass
	for i := 0; i < 3; i++ {
		if !limiter.Allow("project1") {
			t.Errorf("request %d should be allowed", i+1)
		}
	}
	// 4th blocked
	if limiter.Allow("project1") {
		t.Error("4th request should be rate limited")
	}
}

func TestPipelineIngest(t *testing.T) {
	pipeline, st, _ := setupTestPipeline(t)
	projectID := getTestProject(t, st)
	ctx := context.Background()

	payloads, _ := ParseJSON(strings.NewReader(`{"service":"api","level":"ERROR","message":"test error"}`))
	result, err := pipeline.Ingest(ctx, projectID, payloads)
	if err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	if result.Ingested != 1 {
		t.Errorf("expected 1 ingested, got %d", result.Ingested)
	}
}

func TestPipelineIngestBatch(t *testing.T) {
	pipeline, st, _ := setupTestPipeline(t)
	projectID := getTestProject(t, st)
	ctx := context.Background()

	payloads, _ := ParseJSON(strings.NewReader(`[
		{"service":"a","level":"INFO","message":"1"},
		{"service":"b","level":"INFO","message":"2"},
		{"service":"c","level":"INFO","message":"3"}
	]`))
	result, err := pipeline.Ingest(ctx, projectID, payloads)
	if err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	if result.Ingested != 3 {
		t.Errorf("expected 3 ingested, got %d", result.Ingested)
	}
}

func TestPipelineIngestInvalid(t *testing.T) {
	pipeline, st, _ := setupTestPipeline(t)
	projectID := getTestProject(t, st)
	ctx := context.Background()

	// Missing message
	payloads, _ := ParseJSON(strings.NewReader(`{"service":"a","level":"INFO"}`))
	result, err := pipeline.Ingest(ctx, projectID, payloads)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Ingested != 0 {
		t.Errorf("expected 0 ingested for invalid payload, got %d", result.Ingested)
	}
	if len(result.Errors) == 0 {
		t.Error("expected validation errors")
	}
}

func TestBroadcastOnIngest(t *testing.T) {
	pipeline, st, hub := setupTestPipeline(t)
	projectID := getTestProject(t, st)
	ctx := context.Background()

	ch, unsubscribe := hub.Subscribe(projectID)
	defer unsubscribe()

	payloads, _ := ParseJSON(strings.NewReader(`{"service":"api","level":"INFO","message":"broadcast test"}`))
	result, err := pipeline.Ingest(ctx, projectID, payloads)
	if err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	if result.Ingested != 1 {
		t.Fatalf("expected 1 ingested, got %d", result.Ingested)
	}

	// Should receive broadcast
	select {
	case msg := <-ch:
		if msg.Type != "log" {
			t.Errorf("expected type 'log', got %q", msg.Type)
		}
		if msg.LogEntry.Message != "broadcast test" {
			t.Errorf("expected message 'broadcast test', got %q", msg.LogEntry.Message)
		}
	default:
		t.Error("expected broadcast message on channel")
	}
}

func TestIngestPayloadValidate(t *testing.T) {
	tests := []struct {
		name    string
		p       model.IngestPayload
		wantErr bool
	}{
		{"valid", model.IngestPayload{Service: "api", Level: "INFO", Message: "hello", Metadata: json.RawMessage(`{}`)}, false},
		{"empty message", model.IngestPayload{Service: "api", Level: "INFO"}, true},
		{"invalid level", model.IngestPayload{Service: "api", Level: "INVALID", Message: "hello"}, true},
		{"empty service", model.IngestPayload{Service: "", Level: "INFO", Message: "hello"}, true},
		{"long message", model.IngestPayload{Service: "api", Level: "INFO", Message: strings.Repeat("x", 70000)}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.p.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
