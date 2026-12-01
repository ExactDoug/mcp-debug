package main

import (
	"os"
	"path/filepath"
	"testing"
)

func chdirTemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(old) })
	return dir
}

func write(t *testing.T, name, data string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
}

func mustRead(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("%s should still exist: %v", name, err)
	}
	return string(b)
}

func TestDiscoverForeignConfigUntouched(t *testing.T) {
	chdirTemp(t)
	const foreign = "dashboard:\n  port: 8080\n"
	write(t, "config.yaml", foreign)

	if got := discoverConfigFile(); got != "" {
		t.Fatalf("expected no config, got %q", got)
	}
	if mustRead(t, "config.yaml") != foreign {
		t.Fatal("config.yaml was modified")
	}
	if _, err := os.Stat(".mcp-debug.yaml"); err == nil {
		t.Fatal(".mcp-debug.yaml must not be created")
	}
}

func TestDiscoverIdenticalFilesNoBackupClobber(t *testing.T) {
	chdirTemp(t)
	write(t, ".mcp-debug.yaml", "servers: []\n")
	write(t, "config.yaml", "servers: []\n")
	write(t, "config.yaml.bak", "older: backup\n")

	got := discoverConfigFile()
	if got == "" || !filepath.IsAbs(got) || filepath.Base(got) != ".mcp-debug.yaml" {
		t.Fatalf("expected absolute path to .mcp-debug.yaml, got %q", got)
	}
	if mustRead(t, "config.yaml.bak") != "older: backup\n" {
		t.Fatal("existing backup was modified")
	}
	mustRead(t, "config.yaml")
}

func TestDiscoverDifferingFilesUntouched(t *testing.T) {
	chdirTemp(t)
	write(t, ".mcp-debug.yaml", "servers: []\n")
	write(t, "config.yaml", "proxy:\n  maxRetries: 5\n")

	if got := discoverConfigFile(); filepath.Base(got) != ".mcp-debug.yaml" {
		t.Fatalf("expected .mcp-debug.yaml, got %q", got)
	}
	if mustRead(t, "config.yaml") != "proxy:\n  maxRetries: 5\n" {
		t.Fatal("config.yaml was modified")
	}
}

func TestDiscoverNoFiles(t *testing.T) {
	chdirTemp(t)
	if got := discoverConfigFile(); got != "" {
		t.Fatalf("expected empty result, got %q", got)
	}
}
