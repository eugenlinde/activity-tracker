package api

import (
	"encoding/json"
	"testing"
	"time"

	"activitytracker/internal/javafmt"
)

func TestYearHint(t *testing.T) {
	cases := map[string]*int{
		"weights-2026.csv":      intp(2026),
		"2025 and 2026.csv":     nil,
		"log.csv":               nil,
		"x12026.csv":            nil,
		"2026_2026.csv":         intp(2026),
		"20261.csv":             nil,
		"report-2099-final.csv": intp(2099),
	}
	for name, want := range cases {
		got := yearHint(name)
		if (got == nil) != (want == nil) || (got != nil && *got != *want) {
			t.Errorf("%q: %v", name, got)
		}
	}
}

func TestHead(t *testing.T) {
	text := "a\r\n\r\n  \nb\rc\nd\n"
	if got := head(text, 3); got != "a\nb\nc" {
		t.Errorf("head = %q", got)
	}
}

func TestNormalise(t *testing.T) {
	weights := map[string]string{"81.25": "81.3", "19.94": "", "400.04": "400.0", "400.05": ""}
	for in, want := range weights {
		got := normaliseWeight(javafmt.MustDecimal(in))
		if (got == nil && want != "") || (got != nil && got.String() != want) {
			t.Errorf("weight %s: %v", in, got)
		}
	}
	fats := map[string]string{"0.215": "21.5", "19.04": "19.0", "0.02": "", "61": "", "1": ""}
	for in, want := range fats {
		got := normaliseBodyFat(javafmt.MustDecimal(in))
		if (got == nil && want != "") || (got != nil && got.String() != want) {
			t.Errorf("body fat %s: %v", in, got)
		}
	}
}

func TestReadMoment(t *testing.T) {
	cases := map[string]string{
		"2026-11-01":                "2026-11-01T00:00:00Z",
		"2026-11-01T07:00:00+02:00": "2026-11-01T07:00:00Z",
		"2026-11-01T23:30:00-05:00": "2026-11-01T23:30:00Z",
		"2026-11-01T07:00:00":       "2026-11-01T07:00:00Z",
		"2026-11-01T07:00":          "2026-11-01T07:00:00Z",
		"2026-11-1":                 "",
		"bad":                       "",
		"2026-13-01T00:00:00Z":      "",
	}
	for in, want := range cases {
		got, ok := readMoment(in)
		if (want == "") == ok || (ok && javafmt.Instant(got) != want) {
			t.Errorf("%q: %v %v", in, got, ok)
		}
	}
}

func TestReadNumber(t *testing.T) {
	cases := map[string]string{`81.25`: "81.25", `80`: "80", `"80,5"`: "80.5", `"1e2"`: "", `"8O"`: "", `true`: "", `1e2`: "100.0"}
	for in, want := range cases {
		got := readNumber(json.RawMessage(in))
		if (got == nil && want != "") || (got != nil && got.String() != want) {
			t.Errorf("%s: %v", in, got)
		}
	}
}

func TestPreviewLimiter(t *testing.T) {
	l := newPreviewLimiter(2)
	day := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	for i, want := range []bool{true, true, false} {
		if err := l.acquire(1, day); (err == nil) != want {
			t.Errorf("call %d: %v", i, err)
		}
	}
	if err := l.acquire(2, day); err != nil {
		t.Errorf("other user limited: %v", err)
	}
	if err := l.acquire(1, day.AddDate(0, 0, 1)); err != nil {
		t.Errorf("new day limited: %v", err)
	}
}

func intp(v int) *int {
	return &v
}
