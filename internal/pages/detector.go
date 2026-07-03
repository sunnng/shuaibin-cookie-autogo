package pages

// Detector 页面检测器接口
type Detector interface {
	Current() Page
	Register(page Page, check func() bool)
}

// OrderedDetector 按注册顺序检测，返回第一个匹配页面
type OrderedDetector struct {
	rules []rule
}

type rule struct {
	page  Page
	check func() bool
}

// NewOrderedDetector 创建按注册顺序匹配的页面检测器
func NewOrderedDetector() *OrderedDetector {
	return &OrderedDetector{}
}

func (d *OrderedDetector) Register(page Page, check func() bool) {
	d.rules = append(d.rules, rule{page: page, check: check})
}

func (d *OrderedDetector) Current() Page {
	for _, r := range d.rules {
		if r.check() {
			return r.page
		}
	}
	return PageUnknown
}
