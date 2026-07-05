package engine

import (
	"app/adapters/input"
	"app/internal/logger"
	"app/internal/pages"
)

// Recovery 异常恢复器
type Recovery struct {
	log      logger.Logger
	input    input.Input
	maxRetry int
}

func NewRecovery(log logger.Logger, in input.Input, maxRetry int) *Recovery {
	if maxRetry <= 0 {
		maxRetry = 3
	}
	return &Recovery{log: log, input: in, maxRetry: maxRetry}
}

// Recover 尝试回到安全页面
func (r *Recovery) Recover(page pages.Page, err error) bool {
	r.log.Error("recovering from error", "error", err.Error(), "target_page", string(page))
	// 简化版：连续点击返回键回到首页
	for i := 0; i < r.maxRetry; i++ {
		if r.input != nil {
			r.input.Back()
		}
	}
	return true
}
