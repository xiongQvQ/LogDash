package server

import (
	"io/fs"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/xiongQvQ/LogDash/internal/alert"
	"github.com/xiongQvQ/LogDash/internal/broadcast"
	"github.com/xiongQvQ/LogDash/internal/ingest"
	"github.com/xiongQvQ/LogDash/internal/projectapi"
	"github.com/xiongQvQ/LogDash/internal/query"
	"github.com/xiongQvQ/LogDash/internal/store"
)

type RouterConfig struct {
	Store      *store.Store
	Hub        *broadcast.Hub
	IngestH    *ingest.Handler
	QueryH     *query.Handler
	ProjectH   *projectapi.Handler
	AlertH     *alert.Handler
	AdminToken string
	DevProxy   string
	WebAssets  fs.FS
}

func NewRouter(cfg RouterConfig) http.Handler {
	mux := http.NewServeMux()

	// API routes — ingest with auth middleware
	ingestAuth := projectapi.AuthMiddleware(cfg.Store)
	mux.Handle("POST /api/v1/ingest", ingestAuth(cfg.IngestH))

	// Query routes (auth via token query param or header)
	mux.HandleFunc("GET /api/v1/logs", cfg.QueryH.ServeLogs)
	mux.HandleFunc("GET /api/v1/stats", cfg.QueryH.ServeStats)
	mux.HandleFunc("GET /api/v1/services", cfg.QueryH.ServeServices)
	mux.HandleFunc("GET /api/v1/timeseries", cfg.QueryH.ServeTimeSeries)
	mux.HandleFunc("GET /api/v1/logs/stream", query.StreamHandler(cfg.Hub))

	// Project management (admin auth for UI)
	adminAuth := projectapi.AdminAuthMiddleware(cfg.AdminToken)
	mux.Handle("GET /api/v1/projects", adminAuth(http.HandlerFunc(cfg.ProjectH.ListProjects)))
	mux.Handle("POST /api/v1/projects", adminAuth(http.HandlerFunc(cfg.ProjectH.CreateProject)))
	mux.HandleFunc("GET /api/v1/projects/{id}", cfg.ProjectH.GetProject)
	mux.Handle("DELETE /api/v1/projects/{id}", adminAuth(http.HandlerFunc(cfg.ProjectH.DeleteProject)))

	// Alert management
	mux.HandleFunc("GET /api/v1/alerts", cfg.AlertH.ListAlerts)
	mux.Handle("POST /api/v1/alerts", adminAuth(http.HandlerFunc(cfg.AlertH.CreateAlert)))
	mux.Handle("PUT /api/v1/alerts/{id}", adminAuth(http.HandlerFunc(cfg.AlertH.UpdateAlert)))
	mux.Handle("DELETE /api/v1/alerts/{id}", adminAuth(http.HandlerFunc(cfg.AlertH.DeleteAlert)))

	// Health
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /api/v1/health/ready", func(w http.ResponseWriter, r *http.Request) {
		if err := cfg.Store.DB().Ping(); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"status":"not ready"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ready"}`))
	})

	// Static files (SPA)
	if cfg.DevProxy != "" {
		target, _ := url.Parse(cfg.DevProxy)
		proxy := httputil.NewSingleHostReverseProxy(target)
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			// Don't proxy API routes
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.NotFound(w, r)
				return
			}
			proxy.ServeHTTP(w, r)
		})
	} else {
		assets, _ := fs.Sub(cfg.WebAssets, "web/dist")
		fileServer := http.FileServer(http.FS(assets))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			// SPA fallback: if file doesn't exist, serve index.html
			if r.URL.Path != "/" {
				f, err := assets.Open(strings.TrimPrefix(r.URL.Path, "/"))
				if err != nil {
					r.URL.Path = "/"
				} else {
					f.Close()
				}
			}
			fileServer.ServeHTTP(w, r)
		})
	}

	// Middleware stack (outermost first)
	var h http.Handler = mux
	h = accessLog(h)
	h = cors(h)
	h = recovery(h)
	h = requestID(h)

	return h
}
