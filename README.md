# upload-starter

基于 [goupload](https://github.com/kordar/goupload) 的上传 Starter，根据配置创建并注册上传器实例（COS / Local），统一将 `goupload.BucketUploader` 注入到容器。

提供两种接入方式：

- **[Fx 模块](fx/README.md)（推荐）** — 实现 `gocfg-load-module/fx` 的 `GoCfgModule` 接口，适用于 `go.uber.org/fx` 项目
- **传统模块** — `starter.go`，适用于非 Fx 场景

## 安装

```bash
go get github.com/kordar/upload-starter

# Fx 子模块
go get github.com/kordar/upload-starter/fx/v2
```

## 快速开始（Fx，推荐）

```go
import (
    gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
    uploadstarterfx "github.com/kordar/upload-starter/fx/v2"
)

gocfgmodulefx.Register(uploadstarterfx.StarterModule("upload"))
```

TOML 配置：

```toml
# 默认/通用上传实例（系统资源、业务附件等）
[upload.file]
driver = "local"
bucket = "uploads"
root = "./data"
domain = "/static/file/"
max_size = 10485760

# 扩展备用实例（按需启用）
# [upload.sys]
# driver = "cos"
# bucket = "my-bucket"
# region = "ap-guangzhou"
# secret_id = "AKID****"
# secret_key = "****"
# domain = "https://cdn.example.com"
```

注入到业务模块：

```go
type MyService struct {
    fx.In
    File goupload.BucketUploader `name:"upload.file"`
    Sys  goupload.BucketUploader `name:"upload.sys" optional:"true"` // 扩展备用
}
```

## 传统模块

```go
import upload "github.com/kordar/upload-starter"

m := upload.NewUploadModule("upload", nil, nil)
m.Load(map[string]any{
    "file": map[string]any{
        "driver": "local", "bucket": "uploads",
        "root": "./data", "domain": "/static/file/",
    },
})

// 运行时检查
if upload.HasUploadInstance("file") { ... }
```

## 配置项参考

| 配置 | 驱动 | 必填 | 说明 |
|------|------|------|------|
| `driver` | 通用 | 是 | `cos` / `local` |
| `bucket` | 通用 | 是 | 存储桶/目录标识 |
| `domain` | 通用 | 否 | 访问域名 |
| `max_size` | 通用 | 否 | 最大上传大小（字节），0 不限制 |
| `region` | COS | 是 | 地域，如 `ap-guangzhou` |
| `secret_id` | COS | 是 | 腾讯云 SecretId |
| `secret_key` | COS | 是 | 腾讯云 SecretKey |
| `root` | Local | 是 | 本地存储根目录 |

约定：`file` 为默认通用实例；`sys` 等其他 id 作为扩展备用，按业务需要注入。

## 依赖

- [goupload](https://github.com/kordar/goupload) — 上传接口
- [goupload_cos](https://github.com/kordar/goupload_cos) — COS 实现
- [goupload_local](https://github.com/kordar/goupload_local) — 本地存储实现
- [goframework-upload](https://github.com/kordar/goframework-upload) — 上传实例注册管理

## License

MIT
