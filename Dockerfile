# AegisRAG Backend Dockerfile
# 多阶段构建，优化镜像大小和构建速度

# ========== 构建阶段 ==========
FROM golang:1.24-bookworm AS builder

# 设置工作目录
WORKDIR /app

# 设置 GO 代理，解决国内网络下载超时的问题
ENV GOPROXY=https://goproxy.cn,direct

# 复制依赖文件并下载依赖（利用 Docker 缓存层）
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
# - CGO_ENABLED=1: 开启 CGO，以支持 duckdb、gojieba 等依赖 C 库的模块
# - ldflags="-w -s": 去除调试信息和符号表，减小二进制大小
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o server \
    ./cmd/server

# ========== 运行阶段 ==========
FROM debian:12-slim

# 设置工作目录
WORKDIR /app

# 替换为阿里云镜像源，解决国内网络 apt-get 下载超时的问题
RUN sed -i 's/deb.debian.org/mirrors.aliyun.com/g' /etc/apt/sources.list.d/debian.sources

# 安装运行时依赖
# - ca-certificates: HTTPS 连接所需
# - tzdata: 时区数据
# - postgresql-client: PostgreSQL 客户端（用于数据库迁移和调试）
# - curl: 用于健康检查
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    tzdata \
    postgresql-client \
    curl \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

# 从构建阶段复制文件
COPY --from=builder /app/server /app/server
COPY --from=builder /app/config /app/config
COPY --from=builder /app/migrations /app/migrations
COPY --from=builder /app/.env* /app/

# 复制 jieba 词典文件
COPY --from=builder /go/pkg/mod/github.com/yanyiwu/gojieba@v1.4.5/deps/cppjieba/dict /app/dict

# 创建非 root 用户（安全最佳实践）
RUN useradd -m -u 1000 appuser && \
    chown -R appuser:appuser /app

# 切换到非 root 用户
USER appuser

# 设置 gojieba 字典路径
ENV DICT_DIR=/app/dict

# 暴露端口（默认 8082，可通过环境变量配置）
EXPOSE 8082

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8082/health || exit 1

# 设置环境变量默认值
ENV GIN_MODE=release
ENV TZ=Asia/Shanghai

# 启动应用
# 应用会自动加载 .env 文件（如果存在）或使用环境变量
CMD ["./server"]
