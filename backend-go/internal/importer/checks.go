package importer

import (
	"math"
	"strconv"
)

const maxProblems = 10

func LayoutProblems(rows [][]string, layout GridLayout) []string {
	problems := []string{}
	if len(layout.Weeks) == 0 || len(layout.Workouts) == 0 {
		return problems
	}
	problems = columnsNamedOnce(layout, problems)
	problems = weeksAlike(layout, problems)
	problems = weekLabelsFromTheSheet(rows, layout, problems)
	problems = workoutRows(layout, problems)
	problems = workoutLabelsFromTheSheet(rows, layout, problems)
	problems = noExerciseRowLeftOut(rows, layout, problems)
	if len(problems) > maxProblems {
		problems = problems[:maxProblems]
	}
	return problems
}

type columnClaims struct {
	named    map[int]string
	problems []string
}

func (c *columnClaims) claim(column *int, field string) {
	if column == nil {
		return
	}
	if earlier, ok := c.named[*column]; ok {
		c.problems = append(c.problems, field+" and "+earlier+" both name column "+strconv.Itoa(*column)+"; every column has one meaning")
		return
	}
	c.named[*column] = field
}

func columnsNamedOnce(layout GridLayout, problems []string) []string {
	claims := &columnClaims{named: map[int]string{}, problems: problems}
	nameColumn := layout.NameColumn
	claims.claim(&nameColumn, "nameColumn")
	claims.claim(layout.TargetRepsColumn, "targetRepsColumn")
	claims.claim(layout.VideoColumn, "videoColumn")
	for i, week := range layout.Weeks {
		prefix := "weeks[" + strconv.Itoa(i) + "]."
		repsColumn := week.RepsColumn
		claims.claim(week.WeightColumn, prefix+"weightColumn")
		claims.claim(&repsColumn, prefix+"repsColumn")
		claims.claim(week.RepsInReserveColumn, prefix+"repsInReserveColumn")
		claims.claim(week.CommentColumn, prefix+"commentColumn")
	}
	return claims.problems
}

func offset(column *int, week GridWeek) *int {
	if column == nil {
		return nil
	}
	result := *column - week.RepsColumn
	return &result
}

func sameOffset(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func weeksAlike(layout GridLayout, problems []string) []string {
	first := layout.Weeks[0]
	for i := 1; i < len(layout.Weeks); i++ {
		week := layout.Weeks[i]
		alike := sameOffset(offset(first.WeightColumn, first), offset(week.WeightColumn, week)) &&
			sameOffset(offset(first.RepsInReserveColumn, first), offset(week.RepsInReserveColumn, week)) &&
			sameOffset(offset(first.CommentColumn, first), offset(week.CommentColumn, week))
		if !alike {
			problems = append(problems, "weeks["+strconv.Itoa(i)+"]: its columns are not in the same order and spacing as in weeks[0]")
		}
		if week.RepsColumn <= layout.Weeks[i-1].RepsColumn {
			problems = append(problems, "weeks["+strconv.Itoa(i)+"]: its repsColumn is not to the right of the one before; list the week blocks from left to right")
		}
	}
	return problems
}

type cellArea struct {
	firstRow, lastRow, firstColumn, lastColumn int
}

func hasCell(rows [][]string, text string, area cellArea) bool {
	wanted := normalise(text)
	for number := max(area.firstRow, 1); number <= min(area.lastRow, len(rows)); number++ {
		row := rows[number-1]
		for column := max(area.firstColumn, 0); column < len(row) && column <= area.lastColumn; column++ {
			if normalise(row[column]) == wanted {
				return true
			}
		}
	}
	return false
}

func weekLabelsFromTheSheet(rows [][]string, layout GridLayout, problems []string) []string {
	firstWorkoutRow := layout.Workouts[0].FirstRow
	for _, w := range layout.Workouts {
		firstWorkoutRow = min(firstWorkoutRow, w.FirstRow)
	}
	for i, week := range layout.Weeks {
		afterColumn := -1
		if i > 0 {
			afterColumn = layout.Weeks[i-1].RepsColumn
		}
		area := cellArea{firstRow: 1, lastRow: firstWorkoutRow - 1, firstColumn: afterColumn + 1, lastColumn: week.RepsColumn}
		if !hasCell(rows, week.Label, area) {
			problems = append(problems, "weeks["+strconv.Itoa(i)+"].label is not the text of a cell above the workouts and within that week block's columns")
		}
	}
	return problems
}

func workoutRows(layout GridLayout, problems []string) []string {
	for i, workout := range layout.Workouts {
		if workout.FirstRow > workout.LastRow {
			problems = append(problems, "workouts["+strconv.Itoa(i)+"]: firstRow is after lastRow")
		}
		for j := 0; j < i; j++ {
			earlier := layout.Workouts[j]
			if workout.FirstRow <= earlier.LastRow && earlier.FirstRow <= workout.LastRow {
				problems = append(problems, "workouts["+strconv.Itoa(i)+"]: its rows overlap the rows of workouts["+strconv.Itoa(j)+"]")
			}
		}
	}
	return problems
}

func workoutLabelsFromTheSheet(rows [][]string, layout GridLayout, problems []string) []string {
	for i, workout := range layout.Workouts {
		previousLastRow := 0
		for _, other := range layout.Workouts {
			if other.LastRow < workout.FirstRow {
				previousLastRow = max(previousLastRow, other.LastRow)
			}
		}
		area := cellArea{firstRow: previousLastRow + 1, lastRow: workout.FirstRow, firstColumn: 0, lastColumn: math.MaxInt}
		if !hasCell(rows, workout.Label, area) {
			problems = append(problems, "workouts["+strconv.Itoa(i)+"].label is not the text of a cell between the workout before and this workout's first row")
		}
	}
	return problems
}

func noExerciseRowLeftOut(rows [][]string, layout GridLayout, problems []string) []string {
	nameColumn := layout.NameColumn
	for number := 1; number <= len(rows); number++ {
		inAWorkout := false
		for _, w := range layout.Workouts {
			inAWorkout = inAWorkout || (w.FirstRow <= number && number <= w.LastRow)
		}
		row := rows[number-1]
		if inAWorkout || gridCell(row, &nameColumn) == nil {
			continue
		}
		hasRepetitions := false
		for _, week := range layout.Weeks {
			repsColumn := week.RepsColumn
			cell := gridCell(row, &repsColumn)
			hasRepetitions = hasRepetitions || (cell != nil && isRepetitions(*cell))
		}
		if hasRepetitions {
			problems = append(problems, "row "+strconv.Itoa(number)+" has an exercise name and repetitions but belongs to no workout")
		}
	}
	return problems
}
