package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"gopkg.in/yaml.v3"
)

// SecretType represents a single secret detector with a name and regex pattern.
type SecretType struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
	Pattern     string `yaml:"regex"`
}

// Config contains the collection of secret detectors.
type Config struct {
	SecretTypes []SecretType `yaml:"secret_types"`
}

// CompiledSecretType exposes the compiled form of SecretType for scanning logic.
type CompiledSecretType struct {
	Name        string
	Description string
	Regex       *regexp.Regexp
}

const defaultConfigName = "secret-config.yml"

// Load returns the compiled configuration from the provided YAML file path.
// When path is empty, the loader attempts to locate secret-config.yml next to the
// executable or in the current (or parent) working directories.
func Load(path string) ([]CompiledSecretType, error) {
	resolvedPath, err := resolvePath(path)
	if err != nil {
		return nil, err
	}

	content, err := os.ReadFile(resolvedPath)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	if len(cfg.SecretTypes) == 0 {
		return nil, errors.New("no secret types configured")
	}

	compiled := make([]CompiledSecretType, 0, len(cfg.SecretTypes))
	for _, st := range cfg.SecretTypes {
		if st.Name == "" {
			return nil, errors.New("secret type missing name")
		}
		if st.Pattern == "" {
			return nil, fmt.Errorf("secret type %q missing regex", st.Name)
		}
		re, err := regexp.Compile(st.Pattern)
		if err != nil {
			return nil, fmt.Errorf("compile regex for %q: %w", st.Name, err)
		}
		compiled = append(compiled, CompiledSecretType{
			Name:        st.Name,
			Description: st.Description,
			Regex:       re,
		})
	}
	return compiled, nil
}

func resolvePath(userPath string) (string, error) {
	if userPath != "" {
		return expandPath(userPath)
	}
	if path, ok := configInExecutableDir(); ok {
		return path, nil
	}
	if path, ok := configInWorkingDir(); ok {
		return path, nil
	}
	return "", fmt.Errorf("config file %q not found; provide path with -config", defaultConfigName)
}

func expandPath(path string) (string, error) {
	if path == "" {
		return "", errors.New("path is empty")
	}
	if path[0] == '~' {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[1:]), nil
	}
	return path, nil
}

func configInExecutableDir() (string, bool) {
	execPath, err := os.Executable()
	if err != nil {
		return "", false
	}
	dir := filepath.Dir(execPath)
	path := filepath.Join(dir, defaultConfigName)
	info, err := os.Stat(path)
	if err == nil && !info.IsDir() {
		return path, true
	}
	return "", false
}

func configInWorkingDir() (string, bool) {
	wd, err := os.Getwd()
	if err != nil {
		return "", false
	}
	return findInParents(wd, defaultConfigName)
}

func findInParents(dir, name string) (string, bool) {
	current := dir
	for {
		path := filepath.Join(current, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, true
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", false
		}
		current = parent
	}
}
