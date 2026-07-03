package logger

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewWithInvalidLevel(t *testing.T) {
	_, err := New("invalid")
	if err == nil {
		t.Fatal("expected error for invalid level")
	}
}

func TestLoggerOutput(t *testing.T) {
	var buf bytes.Buffer
	log, err := New("info", &buf)
	if err != nil {
		t.Fatalf("new logger: %v", err)
	}

	log.Info("hello", "key", "value")
	out := buf.String()
	if !strings.Contains(out, "hello") {
		t.Errorf("expected 'hello' in output, got %q", out)
	}
	if !strings.Contains(out, "key=value") {
		t.Errorf("expected 'key=value' in output, got %q", out)
	}
}

func TestLoggerDebugIgnored(t *testing.T) {
	var buf bytes.Buffer
	log, err := New("info", &buf)
	if err != nil {
		t.Fatalf("new logger: %v", err)
	}

	log.Debug("hidden")
	if buf.Len() != 0 {
		t.Errorf("expected no debug output, got %q", buf.String())
	}
}

func TestLoggerWith(t *testing.T) {
	var buf bytes.Buffer
	log, err := New("info", &buf)
	if err != nil {
		t.Fatalf("new logger: %v", err)
	}

	log.With("task", "daily").Info("running")
	out := buf.String()
	if !strings.Contains(out, "task=daily") {
		t.Errorf("expected 'task=daily' in output, got %q", out)
	}
}
