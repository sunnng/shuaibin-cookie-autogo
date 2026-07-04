package vision

import (
	"context"
	"fmt"
	"image"
	"strconv"
	"strings"
	"time"

	"github.com/Dasongzi1366/AutoGo/motion"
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
	ppocr *ppocr.Ppocr
	// capturer 为将来扩展或测试注入，当前 OCR 实现直接调用 ppocr。
	capturer        ScreenCapturer
	clicker         ClickHelper
	rules           []TextFixRule
	displayId       int
	defaultTimeout  time.Duration
	defaultInterval time.Duration
	// ocrCall 是 WaitOCR 内部使用的测试接缝，生产环境指向 c.OCR。
	ocrCall func(region, colorStr string) ([]OCRResult, error)
}

// NewOCRClient 创建一个新的 OCRClient 实例。
func NewOCRClient(ocr *ppocr.Ppocr, cap ScreenCapturer, click ClickHelper) *OCRClient {
	client := &OCRClient{
		ppocr:           ocr,
		capturer:        cap,
		clicker:         click,
		displayId:       0,
		defaultTimeout:  30 * time.Second,
		defaultInterval: 200 * time.Millisecond,
	}
	client.ocrCall = func(region, colorStr string) ([]OCRResult, error) {
		return client.OCR(region, colorStr)
	}
	return client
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
	result, ok, err := c.tryMatch(targetText, region, colorStr)
	if err != nil {
		return nil, err
	}
	if ok {
		return result, nil
	}

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("wait_ocr: timeout after %v: %w", timeout, ctx.Err())
		case <-ticker.C:
			result, ok, err := c.tryMatch(targetText, region, colorStr)
			if err != nil {
				return nil, err
			}
			if ok {
				return result, nil
			}
		}
	}
}

func (c *OCRClient) tryMatch(targetText, region, colorStr string) (*OCRResult, bool, error) {
	results, err := c.ocrCall(region, colorStr)
	if err != nil {
		return nil, false, fmt.Errorf("wait_ocr: %w", err)
	}
	for i := range results {
		if targetText == "" || results[i].Label == targetText || strings.Contains(results[i].Label, targetText) {
			return &results[i], true, nil
		}
	}
	return nil, false, nil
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
