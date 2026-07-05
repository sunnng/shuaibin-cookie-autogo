package vision

// MockVision 测试用 mock，供其他包注入自定义视觉行为。
type MockVision struct {
	DetectFunc func(spec string, threshold float64, flag int) bool
}

func (m *MockVision) DetectMultiColors(spec string, threshold float64, flag int) bool {
	if m.DetectFunc != nil {
		return m.DetectFunc(spec, threshold, flag)
	}
	return false
}
