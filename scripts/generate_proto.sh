#!/bin/bash
# 从 docreader.proto 重新生成 Go 代码（修复手改描述符导致的 slice bounds panic）
# 用法: 在项目根目录执行 ./scripts/generate_proto.sh 或 sh scripts/generate_proto.sh

set -e
cd "$(dirname "$0")/.."
ROOT="$(pwd)"
PROTO_REL="docreader/proto/docreader.proto"

run_protoc() {
  protoc -I. \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    "$PROTO_REL"
}

# 优先使用本机 protoc（需已安装 protoc 与 protoc-gen-go、protoc-gen-go-grpc）
export PATH="${PATH}:${HOME}/go/bin"
if command -v protoc >/dev/null 2>&1; then
  echo "使用本机 protoc 生成..."
  run_protoc
  echo "生成完成: docreader/proto/docreader.pb.go, docreader/proto/docreader_grpc.pb.go"
  exit 0
fi

# 未安装 protoc 时用 Docker 生成（首次会拉镜像并安装插件，较慢）
echo "未检测到 protoc，使用 Docker 生成（需已安装 Docker）..."
docker run --rm -v "${ROOT}:/work" -w /work golang:1.24-bookworm bash -c '
  apt-get update -qq && apt-get install -y -qq protobuf-compiler >/dev/null 2>&1
  go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
  go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2.0
  export PATH="$PATH:$(go env GOPATH)/bin"
  protoc -I. --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    docreader/proto/docreader.proto
'
echo "生成完成: docreader/proto/docreader.pb.go, docreader/proto/docreader_grpc.pb.go"
echo ""
echo "若希望本机直接使用 protoc，可安装："
echo "  brew install protobuf"
echo "  go install google.golang.org/protobuf/cmd/protoc-gen-go@latest"
echo "  go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest"
