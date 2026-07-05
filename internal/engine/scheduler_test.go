package engine_test

import (
	"testing"
	"time"

	"app/internal/engine"
)

type schedulerDummyTask struct {
	name string
}

func (t *schedulerDummyTask) Name() string                { return t.name }
func (t *schedulerDummyTask) Init(ctx *engine.TaskCtx) error { return nil }
func (t *schedulerDummyTask) Run() error                  { return nil }
func (t *schedulerDummyTask) Stop() error                 { return nil }
func (t *schedulerDummyTask) DefaultConfig() any          { return nil }

func TestSchedulerNextBeforeStart(t *testing.T) {
	s := engine.NewScheduler()
	name, ok := s.Next()
	if ok {
		t.Fatalf("expected no task before Start, got %q", name)
	}
}

func TestSchedulerNextAfterStop(t *testing.T) {
	s := engine.NewScheduler()
	s.Start()
	s.Stop()

	time.Sleep(50 * time.Millisecond)
	for i := 0; i < 10; i++ {
		name, ok := s.Next()
		if ok {
			t.Fatalf("Next returned true after Stop with name %q", name)
		}
	}
}

func TestSchedulerTriggerAndNext(t *testing.T) {
	s := engine.NewScheduler()
	s.Register(&schedulerDummyTask{name: "dummy"})
	s.Start()
	defer s.Stop()

	if err := s.Trigger("dummy"); err != nil {
		t.Fatalf("trigger dummy task: %v", err)
	}

	time.Sleep(50 * time.Millisecond)
	name, ok := s.Next()
	if !ok || name != "dummy" {
		t.Fatalf("expected dummy task, got name=%q ok=%v", name, ok)
	}
}

func TestSchedulerTriggerUnregistered(t *testing.T) {
	s := engine.NewScheduler()
	s.Start()
	defer s.Stop()

	if err := s.Trigger("not-registered"); err == nil {
		t.Fatal("expected error triggering unregistered task")
	}
}

func TestSchedulerRunOnStartFiltersUnknown(t *testing.T) {
	s := engine.NewScheduler()
	s.Register(&schedulerDummyTask{name: "known"})
	s.Start()
	defer s.Stop()

	done := make(chan struct{})
	go func() {
		s.RunOnStart([]string{"unknown-task", "known"})
		close(done)
	}()

	select {
	case <-done:
		// ok
	case <-time.After(time.Second):
		t.Fatal("RunOnStart blocked")
	}

	name, ok := s.Next()
	if !ok || name != "known" {
		t.Fatalf("expected known task, got name=%q ok=%v", name, ok)
	}

	name, ok = s.Next()
	if ok {
		t.Fatalf("expected no more tasks, got %q", name)
	}
}

func TestSchedulerTriggerChannelFull(t *testing.T) {
	s := engine.NewScheduler()
	s.Register(&schedulerDummyTask{name: "dummy"})
	s.Start()
	defer s.Stop()

	// Fill the manual channel without draining it.
	for i := 0; i < 10; i++ {
		if err := s.Trigger("dummy"); err != nil {
			t.Fatalf("trigger to fill channel: %v", err)
		}
	}

	if err := s.Trigger("dummy"); err == nil {
		t.Fatal("expected error when manual channel is full")
	}
}

func TestSchedulerTriggerAfterStop(t *testing.T) {
	s := engine.NewScheduler()
	s.Register(&schedulerDummyTask{name: "dummy"})
	s.Start()
	s.Stop()

	if err := s.Trigger("dummy"); err == nil {
		t.Fatal("expected error triggering after Stop")
	}
}
