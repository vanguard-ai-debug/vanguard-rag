# AegisRAG Backend

Go 语言编写的后端服务，提供 RESTful API 和业务逻辑。支持在本仓库内独立构建与运行，便于单独容器部署。

## 环境变量 / .env

与主仓库一致。二选一：

**方式一：从主仓抄一份 .env（推荐）**

```bash
# 在 aegis-rag-backend 目录下执行（主仓在 ../..）
cp ../../.env .
```

**方式二：从本仓示例新建**

```bash
cp env.example .env
# 编辑 .env，填写 DB_USER、DB_PASSWORD、DB_NAME、REDIS_PASSWORD 等
```

必填：`DB_DRIVER`（默认 postgres）、`DB_HOST`、`DB_PORT`、`DB_USER`、`DB_PASSWORD`、`DB_NAME`、`REDIS_ADDR`、`REDIS_PASSWORD`。

**若用主仓 Docker 的 Postgres 且报 `password authentication failed`**：说明容器里的密码和本仓 `.env` 的 `DB_PASSWORD` 不一致（Postgres 首次创建时用的 .env 决定密码）。二选一：
- **重做 Postgres 并和主仓 .env 对齐**：到主仓执行 `docker compose down postgres`，`docker volume ls` 找到 postgres 的 volume 后 `docker volume rm <名字>`，再 `docker compose up -d postgres`（会按主仓当前 .env 建库）。然后把主仓 .env 拷到本仓，启动 backend。
- **不改数据，只改本仓密码**：把本仓 `.env` 的 `DB_PASSWORD` 改成当初起 Postgres 时用的密码（当时没设就留空：`DB_PASSWORD=`）。

## 本地构建与运行

入口为 `cmd/server`，在本仓库根目录执行：

```bash
# 构建
go build -o server ./cmd/server

# 运行（会自动加载当前目录或可执行文件同目录的 .env）
./server
```

默认监听 `config/config.yaml` 中的 `server.host` / `server.port`（示例为 `0.0.0.0:8082`）。

## Docker 构建（可选）

若项目内提供 Dockerfile，可：

```bash
docker build -t aegis-rag-backend -f docker/Dockerfile.app .
docker run -p 8080:8080 aegis-rag-backend
```

## 部署

```bash
./scripts/deploy.sh
```
# vanguard-rag
