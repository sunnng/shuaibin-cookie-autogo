package pages

import "app/adapters/vision"

// ColorRule 颜色识别规则
type ColorRule struct {
	Page      Page
	Spec      string
	Threshold float64
	Flag      int
}

// NewColorDetector 基于颜色规则创建 Detector
func NewColorDetector(v vision.Vision, rules []ColorRule) Detector {
	d := NewSimpleDetector()
	for _, r := range rules {
		r := r
		d.Register(r.Page, func() bool {
			return v.DetectMultiColors(r.Spec, r.Threshold, r.Flag)
		})
	}
	return d
}
