# 冲呀！饼干人王国 AutoGo 生产级脚本设计

> 设计日期：2026-07-03  
> 目标游戏：冲呀！饼干人王国  
> 运行环境：Android 模拟器（APK 内运行）  
> 核心玩法：日常任务、资源采集、竞技场

---

## 1. 设计目标

构建一个可长期稳定运行、易于维护扩展、具备可视化配置能力的 AutoGo 游戏自动化脚本。

按优先级排序：

1. **稳定性**：7×24 无人值守运行，自动处理弹窗、卡死、网络异常、游戏更新提示。
2. **可观测性**：结构化日志、异常截图、实时状态查看。
3. **可配置性**：通过配置文件与 UI 灵活调整任务、调度、参数。
4. **可维护性**：模块化分层，新玩法以插件形式扩展。

---

## 2. 总体架构

```
┌─────────────────────────────────────────────┐
│                 APK 入口层                    │
│              main.go / app.go               │
└───────────────────┬─────────────────────────┘
                    ▼
┌─────────────────────────────────────────────┐
│              核心引擎 (engine)                │
│  ┌─────────┐ ┌─────────┐ ┌─────────────┐   │
│  │ 调度器   │ │ 状态机  │ │ 异常恢复/看门狗 │  │
│  │Scheduler│ │  State  │ │  Recovery   │   │
│  └─────────┘ └─────────┘ └─────────────┘   │
│  ┌─────────┐ ┌─────────┐                   │
│  │ 配置中心 │ │ 日志中心 │                   │
│  │ Config  │ │ Logger  │                   │
│  └─────────┘ └─────────┘                   │
└───────────────────┬─────────────────────────┘
                    ▼
┌─────────────────────────────────────────────┐
│              任务插件层 (tasks)               │
│  ┌─────────┐ ┌─────────┐ ┌─────────────┐   │
│  │ 日常任务 │ │ 资源采集 │ │   竞技场     │  │
│  │ Daily   │ │ Gather  │ │   Arena     │   │
│  └─────────┘ └─────────┘ └─────────────┘   │
│  ┌─────────┐                                 │
│  │ 更多玩法 │  ← 后续按统一接口扩展          │
│  └─────────┘                                 │
└───────────────────┬─────────────────────────┘
                    ▼
┌─────────────────────────────────────────────┐
│              能力适配层 (adapters)            │
│  图像识别(images)  OCR(dotocr/ppocr)          │
│  点击滑动(motion)   设备信息(device)          │
│  页面识别(pages)    工具函数(utils)           │
└─────────────────────────────────────────────┘
```

### 2.1 设计要点

- **Engine 作为唯一进程主循环**，负责任务编排、状态保存、异常兜底。
- **Task 接口统一**：每个玩法只需实现标准接口，新玩法以插件包形式注册。
- **Adapters 层隔离 AutoGo API**：业务代码不直接调用 `images.DetectsMultiColors`，便于单元测试与框架迁移。
- **配置、日志、页面识别器统一由 Engine 注入到 Task**，任务只关心玩法逻辑。

---

## 3. 核心组件

### 3.1 Engine

| 子模块 | 职责 |
|---|---|
| **Scheduler** | 维护任务队列与 cron 表达式；支持立即执行、定时执行、循环执行。 |
| **StateMachine** | 记录当前页面、当前任务、运行阶段；任务中断后可恢复。 |
| **Recovery** | 异常时自动回到安全页面（如王国首页）；连续失败 N 次后停止并记录。 |
| **ConfigCenter** | 加载 `/sdcard/AutoGo/config.toml`，支持热重载，向 Task 注入配置。 |
| **Logger** | 结构化日志，按日期切分，同时写入文件与 Android logcat。 |
| **Watchdog** | 监控任务卡死（无日志超过阈值），触发截图 + 重启任务。 |

### 3.2 Task 接口

所有任务插件必须实现以下接口：

```go
type Task interface {
    Name() string
    Init(ctx *TaskCtx) error
    Run() error
    Stop() error
    DefaultConfig() any
}
```

### 3.3 Tasks（任务插件）

| 任务 | 说明 |
|---|---|
| **Daily** | 日常任务自动化，具体子流程待补充。 |
| **Gather** | 资源采集自动化，具体子流程待补充。 |
| **Arena** | 竞技场自动化，具体子流程待补充。 |

### 3.4 Adapters

- `vision`：多点找色、找图、OCR 识别。
- `input`：点击、滑动、长按、按键。
- `pages`：页面状态机与页面识别。
- `device`：截图、分辨率、横竖屏、网络状态。

### 3.5 UI 层

- **HUD/ImGui 悬浮窗**：最小化状态球 + 展开面板（当前任务、启停按钮、最近日志）。
- **Web 面板**：基于 AutoGo `https` 模块提供 REST API + 静态页面，支持配置编辑、日志查看、手动触发任务。

---

## 4. 数据流与状态流转

### 4.1 启动流程

```
APK 启动
   │
   ▼
初始化 ConfigCenter ──► 读取 /sdcard/AutoGo/config.toml
   │                    失败则写入默认配置并退出
   ▼
初始化 Logger ──► 创建 /sdcard/AutoGo/logs/YYYY-MM-DD.log
   ▼
初始化 Engine ──► 加载所有 Task 插件
   ▼
启动 HUD 悬浮窗 + Web 服务
   ▼
进入主循环 ──► Scheduler 按配置决定执行任务
```

### 4.2 单次任务执行流

```
Scheduler 派发任务
        │
        ▼
   Task.Init(ctx)          // 注入配置、日志、页面识别器
        │
        ▼
   Task.Run()  ─────────► 内部调用 vision/input/pages
        │                      每步通过 StateMachine 更新状态
        │                      遇到异常抛给 Recovery
        ▼
   成功 ──► 写日志、更新状态、Scheduler 安排下一次
   失败 ──► Recovery 尝试回到安全页面 ──► 重试或标记失败
```

### 4.3 配置热重载流

```
用户修改 config.toml
        │
        ▼
   ConfigCenter 监听文件 mtime
        │
        ▼
   校验新配置 ──► 失败则回滚并记录错误
        │
        ▼
   通知正在运行的 Task（如有字段变更）
        │
        ▼
   Web 面板与 HUD 同步显示最新配置
```

### 4.4 Web API

| 接口 | 方法 | 说明 |
|---|---|---|
| `/api/status` | GET | 当前任务、状态、最后日志 |
| `/api/config` | GET | 当前配置 |
| `/api/config` | POST | 写入配置，触发校验与热重载 |
| `/api/tasks/:name` | POST | 手动触发指定任务 |
| `/api/tasks/:name/stop` | POST | 停止当前任务 |
| `/api/logs` | GET | 返回最近 N 条日志 |

### 4.5 页面状态机

统一维护页面状态，避免每个任务重复识别：

```go
type Page string

const (
    PageUnknown      Page = "unknown"
    PageKingdomHome  Page = "kingdom_home"
    PageBattle       Page = "battle"
    PageArena        Page = "arena"
    PageLoading      Page = "loading"
    // 后续补充
)
```

`PageDetector` 按配置间隔识别当前页面，任务通过 `ctx.CurrentPage()` 读取。

---

## 5. 异常处理与稳定性保障

### 5.1 异常分类

| 类型 | 示例 | 处理策略 |
|---|---|---|
| 可恢复异常 | 页面加载慢、识别失败一次 | 重试 3 次，间隔指数退避 |
| 页面异常 | 弹窗遮挡、网络错误提示 | Recovery 关闭弹窗/点击确认，再回首页 |
| 任务异常 | 任务执行步骤不匹配 | 记录失败截图，停止当前任务，不影响其他任务 |
| 致命异常 | AutoGo 崩溃、设备断开 | 捕获 panic，记录堆栈，停止所有任务 |

### 5.2 Recovery 机制

1. 截图保存到 `/sdcard/AutoGo/errors/任务名_时间.png`。
2. 尝试识别并关闭常见弹窗。
3. 尝试返回王国首页（安全页面）。
4. 返回是否恢复成功。

### 5.3 Watchdog

- 监控每个任务的最后活跃时间。
- 超过阈值（默认 60 秒无日志/无状态更新）判定为卡死。
- 触发：截图 → 停止任务 → Recovery 回首页 → 重新调度。

### 5.4 日志与截图保留

- 日志按天滚动，保留 7 天。
- 异常截图保留 30 天或按容量清理。

---

## 6. 配置与 UI

### 6.1 配置文件

路径：`/sdcard/AutoGo/config.toml`

```toml
[engine]
log_level = "info"
log_retention_days = 7
error_screenshot_retention_days = 30
watchdog_timeout_seconds = 60
recovery_max_retries = 3

[scheduler]
# 定时任务：cron 表达式
tasks = [
    { name = "daily", cron = "0 8 * * *" },
    { name = "gather", cron = "0 */2 * * *" },
    { name = "arena", cron = "0 12,20 * * *" },
]

# 启动后立即执行一次
run_on_start = ["daily"]

[daily]
enabled = true
# 具体子流程参数待补充

[gather]
enabled = true
# 具体子流程参数待补充

[arena]
enabled = true
# 具体子流程参数待补充

[ui]
hud_enabled = true
web_enabled = true
web_port = 8080
```

### 6.2 UI 功能

| 界面 | 功能 |
|---|---|
| HUD 悬浮窗 | 显示当前任务与状态；一键启停；最近日志 |
| Web 面板 | 查看完整状态、编辑配置、手动触发任务、查看日志、下载错误截图 |

### 6.3 运行目录

```
/sdcard/AutoGo/
├── config.toml
├── logs/
│   └── 2026-07-03.log
├── errors/
│   └── daily_20260703_143022.png
└── screenshots/       # debug 模式中间截图
```

---

## 7. 测试策略

### 7.1 单元测试

- Task 纯逻辑：传入 mock 的 `TaskCtx`。
- PageDetector：使用预截图样本断言识别结果。
- ConfigCenter：临时 TOML 文件 + 热重载验证。
- Recovery：mock vision/input，验证重试与回首页流程。

### 7.2 集成测试

- 在模拟器上运行「单任务模式」，验证完整流程。
- 使用调试配置：降低识别阈值、增加截图、延长超时。

### 7.3 截图样本回归测试

- 维护一套游戏截图样本（不同分辨率、不同界面状态）。
- 新改动的识别逻辑先在样本集上跑一遍，避免回归。

### 7.4 调试模式

配置项 `debug = true` 时：

- 每个识别步骤保存中间截图。
- 在截图上绘制识别区域。
- HUD 显示当前页面状态与下一步动作。
- Web 面板实时显示识别结果。

---

## 8. 扩展预留

以下能力不在首期实现，但架构预留扩展点：

- **反检测**：随机点击偏移、操作间隔抖动、模拟真人滑动轨迹。
- **多账号**：多开模拟器或多账号轮询调度。
- **远程通知**：企业微信 / 钉钉 / Server酱 Webhook（当前由日志与截图替代）。
- **云端配置**：配置远程拉取与版本管理。

---

## 9. 项目目录结构（建议）

```
shuaibin-cookie-autogo/
├── main.go
├── app.go
├── go.mod
├── go.sum
├── internal/
│   ├── engine/        # 调度器、状态机、Recovery、Watchdog
│   ├── config/        # 配置加载与热重载
│   ├── logger/        # 结构化日志
│   ├── pages/         # 页面状态与识别
│   └── ui/            # HUD + Web 服务
├── tasks/
│   ├── daily/
│   ├── gather/
│   └── arena/
├── adapters/
│   ├── vision/
│   ├── input/
│   ├── device/
│   └── utils/
├── pkg/               # 可复用公共库
├── docs/
│   └── superpowers/
│       └── specs/
│           └── 2026-07-03-cookie-autogo-design.md
└── tests/
    └── fixtures/      # 截图样本
```

---

## 10. 待补充项

- [ ] Daily 任务具体子流程与参数
- [ ] Gather 任务具体子流程与参数
- [ ] Arena 任务具体子流程与参数
- [ ] 完整 Page 枚举与识别规则
- [ ] 弹窗/异常页面识别与关闭规则
- [ ] 截图样本集

---

*本设计经用户确认后生成，后续实现前请先补充第 10 节待补充项。*
