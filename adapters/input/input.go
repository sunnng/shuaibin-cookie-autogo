package input

// Input 输入操作接口
type Input interface {
	Click(x, y int)
	Swipe(x1, y1, x2, y2 int, durationMs int)
	Back()
}

// MockInput 测试用 mock
type MockInput struct {
	ClickCalls []struct{ X, Y int }
	SwipeCalls []struct{ X1, Y1, X2, Y2, Dur int }
	BackCalls  int
}

func (m *MockInput) Click(x, y int) {
	m.ClickCalls = append(m.ClickCalls, struct{ X, Y int }{x, y})
}

func (m *MockInput) Swipe(x1, y1, x2, y2 int, durationMs int) {
	m.SwipeCalls = append(m.SwipeCalls, struct{ X1, Y1, X2, Y2, Dur int }{x1, y1, x2, y2, durationMs})
}

func (m *MockInput) Back() {
	m.BackCalls++
}
