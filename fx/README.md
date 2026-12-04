# upload-starter/fx

基于 `go.uber.org/fx` 的上传 starter，实现 `gocfg-load-module/fx` 的 `GoCfgModule` 接口，将上传驱动器封装为 `goupload.BucketUploader` 接口注入到 Fx 容器。

当前支持两种驱动：
- `cos`：腾讯云 COS 对象存储
- `local`：本地文件系统

## 快速接入

### 1. 注册 starter

```go
import (
    gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
    uploadstarterfx "github.com/kordar/upload-starter/fx/v2"
)

gocfgmodulefx.Register(uploadstarterfx.StarterModule("upload"))
```

### 2. 配置（TOML）

每个子段代表一个独立的上传实例，key 即为实例 ID。约定 `file` 为默认通用实例，`sys` 等为扩展备用：

```toml
[upload.file]
driver = "local"
bucket = "uploads"
root = "./data"
domain = "/static/file/"
max_size = 10485760

# 扩展备用（可选）
# [upload.sys]
# driver = "cos"
# bucket = "my-bucket"
# region = "ap-guangzhou"
# secret_id = "AKID****"
# secret_key = "****"
# domain = "https://cdn.example.com"
```

### 3. 在业务模块中注入

实例以 `name:"upload.<id>"` 注册，返回类型为 `goupload.BucketUploader`：

```go
type MyService struct {
    fx.In
    FileUploader goupload.BucketUploader `name:"upload.file"`
    SysUploader  goupload.BucketUploader `name:"upload.sys" optional:"true"`
}
```

## 配置项说明

### 通用配置项

| 配置项 | 类型 | 必填 | 默认值 | 说明 |
|--------|------|------|--------|------|
| `driver` | string | 是 | — | 驱动类型，可选 `cos` / `local` |
| `bucket` | string | 是 | — | 存储桶名称（标识用） |
| `domain` | string | 否 | `""` | 访问域名，用于拼接文件 URL |
| `max_size` | int | 否 | `0` | 最大上传大小（字节），0 表示不限制 |

### COS 驱动

| 配置项 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| `region` | string | 是 | 地域，如 `ap-guangzhou`、`ap-shanghai` |
| `secret_id` | string | 是 | 腾讯云 SecretId |
| `secret_key` | string | 是 | 腾讯云 SecretKey |

### Local 驱动

| 配置项 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| `root` | string | 是 | 本地存储根目录 |

## 自定义 Local 过滤器

默认过滤路径中包含 `.` 开头的组件（隐藏文件/目录）。如需自定义：

```go
fx.Provide(func() uploadstarterfx.ModuleConfig {
    return uploadstarterfx.ModuleConfig{
        Instances: []uploadstarterfx.UploadConfig{
            {
                ID:     "custom",
                Driver: "local",
                Config: map[string]string{
                    "root":   "/data",
                    "bucket": "files",
                },
                Filter: func(s string, entry fs.DirEntry) bool {
                    return strings.HasSuffix(s, ".tmp")
                },
            },
        },
    }
})
```

## 与 goadmin-bucket 的集成

上传实例注入后，可通过 `bucketimpl.NewUploadHandlerAdapter` 适配为 bucket 模块所需的 `UploadHandler` 接口：

```go
import (
    bucketimpl "gitee.com/kordar/goadmin-bucket/service/impl"
)

func ProvideBucketHandler(client goupload.BucketUploader) {
    handler := bucketimpl.NewUploadHandlerAdapter(client)
    service := bucketimpl.NewBucketService(handler)
    // ...
}
```

## 实现说明

- 实现 `gocfgmodulefx.GoCfgModule`，可接入 `gocfg-load-module/fx`
- 每个实例以 `name:"upload.<id>"` 注册到 Fx 容器，类型为 `goupload.BucketUploader`
- 实例同时通过 `goframeworkupload.AddUploaderInstance()` 注册到全局上传管理器
- 日志使用 `log/slog` 标准库
- `HasUploadInstance(id)` 可用于运行时检查实例是否已初始化
