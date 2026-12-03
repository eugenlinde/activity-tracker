package importer

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

const (
	maxSets       = 12
	maxCellLength = 60
	maxReps       = 1000
	maxLiftWeight = 1000.0
)

var (
	repsPattern   = regexp.MustCompile(`^[0-9]{1,4}(?:` + ws + `*[,;/]` + ws + `*[0-9]{1,4}|` + ws + `+[0-9]{1,4})*$`)
	numberPattern = regexp.MustCompile(`[0-9]+`)
	liftPattern   = regexp.MustCompile(`(?i)^([0-9]{1,4}(?:[.,][0-9]{1,3})?)` + ws + `*(?:kg)?$`)
)

func javaLength(s string) int {
	result := len(utf16.Encode([]rune(s)))
	return result
}

func gridCell(row []string, column *int) *string {
	if column == nil || *column < 0 || *column >= len(row) {
		return nil
	}
	spaced := strings.NewReplacer(" ", " ", " ", " ").Replace(row[*column])
	value := Strip(spaced)
	if value == "" {
		return nil
	}
	return &value
}

func parseReps(cell string) ([]int, bool) {
	if javaLength(cell) > maxCellLength || !repsPattern.MatchString(cell) {
		return nil, false
	}
	var reps []int
	for _, n := range numberPattern.FindAllString(cell, -1) {
		value := atoi(n)
		if value > maxReps {
			return nil, false
		}
		reps = append(reps, value)
	}
	if len(reps) > maxSets {
		return nil, false
	}
	return reps, true
}

func isRepetitions(cell string) bool {
	_, ok := parseReps(cell)
	return ok
}

func parseLift(cell string) (float64, bool) {
	m := liftPattern.FindStringSubmatch(cell)
	if javaLength(cell) > maxCellLength || m == nil {
		return 0, false
	}
	value, err := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
	if err != nil || value > maxLiftWeight {
		return 0, false
	}
	return value, true
}

func webAddress(cell *string) *string {
	if cell == nil {
		return nil
	}
	lower := strings.ToLower(*cell)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return cell
	}
	return nil
}

func ReadGrid(rows [][]string, layout GridLayout) GridRows {
	var drafts []WorkoutDraft
	var skipped []SkippedEntry
	nameColumn := layout.NameColumn
	for _, week := range layout.Weeks {
		repsColumn := week.RepsColumn
		for _, workout := range layout.Workouts {
			label := Strip(week.Label) + " / " + Strip(workout.Label)
			var exercises []DraftExercise
			last := min(workout.LastRow, len(rows))
			for number := max(workout.FirstRow, 1); number <= last; number++ {
				row := rows[number-1]
				name := gridCell(row, &nameColumn)
				repsCell := gridCell(row, &repsColumn)
				if repsCell == nil {
					continue
				}
				if name == nil {
					skipped = append(skipped, SkippedEntry{Row: number, Workout: label})
					continue
				}
				reps, repsOK := parseReps(*repsCell)
				weightCell := gridCell(row, week.WeightColumn)
				var weight *float64
				weightOK := false
				if weightCell != nil {
					var value float64
					value, weightOK = parseLift(*weightCell)
					if weightOK {
						weight = &value
					}
				}
				if !repsOK || (weightCell != nil && !weightOK) {
					skipped = append(skipped, SkippedEntry{Row: number, Workout: label, Exercise: name})
					continue
				}
				exercises = append(exercises, DraftExercise{
					Name:          *name,
					TargetReps:    gridCell(row, layout.TargetRepsColumn),
					Weight:        weight,
					RepsInReserve: gridCell(row, week.RepsInReserveColumn),
					Reps:          reps,
					Comment:       gridCell(row, week.CommentColumn),
					VideoURL:      webAddress(gridCell(row, layout.VideoColumn)),
				})
			}
			if len(exercises) > 0 {
				drafts = append(drafts, WorkoutDraft{Label: label, Exercises: exercises})
			}
		}
	}
	result := GridRows{Drafts: drafts, Skipped: skipped}
	return result
}
