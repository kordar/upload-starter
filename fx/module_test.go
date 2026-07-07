package upload_starter

import (
	"sort"
	"testing"
)

func TestBuildModuleConfigEmpty(t *testing.T) {
	cfg := buildModuleConfig(nil)
	if len(cfg.Instances) != 0 {
		t.Fatalf("expected 0 instances, got %d", len(cfg.Instances))
	}

	cfg = buildModuleConfig(map[string]any{})
	if len(cfg.Instances) != 0 {
		t.Fatalf("expected 0 instances, got %d", len(cfg.Instances))
	}
}

func TestBuildModuleConfigMultipleInstances(t *testing.T) {
	cfg := buildModuleConfig(map[string]any{
		"sys": map[string]any{
			"driver":     "cos",
			"bucket":     "my-bucket",
			"region":     "ap-guangzhou",
			"secret_id":  "AKID",
			"secret_key": "KEY",
		},
		"file": map[string]any{
			"driver": "local",
			"bucket": "files",
			"root":   "/data/uploads",
		},
	})

	if len(cfg.Instances) != 2 {
		t.Fatalf("expected 2 instances, got %d", len(cfg.Instances))
	}

	// map 遍历顺序不确定，按 ID 排序后验证
	sort.Slice(cfg.Instances, func(i, j int) bool {
		return cfg.Instances[i].ID < cfg.Instances[j].ID
	})

	first := cfg.Instances[0]
	if first.ID != "file" {
		t.Fatalf("expected first instance id 'file', got %q", first.ID)
	}
	if first.Driver != "local" {
		t.Fatalf("expected local driver, got %q", first.Driver)
	}

	second := cfg.Instances[1]
	if second.ID != "sys" {
		t.Fatalf("expected second instance id 'sys', got %q", second.ID)
	}
	if second.Driver != "cos" {
		t.Fatalf("expected cos driver, got %q", second.Driver)
	}
}

func TestProvideUploaderEmptyID(t *testing.T) {
	_, err := provideUploader(UploadConfig{ID: ""})
	if err == nil {
		t.Fatal("expected error for empty id")
	}
}

func TestProvideUploaderUnsupportedDriver(t *testing.T) {
	_, err := provideUploader(UploadConfig{ID: "test", Driver: "s3"})
	if err == nil {
		t.Fatal("expected error for unsupported driver")
	}
}

func TestDefaultLocalFilter(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{".hidden", true},
		{".git/HEAD", true},
		{"visible.txt", false},
		{"dir/file.txt", false},
		{"", true},
	}

	for _, tt := range tests {
		result := func() bool {
			// DirEntry is not used by defaultLocalFilter
			return defaultLocalFilter(tt.path, nil)
		}()
		if result != tt.expected {
			t.Errorf("defaultLocalFilter(%q) = %v, want %v", tt.path, result, tt.expected)
		}
	}
}
