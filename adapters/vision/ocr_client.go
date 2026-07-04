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
