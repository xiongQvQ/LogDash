package config

import (
	"os"
	"strconv"
)

type Config struct {
	DBPath             string
	ListenAddr         string
	AdminToken         string
	DataDir            string
	DevProxy           string // Vite dev server URL for HMR
	RateLimitBurst     int
	RateLimitSustained float64
}

func Parse() *Config {
	cfg := &Config{
		DBPath:             envOrDefault("LOGDASH_DB_PATH", "./data/logwise.db"),
		ListenAddr:         envOrDefault("LOGDASH_LISTEN_ADDR", ":8080"),
		AdminToken:         os.Getenv("LOGDASH_ADMIN_TOKEN"),
		DataDir:            envOrDefault("LOGDASH_DATA_DIR", "./data"),
		DevProxy:           os.Getenv("LOGDASH_DEV_PROXY"),
		RateLimitBurst:     envIntOrDefault("LOGDASH_RATE_LIMIT_BURST", 1000),
		RateLimitSustained: envFloatOrDefault("LOGDASH_RATE_LIMIT_RATE", 500),
	}
	return cfg
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func envIntOrDefault(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return defaultVal
}

func envFloatOrDefault(key string, defaultVal float64) float64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			return n
		}
	}
	return defaultVal
}
