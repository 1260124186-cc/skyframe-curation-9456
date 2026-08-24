# skyframe-curation__013 Docker 交付说明

基于 Go 实现的Go HTTP API 服务，用于天文影像研究团队的观测会话、质量分析、复核与发布服务。

## 项目概览
- SkyFrame Curation 是一个本地运行的天文影像研究协作服务。研究团队可以创建观测会话、登记曝光帧、运行质量分析、复核候选帧，并发布可复现的影像集摘要。它只使用内存数据，适合演示完整的跨层业务路径。
- Go module: `example.com/skyframe-curation`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/skyframe
```

## Docker 构建

```bash
./build_benzhi_docker.sh skyframe-curation__013-benzhi linux/amd64
docker run --rm -it skyframe-curation__013-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `16`, `8080`
