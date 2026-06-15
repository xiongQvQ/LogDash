package model

import "time"

type LogFilter struct {
	ProjectID string
	Query     string    // FTS5 query string
	Levels    []LogLevel
	Service   string
	From      time.Time // zero = no lower bound
	To        time.Time // zero = no upper bound
	Limit     int       // capped at 1000
	Cursor    int64     // 0 = first page (keyset pagination)
	Sort      string    // "desc" (default) or "asc"
}

func (f *LogFilter) Normalize() {
	if f.Limit <= 0 || f.Limit > 1000 {
		f.Limit = 100
	}
	if f.Sort != "asc" {
		f.Sort = "desc"
	}
}
