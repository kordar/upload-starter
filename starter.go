package upload_starter

import (
	"io/fs"
	"log/slog"
	"strings"

	goframework_upload "github.com/kordar/goframework-upload"
	"github.com/kordar/goupload_cos"
	"github.com/kordar/goupload_local"
	"github.com/spf13/cast"
)

// UploadModule 传统（非 Fx）上传模块，适用于不使用 go.uber.org/fx 的场景。
// 推荐新项目使用 fx/ 子模块。
type UploadModule struct {
	name string
	args map[string]interface{}
	load func(moduleName string, itemId string, item map[string]string)
}

func NewUploadModule(name string, load func(moduleName string, itemId string, item map[string]string), args map[string]interface{}) *UploadModule {
	return &UploadModule{name: name, load: load, args: args}
}

func (m UploadModule) Name() string {
	return m.name
}

func (m UploadModule) loadInstance(id string, cfg map[string]string) {
	if id == "" {
		slog.Error("upload-starter: instance id cannot be empty", "module", m.Name())
		return
	}

	driver := cfg["driver"]
	switch driver {
	case "cos":
		m.initCOS(id, cfg)
	case "local":
		m.initLocal(id, cfg)
	default:
		slog.Error("upload-starter: unsupported driver", "module", m.Name(), "id", id, "driver", driver)
		return
	}

	if m.load != nil {
		m.load(m.name, id, cfg)
		slog.Debug("upload-starter: custom loader completed", "module", m.Name(), "id", id)
	}

	slog.Info("upload-starter: instance loaded", "module", m.Name(), "id", id)
}

func (m UploadModule) initCOS(id string, cfg map[string]string) {
	if cfg["bucket"] == "" || cfg["region"] == "" || cfg["secret_key"] == "" || cfg["secret_id"] == "" {
		slog.Error("upload-starter: cos requires bucket, region, secret_id, secret_key",
			"module", m.Name(), "id", id)
		return
	}

	client := goupload_cos.NewCOSClient(cfg["bucket"], cfg["region"], cfg["secret_id"], cfg["secret_key"])
	if err := goframework_upload.AddUploaderInstance(id, client); err != nil {
		slog.Error("upload-starter: create cos instance failed", "module", m.Name(), "id", id, "err", err)
	}
}

func (m UploadModule) initLocal(id string, cfg map[string]string) {
	if cfg["bucket"] == "" || cfg["root"] == "" {
		slog.Error("upload-starter: local requires bucket, root",
			"module", m.Name(), "id", id)
		return
	}

	filter := defaultLocalFilter
	if m.args != nil {
		if f, ok := m.args["filter"].(goupload_local.FilterDirItem); ok {
			filter = f
		}
	}

	client := goupload_local.NewLocalUploader(cfg["root"], cfg["bucket"], filter)
	if err := goframework_upload.AddUploaderInstance(id, client); err != nil {
		slog.Error("upload-starter: create local instance failed", "module", m.Name(), "id", id, "err", err)
	}
}

// defaultLocalFilter 默认过滤路径中包含 "." 开头的组件（隐藏文件/目录）
func defaultLocalFilter(s string, _ fs.DirEntry) bool {
	if s == "" {
		return true
	}
	for _, part := range strings.Split(s, "/") {
		if strings.HasPrefix(part, ".") {
			return true
		}
	}
	return false
}

// HasUploadInstance 检查上传实例是否已初始化。
func HasUploadInstance(id string) bool {
	return goframework_upload.HasUploaderInstance(id)
}

// Load 加载配置，支持单实例（含 "id" 字段）或多实例（map）两种格式。
func (m UploadModule) Load(value interface{}) {
	items := cast.ToStringMap(value)
	if items["id"] != nil {
		id := cast.ToString(items["id"])
		m.loadInstance(id, cast.ToStringMapString(value))
		return
	}

	for key, item := range items {
		m.loadInstance(key, cast.ToStringMapString(item))
	}
}

// Close 实现模块关闭接口（当前无资源需释放）。
func (m UploadModule) Close() {}
