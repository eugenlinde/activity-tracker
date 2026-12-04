package javafmt

import (
	"testing"
	"time"
)

func TestInstant(t *testing.T) {
	cases := []struct {
		in   time.Time
		want string
	}{
		{time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC), "2026-11-01T10:00:00Z"},
		{time.Date(2026, 11, 1, 10, 0, 0, 120_000_000, time.UTC), "2026-11-01T10:00:00.120Z"},
		{time.Date(2026, 11, 1, 10, 0, 0, 123_457_000, time.UTC), "2026-11-01T10:00:00.123457Z"},
		{time.Date(2026, 11, 1, 10, 0, 0, 123_456_789, time.UTC), "2026-11-01T10:00:00.123456789Z"},
		{time.Date(2026, 11, 1, 12, 0, 0, 0, time.FixedZone("x", 7200)), "2026-11-01T10:00:00Z"},
	}
	for _, c := range cases {
		if got := Instant(c.in); got != c.want {
			t.Errorf("Instant(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDuration(t *testing.T) {
	cases := []struct {
		nanos int64
		want  string
	}{
		{0, "PT0S"},
		{1800 * 1e9, "PT30M"},
		{5400 * 1e9, "PT1H30M"},
		{3601*1e9 + 500_000_000, "PT1H1.5S"},
		{-500_000_000, "PT-0.5S"},
		{-90 * 1e9, "PT-1M-30S"},
		{86400 * 1e9 * 2, "PT48H"},
		{1, "PT0.000000001S"},
	}
	for _, c := range cases {
		if got := Duration(c.nanos); got != c.want {
			t.Errorf("Duration(%d) = %q, want %q", c.nanos, got, c.want)
		}
	}
}

func TestParseDuration(t *testing.T) {
	cases := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{"PT30M", 1800 * 1e9, false},
		{"pt1h", 3600 * 1e9, false},
		{"P1DT2H", 26 * 3600 * 1e9, false},
		{"PT1.5S", 1_500_000_000, false},
		{"-PT5M", -300 * 1e9, false},
		{"PT-0.5S", -500_000_000, false},
		{"PT", 0, true},
		{"P", 0, true},
		{"30 minutes", 0, true},
		{"", 0, true},
	}
	for _, c := range cases {
		got, err := ParseDuration(c.in)
		if (err != nil) != c.wantErr || (!c.wantErr && got != c.want) {
			t.Errorf("ParseDuration(%q) = %d, %v; want %d, err %v", c.in, got, err, c.want, c.wantErr)
		}
	}
}

func TestDurationFromSeconds(t *testing.T) {
	got, err := DurationFromSeconds("1800.25")
	if err != nil || got != 1_800_250_000_000 {
		t.Fatalf("got %d, %v", got, err)
	}
	if _, err := DurationFromSeconds("abc"); err == nil {
		t.Fatal("want error for abc")
	}
}

func TestDouble(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{60, "60.0"},
		{60.5, "60.5"},
		{0, "0.0"},
		{0.001, "0.001"},
		{0.0001, "1.0E-4"},
		{1e7, "1.0E7"},
		{9999999, "9999999.0"},
		{-2.5, "-2.5"},
		{123456789.125, "1.23456789125E8"},
		{0.30000000000000004, "0.30000000000000004"},
	}
	for _, c := range cases {
		if got := Double(c.in); got != c.want {
			t.Errorf("Double(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDecimal(t *testing.T) {
	cases := []struct {
		in, str, plain string
		precision      int
		scale          int
	}{
		{"81.3", "81.3", "81.3", 3, 1},
		{"80.10", "80.10", "80.10", 4, 2},
		{"80", "80", "80", 2, 0},
		{"8e1", "8E+1", "80", 1, -1},
		{"0.0001", "0.0001", "0.0001", 1, 4},
		{"0.0000001", "1E-7", "0.0000001", 1, 7},
		{"-1.5", "-1.5", "-1.5", 2, 1},
	}
	for _, c := range cases {
		d, err := ParseDecimal(c.in)
		if err != nil {
			t.Fatalf("ParseDecimal(%q): %v", c.in, err)
		}
		if d.String() != c.str || d.PlainString() != c.plain || d.Precision() != c.precision || d.Scale() != c.scale {
			t.Errorf("%q: got %q %q p%d s%d", c.in, d.String(), d.PlainString(), d.Precision(), d.Scale())
		}
	}
	for _, bad := range []string{"", "abc", "1.2.3", "."} {
		if _, err := ParseDecimal(bad); err == nil {
			t.Errorf("ParseDecimal(%q) should fail", bad)
		}
	}
}

func TestRescaleHalfUp(t *testing.T) {
	cases := []struct{ in, want string }{
		{"81.25", "81.3"},
		{"81.24", "81.2"},
		{"-81.25", "-81.3"},
		{"80", "80.0"},
		{"0.05", "0.1"},
	}
	for _, c := range cases {
		if got := MustDecimal(c.in).Rescale(1, true).String(); got != c.want {
			t.Errorf("Rescale(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDecimalCompareAndStrip(t *testing.T) {
	if MustDecimal("80.0").Cmp(MustDecimal("80")) != 0 {
		t.Error("80.0 should equal 80")
	}
	if MustDecimal("19.9").Cmp(MustDecimal("20.0")) >= 0 {
		t.Error("19.9 < 20.0")
	}
	if got := MustDecimal("62.50").StripTrailingZeros().PlainString(); got != "62.5" {
		t.Errorf("strip = %q", got)
	}
	if got := MustDecimal("100").StripTrailingZeros().String(); got != "1E+2" {
		t.Errorf("strip 100 = %q", got)
	}
	if !MustDecimal("1.5").HasFraction() || MustDecimal("5000.0").HasFraction() {
		t.Error("HasFraction wrong")
	}
}

func TestJavaRandomMatchesJDK(t *testing.T) {
	r := NewRandom(42)
	if got := r.NextInt(10); got != 0 {
		t.Errorf("new Random(42).nextInt(10) = %d, want 0", got)
	}
	r = NewRandom(42)
	if got := r.NextDouble(); got != 0.7275636800328681 {
		t.Errorf("new Random(42).nextDouble() = %v, want 0.7275636800328681", got)
	}
	r = NewRandom(42)
	if got := r.next(32); got != -1170105035 {
		t.Errorf("new Random(42).nextInt() = %d, want -1170105035", got)
	}
	r = NewRandom(0)
	if got := r.NextInt(100); got != 60 {
		t.Errorf("new Random(0).nextInt(100) = %d, want 60", got)
	}
	r = NewRandom(7)
	if got := r.NextInt(16); got < 0 || got >= 16 {
		t.Errorf("power-of-two bound out of range: %d", got)
	}
}

func TestRound(t *testing.T) {
	cases := map[float64]int64{2.5: 3, -2.5: -2, 1999.4: 1999, -0.4: 0}
	for in, want := range cases {
		if got := Round(in); got != want {
			t.Errorf("Round(%v) = %d, want %d", in, got, want)
		}
	}
}
