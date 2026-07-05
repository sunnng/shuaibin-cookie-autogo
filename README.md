# 冲呀！饼干人王国 AutoGo 脚本

基于 [AutoGo](https://github.com/Dasongzi1366/AutoGo) 的《冲呀！饼干人王国》自动化脚本，采用「Engine + Task 插件 + Adapters」分层架构，目标是在 Android 模拟器/APK 内 7×24 小时稳定运行。

---

## 功能特性

- **核心引擎**：负责任务调度、状态机、异常恢复、看门狗监控
- **任务插件**：统一接口，便于扩展 Daily / Gather / Arena 等玩法
- **配置中心**：TOML 配置文件，支持热重载
- **结构化日志**：按天滚动，支持多级别输出
- **页面识别**：基于多点找色的页面检测框架
- **OCR 客户端**：包装 `ppocr`，支持超时轮询、自动点击、文本修正
- **Web 管理面板**：查看状态、手动触发任务
- **HUD 悬浮窗**：占位实现，后续接入 ImGui

---

## 技术栈

- Go 1.25.0
- AutoGo（本地 replace：`./AutoGo`）
- `pelletier/go-toml/v2`：TOML 配置
- `fsnotify`：配置热重载
- `robfig/cron/v3`：定时调度
- `log/slog`：结构化日志

---

## 快速开始

### 1. 环境要求

- Go 1.25+
- Android 模拟器或真机（APK 运行环境）
- `/sdcard/AutoGo/` 目录可写

### 2. 获取依赖

```bash
go mod tidy
```

### 3. 编译

```bash
go build .
```

### 4. 运行

APK 启动后会自动创建默认配置：

```toml
[engine]
log_level = "info"
log_retention_days = 7
error_screenshot_retention_days = 30
watchdog_timeout_seconds = 60
recovery_max_retries = 3

[scheduler]
tasks = [
    { name = "daily", cron = "0 8 * * *" },
    { name = "gather", cron = "0 */2 * * *" },
    { name = "arena", cron = "0 12,20 * * *" },
]
run_on_start = ["daily"]

[ui]
hud_enabled = true
web_enabled = true
web_port = 8080
```

---

## 项目结构

```
shuaibin-cookie-autogo/
├── main.go                          # 程序入口
├── app.go                           # 应用生命周期占位
├── go.mod / go.sum
├── internal/
│   ├── engine/                      # Engine、Scheduler、StateMachine、Recovery、Watchdog
│   ├── config/                      # TOML 配置加载与热重载
│   ├── logger/                      # 结构化日志接口与 slog 实现
│   ├── pages/                       # 页面类型与颜色识别检测器
│   ├── text/                        # 文本工具（如中文时长解析）
│   └── ui/                          # Web API + HUD
├── adapters/
│   ├── vision/                      # Vision 接口 + OCRClient
│   ├── input/                       # Input 接口
│   └── device/                      # Device 接口
├── tasks/
│   └── noop/                        # 示例任务
├── docs/
│   ├── adapters/vision.md           # 视觉适配层说明
│   └── superpowers/
│       ├── specs/                   # 设计文档
│       └── plans/                   # 实现计划
└── tests/
    └── fixtures/                    # 截图样本（待补充）
```

---

## 架构概览

```
┌─────────────────────────────────────────────┐
│              APK 入口层                       │
│              main.go / app.go               │
└───────────────────┬─────────────────────────┘
                    ▼
┌─────────────────────────────────────────────┐
│              核心引擎 (engine)                │
│  Scheduler │ StateMachine │ Recovery/Watchdog │
│  Config    │ Logger       │                  │
└───────────────────┬─────────────────────────┘
                    ▼
┌─────────────────────────────────────────────┐
│              任务插件层 (tasks)               │
│     Daily │ Gather │ Arena │ 更多玩法        │
└───────────────────┬─────────────────────────┘
                    ▼
┌─────────────────────────────────────────────┐
│              能力适配层 (adapters)            │
│   vision (多点找色/OCR) │ input │ device     │
└─────────────────────────────────────────────┘
```

---

## 添加新任务

实现 `app/internal/engine.Task` 接口：

```go
package mytask

import "app/internal/engine"

type MyTask struct {
    ctx *engine.TaskCtx
}

func New() *MyTask { return &MyTask{} }

func (t *MyTask) Name() string { return "mytask" }

func (t *MyTask) Init(ctx *engine.TaskCtx) error {
    t.ctx = ctx
    return nil
}

func (t *MyTask) Run() error {
    // 使用 t.ctx.Vision / t.ctx.OCR / t.ctx.Input / t.ctx.Pages
    return nil
}

func (t *MyTask) Stop() error { return nil }

func (t *MyTask) DefaultConfig() any {
    return map[string]any{"enabled": true}
}
```

然后在 `main.go` 中注册：

```go
eng := engine.New(cfg, log, []engine.Task{
    noop.New(),
    mytask.New(),
}, detector, vis, ocr, in, dev)
```

---

## 测试

```bash
# 运行全部测试
go test ./...

# 运行特定包测试
go test ./internal/engine/...
go test ./adapters/vision/...
```

---

## Web API

启动后可通过以下接口管理脚本：

| 接口 | 方法 | 说明 |
|---|---|---|
| `/api/status` | GET | 当前状态 |
| `/api/tasks/:name` | POST | 手动触发任务 |

---

## 运行目录

```
/sdcard/AutoGo/
├── config.toml
├── logs/
│   └── 2026-07-05.log
└── errors/
    └── daily_20260705_143022.png
```

---

## 文档索引

- [核心设计文档](docs/superpowers/specs/2026-07-03-cookie-autogo-design.md)
- [OCR Client 设计文档](docs/superpowers/specs/2026-07-04-ocr-client-design.md)
- [核心实现计划](docs/superpowers/plans/2026-07-03-cookie-autogo-core-implementation.md)
- [OCR Client 实现计划](docs/superpowers/plans/2026-07-04-ocr-client-implementation.md)
- [视觉适配层说明](docs/adapters/vision.md)
- [开发指引](docs/development.md)
- [AI 助手代码库文档](CLAUDE.md)

---

## 待补充项

- [ ] Daily / Gather / Arena 具体子流程
- [ ] 完整页面枚举与识别规则
- [ ] 弹窗/异常页面识别与关闭规则
- [ ] 截图样本集与回归测试
