package vision

// Rect 表示屏幕区域
type Rect struct {
	X, Y, W, H int
}

// Vision 图像识别能力接口
type Vision interface {
	// DetectMultiColors 多点找色
	DetectMultiColors(spec string, threshold float64, flag int) bool
	// FindImage 找图，返回找到的中心坐标 (x, y) 和是否找到
	FindImage(template string, threshold float64) (int, int, bool)
	// OCR 区域文字识别
	OCR(region Rect) (string, error)
}

// MockVision 测试用 mock
type MockVision struct {
	DetectFunc func(spec string, threshold float64, flag int) bool
	FindFunc   func(template string, threshold float64) (int, int, bool)
	OCRFunc    func(region Rect) (string, error)
}

func (m *MockVision) DetectMultiColors(spec string, threshold float64, flag int) bool {
	if m.DetectFunc != nil {
		return m.DetectFunc(spec, threshold, flag)
	}
	return false
}

func (m *MockVision) FindImage(template string, threshold float64) (int, int, bool) {
	if m.FindFunc != nil {
		return m.FindFunc(template, threshold)
	}
	return 0, 0, false
}

func (m *MockVision) OCR(region Rect) (string, error) {
	if m.OCRFunc != nil {
		return m.OCRFunc(region)
	}
	return "", nil
}
