package device

import "testing"

func TestMockDevice(t *testing.T) {
	m := &MockDevice{WidthPx: 1080, HeightPx: 1920, ScreenshotFunc: func() ([]byte, error) {
		return []byte("fake"), nil
	}}
	if m.Width() != 1080 {
		t.Errorf("expected width 1080, got %d", m.Width())
	}
	if m.Height() != 1920 {
		t.Errorf("expected height 1920, got %d", m.Height())
	}
	data, err := m.Screenshot()
	if err != nil {
		t.Fatalf("screenshot: %v", err)
	}
	if string(data) != "fake" {
		t.Errorf("expected fake screenshot, got %s", string(data))
	}
}
