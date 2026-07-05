package vision

import "testing"

func TestMockVisionDetect(t *testing.T) {
	m := &MockVision{
		DetectFunc: func(spec string, threshold float64, flag int) bool {
			return spec == "kingdom"
		},
	}
	if !m.DetectMultiColors("kingdom", 0.9, 0) {
		t.Error("expected detect true")
	}
	if m.DetectMultiColors("other", 0.9, 0) {
		t.Error("expected detect false")
	}
}

func TestVisionDetect(t *testing.T) {
	v := New()
	if v.DetectMultiColors("nonexistent", 0.9, 0) {
		t.Error("expected detect false for invalid spec on test env")
	}
}
