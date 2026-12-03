package importer

import (
	"testing"
	"time"
)

func day(iso string) time.Time {
	t, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		panic(err)
	}
	return t
}

func intp(n int) *int {
	return &n
}

func TestReadDate(t *testing.T) {
	good := []struct {
		cell  string
		order DateOrder
		want  string
	}{
		{"3.11.2026", DMY, "2026-11-03"},
		{"03.11.2026", DMY, "2026-11-03"},
		{"03/11/26", DMY, "2026-11-03"},
		{"3-11-2026", DMY, "2026-11-03"},
		{"11/3/2026", MDY, "2026-11-03"},
		{"2026-11-03", YMD, "2026-11-03"},
		{"2026/11/3", YMD, "2026-11-03"},
		{"2026-11-03 00:00:00", YMD, "2026-11-03"},
		{" 3.11.2026 ", DMY, "2026-11-03"},
		{"03/11/2026", MDY, "2026-03-11"},
	}
	for _, c := range good {
		got, ok := readDate(c.cell, c.order)
		if !ok || !got.Equal(day(c.want)) {
			t.Errorf("%q %s: got %v %v", c.cell, c.order, got, ok)
		}
	}
	for _, cell := range []string{"", "  ", "Kuupäev", "31.02.2026", "3 Nov 2026", "13/13/2026", "2026-11", "03.11.206", "1.1.1850", "03.11.2206"} {
		if _, ok := readDate(cell, DMY); ok {
			t.Errorf("%q should not be a date", cell)
		}
	}
}

func TestCells(t *testing.T) {
	weights := map[string]string{"81,3": "81.3", "81,1 kg": "81.1", "81.25": "81.3", "80": "80.0", "74.45": "74.5"}
	for cell, want := range weights {
		got, ok := parseWeight(cell)
		if !ok || got.String() != want {
			t.Errorf("weight %q: got %v %v", cell, got, ok)
		}
	}
	for _, cell := range []string{"810", "abc", "7.5", "-80"} {
		if _, ok := parseWeight(cell); ok {
			t.Errorf("weight %q should fail", cell)
		}
	}
	steps := map[string]int{"10,234": 10234, "10.234": 10234, "10 234": 10234, "10234.0": 10234, "987": 987}
	for cell, want := range steps {
		got, ok := parseSteps(cell)
		if !ok || got != want {
			t.Errorf("steps %q: got %v %v", cell, got, ok)
		}
	}
	for _, cell := range []string{"250000", "tuhat", "-5", "12345678"} {
		if _, ok := parseSteps(cell); ok {
			t.Errorf("steps %q should fail", cell)
		}
	}
}

func TestReadTable(t *testing.T) {
	result := ReadTable([][]string{{"Kuupäev", "Kaal", "Sammud"}, {"01.11.2026", "81,3", "10 234"}, {"02.11.2026", "81,1 kg", "9876"}},
		TableMapping{HeaderRows: 1, DateColumn: 0, DateOrder: DMY, WeightColumn: intp(1), StepsColumn: intp(2)})
	if len(result.Weights) != 2 || result.Weights[1].WeightKg.String() != "81.1" || result.Steps[0].Steps != 10234 || result.Unreadable != 0 {
		t.Fatalf("both kinds: %+v", result)
	}

	bad := ReadTable([][]string{{"kokku", "81.3", "5000"}, {"2026-11-02", "810", "5000"}, {"2026-11-03", "81.3", "250000"}, {"2026-11-04", "abc", "tuhat"}},
		TableMapping{DateOrder: YMD, WeightColumn: intp(1), StepsColumn: intp(2)})
	if len(bad.Weights) != 1 || !bad.Weights[0].Date.Equal(day("2026-11-03")) || len(bad.Steps) != 1 || bad.Unreadable != 5 {
		t.Fatalf("unreadable: %+v", bad)
	}

	twice := ReadTable([][]string{{"2026-11-01", "81.3"}, {"2026-11-02", "80.0"}, {"2026-11-01", "80.9"}}, TableMapping{DateOrder: YMD, WeightColumn: intp(1)})
	if len(twice.Weights) != 2 || !twice.Weights[1].Date.Equal(day("2026-11-01")) || twice.Weights[1].WeightKg.String() != "80.9" {
		t.Fatalf("last value wins and moves to the end: %+v", twice.Weights)
	}

	var november [][]string
	for d := 1; d <= 30; d++ {
		november = append(november, []string{time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC).Format("02.01.2006"), "81,3"})
	}
	fits := ReadTable(november, TableMapping{DateOrder: MDY, WeightColumn: intp(1)})
	if len(fits.Weights) != 30 || !fits.Weights[29].Date.Equal(day("2026-11-30")) {
		t.Fatalf("order that fits all: %d", len(fits.Weights))
	}

	close := ReadTable([][]string{{"01/11/2026", "81,3"}, {"05/11/2026", "81,1"}, {"08/11/2026", "80,9"}, {"12/11/2026", "80,7"}}, TableMapping{DateOrder: MDY, WeightColumn: intp(1)})
	if !close.Weights[3].Date.Equal(day("2026-11-12")) {
		t.Fatalf("dates close together: %v", close.Weights[3].Date)
	}

	single := ReadTable([][]string{{"03/11/2026", "81,3"}}, TableMapping{DateOrder: MDY, WeightColumn: intp(1)})
	if !single.Weights[0].Date.Equal(day("2026-03-11")) {
		t.Fatalf("single ambiguous: %v", single.Weights[0].Date)
	}

	wide := ReadTable([][]string{{"Date", "Weight"}, {"03.11.2026", "81", "3"}, {"04.11.2026", "80.9", "", ""}}, TableMapping{HeaderRows: 1, DateOrder: DMY, WeightColumn: intp(1)})
	if len(wide.Weights) != 1 || wide.Unreadable != 1 {
		t.Fatalf("wider than header: %+v", wide)
	}

	short := ReadTable([][]string{{"2026-11-01"}, {"2026-11-02", "81.3"}, {"", "", ""}}, TableMapping{DateOrder: YMD, WeightColumn: intp(1), StepsColumn: intp(2)})
	if len(short.Weights) != 1 || short.Unreadable != 0 {
		t.Fatalf("short rows: %+v", short)
	}
}
