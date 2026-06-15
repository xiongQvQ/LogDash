# LogDash

**Self-hosted log management, as easy as Uptime Kuma.**

30-second Docker deployment. SQLite single-file storage. Full-text search. Real-time streaming. Alert notifications. No PhD required.

[中文文档](README_zh.md)

## Quick Start

```bash
docker run -d -p 8080:8080 -v logdash_data:/data ghcr.io/logdash/logdash:latest
```

Open `http://localhost:8080`, enter the admin token printed on startup, create a project, and start sending logs.

Or start without Docker:

```bash
# macOS
brew install logdash/tap/logdash

# Linux / manual
curl -fsSL https://github.com/logdash/logdash/releases/latest/download/logdash_linux_amd64.tar.gz | tar xz
LOGDASH_ADMIN_TOKEN=mytoken ./logdash
```

## Why LogDash?

| | ELK | Loki | Dozzle | LogDash |
|---|---|---|---|---|
| Deploy time | Hours | Hours | 30s | **30s** |
| RAM (idle) | 4GB+ | 750MB | 50MB | **<150MB** |
| External DB | Elasticsearch | None | None | **None (SQLite)** |
| Full-text search | ✅ | LogQL | ❌ | **✅ (FTS5)** |
| Persistent storage | ✅ | ✅ | ❌ | **✅** |
| Log sources | All | All | Docker | **HTTP, Syslog, Docker** |
| Real-time streaming | ✅ | ✅ | ✅ | **✅ (WebSocket)** |
| Alerting | ✅ | Via Grafana | ❌ | **✅ (Slack/Discord/Webhook)** |
| Docker auto-discovery | ❌ | ❌ | ✅ | **✅ (label-based)** |
| UI quality | Complex | Complex | Basic | **Modern dark/light** |

## Features

- **Single binary** — No external dependencies. Data is one SQLite file.
- **Full-text search** — SQLite FTS5 with porter stemming. Find anything instantly.
- **Real-time streaming** — WebSocket live tail. Watch logs arrive as they happen.
- **Multi-project isolation** — Separate projects with unique API keys. Use one instance for all your apps.
- **Docker auto-discovery** — Mount `docker.sock`, add `logdash.enable=true` label, logs appear automatically.
- **Alert notifications** — Slack, Discord, generic webhook. Get notified when error rate spikes.
- **HTTP ingestion** — POST JSON from any language, or just `text/plain` with headers.
- **Dark/light mode** — Respects your system preference. Looks great either way.
- **Retention policies** — Auto-cleanup by age and size. Set and forget.

## API

Send logs from any language:

```bash
# JSON
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -H "X-Logdash-Token: <api_key>" \
  -d '{"service":"myapp","level":"INFO","message":"Hello!"}'

# Batch JSON
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -H "X-Logdash-Token: <api_key>" \
  -d '[{"service":"api","level":"INFO","message":"1"},{"service":"api","level":"ERROR","message":"2"}]'

# Plain text
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: text/plain" \
  -H "X-Log-Service: cron" \
  -H "X-Log-Level: WARN" \
  -H "X-Logdash-Token: <api_key>" \
  -d "disk usage at 92%"
```

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/v1/ingest` | Ingest logs (JSON or text) |
| `GET` | `/api/v1/logs` | Query logs with filters |
| `GET` | `/api/v1/logs/stream` | WebSocket real-time stream |
| `GET` | `/api/v1/stats` | Dashboard statistics |
| `GET` | `/api/v1/timeseries` | Time-series data for charts |
| `GET/POST` | `/api/v1/projects` | List/create projects |
| `GET/DELETE` | `/api/v1/projects/{id}` | Get/delete project |
| `GET/POST/PUT/DELETE` | `/api/v1/alerts` | Manage alert rules |
| `GET` | `/api/v1/health` | Health check |

## Docker Log Auto-Discovery

Mount the Docker socket and add labels to your containers:

```yaml
services:
  my-api:
    image: my-api:latest
    labels:
      logdash.enable: "true"         # Required
      logdash.service: "my-api"      # Optional (default: container name)
      logdash.project: "production"  # Optional (auto-creates project)
```

LogDash automatically discovers labeled containers, tails their stdout/stderr, and pipes them into the matching project.

## Development

```bash
# Prerequisites: Go 1.23+, Node.js 22+
git clone https://github.com/logdash/logdash.git
cd logdash

# Backend tests
make test

# Frontend + backend dev mode (HMR)
make dev

# Production build
make build
```

## License

MIT
