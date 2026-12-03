package importer

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

const daySheet = `Harjumused,,,,,,,,,
<<<JAANUAR,,,,,,,,,
Kuupäev,5.01,6.01,7.01,8.01,9.01,10.01,11.01,Keskmine,
Kaal,81.3,"81,1",,80.9,,,,81.1,eesmärk 80kg
Toitumine,ok,ok,,,,,,,
Sammud,10234,9876,,,12 001,,,10000.5,
Kuupäev,12.01,13.01,14.01,15.01,16.01,17.01,18.01,Keskmine,
Kaal,80.7,,,,,,,80.7,
Sammud,,8120,,,,,,8120.0,
`

var dayMapping = DayGridMapping{LabelColumn: 0, DateLabel: "Kuupäev", WeightLabel: strp("Kaal"), StepsLabel: strp("Sammud"), DateOrder: DMY}

var dayToday = day("2026-11-18")

func strp(s string) *string {
	return &s
}

func readDay(sheet string, year *int, today time.Time) DayGridRows {
	rows := Parse(sheet)
	result := ReadDayGrid(rows, dayMapping, year, nil, today)
	return result
}

func weightList(rows DayGridRows) string {
	var parts []string
	for _, w := range rows.Table.Weights {
		parts = append(parts, w.Date.Format(time.DateOnly)+"="+w.WeightKg.String())
	}
	result := strings.Join(parts, " ")
	return result
}

func yearOf(rows DayGridRows) string {
	if rows.AssumedYear == nil {
		return "nil"
	}
	return fmt.Sprint(*rows.AssumedYear)
}

func TestDayGridValuesFromOwnColumns(t *testing.T) {
	grid := readDay(daySheet, intp(2026), dayToday)
	if got := weightList(grid); got != "2026-01-05=81.3 2026-01-06=81.1 2026-01-08=80.9 2026-01-12=80.7" {
		t.Fatalf("weights %s", got)
	}
	var steps []string
	for _, s := range grid.Table.Steps {
		steps = append(steps, fmt.Sprintf("%s=%d", s.Date.Format(time.DateOnly), s.Steps))
	}
	if got := strings.Join(steps, " "); got != "2026-01-05=10234 2026-01-06=9876 2026-01-09=12001 2026-01-13=8120" {
		t.Fatalf("steps %s", got)
	}
	if grid.Table.Unreadable != 0 || yearOf(grid) != "2026" {
		t.Fatalf("unreadable %d year %s", grid.Table.Unreadable, yearOf(grid))
	}
}

func TestDayGridGuessesYear(t *testing.T) {
	cases := map[string]string{"2026-11-18": "2026", "2026-01-13": "2026", "2026-01-12": "2025", "2027-03-01": "2027"}
	for today, want := range cases {
		if got := yearOf(readDay(daySheet, nil, day(today))); got != want {
			t.Errorf("today %s: %s want %s", today, got, want)
		}
	}
}

func TestDayGridYearHint(t *testing.T) {
	rows := Parse("Kuupäev,1.12,2.12,3.12\nKaal,81.3,,\n")
	today := day("2026-11-17")
	cases := []struct {
		year, hint *int
		want       string
	}{{nil, intp(2024), "2024"}, {nil, intp(2026), "2025"}, {intp(2026), intp(2024), "2026"}}
	for _, c := range cases {
		if got := yearOf(ReadDayGrid(rows, dayMapping, c.year, c.hint, today)); got != c.want {
			t.Errorf("got %s want %s", got, c.want)
		}
	}
}

func TestDayGridAcrossNewYear(t *testing.T) {
	sheet := "Kuupäev,28.12,29.12,30.12,31.12,1.01,2.01,3.01\nKaal,80.1,,,80.4,80.5,,\nKuupäev,4.01,5.01,6.01,7.01,8.01,9.01,10.01\nKaal,80.6,,,,,,\n"
	given := readDay(sheet, intp(2027), day("2027-06-01"))
	guessed := readDay(sheet, nil, day("2027-01-05"))
	want := "2026-12-28=80.1 2026-12-31=80.4 2027-01-01=80.5 2027-01-04=80.6"
	if weightList(given) != want || weightList(guessed) != want || yearOf(guessed) != "2027" {
		t.Fatalf("given %s guessed %s %s", weightList(given), weightList(guessed), yearOf(guessed))
	}
}

func TestDayGridNewestFirst(t *testing.T) {
	sheet := "Kuupäev,12.01,13.01,14.01\nKaal,80.4,,\nKuupäev,5.01,6.01,7.01\nKaal,80.3,,\nKuupäev,29.12,30.12,31.12\nKaal,80.2,,\nKuupäev,22.12,23.12,24.12\nKaal,80.1,,\n"
	given := readDay(sheet, intp(2025), day("2026-11-17"))
	guessed := readDay(sheet, nil, day("2026-01-20"))
	want := "2026-01-12=80.4 2026-01-05=80.3 2025-12-29=80.2 2025-12-22=80.1"
	if weightList(given) != want || weightList(guessed) != want || given.Table.Unreadable != 0 {
		t.Fatalf("given %s guessed %s", weightList(given), weightList(guessed))
	}
}

func TestDayGridFullDates(t *testing.T) {
	sheet := "Kuupäev,05.01.2025,06.01.2025,07.01.2025\nKaal,81.3,,81.0\n"
	grid := readDay(sheet, intp(2026), dayToday)
	if weightList(grid) != "2025-01-05=81.3 2025-01-07=81.0" || grid.AssumedYear != nil {
		t.Fatalf("%s %s", weightList(grid), yearOf(grid))
	}
}

func TestDayGridUnreadable(t *testing.T) {
	cases := []struct {
		name, sheet, weights string
		unreadable           int
	}{
		{"repeating or far week", "Kuupäev,5.01,6.01,7.01\nKaal,81.3,81.2,\nKuupäev,6.01,7.01,8.01\nKaal,80.0,,\nKuupäev,8.01,9.01,10.01\nKaal,81.0,,\nKuupäev,15.06,16.06,17.06\nKaal,79.0,79.1,\n", "2026-01-05=81.3 2026-01-06=81.2 2026-01-08=81.0", 3},
		{"every other day", "Kuupäev,12.01,14.01,16.01\nKaal,80.0,81.0,82.0\n", "", 3},
		{"day that does not exist", "Kuupäev,30.01,31.01,32.01,2.02\nKaal,80.0,81.0,82.0,83.0\n", "", 4},
		{"unreadable date column", "Kuupäev,5.01,6.01,\"7,01\",8.01,9.01,Keskmine\nKaal,80.0,81.0,82.0,83.0,84.0,82.0\n", "2026-01-05=80.0 2026-01-06=81.0 2026-01-08=83.0 2026-01-09=84.0", 1},
		{"not a date format", "Kuupäev,E 5.01,T 6.01,K 7.01\nKaal,80.0,81.0,\n", "", 2},
		{"bad values", "Kuupäev,5.01,6.01,7.01,8.01\nKaal,haige,7.5,81.3,\nSammud,palju,250000,,-5\n", "2026-01-07=81.3", 5},
		{"29 february in 2026", "Kuupäev,27.02,28.02,29.02,1.03\nKaal,81.3,,,81.0\n", "", 2},
		{"rounded", "Kuupäev,5.01,6.01\nKaal,74.45,75.25\n", "2026-01-05=74.5 2026-01-06=75.3", 0},
	}
	for _, c := range cases {
		grid := readDay(c.sheet, intp(2026), dayToday)
		if weightList(grid) != c.weights || grid.Table.Unreadable != c.unreadable {
			t.Errorf("%s: %q unreadable %d", c.name, weightList(grid), grid.Table.Unreadable)
		}
	}
}

func TestDayGridOctoberAsNumbers(t *testing.T) {
	sheet := `Kuupäev,21.09,22.09,23.09,24.09,25.09,26.09,27.09
Kaal,80.0,,,,,,
Kuupäev,28.09,29.09,30.09,1.1,2.1,3.1,4.1
Kaal,80.1,,,,,,80.2
Kuupäev,5.1,6.1,7.1,8.1,9.1,10.1,11.1
Kaal,80.3,,,,,80.4,
Kuupäev,26.1,27.1,28.1,29.1,30.1,31.1,1.11
Kaal,80.5,,,,,,
Kuupäev,2.11,3.11,4.11,5.11,6.11,7.11,8.11
Kaal,80.6,,,,,,
`
	grid := readDay(sheet, intp(2025), day("2026-06-01"))
	if weightList(grid) != "2025-09-21=80.0 2025-11-02=80.6" || grid.Table.Unreadable != 5 {
		t.Fatalf("%s %d", weightList(grid), grid.Table.Unreadable)
	}
}

func TestDayGridMonthFirstWorkedOut(t *testing.T) {
	mapping := DayGridMapping{DateLabel: "Date", WeightLabel: strp("Weight"), DateOrder: DMY}
	rows := Parse("Date,01/05,01/06,01/07,01/08\nWeight,81.3,81.2,,81.0\n")
	grid := ReadDayGrid(rows, mapping, intp(2026), nil, dayToday)
	if weightList(grid) != "2026-01-05=81.3 2026-01-06=81.2 2026-01-08=81.0" {
		t.Fatal(weightList(grid))
	}
}

func TestDayGridLabels(t *testing.T) {
	mapping := DayGridMapping{DateLabel: "Kuupäev", StepsLabel: strp("Sammude arv"), DateOrder: DMY}
	rows := Parse("  KUUPÄEV ,5.01,6.01\nsammude  arv,5000,6000\nSammude arv kokku,1,2\n")
	grid := ReadDayGrid(rows, mapping, intp(2026), nil, dayToday)
	if len(grid.Table.Steps) != 2 || grid.Table.Steps[1].Steps != 6000 {
		t.Fatalf("%+v", grid.Table.Steps)
	}
	missing := ReadDayGrid(Parse(daySheet), DayGridMapping{LabelColumn: 40, DateLabel: "Kuupäev", WeightLabel: strp("Kaal"), DateOrder: DMY}, intp(2026), nil, dayToday)
	if len(missing.Table.Weights) != 0 || missing.AssumedYear != nil {
		t.Fatalf("%+v", missing)
	}
}
