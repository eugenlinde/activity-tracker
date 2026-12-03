package importer

import (
	"reflect"
	"strings"
	"testing"
)

const liftSheet = `TREENINGKAVA,,,,,,,,,,,,,
,,,Nädal 1,,,,,,Nädal 2,,,,
,Treening 1,,Seeriad,Raskus,Varus,Kordused,Kommentaar,,Seeriad,Raskus,Varus,Kordused,Kommentaar
5-20,Kükk,https://example.test/kukk,2,100,3,"8, 7",filmi,,3,"102,5",1-2,"8,7,6","filmi, RP"
10-15,Lõuatõmbed,,2,0,3,"12,12",,,3,0,1-2,,KP
,,,,,,,,,,,,,
,Treening 2,,,,,,,,,,,,
8-12,Rinnalt surumine,https://example.test/surumine,2,60 kg,3,10,,,,,,,
,,,KKK,,,,,,,,,,
,,,"Mida tähendab ""varus""? Pikk jutt, 12, 11",,,,,,,,,,
`

var liftLayout = GridLayout{
	NameColumn: 1, TargetRepsColumn: intp(0), VideoColumn: intp(2),
	Weeks:    []GridWeek{{Label: "Nädal 1", WeightColumn: intp(4), RepsColumn: 6, RepsInReserveColumn: intp(5), CommentColumn: intp(7)}, {Label: "Nädal 2", WeightColumn: intp(10), RepsColumn: 12, RepsInReserveColumn: intp(11), CommentColumn: intp(13)}},
	Workouts: []GridWorkout{{Label: "Treening 1", FirstRow: 4, LastRow: 5}, {Label: "Treening 2", FirstRow: 8, LastRow: 8}},
}

func floatp(f float64) *float64 {
	return &f
}

func TestReadGrid(t *testing.T) {
	grid := ReadGrid(Parse(liftSheet), liftLayout)
	var labels []string
	for _, d := range grid.Drafts {
		labels = append(labels, d.Label)
	}
	if strings.Join(labels, "|") != "Nädal 1 / Treening 1|Nädal 1 / Treening 2|Nädal 2 / Treening 1" || len(grid.Skipped) != 0 {
		t.Fatalf("%v %v", labels, grid.Skipped)
	}
	want := []DraftExercise{
		{Name: "Kükk", TargetReps: strp("5-20"), Weight: floatp(100), RepsInReserve: strp("3"), Reps: []int{8, 7}, Comment: strp("filmi"), VideoURL: strp("https://example.test/kukk")},
		{Name: "Lõuatõmbed", TargetReps: strp("10-15"), Weight: floatp(0), RepsInReserve: strp("3"), Reps: []int{12, 12}},
	}
	if !reflect.DeepEqual(grid.Drafts[0].Exercises, want) {
		t.Fatalf("%+v", grid.Drafts[0].Exercises)
	}
	weekTwo := grid.Drafts[2].Exercises
	if len(weekTwo) != 1 || *weekTwo[0].Weight != 102.5 || !reflect.DeepEqual(weekTwo[0].Reps, []int{8, 7, 6}) {
		t.Fatalf("%+v", weekTwo)
	}
	if *grid.Drafts[1].Exercises[0].Weight != 60 {
		t.Fatal("weight with unit")
	}
}

func TestReadGridSkipped(t *testing.T) {
	grid := ReadGrid(Parse(strings.Replace(liftSheet, `"8,7,6"`, "3x8", 1)), liftLayout)
	if len(grid.Skipped) != 1 || grid.Skipped[0].Row != 4 || grid.Skipped[0].Workout != "Nädal 2 / Treening 1" || *grid.Skipped[0].Exercise != "Kükk" {
		t.Fatalf("%+v", grid.Skipped)
	}
}

func TestLayoutProblems(t *testing.T) {
	rows := Parse(liftSheet)
	if got := LayoutProblems(rows, liftLayout); len(got) != 0 {
		t.Fatalf("matching layout: %v", got)
	}
	if got := LayoutProblems(rows, GridLayout{}); len(got) != 0 {
		t.Fatalf("empty layout: %v", got)
	}
	mutate := func(change func(*GridLayout)) GridLayout {
		copied := liftLayout
		copied.Weeks = append([]GridWeek(nil), liftLayout.Weeks...)
		copied.Workouts = append([]GridWorkout(nil), liftLayout.Workouts...)
		change(&copied)
		return copied
	}
	cases := []struct {
		name     string
		layout   GridLayout
		fragment string
	}{
		{"same weight column", mutate(func(l *GridLayout) { l.Weeks[1].WeightColumn = intp(4) }), "both name column 4"},
		{"slipped column", mutate(func(l *GridLayout) { l.Weeks[1].CommentColumn = nil }), "same order and spacing"},
		{"week label swapped", mutate(func(l *GridLayout) { l.Weeks[0].Label, l.Weeks[1].Label = "Nädal 2", "Nädal 1" }), "weeks[0].label"},
		{"workout rows backwards", mutate(func(l *GridLayout) { l.Workouts[0] = GridWorkout{Label: "Treening 1", FirstRow: 5, LastRow: 4} }), "firstRow is after lastRow"},
		{"overlap", mutate(func(l *GridLayout) { l.Workouts[1].FirstRow = 5 }), "overlap"},
		{"row left out", mutate(func(l *GridLayout) { l.Workouts[0].LastRow = 4 }), "row 5 has an exercise name"},
		{"unknown workout label", mutate(func(l *GridLayout) { l.Workouts[1].Label = "Treening 9" }), "workouts[1].label"},
	}
	for _, c := range cases {
		problems := LayoutProblems(rows, c.layout)
		if !strings.Contains(strings.Join(problems, "\n"), c.fragment) {
			t.Errorf("%s: %v", c.name, problems)
		}
	}
}
