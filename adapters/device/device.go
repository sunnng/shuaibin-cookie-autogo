package device

// Device 设备信息接口
type Device interface {
	Screenshot() ([]byte, error)
	Width() int
	Height() int
}

// MockDevice 测试用 mock
type MockDevice struct {
	ScreenshotFunc func() ([]byte, error)
	WidthPx        int
	HeightPx       int
}

func (m *MockDevice) Screenshot() ([]byte, error) {
	if m.ScreenshotFunc != nil {
		return m.ScreenshotFunc()
	}
	return nil, nil
}

func (m *MockDevice) Width() int  { return m.WidthPx }
func (m *MockDevice) Height() int { return m.HeightPx }
