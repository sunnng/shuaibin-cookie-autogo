package input

// Input 输入操作接口
type Input interface {
	Click(x, y int)
	Swipe(x1, y1, x2, y2 int, durationMs int)
	Back()
}

// ClickCall 记录一次点击
type ClickCall struct{ X, Y int }

// SwipeCall 记录一次滑动
type SwipeCall struct{ X1, Y1, X2, Y2, Dur int }

// MockInput 测试用 mock
type MockInput struct {
	Clicks []ClickCall
	Swipes []SwipeCall
	Backs  int
}

func (m *MockInput) Click(x, y int) {
	m.Clicks = append(m.Clicks, ClickCall{x, y})
}

func (m *MockInput) Swipe(x1, y1, x2, y2 int, durationMs int) {
	m.Swipes = append(m.Swipes, SwipeCall{x1, y1, x2, y2, durationMs})
}

func (m *MockInput) Back() {
	m.Backs++
}
