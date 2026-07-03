package vision

// New 创建最佳可用的 Vision 实现。
// 优先尝试 TomatoOCR；失败则回退到仅 AutoGo 实现。
func New() (Vision, error) {
	if v, err := NewTomatoVision(); err == nil {
		return v, nil
	}
	return NewAutogoVision(), nil
}
