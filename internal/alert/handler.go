package alert

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/xiongQvQ/LogDash/internal/store"
)

type Handler struct {
	db *sql.DB
}

func NewHandler(st *store.Store) *Handler {
	return &Handler{db: st.DB()}
}

func (h *Handler) ListAlerts(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project_id required")
		return
	}

	rows, err := h.db.QueryContext(r.Context(),
		`SELECT id, project_id, name, channel_type, channel_config, query, level_filter,
		        threshold_count, threshold_window_seconds, cooldown_seconds, enabled, last_fired_at
		 FROM alerts WHERE project_id = ? ORDER BY created_at DESC`, projectID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var alerts []map[string]any
	for rows.Next() {
		var id, pid, name, chType, chConfig, query, levelFilter string
		var threshCount, threshWindow, cooldown int
		var enabled bool
		var lastFired sql.NullString
		if err := rows.Scan(&id, &pid, &name, &chType, &chConfig, &query, &levelFilter,
			&threshCount, &threshWindow, &cooldown, &enabled, &lastFired); err != nil {
			continue
		}
		a := map[string]any{
			"id": id, "project_id": pid, "name": name,
			"channel_type": chType, "channel_config": chConfig,
			"query": query, "level_filter": levelFilter,
			"threshold_count": threshCount, "threshold_window_seconds": threshWindow,
			"cooldown_seconds": cooldown, "enabled": enabled,
		}
		if lastFired.Valid {
			a["last_fired_at"] = lastFired.String
		}
		alerts = append(alerts, a)
	}
	writeJSON(w, http.StatusOK, alerts)
}

func (h *Handler) CreateAlert(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectID              string `json:"project_id"`
		Name                   string `json:"name"`
		ChannelType            string `json:"channel_type"`
		ChannelConfig          string `json:"channel_config"`
		Query                  string `json:"query"`
		LevelFilter            string `json:"level_filter"`
		ThresholdCount         int    `json:"threshold_count"`
		ThresholdWindowSeconds int    `json:"threshold_window_seconds"`
		CooldownSeconds        int    `json:"cooldown_seconds"`
		Enabled                bool   `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.Name == "" || req.ChannelType == "" || req.ProjectID == "" {
		writeError(w, http.StatusBadRequest, "name, channel_type, project_id required")
		return
	}

	id, _ := generateID()
	enabled := 0
	if req.Enabled {
		enabled = 1
	}
	if req.ThresholdWindowSeconds == 0 {
		req.ThresholdWindowSeconds = 300
	}
	if req.CooldownSeconds == 0 {
		req.CooldownSeconds = 300
	}
	if req.LevelFilter == "" {
		req.LevelFilter = "ERROR,FATAL"
	}
	if req.ThresholdCount == 0 {
		req.ThresholdCount = 1
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := h.db.ExecContext(r.Context(),
		`INSERT INTO alerts (id, project_id, name, channel_type, channel_config, query, level_filter,
		 threshold_count, threshold_window_seconds, cooldown_seconds, enabled, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		id, req.ProjectID, req.Name, req.ChannelType, req.ChannelConfig, req.Query,
		req.LevelFilter, req.ThresholdCount, req.ThresholdWindowSeconds, req.CooldownSeconds, enabled, now, now)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (h *Handler) DeleteAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_, err := h.db.ExecContext(r.Context(), `DELETE FROM alerts WHERE id = ?`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct{ Enabled bool `json:"enabled"` }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	enabled := 0
	if req.Enabled {
		enabled = 1
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := h.db.ExecContext(r.Context(),
		`UPDATE alerts SET enabled = ?, updated_at = ? WHERE id = ?`, enabled, now, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func generateID() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
