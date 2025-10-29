package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultConfig(t *testing.T) {
	detectors, err := Load("")
	if err != nil {
		t.Fatalf("Load default config: %v", err)
	}
	if len(detectors) < 1 {
		t.Fatalf("expected default detectors, got none")
	}
	expected := map[string]bool{
		"aws_access_key_id":     false,
		"aws_secret_access_key": false,
		"aws_session_token":     false,
	}
	for _, detector := range detectors {
		if _, ok := expected[detector.Name]; ok {
			expected[detector.Name] = true
		}
	}
	for name, present := range expected {
		if !present {
			t.Fatalf("expected default detector %q to be present", name)
		}
	}
}

func TestLoadCustomConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	content := `
secret_types:
  - name: test
    regex: test\d+
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	detectors, err := Load(path)
	if err != nil {
		t.Fatalf("Load custom config: %v", err)
	}
	if len(detectors) != 1 || detectors[0].Name != "test" {
		t.Fatalf("unexpected detectors: %#v", detectors)
	}
}

func TestLoadDefaultConfigFromWorkingDir(t *testing.T) {
	temp := t.TempDir()
	content := `
secret_types:
  - name: sample
    regex: sample\d+
`
	configPath := filepath.Join(temp, defaultConfigName)
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp config: %v", err)
	}

	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() {
		if chdirErr := os.Chdir(originalWD); chdirErr != nil {
			t.Fatalf("restore wd: %v", chdirErr)
		}
	}()

	if err := os.Chdir(temp); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	detectors, err := Load("")
	if err != nil {
		t.Fatalf("Load default from working dir: %v", err)
	}
	if len(detectors) != 1 || detectors[0].Name != "sample" {
		t.Fatalf("unexpected detectors: %#v", detectors)
	}
}
