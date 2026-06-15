# LogDash

**自托管日志管理，像 Uptime Kuma 一样简单。**

30 秒 Docker 部署，SQLite 单文件存储，全文搜索，实时流式推送，告警通知。不用拿日志学博士。

[English](README.md)

## 快速开始

```bash
docker run -d -p 8080:8080 -v logdash_data:/data ghcr.io/logdash/logdash:latest
```

打开 `http://localhost:8080`，输入启动时打印的 admin token，创建项目，开始发日志。

或者不用 Docker：

```bash
# macOS
brew install logdash/tap/logdash

# Linux / 手动下载
curl -fsSL https://github.com/logdash/logdash/releases/latest/download/logdash_linux_amd64.tar.gz | tar xz
LOGDASH_ADMIN_TOKEN=mytoken ./logdash
```

## 为什么用 LogDash？

| | ELK | Loki | Dozzle | LogDash |
|---|---|---|---|---|
| 部署时间 | 几小时 | 几小时 | 30s | **30s** |
| 空闲内存 | 4GB+ | 750MB | 50MB | **<150MB** |
| 外部数据库 | Elasticsearch | 无 | 无 | **无（SQLite）** |
| 全文搜索 | ✅ | LogQL | ❌ | **✅（FTS5）** |
| 持久化存储 | ✅ | ✅ | ❌ | **✅** |
| 日志来源 | 全 | 全 | 仅 Docker | **HTTP、Syslog、Docker** |
| 实时流 | ✅ | ✅ | ✅ | **✅（WebSocket）** |
| 告警通知 | ✅ | 需配 Grafana | ❌ | **✅（Slack/Discord/Webhook）** |
| Docker 自动发现 | ❌ | ❌ | ✅ | **✅（基于 label）** |
| UI 品质 | 复杂 | 复杂 | 基础 | **现代暗色/亮色** |

## 功能

- **单二进制文件** — 零外部依赖。数据就是一个 SQLite 文件，备份 = 复制。
- **全文搜索** — SQLite FTS5 + porter 词干提取。秒搜任何内容。
- **实时流** — WebSocket 推送。像 `tail -f` 一样，但是在浏览器里。
- **多项目隔离** — 独立 API key 隔离不同应用的数据。
- **Docker 自动发现** — 挂载 `docker.sock`，加 `logdash.enable=true` label，日志自动出现。
- **告警通知** — Slack、Discord、通用 Webhook。错误爆发时主动通知你。
- **HTTP 摄入** — 任意语言 POST JSON，或用 `text/plain` + headers 极简接入。
- **暗色/亮色主题** — 跟随系统偏好，或手动切换。
- **保留策略** — 按时间/大小自动清理。配置一次，不再操心。

## API

任何语言都可以发日志：

```bash
# JSON
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -H "X-Logdash-Token: <api_key>" \
  -d '{"service":"myapp","level":"INFO","message":"Hello!"}'

# 批量 JSON
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -H "X-Logdash-Token: <api_key>" \
  -d '[{"service":"api","level":"INFO","message":"1"},{"service":"api","level":"ERROR","message":"2"}]'

# 纯文本
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: text/plain" \
  -H "X-Log-Service: cron" \
  -H "X-Log-Level: WARN" \
  -H "X-Logdash-Token: <api_key>" \
  -d "磁盘使用率 92%"
```

| 方法 | 路径 | 说明 |
|---|---|---|
| `POST` | `/api/v1/ingest` | 摄入日志（JSON 或文本） |
| `GET` | `/api/v1/logs` | 查询日志，支持筛选 |
| `GET` | `/api/v1/logs/stream` | WebSocket 实时流 |
| `GET` | `/api/v1/stats` | 仪表盘统计 |
| `GET` | `/api/v1/timeseries` | 时间序列数据 |
| `GET/POST` | `/api/v1/projects` | 项目列表/创建 |
| `GET/DELETE` | `/api/v1/projects/{id}` | 项目详情/删除 |
| `GET/POST/PUT/DELETE` | `/api/v1/alerts` | 告警规则管理 |
| `GET` | `/api/v1/health` | 健康检查 |

## Docker 日志自动发现

挂载 Docker socket 并给容器加 label：

```yaml
services:
  my-api:
    image: my-api:latest
    labels:
      logdash.enable: "true"         # 必须
      logdash.service: "my-api"      # 可选（默认用容器名）
      logdash.project: "production"  # 可选（自动创建项目）
```

LogDash 自动发现带 label 的容器，tail 它们的 stdout/stderr，自动送入对应项目。

## 谁在用 LogDash？

- **独立开发者**：$5 VPS 跑 5 个容器，之前只能 `docker logs --tail 100`，现在有持久化搜索
- **小团队**：之前搭了 Loki 但没人维护，换成 LogDash 后再也不用管
- **HomeLab 玩家**：30+ 容器，树莓派上跑，Dozzle 不够用，ELK 跑不动

## 开发

```bash
# 需要 Go 1.23+, Node.js 22+
git clone https://github.com/logdash/logdash.git
cd logdash

# 后端测试
make test

# 前后端开发模式（HMR）
make dev

# 生产构建
make build
```

## License

MIT
