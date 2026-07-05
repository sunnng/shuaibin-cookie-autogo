# CLAUDE.md — 冲呀！饼干人王国 AutoGo 脚本

本文件面向 AI 助手和后续开发者，概括代码库结构、关键约定与常见任务。

---

## 1. 项目概述

- **模块名**：`app`
- **Go 版本**：1.25.0
- **运行环境**：Android 模拟器 / APK 内运行
- **核心目标**：稳定自动化运行《冲呀！饼干人王国》日常、采集、竞技场等玩法
- **架构**：Engine + Task 插件 + Adapters 分层

---

## 2. 目录约定

```
├── main.go              # 初始化所有组件并启动 Engine，随后阻塞主协程
├── app.go               # 应用生命周期占位文件
├── internal/            # 仅本项目使用的内部包
│   ├── engine/          # Engine、Scheduler、StateMachine、Recovery、Watchdog
│   ├── config/          # TOML 配置结构与 Loader
│   ├── logger/          # Logger 接口与 slog 实现
│   ├── pages/           # Page 类型与 Detector
│   ├── text/            # 文本处理工具
│   └── ui/              # WebServer、HUD
├── adapters/            # 外部 SDK 适配层，全部通过接口隔离
│   ├── vision/          # Vision 接口 + OCRClient
│   ├── input/           # Input 接口
│   └── device/          # Device 接口
├── tasks/               # 任务插件包
│   └── noop/            # 示例任务
├── docs/                # 设计文档、实现计划、开发指引
└── tests/fixtures/      # 截图样本（待补充）
```

---

## 3. 关键接口

### Task 插件接口

```go
type Task interface {
    Name() string
    Init(ctx *TaskCtx) error
    Run() error
    Stop() error
    DefaultConfig() any
}
```

### TaskCtx

```go
type TaskCtx struct {
    Logger logger.Logger
    Vision vision.Vision          // 多点找色
    OCR    *vision.OCRClient      // OCR 文字识别
    Input  input.Input            // 点击、滑动、返回
    Device device.Device          // 截图、分辨率
    Pages  pages.Detector         // 当前页面识别
    Config *config.Config         // 完整配置
}
```

### 适配器接口

```go
// vision.Vision
type Vision interface {
    DetectMultiColors(spec string, threshold float64, flag int) bool
}

// input.Input
type Input interface {
    Click(x, y int)
    Swipe(x1, y1, x2, y2 int, durationMs int)
    Back()
}

// device.Device
type Device interface {
    Screenshot() ([]byte, error)
    Width() int
    Height() int
}
```

---

## 4. 常见任务

### 4.1 添加新任务插件

1. 在 `tasks/<name>/` 下创建 `<name>.go` 和 `<name>_test.go`
2. 实现 `engine.Task` 接口
3. 在 `main.go` 的 `engine.New(...)` 调用中加入该任务
4. 在 `config.toml` 的 `[scheduler]` 中配置 cron / run_on_start
5. 提交

### 4.2 添加新页面识别规则

1. 在 `internal/pages/` 下创建 `<page>.go`
2. 定义 `ColorRule` 变量：

```go
var SomePageRule = ColorRule{
    Page:      PageSomePage,
    Spec:      "x1,y1,color1-offset,...",
    Threshold: 0.9,
    Flag:      0,
}
```

3. 在 `main.go` 的 `pages.NewColorDetector` 规则列表中加入该规则

### 4.3 使用 OCR

```go
results, err := ctx.OCR.OCR("100,200,800,1200", "FFFFFF-101010")
if err != nil { return err }
for _, r := range results {
    if strings.Contains(r.Label, "开始游戏") {
        // ...
    }
}
```

### 4.4 等待文字并点击

```go
err := ctx.OCR.WaitClickOCR("确认", 10*time.Second, 200*time.Millisecond, "0,0,1080,1920", "")
```

注意：`WaitClickOCR` 需要 `OCRClient` 构造时传入 `ClickHelper`。当前 `main.go` 已使用 `Input` 适配器作为 click helper。

---

## 5. 配置与日志

- **配置文件**：`/sdcard/AutoGo/config.toml`
- **日志文件**：`/sdcard/AutoGo/logs/YYYY-MM-DD.log`
- **错误截图**：`/sdcard/AutoGo/errors/任务名_时间.png`

首次启动时若配置文件不存在，`config.Loader` 会自动写入默认配置。

---

## 6. 测试约定

- 所有依赖 AutoGo 的包必须提供 mock 实现
- 单元测试优先使用 mock，不依赖真实设备
- 运行命令：`go test ./...`
- 新增任务需包含至少一个 happy-path 测试

---

## 7. Git 约定

- 频繁提交，每个 Task 一个提交
- 提交信息格式：`feat(scope): 描述` / `fix(scope): 描述` / `chore: 描述`
- 提交末尾添加：
  ```
  Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>
  ```

---

## 8. 已知限制

- `Recovery.Recover` 当前简化为连续按 Back，不验证是否回到目标页面
- `Watchdog` 只能记录卡死状态，无法中断同步执行的 `task.Run()`
- `Engine.loop` 使用非阻塞 `scheduler.Next()`，存在忙等待
- `device.Screenshot()` 当前为占位实现，返回 `nil, nil`
- HUD 为占位实现，未接入 ImGui

---

## 9. 文档索引

- [README](README.md)
- [开发指引](docs/development.md)
- [核心设计](docs/superpowers/specs/2026-07-03-cookie-autogo-design.md)
- [OCR Client 设计](docs/superpowers/specs/2026-07-04-ocr-client-design.md)
- [视觉适配层](docs/adapters/vision.md)
