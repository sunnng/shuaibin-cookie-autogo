package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Engine.LogLevel != "info" {
		t.Errorf("expected log_level info, got %s", cfg.Engine.LogLevel)
	}
	if len(cfg.Scheduler.Tasks) != 3 {
		t.Errorf("expected 3 scheduled tasks, got %d", len(cfg.Scheduler.Tasks))
	}
}

func TestLoadMissingWritesDefault(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	loader := NewLoader(path)

	cfg, err := loader.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Engine.WatchdogTimeoutSeconds != 60 {
		t.Errorf("expected watchdog 60, got %d", cfg.Engine.WatchdogTimeoutSeconds)
	}

	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected default config file created: %v", err)
	}
}

func TestLoadExistingConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	content := `
[engine]
log_level = "debug"
watchdog_timeout_seconds = 120
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write test config: %v", err)
	}

	loader := NewLoader(path)
	cfg, err := loader.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Engine.LogLevel != "debug" {
		t.Errorf("expected log_level debug, got %s", cfg.Engine.LogLevel)
	}
	if cfg.Engine.WatchdogTimeoutSeconds != 120 {
		t.Errorf("expected watchdog 120, got %d", cfg.Engine.WatchdogTimeoutSeconds)
	}
}

func TestWatchReload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	loader := NewLoader(path)
	if _, err := loader.Load(); err != nil {
		t.Fatalf("initial load: %v", err)
	}

	called := make(chan *Config, 1)
	if err := loader.Watch(func(cfg *Config) { called <- cfg }); err != nil {
		t.Fatalf("watch: %v", err)
	}
	defer loader.Stop()

	content := `
[engine]
log_level = "error"
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	select {
	case cfg := <-called:
		if cfg.Engine.LogLevel != "error" {
			t.Errorf("expected log_level error after reload, got %s", cfg.Engine.LogLevel)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("config reload callback not called")
	}
}
