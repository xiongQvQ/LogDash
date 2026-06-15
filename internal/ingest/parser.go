package ingest

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/xiongQvQ/LogDash/internal/model"
)

// ParseJSON handles single object or array of IngestPayload.
func ParseJSON(r io.Reader) ([]model.IngestPayload, error) {
	body, err := io.ReadAll(io.LimitReader(r, 1<<20)) // 1MB max body
	if err != nil {
		return nil, err
	}
	s := strings.TrimSpace(string(body))
	if len(s) == 0 {
		return nil, nil
	}

	// Try array first
	if s[0] == '[' {
		var payloads []model.IngestPayload
		if err := json.Unmarshal(body, &payloads); err != nil {
			return nil, err
		}
		return payloads, nil
	}

	// Single object
	var p model.IngestPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, err
	}
	return []model.IngestPayload{p}, nil
}

// ParseText creates an IngestPayload from a plain text body, pulling service/level from headers.
func ParseText(r io.Reader, headers http.Header) ([]model.IngestPayload, error) {
	body, err := io.ReadAll(io.LimitReader(r, 1<<20))
	if err != nil {
		return nil, err
	}

	service := headers.Get("X-Log-Service")
	if service == "" {
		service = "default"
	}

	level := model.LogLevel(strings.ToUpper(headers.Get("X-Log-Level")))
	if !level.Valid() {
		level = model.LevelInfo
	}

	message := strings.TrimSpace(string(body))
	if message == "" {
		return nil, nil
	}

	return []model.IngestPayload{
		{
			Service: service,
			Level:   level,
			Message: message,
		},
	}, nil
}
