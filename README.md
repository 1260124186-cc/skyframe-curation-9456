# SkyFrame Curation

SkyFrame Curation 是一个本地运行的天文影像研究协作服务。研究团队可以创建观测会话、登记曝光帧、运行质量分析、复核候选帧，并发布可复现的影像集摘要。它只使用内存数据，适合演示完整的跨层业务路径。

## 目录结构
- `cmd/skyframe`：HTTP 服务启动入口。
- `internal/domain`：观测会话、曝光帧、分析和发布状态规则。
- `internal/store`：线程安全的内存持久层与快照工具。
- `internal/processing`：帧质量计算、候选聚合和分析编排。
- `internal/catalog`：会话、曝光登记、分析、复核和发布业务服务。
- `internal/httpapi`：健康检查、REST API 和演示入口。
- `internal/observability`：运行指标和结构化事件记录。

## 启动与验证
```bash
go build ./...
go test ./...
go run ./cmd/skyframe --addr 127.0.0.1:8080
```

启动后访问 `GET /healthz`。主要 API 为 `POST /v1/sessions`、`POST /v1/sessions/{id}/captures`、`POST /v1/sessions/{id}/analyze`、`POST /v1/sessions/{id}/review`、`POST /v1/sessions/{id}/publish` 与 `GET /v1/sessions/{id}/summary`、`GET /v1/sessions/{id}/diagnostics` 与 `GET /v1/sessions/{id}/captures/{captureID}`。演示入口位于 `POST /v1/demo/ingest`、`POST /v1/demo/analyze`、`POST /v1/demo/review`、`POST /v1/demo/publish` 和 `POST /v1/demo/summary`。
