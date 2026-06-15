package ingest

import (
	"context"

	"github.com/xiongQvQ/LogDash/internal/broadcast"
	"github.com/xiongQvQ/LogDash/internal/model"
	"github.com/xiongQvQ/LogDash/internal/store"
)

type IngestResult struct {
	Ingested int     `json:"ingested"`
	Dropped  int     `json:"dropped"`
	Errors   []string `json:"errors,omitempty"`
}

type Pipeline struct {
	store   *store.Store
	hub     *broadcast.Hub
	limiter *TokenBucketStore
}

func NewPipeline(s *store.Store, h *broadcast.Hub, limiter *TokenBucketStore) *Pipeline {
	return &Pipeline{store: s, hub: h, limiter: limiter}
}

func (p *Pipeline) Ingest(ctx context.Context, projectID string, payloads []model.IngestPayload) (*IngestResult, error) {
	result := &IngestResult{}

	var entries []model.LogEntry
	for _, payload := range payloads {
		if err := payload.Validate(); err != nil {
			result.Errors = append(result.Errors, err.Error())
			continue
		}
		entries = append(entries, payload.ToLogEntry(projectID))
	}
	result.Ingested = len(entries)
	result.Dropped = len(payloads) - len(entries)

	if len(entries) == 0 {
		return result, nil
	}

	if err := p.store.InsertLogs(ctx, entries); err != nil {
		return result, err
	}

	// Broadcast to subscribers (non-blocking)
	for _, e := range entries {
		p.hub.Broadcast(broadcast.Message{
			Type:      "log",
			ProjectID: projectID,
			LogEntry:  e,
		})
	}

	return result, nil
}
