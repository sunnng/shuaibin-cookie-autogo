package text

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

var (
	hourPattern   = regexp.MustCompile(`(\d+)\s*小时`)
	minutePattern = regexp.MustCompile(`(\d+)\s*分钟?`)
)

// ChineseDuration 表示「X小时Y分钟」形式的中文时长。
type ChineseDuration struct {
	Hours   int
	Minutes int
}

// Duration 转为 time.Duration。
func (d ChineseDuration) Duration() time.Duration {
	return time.Duration(d.Hours)*time.Hour + time.Duration(d.Minutes)*time.Minute
}

// TotalMinutes 转为总分钟数。
func (d ChineseDuration) TotalMinutes() int {
	return d.Hours*60 + d.Minutes
}

// ParseChineseDuration 解析如「4小时15分钟」「15分钟」「2小时」等 OCR 文本。
func ParseChineseDuration(s string) (ChineseDuration, error) {
	var d ChineseDuration

	if m := hourPattern.FindStringSubmatch(s); len(m) >= 2 {
		h, err := strconv.Atoi(m[1])
		if err != nil {
			return d, fmt.Errorf("parse hours: %w", err)
		}
		d.Hours = h
	}
	if m := minutePattern.FindStringSubmatch(s); len(m) >= 2 {
		min, err := strconv.Atoi(m[1])
		if err != nil {
			return d, fmt.Errorf("parse minutes: %w", err)
		}
		d.Minutes = min
	}

	if d.Hours == 0 && d.Minutes == 0 {
		return d, fmt.Errorf("no duration in %q", s)
	}
	return d, nil
}
