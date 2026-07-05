package input

import "github.com/Dasongzi1366/AutoGo/motion"

type autogoInput struct{}

// NewAutogoInput 创建基于 AutoGo 的 Input 实现
func NewAutogoInput() Input {
	return &autogoInput{}
}

func (a *autogoInput) Click(x, y int) {
	motion.Click(x, y, 0, 0)
}

func (a *autogoInput) Swipe(x1, y1, x2, y2 int, durationMs int) {
	motion.Swipe(x1, y1, x2, y2, durationMs, 0, 0)
}

func (a *autogoInput) Back() {
	motion.Back(0)
}
