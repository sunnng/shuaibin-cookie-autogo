package engine

import (
	"app/adapters/device"
	"app/adapters/input"
	"app/adapters/vision"
	"app/internal/config"
	"app/internal/logger"
	"app/internal/pages"
)

// TaskCtx 注入给每个 Task 的运行上下文
type TaskCtx struct {
	Logger logger.Logger
	Vision vision.Vision
	OCR    *vision.OCRClient
	Input  input.Input
	Device device.Device
	Pages  pages.Detector
	Config *config.Config
}

// Task 是任务插件接口
type Task interface {
	Name() string
	Init(ctx *TaskCtx) error
	Run() error
	Stop() error
	DefaultConfig() any
}
