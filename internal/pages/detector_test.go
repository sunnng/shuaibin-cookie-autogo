package pages

import (
	"testing"

	"app/adapters/vision"
)

func TestSimpleDetector(t *testing.T) {
	d := NewSimpleDetector()
	d.Register(PageKingdomHome, func() bool { return false })
	d.Register(PageLoading, func() bool { return true })

	if got := d.Current(); got != PageLoading {
		t.Errorf("expected loading, got %s", got)
	}
}

func TestSimpleDetectorUnknown(t *testing.T) {
	d := NewSimpleDetector()
	d.Register(PageKingdomHome, func() bool { return false })

	if got := d.Current(); got != PageUnknown {
		t.Errorf("expected unknown, got %s", got)
	}
}

func TestColorDetector(t *testing.T) {
	mock := &mockVision{matched: true}
	d := NewColorDetector(mock, []ColorRule{KingdomHomeRule})

	if got := d.Current(); got != PageKingdomHome {
		t.Errorf("expected kingdom_home, got %s", got)
	}
	if !mock.called {
		t.Error("expected vision detect called")
	}
}

type mockVision struct {
	called  bool
	matched bool
}

func (m *mockVision) DetectMultiColors(spec string, threshold float64, flag int) bool {
	m.called = true
	return m.matched
}

func (m *mockVision) FindImage(template string, threshold float64) (int, int, bool) {
	return 0, 0, false
}

func (m *mockVision) OCR(region vision.Rect) (string, error) {
	return "", nil
}
