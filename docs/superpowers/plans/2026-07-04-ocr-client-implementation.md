# OCR Client 模块实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在 `adapters/vision/ocr_client.go` 中实现基于 AutoGo `ppocr` 的生产级 OCR 客户端，提供 OCR、超时轮询、点击联动和文本修正功能。

**Architecture:** 通过 `OCRClient` 包装 `ppocr.Ppocr`，注入 `ScreenCapturer`、`ClickHelper` 接口；使用 `context.WithTimeout` + `time.Ticker` 实现轮询等待；维护 `TextFixRule` 链在每次识别后修正 `Label`。

**Tech Stack:** Go 1.25, `github.com/Dasongzi1366/AutoGo/ppocr`, `github.com/Dasongzi1366/AutoGo/motion`（示例）

## Global Constraints

- 文件位置：`adapters/vision/ocr_client.go`
- 导入路径使用真实 AutoGo 模块：`github.com/Dasongzi1366/AutoGo/ppocr`、`github.com/Dasongzi1366/AutoGo/motion`
- `region` 格式：`"x1,y1,x2,y2"`，缺失坐标按 0 处理
- 默认超时 30s，默认轮询间隔 200ms
- 错误统一使用 `fmt.Errorf("op: %w", err)` 包装上下文
- 公开方法必须大写导出（Go 导出规则）

---

## 文件结构

- **Create:** `adapters/vision/ocr_client.go` — OCR 客户端实现与 Example
- **Create:** `adapters/vision/ocr_client_test.go` — 单元测试

---

## Task 1: 实现 OCRClient 核心类型与 OCR 方法

**Files:**
- Create: `adapters/vision/ocr_client.go`
- Test: `adapters/vision/ocr_client_test.go`

**Interfaces:**
- Consumes: `*ppocr.Ppocr` 的 `Ocr(x1, y1, x2, y2 int, colorStr string, displayId int) []ppocr.Result`
- Produces:
  - `type OCRResult = ppocr.Result`
  - `type ScreenCapturer interface { Capture(region string) (*image.NRGBA, error) }`
  - `type ClickHelper interface { Click(x, y int) error }`
  - `type TextFixRule func(string) string`
  - `type OCRClient struct { ... }`（私有字段 `ppocr *ppocr.Ppocr`）
  - `func NewOCRClient(ocr *ppocr.Ppocr, cap ScreenCapturer, click ClickHelper) *OCRClient`
  - `func (c *OCRClient) SetDisplayID(id int)`
  - `func (c *OCRClient) AddTextFix(rules ...TextFixRule)`
  - `func (c *OCRClient) OCR(region, colorStr string) ([]OCRResult, error)`
  - 内部辅助 `func (c *OCRClient) applyFixes(label string) string`
  - 内部辅助 `func parseRegion(region string) (x1, y1, x2, y2 int, err error)`

- [ ] **Step 1: 编写失败测试 `TestParseRegion`、`TestOCR_InvalidRegion`、`TestOCR_NilEngine`、`TestAddTextFixAndApplyFixes`**

```go
package vision

import (
	"testing"
	"time"
)

func TestParseRegion(t *testing.T) {
	cases := []struct {
		in       string
		wantX1   int
		wantY1   int
		wantX2   int
		wantY2   int
		wantErr  bool
	}{
		{"100,200,300,400", 100, 200, 300, 400, false},
		{"100,200", 100, 200, 0, 0, false},
		{"", 0, 0, 0, 0, false},
		{"a,200,300,400", 0, 0, 0, 0, true},
	}
	for _, tc := range cases {
		x1, y1, x2, y2, err := parseRegion(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("parseRegion(%q) expected error", tc.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseRegion(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if x1 != tc.wantX1 || y1 != tc.wantY1 || x2 != tc.wantX2 || y2 != tc.wantY2 {
			t.Errorf("parseRegion(%q) = %d,%d,%d,%d, want %d,%d,%d,%d",
				tc.in, x1, y1, x2, y2, tc.wantX1, tc.wantY1, tc.wantX2, tc.wantY2)
		}
	}
}

func TestOCR_InvalidRegion(t *testing.T) {
	client := NewOCRClient(nil, nil, nil)
	_, err := client.OCR("abc,def", "")
	if err == nil {
		t.Fatal("expected error for invalid region")
	}
	if !contains(err.Error(), "ocr:") {
		t.Errorf("expected error to contain ocr:, got %v", err)
	}
}

func TestOCR_NilEngine(t *testing.T) {
	client := NewOCRClient(nil, nil, nil)
	_, err := client.OCR("0,0,100,100", "")
	if err == nil {
		t.Fatal("expected error for nil engine")
	}
	if !contains(err.Error(), "ocr:") {
		t.Errorf("expected error to contain ocr:, got %v", err)
	}
}

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

func TestAddTextFixAndApplyFixes(t *testing.T) {
	client := NewOCRClient(nil, nil, nil)
	client.AddTextFix(func(s string) string {
		return strings.ReplaceAll(s, "错别子", "错别字")
	})
	client.AddTextFix(func(s string) string {
		return strings.ReplaceAll(s, " ", "")
	})

	got := client.applyFixes(" 错别子 ")
	if got != "错别字" {
		t.Errorf("applyFixes = %q, want 错别字", got)
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./adapters/vision -run 'TestParseRegion|TestOCR_|TestAddTextFix' -v`
Expected: FAIL — `NewOCRClient` / `OCR` / `parseRegion` / `applyFixes` 未定义

- [ ] **Step 3: 实现 `ocr_client.go` 的类型与 OCR 方法**

```go
package vision

import (
	"fmt"
	"image"
	"strconv"
	"strings"
	"time"

	"github.com/Dasongzi1366/AutoGo/ppocr"
)

// OCRResult 是 ppocr.Result 的别名，包含完整坐标和置信度。
type OCRResult = ppocr.Result

// ScreenCapturer 屏幕捕获接口。
type ScreenCapturer interface {
	Capture(region string) (*image.NRGBA, error)
}

// ClickHelper 点击接口。
type ClickHelper interface {
	Click(x, y int) error
}

// TextFixRule 文本修正规则，接收原始 Label 返回修正后的 Label。
type TextFixRule func(string) string

// OCRClient 基于 ppocr 的 OCR 客户端。
type OCRClient struct {
	ppocr           *ppocr.Ppocr
	capturer        ScreenCapturer
	clicker         ClickHelper
	rules           []TextFixRule
	displayId       int
	defaultTimeout  time.Duration
	defaultInterval time.Duration
}

// NewOCRClient 创建一个新的 OCRClient 实例。
func NewOCRClient(ocr *ppocr.Ppocr, cap ScreenCapturer, click ClickHelper) *OCRClient {
	return &OCRClient{
		ppocr:           ocr,
		capturer:        cap,
		clicker:         click,
		displayId:       0,
		defaultTimeout:  30 * time.Second,
		defaultInterval: 200 * time.Millisecond,
	}
}

// SetDisplayID 设置屏幕 ID。
func (c *OCRClient) SetDisplayID(id int) {
	c.displayId = id
}

// AddTextFix 注册文本修正规则，后续识别结果会按注册顺序应用。
func (c *OCRClient) AddTextFix(rules ...TextFixRule) {
	c.rules = append(c.rules, rules...)
}

func (c *OCRClient) applyFixes(label string) string {
	for _, rule := range c.rules {
		label = rule(label)
	}
	return label
}

// OCR 对指定区域执行 OCR 识别并返回修正后的结果列表。
// region 格式为 "x1,y1,x2,y2"；colorStr 例如 "FFFFFF-101010"。
func (c *OCRClient) OCR(region, colorStr string) ([]OCRResult, error) {
	if c.ppocr == nil {
		return nil, fmt.Errorf("ocr: ppocr engine is nil")
	}

	x1, y1, x2, y2, err := parseRegion(region)
	if err != nil {
		return nil, fmt.Errorf("ocr: parse region %q: %w", region, err)
	}

	raw := c.ppocr.Ocr(x1, y1, x2, y2, colorStr, c.displayId)
	results := make([]OCRResult, len(raw))
	for i, r := range raw {
		r.Label = c.applyFixes(r.Label)
		results[i] = r
	}
	return results, nil
}

func parseRegion(region string) (x1, y1, x2, y2 int, err error) {
	parts := strings.Split(region, ",")
	vals := [4]*int{&x1, &y1, &x2, &y2}
	for i := 0; i < 4; i++ {
		if i < len(parts) && strings.TrimSpace(parts[i]) != "" {
			v, parseErr := strconv.Atoi(strings.TrimSpace(parts[i]))
			if parseErr != nil {
				return 0, 0, 0, 0, fmt.Errorf("invalid coordinate at index %d: %w", i, parseErr)
			}
			*vals[i] = v
		}
	}
	return x1, y1, x2, y2, nil
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./adapters/vision -run 'TestParseRegion|TestOCR_|TestAddTextFix' -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add adapters/vision/ocr_client.go adapters/vision/ocr_client_test.go
git commit -m "feat(ocr): implement OCRClient core and OCR method

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 2: 实现 WaitOCR 与 WaitClickOCR

**Files:**
- Modify: `adapters/vision/ocr_client.go`
- Test: `adapters/vision/ocr_client_test.go`

**Interfaces:**
- Consumes: `OCR` 方法
- Produces:
  - `func (c *OCRClient) WaitOCR(targetText string, timeout, interval time.Duration, region, colorStr string) (*OCRResult, error)`
  - `func (c *OCRClient) WaitClickOCR(targetText string, timeout, interval time.Duration, region, colorStr string) error`

- [ ] **Step 1: 编写失败测试 `TestWaitOCR_Timeout`、`TestWaitOCR_HitPath`、`TestWaitClickOCR_NilClicker`**

```go
import (
	"context"
)

// ocrCall 是 WaitOCR 内部使用的测试接缝，生产环境指向 c.OCR。
var ocrCall = func(c *OCRClient, region, colorStr string) ([]OCRResult, error) {
	return c.OCR(region, colorStr)
}

func TestWaitOCR_Timeout(t *testing.T) {
	client := NewOCRClient(nil, nil, nil)
	_, err := client.WaitOCR("不存在", 80*time.Millisecond, 30*time.Millisecond, "0,0,100,100", "")
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !strings.Contains(err.Error(), "wait_ocr") {
		t.Errorf("expected error to contain wait_ocr, got %v", err)
	}
}

func TestWaitOCR_HitPath(t *testing.T) {
	client := NewOCRClient(nil, nil, nil)
	client.AddTextFix(func(s string) string { return s })

	// 替换测试接缝，让第一次调用即命中
	ocrCall = func(c *OCRClient, region, colorStr string) ([]OCRResult, error) {
		return []OCRResult{{Label: "开始游戏"}}, nil
	}
	defer func() {
		ocrCall = func(c *OCRClient, region, colorStr string) ([]OCRResult, error) {
			return c.OCR(region, colorStr)
		}
	}()

	result, err := client.WaitOCR("开始游戏", 500*time.Millisecond, 50*time.Millisecond, "0,0,100,100", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil || result.Label != "开始游戏" {
		t.Fatalf("expected result with label 开始游戏, got %v", result)
	}
}

func TestWaitClickOCR_NilClicker(t *testing.T) {
	client := NewOCRClient(nil, nil, nil)
	ocrCall = func(c *OCRClient, region, colorStr string) ([]OCRResult, error) {
		return []OCRResult{{X: 10, Y: 20, Width: 30, Height: 40, Label: "开始游戏"}}, nil
	}
	defer func() {
		ocrCall = func(c *OCRClient, region, colorStr string) ([]OCRResult, error) {
			return c.OCR(region, colorStr)
		}
	}()

	err := client.WaitClickOCR("开始游戏", 500*time.Millisecond, 50*time.Millisecond, "0,0,100,100", "")
	if err == nil {
		t.Fatal("expected error for nil clicker")
	}
	if !strings.Contains(err.Error(), "wait_click_ocr") {
		t.Errorf("expected error to contain wait_click_ocr, got %v", err)
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./adapters/vision -run TestWait -v`
Expected: FAIL — `WaitOCR` / `WaitClickOCR` / `ocrCall` 未定义

- [ ] **Step 3: 实现 WaitOCR 与 WaitClickOCR**

在 `ocr_client.go` 中新增：

```go
import (
	"context"
)

// WaitOCR 轮询指定区域，直到找到 targetText 或超时。
// targetText 为空时返回第一次成功识别的结果。
func (c *OCRClient) WaitOCR(targetText string, timeout, interval time.Duration, region, colorStr string) (*OCRResult, error) {
	if timeout <= 0 {
		timeout = c.defaultTimeout
	}
	if interval <= 0 {
		interval = c.defaultInterval
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// 立即执行一次，避免首次等待 interval
	if result, ok := c.tryMatch(ctx, targetText, region, colorStr); ok {
		return result, nil
	}

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("wait_ocr: timeout after %v: %w", timeout, ctx.Err())
		case <-ticker.C:
			if result, ok := c.tryMatch(ctx, targetText, region, colorStr); ok {
				return result, nil
			}
		}
	}
}

func (c *OCRClient) tryMatch(ctx context.Context, targetText, region, colorStr string) (*OCRResult, bool) {
	results, err := ocrCall(c, region, colorStr)
	if err != nil {
		return nil, false
	}
	for i := range results {
		if targetText == "" || results[i].Label == targetText || strings.Contains(results[i].Label, targetText) {
			return &results[i], true
		}
	}
	return nil, false
}

// WaitClickOCR 调用 WaitOCR，找到目标后点击结果中心坐标。
func (c *OCRClient) WaitClickOCR(targetText string, timeout, interval time.Duration, region, colorStr string) error {
	result, err := c.WaitOCR(targetText, timeout, interval, region, colorStr)
	if err != nil {
		return fmt.Errorf("wait_click_ocr: %w", err)
	}

	x, y := result.CenterX, result.CenterY
	if x == 0 && y == 0 {
		x = result.X + result.Width/2
		y = result.Y + result.Height/2
	}

	if c.clicker == nil {
		return fmt.Errorf("wait_click_ocr: no clicker configured")
	}
	if err := c.clicker.Click(x, y); err != nil {
		return fmt.Errorf("wait_click_ocr: click at (%d,%d): %w", x, y, err)
	}
	return nil
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./adapters/vision -run TestWait -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add adapters/vision/ocr_client.go adapters/vision/ocr_client_test.go
git commit -m "feat(ocr): implement WaitOCR and WaitClickOCR

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 3: 添加 Example 与辅助类型

**Files:**
- Modify: `adapters/vision/ocr_client.go`

**Interfaces:**
- Consumes: `OCRClient`, `ClickHelper`
- Produces:
  - `type ClickHelperFunc func(int, int) error`
  - `ExampleOCRClient` 函数

- [ ] **Step 1: 在 `ocr_client.go` 末尾添加 Example 与 ClickHelperFunc**

```go
// ClickHelperFunc 允许将普通函数用作 ClickHelper。
type ClickHelperFunc func(x, y int) error

// Click 实现 ClickHelper 接口。
func (f ClickHelperFunc) Click(x, y int) error {
	return f(x, y)
}

// ExampleOCRClient 展示如何初始化并使用 OCRClient。
func ExampleOCRClient() {
	ocrEngine := ppocr.New("v5")
	defer ocrEngine.Close()

	client := NewOCRClient(
		ocrEngine,
		nil, // 截图接口由具体项目注入，例如基于 device/opencv 的适配器
		ClickHelperFunc(func(x, y int) error {
			motion.Click(x, y, 0, 0)
			return nil
		}),
	)
	client.SetDisplayID(0)

	// 注册修正规则：将“错别子”修正为“错别字”
	client.AddTextFix(func(label string) string {
		return strings.ReplaceAll(label, "错别子", "错别字")
	})

	// 等待“开始游戏”出现并点击
	if err := client.WaitClickOCR("开始游戏", 0, 0, "100,200,800,1200", "FFFFFF-101010"); err != nil {
		panic(err)
	}
}
```

- [ ] **Step 2: 编译检查**

Run: `go build ./adapters/vision`
Expected: PASS

- [ ] **Step 3: 提交**

```bash
git add adapters/vision/ocr_client.go
git commit -m "docs(ocr): add ExampleOCRClient and ClickHelperFunc

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## 自审检查

- [x] 规范覆盖：`OCR`、`WaitOCR`、`WaitClickOCR`、`AddTextFix` 均已分配任务。
- [x] 无占位符：所有步骤包含可执行代码与命令。
- [x] 类型一致：`OCRResult` 别名、`TextFixRule`、`ClickHelper`、`ScreenCapturer` 在整个计划中一致。
- [x] 默认超时/间隔在 Task 1 中初始化，在 Task 2 中使用。
- [x] 错误包装符合 `fmt.Errorf("op: %w", err)` 要求。
