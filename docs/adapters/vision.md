# adapters/vision 说明文档

`adapters/vision` 是项目与 AutoGo 视觉 SDK 之间的适配层，封装两类能力：

1. **多点找色**（`Vision`）— 判断屏幕颜色特征，用于页面识别
2. **OCR 文字识别**（`OCRClient`）— 读取屏幕文字，支持轮询等待与自动点击

---

## 目录结构

```
adapters/vision/
├── vision.go          # Vision 接口与 AutoGo 实现
├── mock.go            # MockVision，供测试注入
├── ocr_client.go      # OCRClient 核心实现
├── vision_test.go     # Vision / MockVision 测试
└── ocr_client_test.go # OCRClient 测试
```

---

## 架构概览

```
┌─────────────────────────────────────────────────────────┐
│  业务层                                                  │
│  main.go · internal/pages · 任务脚本                     │
└───────────────┬─────────────────────┬───────────────────┘
                │                     │
         Vision 接口            OCRClient
                │                     │
┌───────────────▼──────────┐  ┌───────▼───────────────────┐
│  vision.go (impl)        │  │  ocr_client.go            │
│  DetectMultiColors       │  │  OCR / WaitOCR / WaitClick│
└───────────────┬──────────┘  └───────┬───────────────────┘
                │                     │
         AutoGo/images          AutoGo/ppocr
         (多点找色)              (OCR 引擎)
                                      │
                               AutoGo/motion
                               (点击，通过 ClickHelper)
```

---

## 一、Vision — 多点找色

### 接口

```go
type Vision interface {
    DetectMultiColors(spec string, threshold float64, flag int) bool
}
```

| 参数 | 说明 |
|------|------|
| `spec` | 颜色规格字符串，格式由 AutoGo 定义（坐标 + 颜色 + 偏色） |
| `threshold` | 相似度阈值，如 `0.9` |
| `flag` | AutoGo 识别模式，`0` 为默认 |

### 创建实例

```go
import "app/adapters/vision"

v := vision.New() // 内部调用 AutoGo/images.DetectsMultiColors
matched := v.DetectMultiColors(spec, 0.9, 0)
```

### 测试 Mock

```go
mock := &vision.MockVision{
    DetectFunc: func(spec string, threshold float64, flag int) bool {
        return spec == "kingdom"
    },
}
```

### 与页面检测集成

`internal/pages/color_detector.go` 将颜色规则映射为页面检测器：

```go
detector := pages.NewColorDetector(vision.New(), []pages.ColorRule{
    pages.KingdomHomeRule,
})
currentPage := detector.Current() // 返回 PageKingdomHome 等
```

---

## 二、OCRClient — 文字识别

### 依赖关系

`OCRClient` 包装 `ppocr.Ppocr` 引擎，截图与识别由 `ppocr.Ocr()` 内部完成，无需外部注入截图接口。

构造签名：

```go
func NewOCRClient(ocr *ppocr.Ppocr, click ClickHelper) *OCRClient
```

| 参数 | 必填 | 说明 |
|------|------|------|
| `ocr` | 是 | `ppocr.New("v5")` 创建的引擎实例 |
| `click` | 否 | 点击实现；仅 `WaitClickOCR` 需要，可传 `nil` |

### 类型定义

#### OCRResult

```go
type OCRResult = ppocr.Result
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `X`, `Y` | `int` | 文字区域左上角坐标 |
| `Width`, `Height` | `int` | 区域宽高 |
| `Label` | `string` | 识别文字（经 TextFix 修正后） |
| `Score` | `float64` | 置信度 |
| `CenterX`, `CenterY` | `int` | 中心坐标，用于点击；为 0 时自动计算 |

#### ClickHelper

```go
type ClickHelper interface {
    Click(x, y int) error
}
```

可用 `ClickHelperFunc` 将普通函数转为接口：

```go
vision.ClickHelperFunc(func(x, y int) error {
    motion.Click(x, y, 0, 0)
    return nil
})
```

#### TextFixRule

```go
type TextFixRule func(string) string
```

识别完成后按注册顺序依次修正 `Label`，用于处理 OCR 常见误识别。

### 配置方法

| 方法 | 说明 | 默认值 |
|------|------|--------|
| `SetDisplayID(id int)` | 多屏设备的屏幕 ID | `0` |
| `AddTextFix(rules ...TextFixRule)` | 注册文本修正规则 | 无 |

`WaitOCR` / `WaitClickOCR` 的默认轮询参数：

- 超时：`30s`（传 `0` 时使用）
- 间隔：`200ms`（传 `0` 时使用）

### 核心方法

#### OCR — 单次识别

```go
results, err := client.OCR("301,143,613,197", "FFFFFF-101010")
```

| 参数 | 格式 | 说明 |
|------|------|------|
| `region` | `"x1,y1,x2,y2"` | 识别区域；可省略部分坐标（缺省为 0） |
| `colorStr` | `"主色-偏色"` | 文字颜色过滤；空字符串表示不过滤 |

**错误前缀：** `ocr:`

#### WaitOCR — 轮询等待

```go
result, err := client.WaitOCR("开始游戏", 10*time.Second, 200*time.Millisecond, "100,200,800,1200", "")
```

**匹配规则：**

- `targetText` 为空 → 返回第一次识别到的任意结果
- 精确匹配 → `Label == targetText`
- 模糊匹配 → `strings.Contains(Label, targetText)`

**行为：** 立即执行一次 OCR，未命中后按 `interval` 轮询，直到命中或 `timeout`。

**错误前缀：** `wait_ocr:`

#### WaitClickOCR — 等待并点击

```go
err := client.WaitClickOCR("确认", 0, 0, "0,0,1080,1920", "")
```

1. 调用 `WaitOCR` 找到目标文字
2. 计算点击坐标：优先 `CenterX/CenterY`，否则 `X + Width/2`, `Y + Height/2`
3. 调用 `clicker.Click(x, y)`

**错误前缀：** `wait_click_ocr:`（含 `"no clicker configured"` 当 click 为 nil 时）

---

## 三、快速开始

### 仅识别文字

```go
package main

import (
    "app/adapters/vision"
    "fmt"

    "github.com/Dasongzi1366/AutoGo/ppocr"
)

func main() {
    ocrEngine := ppocr.New("v5")
    defer ocrEngine.Close()

    client := vision.NewOCRClient(ocrEngine, nil)
    client.SetDisplayID(0)

    results, err := client.OCR("301,143,613,197", "")
    if err != nil {
        fmt.Println("识别失败:", err)
        return
    }

    for _, r := range results {
        fmt.Printf("文字: %s, 坐标: (%d,%d), 置信度: %.2f\n",
            r.Label, r.X, r.Y, r.Score)
    }
}
```

### 等待文字并点击

```go
client := vision.NewOCRClient(
    ppocr.New("v5"),
    vision.ClickHelperFunc(func(x, y int) error {
        motion.Click(x, y, 0, 0)
        return nil
    }),
)

client.AddTextFix(func(label string) string {
    return strings.ReplaceAll(label, "错别子", "错别字")
})

if err := client.WaitClickOCR("开始游戏", 0, 0, "100,200,800,1200", "FFFFFF-101010"); err != nil {
    log.Fatal(err)
}
```

### 页面识别（找色）

```go
detector := pages.NewColorDetector(vision.New(), []pages.ColorRule{
    pages.KingdomHomeRule,
})

switch detector.Current() {
case pages.PageKingdomHome:
    // 在王国首页
case pages.PageUnknown:
    // 未知页面
}
```

---

## 四、错误处理

所有公开方法使用带前缀的 `fmt.Errorf` 包装，便于定位阶段：

| 前缀 | 来源 |
|------|------|
| `ocr:` | `OCR()` — 引擎为空、区域解析失败 |
| `wait_ocr:` | `WaitOCR()` — 轮询超时或 OCR 失败 |
| `wait_click_ocr:` | `WaitClickOCR()` — 等待失败、未配置 clicker、点击失败 |

---

## 五、测试

`ocrCall` 是内部测试接缝，`WaitOCR` 轮询逻辑可在不依赖真实设备的情况下测试：

```go
client := vision.NewOCRClient(nil, nil)
client.ocrCall = func(region, colorStr string) ([]vision.OCRResult, error) {
    return []vision.OCRResult{{Label: "开始游戏"}}, nil
}
```

运行测试：

```bash
go test ./adapters/vision/...
```

---

## 六、设计说明

### 为何没有 ScreenCapturer？

早期设计预留了截图接口，计划走 `Capture → OcrFromImage` 路径。当前实现直接调用 `ppocr.Ocr()`（内部自行截屏），该接口未被使用，已从 API 中移除。

### Vision 与 OCRClient 的分工

| 能力 | 组件 | 典型场景 |
|------|------|----------|
| 颜色匹配 | `Vision` | 判断当前页面（加载中、首页、战斗中等） |
| 文字读取 | `OCRClient.OCR` | 读取数值、标题、按钮文字 |
| 等待 UI | `OCRClient.WaitOCR` | 等待加载完成、弹窗出现 |
| 自动操作 | `OCRClient.WaitClickOCR` | 点击「确认」「开始」等按钮 |

两者可组合使用：先用 `Vision` 确认页面，再用 `OCRClient` 读取或点击目标元素。
