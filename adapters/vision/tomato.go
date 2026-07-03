package vision

import (
	"fmt"

	"github.com/Dasongzi1366/AutoGo/images"
	"app/TomatoOCR"
)

// tomatoVision 基于 AutoGo + TomatoOCR 的 Vision 实现
type tomatoVision struct {
	ocr *TomatoOCR.TmoOcr
}

// NewTomatoVision 创建基于 TomatoOCR 的 Vision 实现。
// 如果 TomatoOCR 初始化失败，返回 error。
func NewTomatoVision() (Vision, error) {
	ocr := TomatoOCR.New()
	if ocr == nil {
		return nil, fmt.Errorf("TomatoOCR init failed")
	}
	return &tomatoVision{ocr: ocr}, nil
}

// NewTomatoVisionWithOCR 使用外部已配置好的 TomatoOCR 实例创建 Vision。
// 适合需要自定义 OCR 参数（如 license、recType 等）的场景。
func NewTomatoVisionWithOCR(ocr *TomatoOCR.TmoOcr) Vision {
	return &tomatoVision{ocr: ocr}
}

func (t *tomatoVision) DetectMultiColors(spec string, threshold float64, flag int) bool {
	return images.DetectsMultiColors(spec, float32(threshold), flag)
}

func (t *tomatoVision) OCR(region Rect) (string, error) {
	if t.ocr == nil {
		return "", ErrOCRNotAvailable
	}
	result := t.ocr.Detect(region.X, region.Y, region.X+region.W, region.Y+region.H, 0)
	if result == "" {
		return "", fmt.Errorf("OCR returned empty")
	}
	return result, nil
}

func (t *tomatoVision) FindText(text string) (string, error) {
	if t.ocr == nil {
		return "", ErrOCRNotAvailable
	}
	result := t.ocr.FindTapPoint(text)
	if result == "" {
		return "", fmt.Errorf("find text returned empty")
	}
	return result, nil
}

func (t *tomatoVision) FindTextAll(text string) (string, error) {
	if t.ocr == nil {
		return "", ErrOCRNotAvailable
	}
	result := t.ocr.FindTapPoints(text)
	if result == "" {
		return "", fmt.Errorf("find text all returned empty")
	}
	return result, nil
}
