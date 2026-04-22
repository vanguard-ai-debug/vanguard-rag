# 文件存储配置说明

## 阿里云 OSS（你当前的配置）

后端已支持 `STORAGE_TYPE=oss`，使用 S3 兼容协议连接阿里云 OSS。

### 环境变量（对应你提供的配置）

在项目根目录创建 `.env` 文件，或导出以下环境变量：

```bash
# 存储类型：oss
export STORAGE_TYPE=oss

# OSS 端点（不要带 https://，程序会自动用 HTTPS）
export OSS_ENDPOINT=s3.oss-cn-hangzhou.aliyuncs.com

# 访问密钥（对应你原来的 storage.s3.access-key / secret-key）
export OSS_ACCESS_KEY_ID=your_oss_access_key_id
export OSS_SECRET_ACCESS_KEY=your_oss_secret_access_key

# 桶名
export OSS_BUCKET_NAME=spotter-e2e-test

# 使用 HTTPS
export OSS_USE_SSL=true
```

### 变量名对照

| 你原来的配置 | 本后端环境变量 |
|-------------|----------------|
| storage.type=oss | STORAGE_TYPE=oss |
| storage.s3.endpoint | OSS_ENDPOINT（去掉 https://） |
| storage.s3.access-key | OSS_ACCESS_KEY_ID |
| storage.s3.secret-key | OSS_SECRET_ACCESS_KEY |
| storage.s3.bucket | OSS_BUCKET_NAME |
| storage.s3.region | 已包含在 endpoint 中，无需单独设置 |

### 使用 .env 文件

在 `aegis-rag-backend` 根目录创建 `.env`，内容示例（**请勿提交到 Git**）：

```
STORAGE_TYPE=oss
OSS_ENDPOINT=s3.oss-cn-hangzhou.aliyuncs.com
OSS_ACCESS_KEY_ID=your_oss_access_key_id
OSS_SECRET_ACCESS_KEY=your_oss_secret_access_key
OSS_BUCKET_NAME=spotter-e2e-test
OSS_USE_SSL=true
```

若启动命令不自动加载 `.env`，可先执行：

```bash
set -a && source .env && set +a
go run ./cmd/server
```

或使用 `dotenv` 等工具在启动时加载 `.env`。
