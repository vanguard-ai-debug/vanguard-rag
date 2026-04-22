# Backend 独立镜像构建（aegis-rag-backend 仓库）
# 构建：docker build -t aegis-rag-backend -f docker/Dockerfile.app .
# 运行：需挂载 config、提供 DB_* / REDIS_* / DOCREADER_ADDR 等环境变量

FROM golang:1.24-bookworm AS builder

WORKDIR /app

# 安装 migrate（用于数据库迁移）
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

COPY go.mod go.sum ./
RUN go mod download
COPY . .

# 构建入口：cmd/server
RUN CGO_ENABLED=0 go build -ldflags="-w -s" -o server ./cmd/server

# 运行阶段
FROM debian:12-slim

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates tzdata postgresql-client \
    && apt-get clean && rm -rf /var/lib/apt/lists/*

COPY --from=builder /go/bin/migrate /usr/local/bin/
COPY --from=builder /app/server ./
COPY --from=builder /app/config ./config
COPY --from=builder /app/migrations ./migrations

EXPOSE 8082

# 通过环境变量配置：DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME, REDIS_ADDR, DOCREADER_ADDR 等
CMD ["./server"]
