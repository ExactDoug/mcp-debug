package config

import (
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

// LoadConfig loads and validates the proxy configuration from a file.
// A missing or unreadable file is an error; callers that want an empty
// configuration must construct it explicitly.
func LoadConfig(path string) (*ProxyConfig, error) {
	// Read configuration file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	return parseConfig(data)
}

// LoadConfigNoFollow is like LoadConfig but refuses to read a config whose final
// path component is a symlink.
// It opens the file once and reads from that handle, then verifies the handle is
// a regular file and is the same file the path names per os.Lstat.
// Use it for auto-discovered configs, where the directory may be attacker-writable.
//
// Limits: this is a best-effort check, not O_NOFOLLOW. Only the final path
// component is checked; a symlinked parent directory is not detected, and the
// Lstat comparison happens by path after the open.
func LoadConfigNoFollow(path string) (*ProxyConfig, error) {
	data, err := readRegularFileNoFollow(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	return parseConfig(data)
}

func readRegularFileNoFollow(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", path)
	}

	linked, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !linked.Mode().IsRegular() || !os.SameFile(opened, linked) {
		return nil, fmt.Errorf("%s is a symlink or changed while being opened; refusing to load it", path)
	}

	return io.ReadAll(f)
}

func parseConfig(data []byte) (*ProxyConfig, error) {
	// Parse YAML
	var config ProxyConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse YAML config: %w", err)
	}

	// Expand environment variables
	config.ExpandEnvVars()

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

// LoadConfigFromString loads configuration from a YAML string (for testing)
func LoadConfigFromString(yamlData string) (*ProxyConfig, error) {
	return parseConfig([]byte(yamlData))
}
