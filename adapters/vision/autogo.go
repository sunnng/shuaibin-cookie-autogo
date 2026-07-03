package vision

import "github.com/Dasongzi1366/AutoGo/images"

type autogoVision struct{}

// NewAutogoVision 创建仅基于 AutoGo 的 Vision 实现（无 OCR 能力）
func NewAutogoVision() Vision {
	return &autogoVision{}
}

func (a *autogoVision) DetectMultiColors(spec string, threshold float64, flag int) bool {
	return images.DetectsMultiColors(spec, float32(threshold), flag)
}

func (a *autogoVision) OCR(region Rect) (string, error) {
	return "", ErrOCRNotAvailable
}

func (a *autogoVision) FindText(text string) (string, error) {
	return "", ErrOCRNotAvailable
}

func (a *autogoVision) FindTextAll(text string) (string, error) {
	return "", ErrOCRNotAvailable
}
