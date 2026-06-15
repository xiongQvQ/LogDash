package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	logwise "github.com/xiongQvQ/LogDash"
	"github.com/xiongQvQ/LogDash/internal/alert"
	"github.com/xiongQvQ/LogDash/internal/broadcast"
	"github.com/xiongQvQ/LogDash/internal/config"
	"github.com/xiongQvQ/LogDash/internal/docker"
	"github.com/xiongQvQ/LogDash/internal/ingest"
	"github.com/xiongQvQ/LogDash/internal/model"
	"github.com/xiongQvQ/LogDash/internal/projectapi"
	"github.com/xiongQvQ/LogDash/internal/query"
	"github.com/xiongQvQ/LogDash/internal/server"
	"github.com/xiongQvQ/LogDash/internal/store"
)

var version = "dev"

func main() {
	cfg := config.Parse()

	log.Printf("logwise %s starting", version)

	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		log.Fatalf("create data dir: %v", err)
	}

	st, err := store.OpenDB(cfg.DBPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer st.Close()

	adminToken := cfg.AdminToken
	if adminToken == "" {
		adminToken, _ = generateToken()
		log.Printf("==========================================")
		log.Printf("  No LOGDASH_ADMIN_TOKEN set.")
		log.Printf("  Generated admin token: %s", adminToken)
		log.Printf("==========================================")
	}

	hub := broadcast.NewHub()
	limiter := ingest.NewTokenBucketStore(cfg.RateLimitBurst, cfg.RateLimitSustained)
	pipeline := ingest.NewPipeline(st, hub, limiter)

	ingestHandler := ingest.NewHandler(pipeline, limiter)
	queryHandler := query.NewHandler(st)
	projectHandler := projectapi.NewHandler(st)
	alertHandler := alert.NewHandler(st)

	routerCfg := server.RouterConfig{
		Store:      st,
		Hub:        hub,
		IngestH:    ingestHandler,
		QueryH:     queryHandler,
		ProjectH:   projectHandler,
		AlertH:     alertHandler,
		AdminToken: adminToken,
		DevProxy:   cfg.DevProxy,
		WebAssets:  logwise.WebAssets,
	}
	router := server.NewRouter(routerCfg)

	// Background services
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go st.RunRetention(ctx, 5*time.Minute)

	alertEngine := alert.NewEngine(st.DB())
	go alertEngine.Run(ctx)

	// Docker log auto-discovery (optional — starts if socket is available)
	dockerSock := os.Getenv("LOGDASH_DOCKER_SOCK")
	if dockerSock == "" {
		dockerSock = "/var/run/docker.sock"
	}
	dockerDiscovery := docker.NewDiscovery(dockerSock,
		func(ictx context.Context, projectID string, payloads []model.IngestPayload) error {
			_, err := pipeline.Ingest(ictx, projectID, payloads)
			return err
		},
		func(projectName string) (string, string, error) {
			// Auto-create or find project for Docker containers
			projects, _ := st.ListProjects(ctx)
			for _, p := range projects {
				if p.Name == projectName {
					return p.ID, p.APIKey, nil
				}
			}
			// Auto-create project
			p, err := st.CreateProject(ctx, projectName, "auto-created from Docker")
			if err != nil {
				return "", "", err
			}
			return p.ID, p.APIKey, nil
		},
	)
	if err := dockerDiscovery.Start(ctx); err != nil {
		log.Printf("[docker] auto-discovery unavailable (no docker socket at %s — mount with -v /var/run/docker.sock:/var/run/docker.sock to enable)", dockerSock)
	}

	srv := server.New(cfg.ListenAddr, router)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}

func generateToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
