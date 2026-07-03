package input

import "testing"

func TestMockInput(t *testing.T) {
	m := &MockInput{}
	m.Click(100, 200)
	m.Swipe(0, 0, 100, 100, 300)
	m.Back()

	if len(m.Clicks) != 1 || m.Clicks[0].X != 100 || m.Clicks[0].Y != 200 {
		t.Errorf("unexpected clicks: %+v", m.Clicks)
	}
	if len(m.Swipes) != 1 {
		t.Errorf("expected 1 swipe, got %d", len(m.Swipes))
	}
	if m.Backs != 1 {
		t.Errorf("expected 1 back, got %d", m.Backs)
	}
}
