package vision

import (
	"strings"
	"testing"
	"time"
)

func TestParseRegion(t *testing.T) {
	cases := []struct {
		in      string
		wantX1  int
		wantY1  int
		wantX2  int
		wantY2  int
		wantErr bool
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
	if !strings.Contains(err.Error(), "ocr:") {
		t.Errorf("expected error to contain ocr:, got %v", err)
	}
}

func TestOCR_NilEngine(t *testing.T) {
	client := NewOCRClient(nil, nil, nil)
	_, err := client.OCR("0,0,100,100", "")
	if err == nil {
		t.Fatal("expected error for nil engine")
	}
	if !strings.Contains(err.Error(), "ocr:") {
		t.Errorf("expected error to contain ocr:, got %v", err)
	}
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

func TestWaitOCR_Timeout(t *testing.T) {
	client := NewOCRClient(nil, nil, nil)
	client.ocrCall = func(region, colorStr string) ([]OCRResult, error) {
		return []OCRResult{}, nil
	}
	defer func() {
		client.ocrCall = func(region, colorStr string) ([]OCRResult, error) {
			return client.OCR(region, colorStr)
		}
	}()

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
	client.ocrCall = func(region, colorStr string) ([]OCRResult, error) {
		return []OCRResult{{Label: "开始游戏"}}, nil
	}
	defer func() {
		client.ocrCall = func(region, colorStr string) ([]OCRResult, error) {
			return client.OCR(region, colorStr)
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
	client.ocrCall = func(region, colorStr string) ([]OCRResult, error) {
		return []OCRResult{{X: 10, Y: 20, Width: 30, Height: 40, Label: "开始游戏"}}, nil
	}
	defer func() {
		client.ocrCall = func(region, colorStr string) ([]OCRResult, error) {
			return client.OCR(region, colorStr)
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
