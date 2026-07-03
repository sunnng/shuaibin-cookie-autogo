package pages

// Detector 页面检测器接口
type Detector interface {
	Current() Page
	Register(page Page, check func() bool)
}

// SimpleDetector 按注册顺序检测，返回第一个匹配页面
type SimpleDetector struct {
	rules []rule
}

type rule struct {
	page  Page
	check func() bool
}

// NewSimpleDetector 创建简单页面检测器
func NewSimpleDetector() *SimpleDetector {
	return &SimpleDetector{}
}

func (d *SimpleDetector) Register(page Page, check func() bool) {
	d.rules = append(d.rules, rule{page: page, check: check})
}

func (d *SimpleDetector) Current() Page {
	for _, r := range d.rules {
		if r.check() {
			return r.page
		}
	}
	return PageUnknown
}
