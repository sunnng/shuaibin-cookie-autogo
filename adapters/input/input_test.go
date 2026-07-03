package input

import "testing"

func TestMockInput(t *testing.T) {
	m := &MockInput{}
	m.Click(100, 200)
	m.Swipe(0, 0, 100, 100, 300)
	m.Back()

	if len(m.ClickCalls) != 1 || m.ClickCalls[0].X != 100 || m.ClickCalls[0].Y != 200 {
		t.Errorf("unexpected click calls: %+v", m.ClickCalls)
	}
	if len(m.SwipeCalls) != 1 {
		t.Errorf("expected 1 swipe, got %d", len(m.SwipeCalls))
	}
	if m.BackCalls != 1 {
		t.Errorf("expected 1 back, got %d", m.BackCalls)
	}
}
