package mux

import (
	"testing"
	"time"
)

func TestParsePeriod(t *testing.T) {
	for input, want := range map[string]time.Duration{
		"1s":                         time.Second,
		"20m":                        20 * time.Minute,
		"+01h":                       time.Hour,
		"1d":                         24 * time.Hour,
		"1h20m":                      80 * time.Minute,
		"1hour":                      time.Hour,
		"2days1hour3minutes4seconds": 49*time.Hour + 3*time.Minute + 4*time.Second,
		"1day2hours1minute1second":   26*time.Hour + time.Minute + time.Second,
		"0h30m":                      30 * time.Minute,
		"9223372036s":                9223372036 * time.Second,
	} {
		if got, ok := parsePeriod(input); !ok || got != want {
			t.Errorf("parsePeriod(%q) = %v, %t, want %v, true", input, got, ok, want)
		}
	}
}

func TestInvalidPeriod(t *testing.T) {
	for _, input := range []string{
		"", "+", "0s", "0h0m", "-1m", "1h-1m", "1h+1m", "1.5h",
		"h", "20", "1h20", "1ms", "1hourly", "1hourss", "1h!", "1h 20m", "1w",
		"9223372037s", "9223372036s1s", "9223372036854775808d",
	} {
		if _, ok := parsePeriod(input); ok {
			t.Errorf("parsePeriod(%q) succeeded", input)
		}
	}
}
