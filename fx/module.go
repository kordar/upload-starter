package upload_starter

import (
	"fmt"
	"io/fs"
	"log/slog"
	"strings"

	gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
	goframeworkupload "github.com/kordar/goframework-upload"
	"github.com/kordar/goupload"
	"github.com/kordar/goupload_cos"
	"github.com/kordar/goupload_local"
	"github.com/spf13/cast"
	"go.uber.org/fx"
)

// UploadConfig 单个上传实例配置
type UploadConfig struct {
	ID      string
	Driver  string
	Domain  string // 访问域名，用于拼接文件 URL
	MaxSize int64  // 最大上传大小（字节），0 表示不限制
	Config  map[string]string
	Filter  goupload_local.FilterDirItem // local 驱动的自定义目录过滤器
}

// ModuleConfig 上传模块配置
type ModuleConfig struct {
	Instances []UploadConfig
}

type cfgModule struct {
	name string
}

var _ gocfgmodulefx.GoCfgModule = cfgModule{}

// StarterModule 返回可注册到 gocfg-load-module/fx 的上传模块适配器。
// name 对应配置段名称，例如 "upload" → [upload] / [upload.xxx]。
func StarterModule(name string) gocfgmodulefx.GoCfgModule {
	return cfgModule{name: name}
}

func (m cfgModule) Name() string {
	return m.name
}

func (m cfgModule) Load(data any) []fx.Option {
	slog.Info("Module Load Complete", "module", "upload-starter(fx)")
	return []fx.Option{
		Module(buildModuleConfig(data)),
	}
}

// Module 返回一个 fx.Option，按配置初始化并注册所有上传实例。
// 每个实例以 `name:"upload.<id>"` 的命名标签注册到 fx 容器。
func Module(config ModuleConfig) fx.Option {
	providers := make([]any, 0, len(config.Instances))
	for _, uc := range config.Instances {
		cfg := uc
		providers = append(providers,
			fx.Annotate(
				func() (goupload.BucketUploader, error) { return provideUploader(cfg) },
				fx.ResultTags(fmt.Sprintf(`name:"upload.%s"`, cfg.ID)),
			),
		)
	}

	return fx.Module("upload-starter",
		fx.Supply(config),
		fx.Provide(providers...),
	)
}

// ---------- 配置解析 ----------

func buildModuleConfig(data any) ModuleConfig {
	cfg := ModuleConfig{
		Instances: make([]UploadConfig, 0),
	}

	section := cast.ToStringMap(data)
	if len(section) == 0 {
		return cfg
	}

	for key, value := range section {
		v := cast.ToStringMapString(value)
		cfg.Instances = append(cfg.Instances, UploadConfig{
			ID:     key,
			Driver: v["driver"],
			Config: v,
		})
	}

	return cfg
}

// ---------- 实例初始化 ----------

func provideUploader(cfg UploadConfig) (goupload.BucketUploader, error) {
	if cfg.ID == "" {
		return nil, fmt.Errorf("upload-starter: instance id cannot be empty")
	}

	driver := cfg.Driver
	switch driver {
	case "cos":
		return initCOSUploader(cfg)
	case "local":
		return initLocalUploader(cfg)
	default:
		return nil, fmt.Errorf("upload[%s]: unsupported driver %q, valid options: cos, local", cfg.ID, driver)
	}
}

func initCOSUploader(cfg UploadConfig) (goupload.BucketUploader, error) {
	c := cfg.Config
	bucket := c["bucket"]
	region := c["region"]
	secretID := c["secret_id"]
	secretKey := c["secret_key"]

	if bucket == "" || region == "" || secretID == "" || secretKey == "" {
		return nil, fmt.Errorf("upload[%s]: cos driver requires bucket, region, secret_id, secret_key", cfg.ID)
	}

	client := goupload_cos.NewCOSClient(bucket, region, secretID, secretKey)
	if err := goframeworkupload.AddUploaderInstance(cfg.ID, client); err != nil {
		return nil, fmt.Errorf("upload[%s]: add cos instance: %w", cfg.ID, err)
	}

	slog.Info("upload instance initialized", "id", cfg.ID, "driver", "cos")
	return client, nil
}

func initLocalUploader(cfg UploadConfig) (goupload.BucketUploader, error) {
	c := cfg.Config
	bucket := c["bucket"]
	root := c["root"]

	if bucket == "" || root == "" {
		return nil, fmt.Errorf("upload[%s]: local driver requires bucket, root", cfg.ID)
	}

	filter := cfg.Filter
	if filter == nil {
		filter = defaultLocalFilter
	}

	client := goupload_local.NewLocalUploader(root, bucket, filter)
	if err := goframeworkupload.AddUploaderInstance(cfg.ID, client); err != nil {
		return nil, fmt.Errorf("upload[%s]: add local instance: %w", cfg.ID, err)
	}

	slog.Info("upload instance initialized", "id", cfg.ID, "driver", "local")
	return client, nil
}

func defaultLocalFilter(s string, entry fs.DirEntry) bool {
	// 检查路径中任意组件是否以 "." 开头（隐藏文件/目录）
	// 空路径视为隐藏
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

// ---------- 工具函数 ----------

// HasUploadInstance 检查上传实例是否已初始化。
func HasUploadInstance(id string) bool {
	return goframeworkupload.HasUploaderInstance(id)
}
