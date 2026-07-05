package ui

import (
	"bytes"
	"net/http"
	"testing"
	"time"

	"app/adapters/device"
	"app/adapters/input"
	"app/adapters/vision"
	"app/internal/config"
	"app/internal/engine"
	"app/internal/logger"
	"app/internal/pages"
	"app/tasks/noop"
)

func TestWebStatus(t *testing.T) {
	var buf bytes.Buffer
	log, _ := logger.New("info", &buf)
	cfg := config.DefaultConfig()
	cfg.UI.WebPort = 18080

	eng := engine.New(cfg, log, []engine.Task{noop.New()}, pages.NewSimpleDetector(), vision.New(), vision.NewOCRClient(nil, nil), &input.MockInput{}, &device.MockDevice{})
	if err := eng.Start(); err != nil {
		t.Fatalf("start engine: %v", err)
	}
	defer eng.Stop()

	web := NewWebServer(eng, cfg.UI.WebPort)
	if err := web.Start(); err != nil {
		t.Fatalf("start web: %v", err)
	}
	defer web.Stop()

	time.Sleep(100 * time.Millisecond)

	resp, err := http.Get("http://localhost:18080/api/status")
	if err != nil {
		t.Fatalf("get status: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}
