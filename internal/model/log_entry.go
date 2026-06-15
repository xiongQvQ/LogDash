package model

import (
	"encoding/json"
	"errors"
	"time"
)

type LogLevel string

const (
	LevelDebug LogLevel = "DEBUG"
	LevelInfo  LogLevel = "INFO"
	LevelWarn  LogLevel = "WARN"
	LevelError LogLevel = "ERROR"
	LevelFatal LogLevel = "FATAL"
)

var validLevels = map[LogLevel]bool{
	LevelDebug: true,
	LevelInfo:  true,
	LevelWarn:  true,
	LevelError: true,
	LevelFatal: true,
}

func (l LogLevel) Valid() bool {
	return validLevels[l]
}

type LogEntry struct {
	ID        int64           `json:"id"`
	ProjectID string          `json:"project_id"`
	Timestamp time.Time       `json:"timestamp"`
	Service   string          `json:"service"`
	Level     LogLevel        `json:"level"`
	Message   string          `json:"message"`
	Metadata  json.RawMessage `json:"metadata"`
	CreatedAt time.Time       `json:"created_at"`
}

type IngestPayload struct {
	Service   string          `json:"service"`
	Level     LogLevel        `json:"level"`
	Message   string          `json:"message"`
	Timestamp *time.Time      `json:"timestamp,omitempty"`
	Metadata  json.RawMessage `json:"metadata,omitempty"`
}

func (p IngestPayload) Validate() error {
	if p.Message == "" {
		return errors.New("message is required")
	}
	if len(p.Message) > 64*1024 {
		return errors.New("message exceeds 64KB limit")
	}
	if !p.Level.Valid() {
		return errors.New("invalid log level: " + string(p.Level))
	}
	if p.Service == "" {
		return errors.New("service is required")
	}
	if len(p.Service) > 256 {
		return errors.New("service name exceeds 256 characters")
	}
	return nil
}

func (p IngestPayload) ToLogEntry(projectID string) LogEntry {
	ts := time.Now().UTC()
	if p.Timestamp != nil {
		ts = p.Timestamp.UTC()
	}
	meta := p.Metadata
	if meta == nil {
		meta = json.RawMessage("{}")
	}
	return LogEntry{
		ProjectID: projectID,
		Timestamp: ts,
		Service:   p.Service,
		Level:     p.Level,
		Message:   p.Message,
		Metadata:  meta,
		CreatedAt: time.Now().UTC(),
	}
}
