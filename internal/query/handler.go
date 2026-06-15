package query

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/xiongQvQ/LogDash/internal/model"
	"github.com/xiongQvQ/LogDash/internal/store"
)

type Handler struct {
	store *store.Store
}

func NewHandler(s *store.Store) *Handler {
	return &Handler{store: s}
}

func (h *Handler) ServeLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	projectID := q.Get("project_id")
	if projectID == "" {
		http.Error(w, `{"error":"project_id required"}`, http.StatusBadRequest)
		return
	}

	f := model.LogFilter{
		ProjectID: projectID,
		Query:     q.Get("q"),
		Service:   q.Get("service"),
		Sort:      q.Get("sort"),
	}

	if lv := q.Get("level"); lv != "" {
		for _, s := range strings.Split(lv, ",") {
			f.Levels = append(f.Levels, model.LogLevel(strings.TrimSpace(s)))
		}
	}

	if s := q.Get("from"); s != "" {
		f.From, _ = time.Parse(time.RFC3339, s)
	}
	if s := q.Get("to"); s != "" {
		f.To, _ = time.Parse(time.RFC3339, s)
	}
	if s := q.Get("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil {
			f.Limit = n
		}
	}
	if s := q.Get("cursor"); s != "" {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			f.Cursor = n
		}
	}

	f.Normalize()

	var results []model.LogEntry
	var hasMore bool
	var err error
	if f.Query != "" {
		results, hasMore, err = h.store.SearchLogs(r.Context(), f)
	} else {
		results, hasMore, err = h.store.QueryLogs(r.Context(), f)
	}
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	if results == nil {
		results = []model.LogEntry{}
	}
	var cursor int64
	if len(results) > 0 {
		cursor = results[len(results)-1].ID
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"logs":     results,
		"cursor":   cursor,
		"has_more": hasMore,
	})
}

func (h *Handler) ServeStats(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	projectID := q.Get("project_id")
	if projectID == "" {
		http.Error(w, `{"error":"project_id required"}`, http.StatusBadRequest)
		return
	}

	var from, to time.Time
	if s := q.Get("from"); s != "" {
		from, _ = time.Parse(time.RFC3339, s)
	}
	if s := q.Get("to"); s != "" {
		to, _ = time.Parse(time.RFC3339, s)
	}

	stats, err := h.store.GetStats(r.Context(), projectID, from, to)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (h *Handler) ServeTimeSeries(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	projectID := q.Get("project_id")
	if projectID == "" {
		writeQueryError(w, "project_id required")
		return
	}
	var from, to time.Time
	if s := q.Get("from"); s != "" { from, _ = time.Parse(time.RFC3339, s) }
	if s := q.Get("to"); s != "" { to, _ = time.Parse(time.RFC3339, s) }
	buckets, err := h.store.GetTimeSeries(r.Context(), projectID, from, to, 5)
	if err != nil {
		writeQueryError(w, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(buckets)
}

func writeQueryError(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func (h *Handler) ServeServices(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		http.Error(w, `{"error":"project_id required"}`, http.StatusBadRequest)
		return
	}

	services, err := h.store.GetDistinctServices(r.Context(), projectID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"services": services})
}
