package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigNoFollowRegularFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), ".mcp-debug.yaml")
	if err := os.WriteFile(p, []byte("servers: []\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfigNoFollow(p)
	if err != nil {
		t.Fatalf("expected regular file to load, got %v", err)
	}
	if len(cfg.Servers) != 0 {
		t.Fatalf("expected 0 servers, got %d", len(cfg.Servers))
	}
}

func TestLoadConfigNoFollowRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.yaml")
	if err := os.WriteFile(target, []byte("servers: []\n"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, ".mcp-debug.yaml")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks not supported: %v", err)
	}
	if _, err := LoadConfigNoFollow(link); err == nil {
		t.Fatal("expected error loading a symlinked config")
	}
}

func TestLoadConfigNoFollowRejectsDirectory(t *testing.T) {
	if _, err := LoadConfigNoFollow(t.TempDir()); err == nil {
		t.Fatal("expected error loading a directory")
	}
}

func TestLoadConfigNoFollowMissingFile(t *testing.T) {
	if _, err := LoadConfigNoFollow(filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
		t.Fatal("expected error for missing file")
	}
}
