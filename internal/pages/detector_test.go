package pages

import (
	"testing"

	"app/adapters/vision"
)

func TestOrderedDetector(t *testing.T) {
	d := NewOrderedDetector()
	d.Register(PageKingdomHome, func() bool { return false })
	d.Register(PageLoading, func() bool { return true })

	if got := d.Current(); got != PageLoading {
		t.Errorf("expected loading, got %s", got)
	}
}

func TestOrderedDetectorUnknown(t *testing.T) {
	d := NewOrderedDetector()
	d.Register(PageKingdomHome, func() bool { return false })

	if got := d.Current(); got != PageUnknown {
		t.Errorf("expected unknown, got %s", got)
	}
}

func TestColorDetector(t *testing.T) {
	called := false
	mock := &vision.MockVision{
		DetectFunc: func(spec string, threshold float64, flag int) bool {
			called = true
			return true
		},
	}
	d := NewColorDetector(mock, []ColorRule{KingdomHomeRule})

	if got := d.Current(); got != PageKingdomHome {
		t.Errorf("expected kingdom_home, got %s", got)
	}
	if !called {
		t.Error("expected vision detect called")
	}
}
