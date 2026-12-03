package importer

import (
	"time"

	"activitytracker/internal/javafmt"
)

type DateOrder string

const (
	DMY DateOrder = "DMY"
	MDY DateOrder = "MDY"
	YMD DateOrder = "YMD"
)

const (
	KindWorkoutGrid = "WORKOUT_GRID"
	KindTable       = "TABLE"
	KindDayGrid     = "DAY_GRID"
	KindUnknown     = "UNKNOWN"
)

type TableMapping struct {
	HeaderRows   int       `json:"headerRows"`
	DateColumn   int       `json:"dateColumn"`
	DateOrder    DateOrder `json:"dateOrder"`
	WeightColumn *int      `json:"weightColumn"`
	StepsColumn  *int      `json:"stepsColumn"`
}

type DayGridMapping struct {
	LabelColumn int       `json:"labelColumn"`
	DateLabel   string    `json:"dateLabel"`
	WeightLabel *string   `json:"weightLabel"`
	StepsLabel  *string   `json:"stepsLabel"`
	DateOrder   DateOrder `json:"dateOrder"`
}

type FileAnalysis struct {
	Kind    string          `json:"kind"`
	Table   *TableMapping   `json:"table"`
	DayGrid *DayGridMapping `json:"dayGrid"`
}

type GridWeek struct {
	Label               string `json:"label"`
	WeightColumn        *int   `json:"weightColumn"`
	RepsColumn          int    `json:"repsColumn"`
	RepsInReserveColumn *int   `json:"repsInReserveColumn"`
	CommentColumn       *int   `json:"commentColumn"`
}

type GridWorkout struct {
	Label    string `json:"label"`
	FirstRow int    `json:"firstRow"`
	LastRow  int    `json:"lastRow"`
}

type GridLayout struct {
	NameColumn       int           `json:"nameColumn"`
	TargetRepsColumn *int          `json:"targetRepsColumn"`
	VideoColumn      *int          `json:"videoColumn"`
	Weeks            []GridWeek    `json:"weeks"`
	Workouts         []GridWorkout `json:"workouts"`
}

type WeightRow struct {
	Date     time.Time
	WeightKg javafmt.Decimal
}

type StepsRow struct {
	Date  time.Time
	Steps int
}

type TableRows struct {
	Weights    []WeightRow
	Steps      []StepsRow
	Unreadable int
}

type DayGridRows struct {
	Table       TableRows
	AssumedYear *int
}

type SkippedEntry struct {
	Row      int
	Workout  string
	Exercise *string
}

type DraftExercise struct {
	Name          string
	TargetReps    *string
	Weight        *float64
	RepsInReserve *string
	Reps          []int
	Comment       *string
	VideoURL      *string
}

type WorkoutDraft struct {
	Label     string
	Exercises []DraftExercise
}

type GridRows struct {
	Drafts  []WorkoutDraft
	Skipped []SkippedEntry
}

type MappingError struct {
	Reason string
}

func (e *MappingError) Error() string {
	return e.Reason
}
