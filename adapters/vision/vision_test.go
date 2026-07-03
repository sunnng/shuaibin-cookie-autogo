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

func TestMockVisionOCR(t *testing.T) {
	m := &MockVision{
		OCRFunc: func(region Rect) (string, error) {
			return "hello", nil
		},
	}
	text, err := m.OCR(Rect{})
	if err != nil {
		t.Fatalf("ocr: %v", err)
	}
	if text != "hello" {
		t.Errorf("expected hello, got %s", text)
	}
}
