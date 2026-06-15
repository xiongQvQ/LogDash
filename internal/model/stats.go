package model

type StatsResponse struct {
	TotalLogs    int64              `json:"total_logs"`
	ErrorCount   int64              `json:"error_count"`
	WarnCount    int64              `json:"warn_count"`
	LogRatePerMin float64           `json:"log_rate_per_minute"`
	TopServices   []ServiceCount    `json:"top_services"`
	LevelDistribution []LevelCount  `json:"level_distribution"`
	ErrorPeak     *ErrorPeak        `json:"error_peak,omitempty"`
}

type ServiceCount struct {
	Service string `json:"service"`
	Count   int64  `json:"count"`
}

type LevelCount struct {
	Level string `json:"level"`
	Count int64  `json:"count"`
}

type TimeBucket struct {
	Time   string           `json:"time"`
	Total  int64            `json:"total"`
	Levels map[string]int64 `json:"levels"`
}

type ErrorPeak struct {
	Timestamp string `json:"timestamp"`
	Count     int64  `json:"count"`
}
