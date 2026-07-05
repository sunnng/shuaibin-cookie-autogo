package engine

import (
	"fmt"
	"sync"
	"time"

	"app/adapters/device"
	"app/adapters/input"
	"app/adapters/vision"
	"app/internal/config"
	"app/internal/logger"
	"app/internal/pages"
)

// Engine 核心引擎
type Engine struct {
	cfg       *config.Config
	log       logger.Logger
	state     *StateMachine
	scheduler *Scheduler
	recovery  *Recovery
	watchdog  *Watchdog
	pages     pages.Detector
	vis       vision.Vision
	ocr       *vision.OCRClient
	in        input.Input
	dev       device.Device
	tasks     map[string]Task
	ctx       *TaskCtx
	mu        sync.Mutex
	running   bool
	stopChan  chan struct{}
}

// New 创建 Engine
func New(cfg *config.Config, log logger.Logger, taskList []Task, detector pages.Detector, vis vision.Vision, ocr *vision.OCRClient, in input.Input, dev device.Device) *Engine {
	scheduler := NewScheduler()
	tasks := make(map[string]Task)
	for _, t := range taskList {
		scheduler.Register(t)
		tasks[t.Name()] = t
	}

	return &Engine{
		cfg:       cfg,
		log:       log,
		state:     NewStateMachine(),
		scheduler: scheduler,
		recovery:  NewRecovery(log, in, cfg.Engine.RecoveryMaxRetries),
		watchdog:  NewWatchdog(log, cfg.Engine.WatchdogTimeoutSeconds),
		pages:     detector,
		vis:       vis,
		ocr:       ocr,
		in:        in,
		dev:       dev,
		tasks:     tasks,
		stopChan:  make(chan struct{}),
	}
}

// Start 启动引擎
func (e *Engine) Start() error {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return fmt.Errorf("engine already running")
	}
	e.running = true
	e.mu.Unlock()

	e.state.SetRunning(true)
	e.log.Info("engine starting")

	// 初始化所有 Task
	e.ctx = &TaskCtx{
		Logger: e.log,
		Config: e.cfg,
		Vision: e.vis,
		OCR:    e.ocr,
		Pages:  e.pages,
		Input:  e.in,
		Device: e.dev,
	}
	for _, t := range e.tasks {
		if err := t.Init(e.ctx); err != nil {
			return fmt.Errorf("init task %s: %w", t.Name(), err)
		}
	}

	// 注册定时任务
	for _, st := range e.cfg.Scheduler.Tasks {
		if err := e.scheduler.Schedule(st.Name, st.Cron); err != nil {
			e.log.Error("schedule task failed", "task", st.Name, "error", err.Error())
		}
	}

	// 启动看门狗
	e.watchdog.Start(func() {
		e.log.Error("watchdog triggered, stopping current task")
		e.state.SetError("watchdog timeout")
	})

	e.scheduler.Start()
	e.scheduler.RunOnStart(e.cfg.Scheduler.RunOnStart)

	go e.loop()
	return nil
}

// Stop 停止引擎
func (e *Engine) Stop() error {
	e.mu.Lock()
	if !e.running {
		e.mu.Unlock()
		return nil
	}
	e.running = false
	e.mu.Unlock()

	close(e.stopChan)
	e.scheduler.Stop()
	e.watchdog.Stop()
	e.state.SetRunning(false)
	e.log.Info("engine stopped")
	return nil
}

// Status 返回当前状态
func (e *Engine) Status() EngineStatus {
	return e.state.Status()
}

// RunTask 手动触发任务
func (e *Engine) RunTask(name string) error {
	return e.scheduler.Trigger(name)
}

func (e *Engine) loop() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-e.stopChan:
			return
		case <-ticker.C:
			if e.pages != nil {
				e.state.SetPage(string(e.pages.Current()))
			}
			e.watchdog.Beat()
		default:
			if name, ok := e.scheduler.Next(); ok {
				e.runTask(name)
			}
		}
	}
}

func (e *Engine) runTask(name string) {
	task, ok := e.tasks[name]
	if !ok {
		e.log.Error("unknown task", "name", name)
		return
	}

	e.state.SetTask(name)
	e.log.Info("task started", "name", name)

	if err := task.Run(); err != nil {
		e.log.Error("task failed", "name", name, "error", err.Error())
		e.state.SetError(err.Error())
		e.recovery.Recover(pages.PageKingdomHome, err)
	} else {
		e.log.Info("task finished", "name", name)
		e.state.SetError("")
	}

	e.state.SetTask("")
	e.watchdog.Beat()
}
