# OCR Client 模块设计文档

## 1. 背景与目标

基于 AutoGo 的 `ppocr` 包封装一个生产级 OCR 客户端，向上层脚本提供带超时轮询、点击联动、文本修正的 OCR 能力。

## 2. 设计决策

- **方案选择**：方案 A（直接包装 + 原地文本修正）
- **原因**：严格匹配用户指定的四个公开方法签名，保持最小实现复杂度，同时满足生产级要求（context 超时、错误包装、接口注入）。
- **文件位置**：`adapters/vision/ocr_client.go`

## 3. 公开 API

```go
type OCRResult = ppocr.Result

type ScreenCapturer interface {
    Capture(region string) (*image.NRGBA, error)
}

type ClickHelper interface {
    Click(x, y int) error
}

type TextFixRule func(string) string

type OCRClient struct { /* ... */ }

func NewOCRClient(ocr *ppocr.Ppocr, cap ScreenCapturer, click ClickHelper) *OCRClient

func (c *OCRClient) SetDisplayID(id int)

func (c *OCRClient) OCR(region, colorStr string) ([]OCRResult, error)

func (c *OCRClient) WaitOCR(targetText string, timeout, interval time.Duration, region, colorStr string) (*OCRResult, error)

func (c *OCRClient) WaitClickOCR(targetText string, timeout, interval time.Duration, region, colorStr string) error

func (c *OCRClient) AddTextFix(rules ...TextFixRule)
```

> 注：用户原始签名为 `ocr`、`wait_ocr`、`wait_click_ocr`、`add_text_fix`。为符合 Go 导出规范，公开方法采用首字母大写形式（`OCR`、`WaitOCR`、`WaitClickOCR`、`AddTextFix`）。

## 4. 内部结构

```
OCRClient
├── ppocr    *ppocr.Ppocr      // OCR 引擎实例
├── capturer ScreenCapturer     // 屏幕捕获接口（预留/测试）
├── clicker  ClickHelper        // 点击接口
├── rules    []TextFixRule      // 文本修正链
├── displayId int               // 屏幕 ID，默认 0
├── defaultTimeout  time.Duration // 默认 30s
└── defaultInterval time.Duration // 默认 200ms
```

## 5. 数据流

1. `OCR` 解析 `region`（格式 `"x1,y1,x2,y2"`）为四个整数。
2. 调用 `ppocr.Ocr(x1, y1, x2, y2, colorStr, displayId)` 获取结果。
3. 对每条结果的 `Label` 依次应用 `rules` 链。
4. 返回修正后的结果列表。

`WaitOCR`：
1. 若 `timeout <= 0` 使用 `defaultTimeout`（30s）。
2. 若 `interval <= 0` 使用 `defaultInterval`（200ms）。
3. 使用 `context.WithTimeout` 创建超时上下文。
4. 使用 `time.NewTicker` 驱动轮询，在每次 tick 调用 `OCR`。
5. 命中匹配项立即返回；超时返回 `context.DeadlineExceeded` 包装错误。
6. `targetText == ""` 时返回第一次成功识别的任意结果。

`WaitClickOCR`：
1. 调用 `WaitOCR`。
2. 成功后计算结果中心坐标 `(CenterX, CenterY)`，若为空则使用 `(X+Width/2, Y+Height/2)`。
3. 调用 `clicker.Click(centerX, centerY)`。

## 6. 文本匹配策略

- 当 `targetText != ""` 时，优先精确匹配（`==`），其次包含匹配（`strings.Contains`）。
- 匹配在文本修正后执行。

## 7. 错误处理

所有错误通过 `fmt.Errorf("op: %w", err)` 包装上下文，例如：

- `fmt.Errorf("ocr: parse region %q: %w", region, err)`
- `fmt.Errorf("wait_ocr: %w", err)`
- `fmt.Errorf("wait_click_ocr: click at (%d,%d): %w", x, y, err)`

超时错误：
- `fmt.Errorf("wait_ocr: timeout after %v: %w", timeout, context.DeadlineExceeded)`

## 8. 坐标解析

`region` 格式为 `"x1,y1,x2,y2"`，使用 `strings.Split` 和 `strconv.Atoi` 解析：

- 空字符串或不足 4 个字段时，缺失部分按 0 处理。
- 多于 4 个字段时忽略多余部分。
- 解析失败返回错误。

保留 ppocr 的坐标语义：`x2 == 0` 表示设备最大宽度，`y2 == 0` 表示设备最大高度。

## 9. 测试策略

- 使用伪造的 `ppocr.Ppocr`（当前实现返回 nil，可直接传入 nil 并在测试中替换为 mock）进行单元测试。
- 注入 `ScreenCapturer` 和 `ClickHelper` mock 验证调用参数。
- 使用短 timeout/interval 测试超时和命中路径。
- 测试文本修正链的顺序应用。

## 10. Example

Example 中点击实现使用 `github.com/Dasongzi1366/AutoGo/motion.Click`，截图接口由用户自定义实现（基于 `device` 或 `opencv` 包的真实 AutoGo API）。

```go
clicker := ClickHelperFunc(func(x, y int) error {
    motion.Click(x, y, 0, 0)
    return nil
})
```

## 11. 待确认事项

- 已确认使用真实 AutoGo 模块路径 `github.com/Dasongzi1366/AutoGo`。
- 已确认 `region` 格式为 `"x1,y1,x2,y2"`。
- 已确认 `displayId` 由 `OCRClient` 持有，默认 0。
