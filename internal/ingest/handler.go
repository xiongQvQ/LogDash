package ingest

import (
	"context"
	"encoding/json"
	"mime"
	"net/http"

	"github.com/xiongQvQ/LogDash/internal/model"
)

type Handler struct {
	pipeline *Pipeline
	limiter  *TokenBucketStore
}

func NewHandler(p *Pipeline, l *TokenBucketStore) *Handler {
	return &Handler{pipeline: p, limiter: l}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	project := GetProjectFromContext(r.Context())
	if project == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	if !h.limiter.Allow(project.ID) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(map[string]any{
			"error":          "rate limit exceeded",
			"retry_after_ms": 1000,
		})
		return
	}

	ct := r.Header.Get("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(ct)

	var payloads []model.IngestPayload
	var err error

	switch {
	case mediaType == "application/json":
		payloads, err = ParseJSON(r.Body)
	case mediaType == "text/plain":
		payloads, err = ParseText(r.Body, r.Header)
	default:
		payloads, err = ParseJSON(r.Body)
	}

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "parse error: " + err.Error()})
		return
	}

	if len(payloads) == 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(IngestResult{})
		return
	}

	result, err := h.pipeline.Ingest(r.Context(), project.ID, payloads)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(result)
}

type contextKey string

const projectContextKey contextKey = "project"

func SetProjectInContext(r *http.Request, project *model.Project) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), projectContextKey, project))
}

func GetProjectFromContext(ctx context.Context) *model.Project {
	p, _ := ctx.Value(projectContextKey).(*model.Project)
	return p
}
