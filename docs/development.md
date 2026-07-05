# 开发指引

本文件介绍如何参与开发、调试和扩展本项目。

---

## 环境准备

### 1. 安装 Go

需要 Go 1.25.0+。验证：

```bash
go version
```

### 2. 获取源码

```bash
git clone https://github.com/sunnng/shuaibin-cookie-autogo.git
cd shuaibin-cookie-autogo
```

### 3. 安装依赖

```bash
go mod tidy
```

`AutoGo` 通过本地 `replace` 指向 `./AutoGo` 目录，请确保该目录存在。

---

## 项目构建

### 本地编译验证

```bash
go build .
```

### 运行测试

```bash
# 全部测试
go test ./...

# 特定包
go test ./internal/engine/...
go test ./adapters/vision/...
```

### APK 构建

AutoGo 项目通常使用 gomobile 或项目自定义构建脚本。具体命令请参考 AutoGo 官方文档或项目构建脚本。

---

## 代码规范

### 包组织

- `internal/`：仅本项目内部使用，不对外暴露
- `adapters/`：外部 SDK 适配层，通过接口隔离
- `tasks/`：任务插件，每个玩法一个子包
- `docs/`：设计文档、计划、开发指引

### 命名约定

- 接口名：`Logger`、`Vision`、`Input`、`Device`
- Mock 实现：`MockVision`、`MockInput`、`MockDevice`
- 接口方法使用动词或动作短语：`DetectMultiColors`、`Click`、`Screenshot`
- 任务包名使用小写英文：`daily`、`gather`、`arena`

### 错误处理

- 使用 `fmt.Errorf("op: %w", err)` 包装上下文
- 公开方法错误前缀统一：
  - `ocr:` — `OCRClient.OCR`
  - `wait_ocr:` — `OCRClient.WaitOCR`
  - `wait_click_ocr:` — `OCRClient.WaitClickOCR`

### 测试规范

- 依赖 AutoGo 的代码必须通过 mock 测试
- 测试文件与实现文件同包或 `_test` 包
- 优先使用表驱动测试和子测试

---

## 调试技巧

### 1. 降低识别阈值

在页面规则或 OCR 调用中临时降低 `threshold`：

```go
pages.KingdomHomeRule.Threshold = 0.7
```

### 2. 保存中间截图

在 `device.Device` 实现中补充截图逻辑后，可在 Task 中保存调试截图：

```go
data, _ := ctx.Device.Screenshot()
os.WriteFile("/sdcard/AutoGo/debug.png", data, 0644)
```

### 3. 提高日志级别

修改 `config.toml`：

```toml
[engine]
log_level = "debug"
```

### 4. Web 面板调试

启动后访问 `http://设备IP:8080/api/status` 查看当前状态。

---

## 扩展任务插件

### 步骤示例：添加 `daily` 任务

1. 创建目录和文件：

```bash
mkdir -p tasks/daily
touch tasks/daily/daily.go tasks/daily/daily_test.go
```

2. 实现任务：

```go
package daily

import "app/internal/engine"

type DailyTask struct {
    ctx *engine.TaskCtx
}

func New() *DailyTask { return &DailyTask{} }

func (t *DailyTask) Name() string { return "daily" }

func (t *DailyTask) Init(ctx *engine.TaskCtx) error {
    t.ctx = ctx
    return nil
}

func (t *DailyTask) Run() error {
    t.ctx.Logger.Info("daily task running")
    // 具体玩法逻辑
    return nil
}

func (t *DailyTask) Stop() error { return nil }

func (t *DailyTask) DefaultConfig() any {
    return map[string]any{"enabled": true}
}
```

3. 注册任务：

在 `main.go` 中：

```go
import "app/tasks/daily"

eng := engine.New(cfg, log, []engine.Task{
    noop.New(),
    daily.New(),
}, detector, vis, ocr, in, dev)
```

4. 配置调度：

```toml
[scheduler]
tasks = [
    { name = "daily", cron = "0 8 * * *" },
]
run_on_start = ["daily"]
```

5. 编写测试并提交。

---

## 提交规范

```bash
git add .
git commit -m "feat(daily): 添加日常任务骨架

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## 常见问题

### Q: 编译提示 AutoGo 包找不到？

确保 `go.mod` 中有：

```
replace github.com/Dasongzi1366/AutoGo => ./AutoGo
```

且 `./AutoGo` 目录存在。

### Q: 配置文件不生效？

检查 `/sdcard/AutoGo/config.toml` 是否存在且可读写。首次运行会自动生成默认配置。

### Q: 测试依赖真实设备？

不应该。所有依赖 AutoGo 的包都提供 mock 实现。如果测试需要真实设备，请检查是否误用了真实适配器。

---

## 相关文档

- [README](../README.md)
- [CLAUDE.md](../CLAUDE.md)
- [核心设计](superpowers/specs/2026-07-03-cookie-autogo-design.md)
- [OCR Client 设计](superpowers/specs/2026-07-04-ocr-client-design.md)
- [视觉适配层](../adapters/vision.md)
