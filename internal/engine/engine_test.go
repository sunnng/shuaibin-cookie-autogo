package engine_test

import (
	"bytes"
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

func TestEngineStartStop(t *testing.T) {
	var buf bytes.Buffer
	log, _ := logger.New("info", &buf)
	cfg := config.DefaultConfig()

	detector := pages.NewSimpleDetector()
	vis := vision.New()
	ocr := vision.NewOCRClient(nil, nil)
	in := &input.MockInput{}
	dev := &device.MockDevice{}

	eng := engine.New(cfg, log, []engine.Task{noop.New()}, detector, vis, ocr, in, dev)
	if err := eng.Start(); err != nil {
		t.Fatalf("start engine: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	status := eng.Status()
	if !status.Running {
		t.Error("expected engine running")
	}

	if err := eng.Stop(); err != nil {
		t.Fatalf("stop engine: %v", err)
	}

	status = eng.Status()
	if status.Running {
		t.Error("expected engine stopped")
	}
}

func TestEngineRunTask(t *testing.T) {
	var buf bytes.Buffer
	log, _ := logger.New("info", &buf)
	cfg := config.DefaultConfig()

	detector := pages.NewSimpleDetector()
	vis := vision.New()
	ocr := vision.NewOCRClient(nil, nil)
	in := &input.MockInput{}
	dev := &device.MockDevice{}

	eng := engine.New(cfg, log, []engine.Task{noop.New()}, detector, vis, ocr, in, dev)
	if err := eng.Start(); err != nil {
		t.Fatalf("start engine: %v", err)
	}
	defer eng.Stop()

	if err := eng.RunTask("noop"); err != nil {
		t.Fatalf("run task: %v", err)
	}

	time.Sleep(200 * time.Millisecond)

	if !bytes.Contains(buf.Bytes(), []byte("noop task running")) {
		t.Errorf("expected noop task log, got %s", buf.String())
	}
}
