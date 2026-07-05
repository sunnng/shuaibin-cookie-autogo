# 冲呀！饼干人王国 AutoGo 脚本核心功能实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 搭建生产级 AutoGo 脚本的核心骨架，包括结构化日志、配置中心、页面识别框架、设备能力适配层、Task 插件接口与 Engine（调度/状态机/Recovery/Watchdog），使其能在 APK 内稳定运行并支持后续扩展具体玩法。

**Architecture:** 采用「Engine + Task 插件 + Adapters」分层架构。Engine 作为唯一主循环负责任务调度、状态保存与异常兜底；Task 通过统一接口注册；Adapters 封装 AutoGo 的图像/输入/设备能力，便于测试与替换。所有核心模块先落地，UI 层在核心稳定后追加。

**Tech Stack:** Go 1.25.0，AutoGo（本地 replace），pelletier/go-toml/v2（TOML 配置），fsnotify（热重载），robfig/cron/v3（定时调度），log/slog（结构化日志）。

## Global Constraints

- Go 版本：`go 1.25.0`
- 模块名：`app`
- AutoGo 本地替换：`replace github.com/Dasongzi1366/AutoGo => ./AutoGo`
- 运行环境：Android 模拟器，APK 内运行
- 配置路径：`/sdcard/AutoGo/config.toml`
- 日志路径：`/sdcard/AutoGo/logs/YYYY-MM-DD.log`
- 异常截图路径：`/sdcard/AutoGo/errors/任务名_时间.png`
- 所有依赖 AutoGo 的代码必须被接口隔离，单元测试使用 mock
- OCR 能力由 `adapters/vision.OCRClient` 提供，其实现参见 `docs/superpowers/plans/2026-07-04-ocr-client-implementation.md`；核心代码负责将其注入 `TaskCtx`
- 每个 Task 实现统一接口：`Name() string`, `Init(ctx *TaskCtx) error`, `Run() error`, `Stop() error`, `DefaultConfig() any`
- 频繁提交，每个 Task 结束必须提交

---

## File Structure

```
shuaibin-cookie-autogo/
├── main.go                          # 入口：初始化并启动 Engine
├── app.go                           # 现有文件，保留但重构为轻量入口包装
├── pages.go                         # 现有文件，将颜色识别迁移到 internal/pages 后删除
├── internal/
│   ├── logger/
│   │   ├── logger.go                # Logger 接口与 slog 实现
│   │   └── logger_test.go
│   ├── config/
│   │   ├── config.go                # 配置结构体
│   │   ├── defaults.go              # 默认配置
│   │   ├── loader.go                # 加载与热重载
│   │   └── loader_test.go
│   ├── pages/
│   │   ├── page.go                  # Page 类型
│   │   ├── detector.go              # Detector 接口
│   │   ├── color_detector.go        # 基于 AutoGo 颜色识别的实现
│   │   └── detector_test.go
│   ├── engine/
│   │   ├── task.go                  # Task 接口与 TaskCtx
│   │   ├── state.go                 # StateMachine
│   │   ├── scheduler.go             # 调度器
│   │   ├── recovery.go              # Recovery
│   │   ├── watchdog.go              # Watchdog
│   │   ├── engine.go                # Engine 主循环
│   │   └── engine_test.go
│   └── ui/
│       ├── web.go                   # Web API 服务
│       └── hud.go                   # ImGui 悬浮窗
├── adapters/
│   ├── vision/
│   │   ├── vision.go                # Vision 接口与 AutoGo 实现（多点找色）
│   │   ├── mock.go                  # MockVision 测试替身
│   │   ├── vision_test.go
│   │   ├── ocr_client.go            # OCRClient 实现（已由 ocrclient plan 定义，核心代码负责集成）
│   │   └── ocr_client_test.go
│   ├── input/
│   │   ├── input.go                 # Input 接口与 AutoGo 实现
│   │   └── input_test.go
│   └── device/
│       ├── device.go                # Device 接口与 AutoGo 实现
│       └── device_test.go
├── tasks/
│   └── noop/                        # 示例 Task，用于验证框架
│       ├── noop.go
│       └── noop_test.go
├── tests/
│   └── fixtures/                    # 截图样本（后续收集）
├── go.mod
└── go.sum
```

---

## Task 1: 添加第三方依赖

**Files:**
- Modify: `go.mod`
- Modify: `go.sum`

**Interfaces:**
- Consumes: 无
- Produces: 项目依赖 `github.com/pelletier/go-toml/v2`, `github.com/fsnotify/fsnotify`, `github.com/robfig/cron/v3`

- [ ] **Step 1: 添加依赖**

```bash
go get github.com/pelletier/go-toml/v2
go get github.com/fsnotify/fsnotify
go get github.com/robfig/cron/v3
```

- [ ] **Step 2: 确认 go.mod 已更新**

```bash
cat go.mod
```

Expected: 出现 `require github.com/pelletier/go-toml/v2 v2.x.x` 等条目。

- [ ] **Step 3: 运行 go mod tidy**

```bash
go mod tidy
```

- [ ] **Step 4: Commit**

```bash
git add go.mod go.sum
git commit -m "chore: 添加 toml, fsnotify, cron 依赖

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 2: 实现结构化 Logger

**Files:**
- Create: `internal/logger/logger.go`
- Create: `internal/logger/logger_test.go`

**Interfaces:**
- Consumes: 无
- Produces:
  - `type Logger interface { Info(msg string, args ...any); Error(msg string, args ...any); Debug(msg string, args ...any); With(args ...any) Logger }`
  - `func New(level string, writers ...io.Writer) (Logger, error)`
  - `func NewFileWriter(path string) (io.WriteCloser, error)`

- [ ] **Step 1: 编写 Logger 接口与实现**

创建 `internal/logger/logger.go`：

```go
package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Logger 是项目统一日志接口
type Logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
	Debug(msg string, args ...any)
	With(args ...any) Logger
}

type slogLogger struct {
	l *slog.Logger
}

func (s *slogLogger) Info(msg string, args ...any)  { s.l.Info(msg, args...) }
func (s *slogLogger) Error(msg string, args ...any) { s.l.Error(msg, args...) }
func (s *slogLogger) Debug(msg string, args ...any) { s.l.Debug(msg, args...) }
func (s *slogLogger) With(args ...any) Logger {
	return &slogLogger{l: s.l.With(args...)}
}

// New 创建 Logger，level 支持 debug/info/error/warn
func New(level string, writers ...io.Writer) (Logger, error) {
	lvl, err := parseLevel(level)
	if err != nil {
		return nil, err
	}

	var out io.Writer
	switch len(writers) {
	case 0:
		out = os.Stdout
	case 1:
		out = writers[0]
	default:
		out = io.MultiWriter(writers...)
	}

	opts := &slog.HandlerOptions{Level: lvl}
	handler := slog.NewTextHandler(out, opts)
	return &slogLogger{l: slog.New(handler)}, nil
}

// NewFileWriter 创建按天滚动的日志文件写入器（简化版：每天一个文件）
func NewFileWriter(path string) (io.WriteCloser, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}
	return f, nil
}

func parseLevel(level string) (slog.Level, error) {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("unknown log level: %s", level)
	}
}
```

- [ ] **Step 2: 编写测试**

创建 `internal/logger/logger_test.go`：

```go
package logger

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewWithInvalidLevel(t *testing.T) {
	_, err := New("invalid")
	if err == nil {
		t.Fatal("expected error for invalid level")
	}
}

func TestLoggerOutput(t *testing.T) {
	var buf bytes.Buffer
	log, err := New("info", &buf)
	if err != nil {
		t.Fatalf("new logger: %v", err)
	}

	log.Info("hello", "key", "value")
	out := buf.String()
	if !strings.Contains(out, "hello") {
		t.Errorf("expected 'hello' in output, got %q", out)
	}
	if !strings.Contains(out, "key=value") {
		t.Errorf("expected 'key=value' in output, got %q", out)
	}
}

func TestLoggerDebugIgnored(t *testing.T) {
	var buf bytes.Buffer
	log, err := New("info", &buf)
	if err != nil {
		t.Fatalf("new logger: %v", err)
	}

	log.Debug("hidden")
	if buf.Len() != 0 {
		t.Errorf("expected no debug output, got %q", buf.String())
	}
}

func TestLoggerWith(t *testing.T) {
	var buf bytes.Buffer
	log, err := New("info", &buf)
	if err != nil {
		t.Fatalf("new logger: %v", err)
	}

	log.With("task", "daily").Info("running")
	out := buf.String()
	if !strings.Contains(out, "task=daily") {
		t.Errorf("expected 'task=daily' in output, got %q", out)
	}
}
```

- [ ] **Step 3: 运行测试**

```bash
go test ./internal/logger/...
```

Expected: `ok`

- [ ] **Step 4: Commit**

```bash
git add internal/logger/
git commit -m "feat(logger): 实现结构化日志接口与 slog 实现

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 3: 实现 ConfigCenter（配置定义 + 加载 + 热重载）

**Files:**
- Create: `internal/config/config.go`
- Create: `internal/config/defaults.go`
- Create: `internal/config/loader.go`
- Create: `internal/config/loader_test.go`

**Interfaces:**
- Consumes: 无
- Produces:
  - `type Config struct { ... }`
  - `type Loader interface { Load() (*Config, error); Watch(callback func(*Config)) error; Stop() }`
  - `func NewLoader(path string) Loader`
  - `func DefaultConfig() *Config`

- [ ] **Step 1: 定义配置结构体**

创建 `internal/config/config.go`：

```go
package config

// SchedulerTask 单个定时任务
type SchedulerTask struct {
	Name string `toml:"name"`
	Cron string `toml:"cron"`
}

// EngineConfig Engine 配置
type EngineConfig struct {
	LogLevel                     string `toml:"log_level"`
	LogRetentionDays             int    `toml:"log_retention_days"`
	ErrorScreenshotRetentionDays int    `toml:"error_screenshot_retention_days"`
	WatchdogTimeoutSeconds       int    `toml:"watchdog_timeout_seconds"`
	RecoveryMaxRetries           int    `toml:"recovery_max_retries"`
}

// SchedulerConfig 调度器配置
type SchedulerConfig struct {
	Tasks      []SchedulerTask `toml:"tasks"`
	RunOnStart []string        `toml:"run_on_start"`
}

// UIConfig UI 配置
type UIConfig struct {
	HUDEnabled bool `toml:"hud_enabled"`
	WebEnabled bool `toml:"web_enabled"`
	WebPort    int  `toml:"web_port"`
}

// TaskConfigs 各任务配置
type TaskConfigs struct {
	Daily  map[string]any `toml:"daily"`
	Gather map[string]any `toml:"gather"`
	Arena  map[string]any `toml:"arena"`
}

// Config 总配置
type Config struct {
	Engine    EngineConfig    `toml:"engine"`
	Scheduler SchedulerConfig `toml:"scheduler"`
	UI        UIConfig        `toml:"ui"`
	Tasks     TaskConfigs     `toml:"tasks"`
}
```

- [ ] **Step 2: 编写默认配置**

创建 `internal/config/defaults.go`：

```go
package config

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Engine: EngineConfig{
			LogLevel:                     "info",
			LogRetentionDays:             7,
			ErrorScreenshotRetentionDays: 30,
			WatchdogTimeoutSeconds:       60,
			RecoveryMaxRetries:           3,
		},
		Scheduler: SchedulerConfig{
			Tasks: []SchedulerTask{
				{Name: "daily", Cron: "0 8 * * *"},
				{Name: "gather", Cron: "0 */2 * * *"},
				{Name: "arena", Cron: "0 12,20 * * *"},
			},
			RunOnStart: []string{"daily"},
		},
		UI: UIConfig{
			HUDEnabled: true,
			WebEnabled: true,
			WebPort:    8080,
		},
		Tasks: TaskConfigs{
			Daily:  map[string]any{"enabled": true},
			Gather: map[string]any{"enabled": true},
			Arena:  map[string]any{"enabled": true},
		},
	}
}
```

- [ ] **Step 3: 实现 Loader**

创建 `internal/config/loader.go`：

```go
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/pelletier/go-toml/v2"
)

// Loader 配置加载器接口
type Loader interface {
	Load() (*Config, error)
	Watch(callback func(*Config)) error
	Stop()
}

type fileLoader struct {
	path     string
	mu       sync.RWMutex
	cfg      *Config
	watcher  *fsnotify.Watcher
	stopChan chan struct{}
}

// NewLoader 创建基于文件的配置加载器
func NewLoader(path string) Loader {
	return &fileLoader{
		path:     path,
		stopChan: make(chan struct{}),
	}
}

func (f *fileLoader) Load() (*Config, error) {
	data, err := os.ReadFile(f.path)
	if err != nil {
		if os.IsNotExist(err) {
			// 文件不存在则写入默认配置并返回
			cfg := DefaultConfig()
			if werr := f.writeDefault(); werr != nil {
				return nil, fmt.Errorf("write default config: %w", werr)
			}
			f.cfg = cfg
			return cfg, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	f.mu.Lock()
	f.cfg = &cfg
	f.mu.Unlock()
	return &cfg, nil
}

func (f *fileLoader) Watch(callback func(*Config)) error {
	if callback == nil {
		return fmt.Errorf("callback is nil")
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create watcher: %w", err)
	}
	f.watcher = watcher

	dir := filepath.Dir(f.path)
	if err := watcher.Add(dir); err != nil {
		return fmt.Errorf("watch config dir: %w", err)
	}

	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Create == fsnotify.Create {
					if event.Name == f.path {
						cfg, err := f.Load()
						if err == nil {
							callback(cfg)
						}
					}
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				_ = err
			case <-f.stopChan:
				return
			}
		}
	}()
	return nil
}

func (f *fileLoader) Stop() {
	close(f.stopChan)
	if f.watcher != nil {
		_ = f.watcher.Close()
	}
}

func (f *fileLoader) writeDefault() error {
	if err := os.MkdirAll(filepath.Dir(f.path), 0755); err != nil {
		return err
	}
	data, err := toml.Marshal(DefaultConfig())
	if err != nil {
		return err
	}
	return os.WriteFile(f.path, data, 0644)
}

func validate(cfg *Config) error {
	if cfg.Engine.WatchdogTimeoutSeconds <= 0 {
		cfg.Engine.WatchdogTimeoutSeconds = 60
	}
	if cfg.Engine.RecoveryMaxRetries < 0 {
		cfg.Engine.RecoveryMaxRetries = 3
	}
	if cfg.UI.WebPort <= 0 {
		cfg.UI.WebPort = 8080
	}
	return nil
}
```

- [ ] **Step 4: 编写 Loader 测试**

创建 `internal/config/loader_test.go`：

```go
package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Engine.LogLevel != "info" {
		t.Errorf("expected log_level info, got %s", cfg.Engine.LogLevel)
	}
	if len(cfg.Scheduler.Tasks) != 3 {
		t.Errorf("expected 3 scheduled tasks, got %d", len(cfg.Scheduler.Tasks))
	}
}

func TestLoadMissingWritesDefault(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	loader := NewLoader(path)

	cfg, err := loader.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Engine.WatchdogTimeoutSeconds != 60 {
		t.Errorf("expected watchdog 60, got %d", cfg.Engine.WatchdogTimeoutSeconds)
	}

	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected default config file created: %v", err)
	}
}

func TestLoadExistingConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	content := `
[engine]
log_level = "debug"
watchdog_timeout_seconds = 120
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write test config: %v", err)
	}

	loader := NewLoader(path)
	cfg, err := loader.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Engine.LogLevel != "debug" {
		t.Errorf("expected log_level debug, got %s", cfg.Engine.LogLevel)
	}
	if cfg.Engine.WatchdogTimeoutSeconds != 120 {
		t.Errorf("expected watchdog 120, got %d", cfg.Engine.WatchdogTimeoutSeconds)
	}
}

func TestWatchReload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	loader := NewLoader(path)
	if _, err := loader.Load(); err != nil {
		t.Fatalf("initial load: %v", err)
	}

	called := make(chan *Config, 1)
	if err := loader.Watch(func(cfg *Config) { called <- cfg }); err != nil {
		t.Fatalf("watch: %v", err)
	}
	defer loader.Stop()

	// 修改配置
	content := `
[engine]
log_level = "error"
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	select {
	case cfg := <-called:
		if cfg.Engine.LogLevel != "error" {
			t.Errorf("expected log_level error after reload, got %s", cfg.Engine.LogLevel)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("config reload callback not called")
	}
}
```

- [ ] **Step 5: 运行测试**

```bash
go test ./internal/config/...
```

Expected: `ok`

- [ ] **Step 6: Commit**

```bash
git add internal/config/
git commit -m "feat(config): 实现 TOML 配置加载与热重载

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 4: 实现 Adapters（vision / input / device）

**Files:**
- Create: `adapters/vision/vision.go`
- Create: `adapters/vision/mock.go`
- Create: `adapters/vision/vision_test.go`
- Create: `adapters/input/input.go`
- Create: `adapters/input/input_test.go`
- Create: `adapters/device/device.go`
- Create: `adapters/device/device_test.go`

**Interfaces:**
- Consumes: 无
- Produces:
  - `type Vision interface { DetectMultiColors(spec string, threshold float64, flag int) bool }`
  - `type MockVision struct { DetectFunc func(spec string, threshold float64, flag int) bool }`
  - `type OCRClient struct { ... }`（已在 ocrclient plan 中实现，见 `adapters/vision/ocr_client.go`）
  - `func NewOCRClient(ocr *ppocr.Ppocr, click ClickHelper) *OCRClient`
  - `func (c *OCRClient) OCR(region, colorStr string) ([]OCRResult, error)`
  - `func (c *OCRClient) WaitOCR(targetText string, timeout, interval time.Duration, region, colorStr string) (*OCRResult, error)`
  - `func (c *OCRClient) WaitClickOCR(targetText string, timeout, interval time.Duration, region, colorStr string) error`
  - `type Input interface { Click(x, y int); Swipe(x1, y1, x2, y2 int, durationMs int); Back() }`
  - `type Device interface { Screenshot() ([]byte, error); Width() int; Height() int }`

- [ ] **Step 1: 实现 Vision 接口与 mock（多点找色）**

创建 `adapters/vision/vision.go`：

```go
package vision

import "github.com/Dasongzi1366/AutoGo/images"

// Vision 图像识别能力接口（当前仅多点找色；OCR 能力由 OCRClient 提供）
type Vision interface {
	// DetectMultiColors 多点找色
	DetectMultiColors(spec string, threshold float64, flag int) bool
}

type impl struct{}

// New 创建基于 AutoGo 的 Vision 实现
func New() Vision {
	return &impl{}
}

func (v *impl) DetectMultiColors(spec string, threshold float64, flag int) bool {
	return images.DetectsMultiColors(spec, float32(threshold), flag)
}
```

创建 `adapters/vision/mock.go`：

```go
package vision

// MockVision 测试用 mock，供其他包注入自定义视觉行为。
type MockVision struct {
	DetectFunc func(spec string, threshold float64, flag int) bool
}

func (m *MockVision) DetectMultiColors(spec string, threshold float64, flag int) bool {
	if m.DetectFunc != nil {
		return m.DetectFunc(spec, threshold, flag)
	}
	return false
}
```

注意：`adapters/vision/ocr_client.go` 已由 ocrclient plan 实现，本 Task 不复述其实现代码，只在后续 Task 中把它注入到 `TaskCtx`。如果 ocr_client.go 尚未存在，先按 `docs/superpowers/plans/2026-07-04-ocr-client-implementation.md` 完成它。

- [ ] **Step 2: 编写 Vision 测试**

创建 `adapters/vision/vision_test.go`：

```go
package vision

import "testing"

func TestMockVisionDetect(t *testing.T) {
	m := &MockVision{
		DetectFunc: func(spec string, threshold float64, flag int) bool {
			return spec == "kingdom"
		},
	}
	if !m.DetectMultiColors("kingdom", 0.9, 0) {
		t.Error("expected detect true")
	}
	if m.DetectMultiColors("other", 0.9, 0) {
		t.Error("expected detect false")
	}
}
```

- [ ] **Step 3: 实现 Input 接口与 mock**

创建 `adapters/input/input.go`：

```go
package input

// Input 输入操作接口
type Input interface {
	Click(x, y int)
	Swipe(x1, y1, x2, y2 int, durationMs int)
	Back()
}

// MockInput 测试用 mock
type MockInput struct {
	ClickCalls  []struct{ X, Y int }
	SwipeCalls  []struct{ X1, Y1, X2, Y2, Dur int }
	BackCalls   int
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
```

- [ ] **Step 4: 编写 Input 测试**

创建 `adapters/input/input_test.go`：

```go
package input

import "testing"

func TestMockInput(t *testing.T) {
	m := &MockInput{}
	m.Click(100, 200)
	m.Swipe(0, 0, 100, 100, 300)
	m.Back()

	if len(m.ClickCalls) != 1 || m.ClickCalls[0].X != 100 || m.ClickCalls[0].Y != 200 {
		t.Errorf("unexpected click calls: %+v", m.ClickCalls)
	}
	if len(m.SwipeCalls) != 1 {
		t.Errorf("expected 1 swipe, got %d", len(m.SwipeCalls))
	}
	if m.BackCalls != 1 {
		t.Errorf("expected 1 back, got %d", m.BackCalls)
	}
}
```

- [ ] **Step 5: 实现 Device 接口与 mock**

创建 `adapters/device/device.go`：

```go
package device

// Device 设备信息接口
type Device interface {
	Screenshot() ([]byte, error)
	Width() int
	Height() int
}

// MockDevice 测试用 mock
type MockDevice struct {
	ScreenshotFunc func() ([]byte, error)
	W              int
	H              int
}

func (m *MockDevice) Screenshot() ([]byte, error) {
	if m.ScreenshotFunc != nil {
		return m.ScreenshotFunc()
	}
	return nil, nil
}

func (m *MockDevice) Width() int  { return m.W }
func (m *MockDevice) Height() int { return m.H }
```

- [ ] **Step 6: 编写 Device 测试**

创建 `adapters/device/device_test.go`：

```go
package device

import "testing"

func TestMockDevice(t *testing.T) {
	m := &MockDevice{W: 1080, H: 1920, ScreenshotFunc: func() ([]byte, error) {
		return []byte("fake"), nil
	}}
	if m.Width() != 1080 {
		t.Errorf("expected width 1080, got %d", m.Width())
	}
	if m.Height() != 1920 {
		t.Errorf("expected height 1920, got %d", m.Height())
	}
	data, err := m.Screenshot()
	if err != nil {
		t.Fatalf("screenshot: %v", err)
	}
	if string(data) != "fake" {
		t.Errorf("expected fake screenshot, got %s", string(data))
	}
}
```

- [ ] **Step 7: 运行测试**

```bash
go test ./adapters/...
```

Expected: `ok`

- [ ] **Step 8: Commit**

```bash
git add adapters/
git commit -m "feat(adapters): 添加 vision/input/device 适配器接口与 mock

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 5: 实现页面识别框架并迁移现有代码

**Files:**
- Create: `internal/pages/page.go`
- Create: `internal/pages/detector.go`
- Create: `internal/pages/color_detector.go`
- Create: `internal/pages/detector_test.go`
- Modify: `pages.go`（最终删除）
- Modify: `main.go`（去掉现有调用）

**Interfaces:**
- Consumes: `adapters/vision.Vision`
- Produces:
  - `type Page string`
  - `type Detector interface { Current() Page; Register(page Page, check func() bool) }`

- [ ] **Step 1: 定义 Page 类型与 Detector 接口**

创建 `internal/pages/page.go`：

```go
package pages

// Page 表示游戏当前页面
type Page string

const (
	PageUnknown     Page = "unknown"
	PageKingdomHome Page = "kingdom_home"
	PageLoading     Page = "loading"
	PageBattle      Page = "battle"
	PageArena       Page = "arena"
)
```

创建 `internal/pages/detector.go`：

```go
package pages

// Detector 页面检测器接口
type Detector interface {
	Current() Page
	Register(page Page, check func() bool)
}

// SimpleDetector 简单实现：按注册顺序检测，返回第一个匹配页面
type SimpleDetector struct {
	rules []struct {
		page Page
		check func() bool
	}
}

func NewSimpleDetector() *SimpleDetector {
	return &SimpleDetector{}
}

func (d *SimpleDetector) Register(page Page, check func() bool) {
	d.rules = append(d.rules, struct {
		page  Page
		check func() bool
	}{page: page, check: check})
}

func (d *SimpleDetector) Current() Page {
	for _, r := range d.rules {
		if r.check() {
			return r.page
		}
	}
	return PageUnknown
}
```

- [ ] **Step 2: 编写 Detector 测试**

创建 `internal/pages/detector_test.go`：

```go
package pages

import "testing"

func TestSimpleDetector(t *testing.T) {
	d := NewSimpleDetector()
	d.Register(PageKingdomHome, func() bool { return false })
	d.Register(PageLoading, func() bool { return true })

	if got := d.Current(); got != PageLoading {
		t.Errorf("expected loading, got %s", got)
	}
}

func TestSimpleDetectorUnknown(t *testing.T) {
	d := NewSimpleDetector()
	d.Register(PageKingdomHome, func() bool { return false })

	if got := d.Current(); got != PageUnknown {
		t.Errorf("expected unknown, got %s", got)
	}
}
```

- [ ] **Step 3: 实现基于 AutoGo 颜色识别的检测器**

创建 `internal/pages/color_detector.go`：

```go
package pages

import "app/adapters/vision"

// ColorRule 颜色识别规则
type ColorRule struct {
	Page  Page
	Spec  string
	Threshold float64
	Flag  int
}

// NewColorDetector 基于颜色规则创建 Detector
func NewColorDetector(v vision.Vision, rules []ColorRule) Detector {
	d := NewSimpleDetector()
	for _, r := range rules {
		r := r
		d.Register(r.Page, func() bool {
			return v.DetectMultiColors(r.Spec, r.Threshold, r.Flag)
		})
	}
	return d
}
```

- [ ] **Step 4: 迁移 pages.go 的颜色规则**

创建 `internal/pages/kingdom.go`：

```go
package pages

// KingdomHomeRule 王国首页颜色识别规则
var KingdomHomeRule = ColorRule{
	Page:      PageKingdomHome,
	Spec:      "1522,62,416383-101010,1292,828,ffc34a-101010,66,570,df994c-101010,105,790,9f0821-101010",
	Threshold: 0.9,
	Flag:      0,
}
```

- [ ] **Step 5: 删除旧的 pages.go 并调整 main.go**

修改 `main.go` 为临时占位：

```go
package main

import "fmt"

func main() {
	fmt.Println("cookie autogo starting...")
}
```

删除 `pages.go`：

```bash
rm pages.go
```

- [ ] **Step 6: 运行测试**

```bash
go test ./internal/pages/...
```

Expected: `ok`

- [ ] **Step 7: Commit**

```bash
git add internal/pages/ main.go
git rm pages.go
git commit -m "feat(pages): 实现页面识别框架并迁移王国首页颜色规则

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 6: 实现 Task 接口与 Noop 示例任务

**Files:**
- Create: `internal/engine/task.go`
- Create: `tasks/noop/noop.go`
- Create: `tasks/noop/noop_test.go`

**Interfaces:**
- Consumes: `adapters/vision.Vision`, `*adapters/vision.OCRClient`, `adapters/input.Input`, `adapters/device.Device`, `internal/pages.Detector`, `internal/logger.Logger`, `internal/config.Config`
- Produces:
  - `type TaskCtx struct { Logger Logger; Vision Vision; OCR *vision.OCRClient; Input Input; Device Device; Pages Detector; Config *config.Config }`
  - `type Task interface { Name() string; Init(ctx *TaskCtx) error; Run() error; Stop() error; DefaultConfig() any }`

- [ ] **Step 1: 定义 TaskCtx 与 Task 接口**

创建 `internal/engine/task.go`：

```go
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
```

- [ ] **Step 2: 实现 Noop Task**

创建 `tasks/noop/noop.go`：

```go
package noop

import "app/internal/engine"

type NoopTask struct {
	ctx  *engine.TaskCtx
	name string
}

func New() *NoopTask {
	return &NoopTask{name: "noop"}
}

func (t *NoopTask) Name() string { return t.name }

func (t *NoopTask) Init(ctx *engine.TaskCtx) error {
	t.ctx = ctx
	return nil
}

func (t *NoopTask) Run() error {
	if t.ctx != nil && t.ctx.Logger != nil {
		t.ctx.Logger.Info("noop task running")
	}
	return nil
}

func (t *NoopTask) Stop() error { return nil }

func (t *NoopTask) DefaultConfig() any {
	return map[string]any{"enabled": true}
}
```

- [ ] **Step 3: 编写 Noop 测试**

创建 `tasks/noop/noop_test.go`：

```go
package noop

import (
	"bytes"
	"testing"

	"app/internal/config"
	"app/internal/engine"
	"app/internal/logger"
)

func TestNoopTask(t *testing.T) {
	var buf bytes.Buffer
	log, _ := logger.New("info", &buf)

	task := New()
	ctx := &engine.TaskCtx{
		Logger: log,
		Config: config.DefaultConfig(),
	}
	if err := task.Init(ctx); err != nil {
		t.Fatalf("init: %v", err)
	}
	if task.Name() != "noop" {
		t.Errorf("expected noop, got %s", task.Name())
	}
	if err := task.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("noop task running")) {
		t.Errorf("expected log output, got %s", buf.String())
	}
}
```

- [ ] **Step 4: 运行测试**

```bash
go test ./internal/engine/... ./tasks/noop/...
```

Expected: `ok`

- [ ] **Step 5: Commit**

```bash
git add internal/engine/task.go tasks/noop/
git commit -m "feat(task): 定义 Task 接口与 TaskCtx，添加 Noop 示例任务

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 7: 实现 Engine（调度器、状态机、Recovery、Watchdog）

**Files:**
- Create: `internal/engine/state.go`
- Create: `internal/engine/scheduler.go`
- Create: `internal/engine/recovery.go`
- Create: `internal/engine/watchdog.go`
- Create: `internal/engine/engine.go`
- Create: `internal/engine/engine_test.go`

**Interfaces:**
- Consumes: `Task`, `TaskCtx`, `config.Config`, `logger.Logger`, `pages.Detector`, `*vision.OCRClient`, `input.Input`
- Produces:
  - `type Engine struct { ... }`
  - `func New(cfg *config.Config, log logger.Logger, tasks []Task, pages pages.Detector, vis vision.Vision, ocr *vision.OCRClient, in input.Input) *Engine`
  - `func (e *Engine) Start() error`
  - `func (e *Engine) Stop() error`
  - `func (e *Engine) Status() EngineStatus`
  - `func (e *Engine) RunTask(name string) error`

- [ ] **Step 1: 实现 StateMachine**

创建 `internal/engine/state.go`：

```go
package engine

import "sync"

// EngineStatus 引擎状态
type EngineStatus struct {
	CurrentTask string
	CurrentPage string
	Running     bool
	LastError   string
}

type StateMachine struct {
	mu          sync.RWMutex
	currentTask string
	currentPage string
	running     bool
	lastError   string
}

func NewStateMachine() *StateMachine {
	return &StateMachine{}
}

func (s *StateMachine) SetRunning(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = v
}

func (s *StateMachine) Running() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

func (s *StateMachine) SetTask(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.currentTask = name
}

func (s *StateMachine) SetPage(page string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.currentPage = page
}

func (s *StateMachine) SetError(err string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastError = err
}

func (s *StateMachine) Status() EngineStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return EngineStatus{
		CurrentTask: s.currentTask,
		CurrentPage: s.currentPage,
		Running:     s.running,
		LastError:   s.lastError,
	}
}
```

- [ ] **Step 2: 实现 Scheduler**

创建 `internal/engine/scheduler.go`：

```go
package engine

import (
	"fmt"
	"sync"

	"github.com/robfig/cron/v3"
)

// Scheduler 任务调度器
type Scheduler struct {
	cron    *cron.Cron
	tasks   map[string]Task
	manual  chan string
	wg      sync.WaitGroup
	mu      sync.Mutex
	running bool
}

func NewScheduler() *Scheduler {
	return &Scheduler{
		cron:   cron.New(),
		tasks:  make(map[string]Task),
		manual: make(chan string, 10),
	}
}

func (s *Scheduler) Register(task Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[task.Name()] = task
}

func (s *Scheduler) Schedule(name, spec string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	task, ok := s.tasks[name]
	if !ok {
		return fmt.Errorf("task %s not registered", name)
	}
	_, err := s.cron.AddFunc(spec, func() {
		s.manual <- task.Name()
	})
	return err
}

func (s *Scheduler) RunOnStart(names []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, name := range names {
		if _, ok := s.tasks[name]; ok {
			s.manual <- name
		}
	}
}

func (s *Scheduler) Next() (string, bool) {
	select {
	case name := <-s.manual:
		return name, true
	default:
		return "", false
	}
}

func (s *Scheduler) Start() {
	s.mu.Lock()
	s.running = true
	s.mu.Unlock()
	s.cron.Start()
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	s.running = false
	s.mu.Unlock()
	s.cron.Stop()
	close(s.manual)
}
```

- [ ] **Step 3: 实现 Recovery**

创建 `internal/engine/recovery.go`：

```go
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
```

- [ ] **Step 4: 实现 Watchdog**

创建 `internal/engine/watchdog.go`：

```go
package engine

import (
	"context"
	"time"

	"app/internal/logger"
)

// Watchdog 任务看门狗
type Watchdog struct {
	log      logger.Logger
	timeout  time.Duration
	lastBeat time.Time
	mu       sync.Mutex
	stop     context.CancelFunc
}

func NewWatchdog(log logger.Logger, timeoutSeconds int) *Watchdog {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 60
	}
	return &Watchdog{
		log:      log,
		timeout:  time.Duration(timeoutSeconds) * time.Second,
		lastBeat: time.Now(),
	}
}

func (w *Watchdog) Start(onHang func()) {
	ctx, cancel := context.WithCancel(context.Background())
	w.stop = cancel
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				w.mu.Lock()
				elapsed := time.Since(w.lastBeat)
				w.mu.Unlock()
				if elapsed > w.timeout {
					w.log.Error("watchdog detected hang", "elapsed", elapsed.String())
					if onHang != nil {
						onHang()
					}
				}
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (w *Watchdog) Stop() {
	if w.stop != nil {
		w.stop()
	}
}

func (w *Watchdog) Beat() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.lastBeat = time.Now()
}
```

修复：在 watchdog.go 顶部添加 `sync` 导入：

```go
import (
	"context"
	"sync"
	"time"

	"app/internal/logger"
)
```

- [ ] **Step 5: 实现 Engine 主循环**

创建 `internal/engine/engine.go`：

```go
package engine

import (
	"fmt"
	"sync"
	"time"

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
	tasks     map[string]Task
	ctx       *TaskCtx
	mu        sync.Mutex
	running   bool
	stopChan  chan struct{}
}

// New 创建 Engine
func New(cfg *config.Config, log logger.Logger, taskList []Task, detector pages.Detector, vis vision.Vision, ocr *vision.OCRClient, in input.Input) *Engine {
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
		Input:  e.recovery.input,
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
	if _, ok := e.tasks[name]; !ok {
		return fmt.Errorf("task %s not found", name)
	}
	// 通过 channel 触发，这里用内部方法
	select {
	case e.scheduler.manual <- name:
		return nil
	default:
		return fmt.Errorf("scheduler manual channel full")
	}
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
```

注意：`e.scheduler.manual` 是私有 channel，需要给 Scheduler 添加一个 `Trigger(name string)` 方法。修改 `internal/engine/scheduler.go`，添加：

```go
func (s *Scheduler) Trigger(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[name]; !ok {
		return fmt.Errorf("task %s not registered", name)
	}
	select {
	case s.manual <- name:
		return nil
	default:
		return fmt.Errorf("manual channel full")
	}
}
```

然后 Engine.RunTask 改为：

```go
func (e *Engine) RunTask(name string) error {
	return e.scheduler.Trigger(name)
}
```

- [ ] **Step 6: 编写 Engine 测试**

创建 `internal/engine/engine_test.go`：

```go
package engine

import (
	"bytes"
	"testing"
	"time"

	"app/adapters/input"
	"app/adapters/vision"
	"app/internal/config"
	"app/internal/logger"
	"app/internal/pages"
	"app/tasks/noop"
)

func TestEngineStartStop(t *testing.T) {
	var buf bytes.Buffer
	log, _ := logger.New("info", &buf)
	cfg := config.DefaultConfig()

	detector := pages.NewSimpleDetector()
	vis := vision.New()
	ocr := vision.NewOCRClient(nil, nil)
	in := &input.MockInput{}

	engine := New(cfg, log, []Task{noop.New()}, detector, vis, ocr, in)
	if err := engine.Start(); err != nil {
		t.Fatalf("start engine: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	status := engine.Status()
	if !status.Running {
		t.Error("expected engine running")
	}

	if err := engine.Stop(); err != nil {
		t.Fatalf("stop engine: %v", err)
	}

	status = engine.Status()
	if status.Running {
		t.Error("expected engine stopped")
	}
}

func TestEngineRunTask(t *testing.T) {
	var buf bytes.Buffer
	log, _ := logger.New("info", &buf)
	cfg := config.DefaultConfig()

	detector := pages.NewSimpleDetector()
	vis := vision.New()
	ocr := vision.NewOCRClient(nil, nil)
	in := &input.MockInput{}

	engine := New(cfg, log, []Task{noop.New()}, detector, vis, ocr, in)
	if err := engine.Start(); err != nil {
		t.Fatalf("start engine: %v", err)
	}
	defer engine.Stop()

	if err := engine.RunTask("noop"); err != nil {
		t.Fatalf("run task: %v", err)
	}

	time.Sleep(200 * time.Millisecond)

	if !bytes.Contains(buf.Bytes(), []byte("noop task running")) {
		t.Errorf("expected noop task log, got %s", buf.String())
	}
}
```

- [ ] **Step 7: 修复 Scheduler 添加 Trigger 方法**

修改 `internal/engine/scheduler.go`，在 `Stop` 方法之前添加：

```go
func (s *Scheduler) Trigger(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[name]; !ok {
		return fmt.Errorf("task %s not registered", name)
	}
	select {
	case s.manual <- name:
		return nil
	default:
		return fmt.Errorf("manual channel full")
	}
}
```

并修改 `Engine.RunTask`：

```go
func (e *Engine) RunTask(name string) error {
	return e.scheduler.Trigger(name)
}
```

- [ ] **Step 8: 运行测试**

```bash
go test ./internal/engine/...
```

Expected: `ok`

- [ ] **Step 9: Commit**

```bash
git add internal/engine/
git commit -m "feat(engine): 实现调度器、状态机、Recovery、Watchdog 与 Engine 主循环

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 8: 连接真实 AutoGo 实现并重构 main.go

**Files:**
- Create: `adapters/input/autogo.go`
- Create: `adapters/device/autogo.go`
- Modify: `main.go`
- Modify: `app.go`

**Interfaces:**
- Consumes: AutoGo API (`github.com/Dasongzi1366/AutoGo/images`, `motion`, `device`, `ppocr`)
- Produces: 真实 `Vision`（已在 `vision.go` 实现）、`OCRClient`（ocrclient plan 实现）、`Input`、`Device` 接入主流程

注意：`adapters/vision/vision.go` 已实现 `Vision` 接口，`adapters/vision/ocr_client.go` 已由 ocrclient plan 实现；本 Task 不再创建 `adapters/vision/autogo.go`。

- [ ] **Step 1: 实现 AutoGo Input 适配器**

创建 `adapters/input/autogo.go`：

```go
package input

import "github.com/Dasongzi1366/AutoGo/motion"

type autogoInput struct{}

// NewAutogoInput 创建基于 AutoGo 的 Input 实现
func NewAutogoInput() Input {
	return &autogoInput{}
}

func (a *autogoInput) Click(x, y int) {
	motion.Click(x, y)
}

func (a *autogoInput) Swipe(x1, y1, x2, y2 int, durationMs int) {
	motion.Swipe(x1, y1, x2, y2, durationMs)
}

func (a *autogoInput) Back() {
	motion.KeyBack()
}
```

注意：具体 motion API 名称需以 AutoGo 实际导出为准。如果 `motion` 包没有 `Swipe` 或 `KeyBack`，后续根据编译错误替换为正确函数名。

- [ ] **Step 2: 实现 AutoGo Device 适配器**

创建 `adapters/device/autogo.go`：

```go
package device

import (
	"github.com/Dasongzi1366/AutoGo/device"
	"github.com/Dasongzi1366/AutoGo/images"
)

type autogoDevice struct{}

// NewAutogoDevice 创建基于 AutoGo 的 Device 实现
func NewAutogoDevice() Device {
	return &autogoDevice{}
}

func (a *autogoDevice) Screenshot() ([]byte, error) {
	// AutoGo 截图实现占位，后续补充
	return nil, nil
}

func (a *autogoDevice) Width() int {
	return device.GetWidth()
}

func (a *autogoDevice) Height() int {
	return device.GetHeight()
}
```

注意：`device.GetWidth()` / `GetHeight()` 名称需根据 AutoGo 实际 API 调整。

- [ ] **Step 3: 重构 main.go 入口**

修改 `main.go`：

```go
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
	"app/tasks/noop"

	"github.com/Dasongzi1366/AutoGo/motion"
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
			motion.Click(x, y, 0, 0)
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

	eng := engine.New(cfg, log, []engine.Task{noop.New()}, detector, vis, ocr, in)
	if err := eng.Start(); err != nil {
		return fmt.Errorf("start engine: %w", err)
	}

	// 阻塞主协程
	select {}
}

func today() string {
	return time.Now().Format("2006-01-02")
}
```

注意：示例中 `motion.Click(x, y, 0, 0)` 的具体签名需以 AutoGo 实际导出为准；如果 ocrclient 不需要点击联动，可传 `nil`。

- [ ] **Step 4: 删除 app.go 或改为最小占位**

修改 `app.go` 为：

```go
package main

// app.go 保留作为未来应用生命周期扩展的占位文件
```

或删除 `app.go`：

```bash
rm app.go
```

建议先保留空文件，避免破坏 IDEA 项目结构。

- [ ] **Step 5: 尝试编译**

```bash
go build .
```

Expected: 通过（可能因 AutoGo API 名称需要调整）

- [ ] **Step 6: Commit**

```bash
git add adapters/input/autogo.go adapters/device/autogo.go main.go app.go
git commit -m "feat(main): 连接 AutoGo 真实实现，重构程序入口并注入 OCRClient

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 9: 实现基础 Web 状态 API

**Files:**
- Create: `internal/ui/web.go`
- Create: `internal/ui/web_test.go`

**Interfaces:**
- Consumes: `engine.Engine`, `engine.EngineStatus`
- Produces: `func NewWebServer(engine *engine.Engine, port int) *WebServer`

- [ ] **Step 1: 实现 Web 服务**

创建 `internal/ui/web.go`：

```go
package ui

import (
	"encoding/json"
	"fmt"
	"net/http"

	"app/internal/engine"
)

// WebServer Web 管理面板服务
type WebServer struct {
	engine *engine.Engine
	port   int
	server *http.Server
}

// NewWebServer 创建 Web 服务
func NewWebServer(eng *engine.Engine, port int) *WebServer {
	mux := http.NewServeMux()
	s := &WebServer{
		engine: eng,
		port:   port,
		server: &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: mux},
	}

	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/tasks/", s.handleTasks)

	return s
}

func (s *WebServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	status := s.engine.Status()
	writeJSON(w, status)
}

func (s *WebServer) handleTasks(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path[len("/api/tasks/"):]
	if name == "" {
		http.Error(w, "task name required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPost:
		if err := s.engine.RunTask(name); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]string{"status": "triggered", "task": name})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// Start 启动 Web 服务（非阻塞）
func (s *WebServer) Start() error {
	go func() {
		_ = s.server.ListenAndServe()
	}()
	return nil
}

// Stop 停止 Web 服务
func (s *WebServer) Stop() error {
	return s.server.Close()
}
```

- [ ] **Step 2: 编写 Web 服务测试**

创建 `internal/ui/web_test.go`：

```go
package ui

import (
	"bytes"
	"net/http"
	"testing"
	"time"

	"app/adapters/input"
	"app/adapters/vision"
	"app/internal/config"
	"app/internal/engine"
	"app/internal/logger"
	"app/internal/pages"
	"app/tasks/noop"
)

func TestWebStatus(t *testing.T) {
	var buf bytes.Buffer
	log, _ := logger.New("info", &buf)
	cfg := config.DefaultConfig()
	cfg.UI.WebPort = 18080

	eng := engine.New(cfg, log, []engine.Task{noop.New()}, pages.NewSimpleDetector(), vision.New(), vision.NewOCRClient(nil, nil), &input.MockInput{})
	if err := eng.Start(); err != nil {
		t.Fatalf("start engine: %v", err)
	}
	defer eng.Stop()

	web := NewWebServer(eng, cfg.UI.WebPort)
	if err := web.Start(); err != nil {
		t.Fatalf("start web: %v", err)
	}
	defer web.Stop()

	time.Sleep(100 * time.Millisecond)

	resp, err := http.Get("http://localhost:18080/api/status")
	if err != nil {
		t.Fatalf("get status: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}
```

- [ ] **Step 3: 在 main.go 中启动 Web 服务**

修改 `main.go` 的 `run` 函数，在 `eng.Start()` 之后添加：

```go
	if cfg.UI.WebEnabled {
		web := ui.NewWebServer(eng, cfg.UI.WebPort)
		if err := web.Start(); err != nil {
			return fmt.Errorf("start web server: %w", err)
		}
		log.Info("web server started", "port", cfg.UI.WebPort)
	}
```

并导入 `app/internal/ui`。

- [ ] **Step 4: 运行测试**

```bash
go test ./internal/ui/...
```

Expected: `ok`

- [ ] **Step 5: Commit**

```bash
git add internal/ui/ main.go
git commit -m "feat(ui): 添加基础 Web 状态 API

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 10: 实现最小化 HUD 悬浮窗

**Files:**
- Create: `internal/ui/hud.go`

**Interfaces:**
- Consumes: `engine.Engine`, `engine.EngineStatus`
- Produces: `func NewHUD(engine *engine.Engine) *HUD`

- [ ] **Step 1: 实现 HUD 占位**

创建 `internal/ui/hud.go`：

```go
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
```

- [ ] **Step 2: 在 main.go 中启动 HUD**

修改 `main.go` 的 `run` 函数：

```go
	if cfg.UI.HUDEnabled {
		hud := ui.NewHUD(eng, log)
		if err := hud.Start(); err != nil {
			return fmt.Errorf("start hud: %w", err)
		}
	}
```

- [ ] **Step 3: 编译验证**

```bash
go build .
```

Expected: 通过

- [ ] **Step 4: Commit**

```bash
git add internal/ui/hud.go main.go
git commit -m "feat(ui): 添加 HUD 悬浮窗占位实现

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 11: 全量测试与收尾

**Files:**
- Modify: 无
- Test: 全部

- [ ] **Step 1: 运行全部测试**

```bash
go test ./...
```

Expected: 所有测试通过

- [ ] **Step 2: 编译 APK 构建验证**

根据 AutoGo 项目构建方式执行，例如：

```bash
# 假设 AutoGo 使用 gomobile 或自定义构建脚本
go build .
```

Expected: 无编译错误

- [ ] **Step 3: 更新 README（可选）**

如果项目有 README，添加核心模块说明。若无，跳过。

- [ ] **Step 4: 最终 Commit**

```bash
git commit --allow-empty -m "chore: 核心功能实现完成

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Self-Review

### Spec Coverage

| 设计文档章节 | 实现任务 |
|---|---|
| 结构化日志 | Task 2 |
| 配置中心 + 热重载 | Task 3 |
| 页面识别框架 | Task 5 |
| Adapters 隔离 AutoGo（Vision / Input / Device） | Task 4 + Task 8 |
| OCRClient 集成到 TaskCtx 与主流程 | Task 4（引用 ocrclient plan）+ Task 6 + Task 8 |
| Task 插件接口 | Task 6 |
| Engine 调度/状态机/Recovery/Watchdog | Task 7 |
| HUD + Web UI | Task 9 + Task 10 |
| main.go 入口 | Task 8 |

### Placeholder Scan

- 无 TBD/TODO 未解释项
- AutoGo API 名称标注为「需根据实际导出调整」，这是必要的，因为 AutoGo 私有 API 无法在本机完全验证
- `OCRClient` 的具体实现已交由 `docs/superpowers/plans/2026-07-04-ocr-client-implementation.md` 覆盖，本计划只负责集成注入
- 任务子流程未实现，符合用户「核心功能优先、子流程后续补充」的要求

### Type Consistency

- `Task` 接口在 Task 6 定义，所有任务实现遵循
- `EngineStatus` 在 Task 7 定义，Web API 使用同一类型
- `TaskCtx` 字段与 Adapters 接口一致：`Vision vision.Vision`、`OCR *vision.OCRClient`
- `Engine.New` 签名在 Task 7 定义，Task 8 main.go 与 Task 9 Web 测试使用同一参数顺序
- `Vision` 接口已简化为仅 `DetectMultiColors`，`OCR` 能力由 `OCRClient` 提供，避免接口职责重叠

---

## 执行方式

计划完成并保存到 `docs/superpowers/plans/2026-07-03-cookie-autogo-core-implementation.md`。

**两种执行方式：**

1. **Subagent-Driven（推荐）**：每个 Task 派发独立子代理，我逐个审查，快速迭代
2. **Inline Execution**：在本会话中批量执行 Task，按阶段检查点

请选择一种方式继续。
