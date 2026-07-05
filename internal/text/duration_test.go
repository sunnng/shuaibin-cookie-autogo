package text

import "testing"

func TestParseChineseDuration(t *testing.T) {
	cases := []struct {
		in          string
		wantHours   int
		wantMinutes int
		wantErr     bool
	}{
		{"4小时15分钟", 4, 15, false},
		{"15分钟", 0, 15, false},
		{"2小时", 2, 0, false},
		{"1小时5分", 1, 5, false},
		{"abc", 0, 0, true},
	}
	for _, tc := range cases {
		got, err := ParseChineseDuration(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("ParseChineseDuration(%q) expected error", tc.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseChineseDuration(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if got.Hours != tc.wantHours || got.Minutes != tc.wantMinutes {
			t.Errorf("ParseChineseDuration(%q) = %d小时%d分钟, want %d小时%d分钟",
				tc.in, got.Hours, got.Minutes, tc.wantHours, tc.wantMinutes)
		}
	}
}
