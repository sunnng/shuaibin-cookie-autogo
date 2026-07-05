package noop

import (
	"bytes"
	"testing"

	"app/internal/config"
	"app/internal/engine"
	"app/internal/logger"
)

func TestNoopTask(t *testing.T) {
	var buf bytes.Buffer
	log, _ := logger.New("info", &buf)

	task := New()
	ctx := &engine.TaskCtx{
		Logger: log,
		Config: config.DefaultConfig(),
	}
	if err := task.Init(ctx); err != nil {
		t.Fatalf("init: %v", err)
	}
	if task.Name() != "noop" {
		t.Errorf("expected noop, got %s", task.Name())
	}
	if err := task.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("noop task running")) {
		t.Errorf("expected log output, got %s", buf.String())
	}
}
