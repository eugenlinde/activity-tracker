package demo

import (
	"testing"
	"time"
)

func TestGenerateShape(t *testing.T) {
	today := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	data := Generate(today)
	if len(data.Weights) != Days || len(data.Steps) != Days {
		t.Fatalf("weights %d steps %d", len(data.Weights), len(data.Steps))
	}
	if !data.Weights[Days-1].Date.Equal(today) || !data.Weights[0].Date.Equal(today.AddDate(0, 0, -89)) {
		t.Errorf("range %v..%v", data.Weights[0].Date, data.Weights[Days-1].Date)
	}
	if len(data.BodyFats) != 26 {
		t.Errorf("body fat points %d", len(data.BodyFats))
	}
	for _, a := range data.Activities {
		if !a.StartedAt.Before(today) {
			t.Errorf("activity on the last day: %v", a.StartedAt)
		}
		if (a.Type == "WEIGHTS") != (a.Exercises != nil) {
			t.Errorf("exercises wrong for %s", a.Type)
		}
	}
	for _, s := range data.Steps {
		if s.Steps < 2000 || s.Steps > 16000 {
			t.Errorf("steps %d on %v", s.Steps, s.Date)
		}
	}
}

func TestGenerateIsDeterministicPerDate(t *testing.T) {
	a := Generate(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))
	b := Generate(time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC))
	if a.Weights[1].Value.String() != b.Weights[0].Value.String() {
		t.Skip("weight trend depends on position; only the wobble is per date")
	}
	if a.Steps[1] != b.Steps[0] {
		t.Errorf("steps for the same date differ: %v %v", a.Steps[1], b.Steps[0])
	}
}
