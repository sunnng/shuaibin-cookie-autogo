package vision

import "github.com/Dasongzi1366/AutoGo/images"

// Vision 图像识别能力接口
type Vision interface {
	// DetectMultiColors 多点找色
	DetectMultiColors(spec string, threshold float64, flag int) bool
}

type impl struct{}

// New 创建基于 AutoGo 的 Vision 实现
func New() Vision {
	return &impl{}
}

func (v *impl) DetectMultiColors(spec string, threshold float64, flag int) bool {
	return images.DetectsMultiColors(spec, float32(threshold), flag)
}
