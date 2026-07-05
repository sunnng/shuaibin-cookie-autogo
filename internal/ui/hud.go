package ui

import (
	"app/internal/engine"
	"app/internal/logger"
)

// HUD 悬浮窗占位实现
type HUD struct {
	engine *engine.Engine
	log    logger.Logger
}

// NewHUD 创建 HUD
func NewHUD(eng *engine.Engine, log logger.Logger) *HUD {
	return &HUD{engine: eng, log: log}
}

// Start 启动 HUD（当前仅记录日志，后续接入 imgui）
func (h *HUD) Start() error {
	h.log.Info("hud started")
	return nil
}

// Stop 停止 HUD
func (h *HUD) Stop() error {
	h.log.Info("hud stopped")
	return nil
}
