package vision

import "fmt"

// Rect 表示屏幕区域
type Rect struct {
	X, Y, W, H int
}

// Point 表示屏幕坐标
type Point struct {
	X, Y int
}

// Vision 图像识别与 OCR 能力接口
type Vision interface {
	// DetectMultiColors 多点找色
	DetectMultiColors(spec string, threshold float64, flag int) bool
	// OCR 对指定区域进行文字识别，返回识别结果（通常为 JSON）
	OCR(region Rect) (string, error)
	// FindText 在屏幕上查找文字，返回点击位置信息（通常为 JSON）
	FindText(text string) (string, error)
	// FindTextAll 查找所有匹配文字位置
	FindTextAll(text string) (string, error)
}

// ErrOCRNotAvailable 表示 OCR 能力不可用
var ErrOCRNotAvailable = fmt.Errorf("OCR not available")

// MockVision 测试用 mock
type MockVision struct {
	DetectFunc   func(spec string, threshold float64, flag int) bool
	OCRFunc      func(region Rect) (string, error)
	FindTextFunc func(text string) (string, error)
}

func (m *MockVision) DetectMultiColors(spec string, threshold float64, flag int) bool {
	if m.DetectFunc != nil {
		return m.DetectFunc(spec, threshold, flag)
	}
	return false
}

func (m *MockVision) OCR(region Rect) (string, error) {
	if m.OCRFunc != nil {
		return m.OCRFunc(region)
	}
	return "", ErrOCRNotAvailable
}

func (m *MockVision) FindText(text string) (string, error) {
	if m.FindTextFunc != nil {
		return m.FindTextFunc(text)
	}
	return "", ErrOCRNotAvailable
}

func (m *MockVision) FindTextAll(text string) (string, error) {
	if m.FindTextFunc != nil {
		return m.FindTextFunc(text)
	}
	return "", ErrOCRNotAvailable
}
