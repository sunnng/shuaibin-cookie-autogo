package main

import (
	"fmt"
	"os"
	"time"

	"app/adapters/device"
	"app/adapters/input"
	"app/adapters/vision"
	"app/internal/config"
	"app/internal/engine"
	"app/internal/logger"
	"app/internal/pages"
	"app/internal/ui"
	"app/tasks/noop"

	"github.com/Dasongzi1366/AutoGo/ppocr"
)

func main() {
	cfgPath := "/sdcard/AutoGo/config.toml"
	if err := run(cfgPath); err != nil {
		fmt.Fprintf(os.Stderr, "run failed: %v\n", err)
		os.Exit(1)
	}
}

func run(cfgPath string) error {
	loader := config.NewLoader(cfgPath)
	cfg, err := loader.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logFilePath := "/sdcard/AutoGo/logs/" + today() + ".log"
	fw, err := logger.NewFileWriter(logFilePath)
	if err != nil {
		return fmt.Errorf("create log file: %w", err)
	}
	defer fw.Close()

	log, err := logger.New(cfg.Engine.LogLevel, fw, os.Stdout)
	if err != nil {
		return fmt.Errorf("new logger: %w", err)
	}

	vis := vision.New()
	in := input.NewAutogoInput()
	dev := device.NewAutogoDevice()

	// OCRClient 包装 ppocr 引擎，提供 WaitOCR / WaitClickOCR 能力
	ocrEngine := ppocr.New("v5")
	defer ocrEngine.Close()
	ocr := vision.NewOCRClient(
		ocrEngine,
		vision.ClickHelperFunc(func(x, y int) error {
			in.Click(x, y)
			return nil
		}),
	)
	ocr.SetDisplayID(0)

	detector := pages.NewColorDetector(vis, []pages.ColorRule{
		pages.KingdomHomeRule,
	})

	// TaskCtx 在 Engine.Start 内部构造；这里先展示完整依赖注入
	taskCtx := &engine.TaskCtx{
		Logger: log,
		Vision: vis,
		OCR:    ocr,
		Input:  in,
		Device: dev,
		Pages:  detector,
		Config: cfg,
	}
	_ = taskCtx

	eng := engine.New(cfg, log, []engine.Task{noop.New()}, detector, vis, ocr, in, dev)
	if err := eng.Start(); err != nil {
		return fmt.Errorf("start engine: %w", err)
	}

	if cfg.UI.WebEnabled {
		web := ui.NewWebServer(eng, cfg.UI.WebPort)
		if err := web.Start(); err != nil {
			return fmt.Errorf("start web server: %w", err)
		}
		log.Info("web server started", "port", cfg.UI.WebPort)
	}

	if cfg.UI.HUDEnabled {
		hud := ui.NewHUD(eng, log)
		if err := hud.Start(); err != nil {
			return fmt.Errorf("start hud: %w", err)
		}
	}

	// 阻塞主协程
	select {}
}

func today() string {
	return time.Now().Format("2006-01-02")
}
