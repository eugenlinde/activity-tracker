package importer

import (
	"strings"
	"time"
)

const (
	monthsBackForNewYear = 6
	longestWeekGap       = 62
	commonYear           = 2023
	leapYear             = 2024
	daysInLeapYear       = 366
)

type gridDay struct {
	column  int
	day     int
	month   int
	year    *int
	yearsOn int
}

type gridWeek struct {
	days              []*gridDay
	dateShapedColumns []int
	otherColumns      []int
	wellFormed        bool
	hasYears          bool
	weightRow         []string
	stepsRow          []string
	placed            bool
}

func dayDate(year *int, d *gridDay) (time.Time, bool) {
	if year == nil {
		return time.Time{}, false
	}
	result, ok := localDate(*year, d.month, d.day)
	return result, ok
}

func fixedYear(year int) func(*gridDay) (time.Time, bool) {
	return func(d *gridDay) (time.Time, bool) {
		return dayDate(&year, d)
	}
}

func ownYear(d *gridDay) (time.Time, bool) {
	result, ok := dayDate(d.year, d)
	return result, ok
}

func followEachOther(days []*gridDay, date func(*gridDay) (time.Time, bool)) bool {
	var previous *gridDay
	var previousDate time.Time
	for _, d := range days {
		current, ok := date(d)
		if !ok {
			return false
		}
		if previous != nil && daysBetween(previousDate, current) != d.column-previous.column {
			return false
		}
		previous = d
		previousDate = current
	}
	result := len(days) > 0
	return result
}

func newGridWeek(dateRow []string, labelColumn int, order DateOrder) *gridWeek {
	w := &gridWeek{}
	broken := false
	for column, cell := range dateRow {
		if column == labelColumn || isBlank(cell) {
			continue
		}
		full, fullOK := readDate(cell, order)
		dm := dayAndMonth.FindStringSubmatch(cell)
		switch {
		case fullOK:
			year := full.Year()
			w.days = append(w.days, &gridDay{column: column, day: full.Day(), month: int(full.Month()), year: &year})
			w.dateShapedColumns = append(w.dateShapedColumns, column)
		case dm != nil:
			first, second := atoi(dm[1]), atoi(dm[2])
			d := &gridDay{column: column, day: second, month: first}
			if order == DMY {
				d = &gridDay{column: column, day: first, month: second}
			}
			w.dateShapedColumns = append(w.dateShapedColumns, column)
			if _, ok := localDate(leapYear, d.month, d.day); ok {
				w.days = append(w.days, d)
			} else {
				broken = true
			}
		case looksLikeDate(cell):
			w.dateShapedColumns = append(w.dateShapedColumns, column)
			broken = true
		default:
			w.otherColumns = append(w.otherColumns, column)
		}
	}
	allWithYear := len(w.days) > 0
	noneWithYear := true
	for _, d := range w.days {
		if d.year == nil {
			allWithYear = false
		} else {
			noneWithYear = false
		}
	}
	w.hasYears = allWithYear
	switch {
	case broken || len(w.days) == 0:
		w.wellFormed = false
	case allWithYear:
		w.wellFormed = followEachOther(w.days, ownYear)
	default:
		w.wellFormed = noneWithYear && (followEachOther(w.days, w.inYear(commonYear)) || followEachOther(w.days, w.inYear(leapYear)))
	}
	return w
}

func (w *gridWeek) inYear(year int) func(*gridDay) (time.Time, bool) {
	yearsOn := map[*gridDay]int{}
	on := 0
	var previous *gridDay
	for _, d := range w.days {
		if previous != nil && previous.month-d.month >= monthsBackForNewYear {
			on++
		}
		yearsOn[d] = on
		previous = d
	}
	return func(d *gridDay) (time.Time, bool) {
		y := year + yearsOn[d]
		return dayDate(&y, d)
	}
}

func filled(row []string, column int) bool {
	result := row != nil && column < len(row) && !isBlank(row[column])
	return result
}

func (w *gridWeek) valuesUnder(columns []int) int {
	values := 0
	for _, column := range columns {
		if filled(w.weightRow, column) {
			values++
		}
		if filled(w.stepsRow, column) {
			values++
		}
	}
	return values
}

func normalise(text string) string {
	spaced := strings.NewReplacer(" ", " ", " ", " ").Replace(text)
	result := javaWhitespace.ReplaceAllString(Strip(spaced), " ")
	return result
}

func gridLabel(text string) string {
	result := strings.ToLower(normalise(text))
	return result
}

func optionalLabel(text *string) *string {
	if text == nil {
		return nil
	}
	result := gridLabel(*text)
	return &result
}

func readWeeks(rows [][]string, mapping DayGridMapping, order DateOrder) []*gridWeek {
	dateLabel := gridLabel(mapping.DateLabel)
	weightLabel := optionalLabel(mapping.WeightLabel)
	stepsLabel := optionalLabel(mapping.StepsLabel)
	var weeks []*gridWeek
	var current *gridWeek
	for _, row := range rows {
		label := ""
		if mapping.LabelColumn >= 0 && mapping.LabelColumn < len(row) {
			label = gridLabel(row[mapping.LabelColumn])
		}
		switch {
		case label == dateLabel:
			current = newGridWeek(row, mapping.LabelColumn, order)
			weeks = append(weeks, current)
		case label == "":
			current = nil
		case current != nil && weightLabel != nil && label == *weightLabel && current.weightRow == nil:
			current.weightRow = row
		case current != nil && stepsLabel != nil && label == *stepsLabel && current.stepsRow == nil:
			current.stepsRow = row
		}
	}
	return weeks
}

func dayOfYear(d *gridDay) int {
	t, _ := localDate(leapYear, d.month, d.day)
	result := t.YearDay()
	return result
}

func isLaterInTheYear(d, other *gridDay) bool {
	result := d.month > other.month || (d.month == other.month && d.day > other.day)
	return result
}

func isLater(d, other *gridDay) bool {
	result := d.yearsOn > other.yearsOn || (d.yearsOn == other.yearsOn && isLaterInTheYear(d, other))
	return result
}

func floorMod(a, b int) int {
	m := a % b
	if m != 0 && (m < 0) != (b < 0) {
		m += b
	}
	return m
}

func newestFirst(weeks []*gridWeek) bool {
	earlier, later := 0, 0
	for i := 1; i < len(weeks); i++ {
		step := floorMod(dayOfYear(weeks[i].days[0])-dayOfYear(weeks[i-1].days[0]), daysInLeapYear)
		if step > 0 && step <= daysInLeapYear/2 {
			later++
		} else {
			earlier++
		}
	}
	result := earlier > later
	return result
}

func yearsOnWithMostDays(placed []*gridWeek) int {
	var keys []int
	counts := map[int]int{}
	for _, w := range placed {
		for _, d := range w.days {
			if _, ok := counts[d.yearsOn]; !ok {
				keys = append(keys, d.yearsOn)
			}
			counts[d.yearsOn]++
		}
	}
	best, most := 0, -1
	for _, k := range keys {
		if counts[k] > most || (counts[k] == most && k < best) {
			best = k
			most = counts[k]
		}
	}
	return best
}

func lastDayWithAValue(placed []*gridWeek) *gridDay {
	var last *gridDay
	for _, w := range placed {
		for _, d := range w.days {
			weight := false
			if filled(w.weightRow, d.column) {
				_, weight = parseWeight(Strip(w.weightRow[d.column]))
			}
			steps := false
			if filled(w.stepsRow, d.column) {
				count, ok := parseSteps(Strip(w.stepsRow[d.column]))
				steps = ok && count > 0
			}
			if (weight || steps) && (last == nil || isLater(d, last)) {
				last = d
			}
		}
	}
	return last
}

type dayGridAttempt struct {
	rows                  DayGridRows
	daysInWellFormedWeeks int
}

type attemptInput struct {
	year, yearHint *int
	today          time.Time
}

func placeWeeks(weeks []*gridWeek) []*gridWeek {
	var withoutYear []*gridWeek
	for _, w := range weeks {
		if w.wellFormed && !w.hasYears {
			withoutYear = append(withoutYear, w)
		}
	}
	inOrder := withoutYear
	if newestFirst(withoutYear) {
		inOrder = make([]*gridWeek, len(withoutYear))
		for i, w := range withoutYear {
			inOrder[len(withoutYear)-1-i] = w
		}
	}
	var placed []*gridWeek
	var last *gridDay
	for _, w := range inOrder {
		first := w.days[0]
		yearsOn := 0
		if last != nil {
			yearsOn = last.yearsOn + 1
			if isLaterInTheYear(first, last) {
				yearsOn = last.yearsOn
			}
			gap := (yearsOn-last.yearsOn)*daysInLeapYear + dayOfYear(first) - dayOfYear(last)
			if gap > longestWeekGap {
				continue
			}
		}
		var previous *gridDay
		for _, d := range w.days {
			if previous != nil && previous.month-d.month >= monthsBackForNewYear {
				yearsOn++
			}
			d.yearsOn = yearsOn
			previous = d
		}
		w.placed = true
		placed = append(placed, w)
		last = previous
	}
	return placed
}

func chooseYear(placed []*gridWeek, in attemptInput) *int {
	if len(placed) == 0 {
		return nil
	}
	mostDays := yearsOnWithMostDays(placed)
	lastFilled := lastDayWithAValue(placed)
	notInTheFuture := func(candidate int) bool {
		if lastFilled == nil {
			return true
		}
		y := candidate + lastFilled.yearsOn - mostDays
		date, ok := dayDate(&y, lastFilled)
		return !ok || !date.After(in.today)
	}
	var assumed int
	switch {
	case in.year != nil:
		assumed = *in.year
	case in.yearHint != nil && notInTheFuture(*in.yearHint):
		assumed = *in.yearHint
	default:
		guess := in.today.Year()
		if lastFilled != nil {
			guess -= lastFilled.yearsOn - mostDays
		}
		assumed = guess
		if !notInTheFuture(guess) {
			assumed = guess - 1
		}
	}
	for _, w := range placed {
		for _, d := range w.days {
			y := assumed + d.yearsOn - mostDays
			d.year = &y
		}
	}
	return &assumed
}

func runAttempt(weeks []*gridWeek, in attemptInput) dayGridAttempt {
	placed := placeWeeks(weeks)
	assumedYear := chooseYear(placed, in)
	weights := newOrderedWeights()
	steps := newOrderedSteps()
	unreadable := 0
	daysInWellFormed := 0
	yearWasNeeded := false
	for _, w := range weeks {
		if w.wellFormed {
			daysInWellFormed += len(w.days)
		}
		readable := w.wellFormed && (w.hasYears || w.placed) && followEachOther(w.days, ownYear)
		if !readable {
			columns := w.dateShapedColumns
			if len(columns) == 0 {
				columns = w.otherColumns
			}
			unreadable += w.valuesUnder(columns)
			continue
		}
		firstColumn := w.days[0].column
		lastColumn := w.days[len(w.days)-1].column
		var between []int
		for _, c := range w.otherColumns {
			if c > firstColumn && c < lastColumn {
				between = append(between, c)
			}
		}
		unreadable += w.valuesUnder(between)
		for _, d := range w.days {
			when, _ := ownYear(d)
			if filled(w.weightRow, d.column) {
				yearWasNeeded = yearWasNeeded || !w.hasYears
				if weight, ok := parseWeight(Strip(w.weightRow[d.column])); ok {
					weights.put(when, weight)
				} else {
					unreadable++
				}
			}
			if filled(w.stepsRow, d.column) {
				yearWasNeeded = yearWasNeeded || !w.hasYears
				if count, ok := parseSteps(Strip(w.stepsRow[d.column])); ok {
					steps.put(when, count)
				} else {
					unreadable++
				}
			}
		}
	}
	table := TableRows{Weights: weights.rows(), Steps: steps.rows(), Unreadable: unreadable}
	rows := DayGridRows{Table: table}
	if yearWasNeeded {
		rows.AssumedYear = assumedYear
	}
	result := dayGridAttempt{rows: rows, daysInWellFormedWeeks: daysInWellFormed}
	return result
}

func ReadDayGrid(rows [][]string, mapping DayGridMapping, year, yearHint *int, today time.Time) DayGridRows {
	var orders []DateOrder
	for _, o := range []DateOrder{mapping.DateOrder, DMY, MDY, YMD} {
		seen := false
		for _, existing := range orders {
			seen = seen || existing == o
		}
		if !seen {
			orders = append(orders, o)
		}
	}
	in := attemptInput{year: year, yearHint: yearHint, today: today}
	var best *dayGridAttempt
	for _, order := range orders {
		weeks := readWeeks(rows, mapping, order)
		attempt := runAttempt(weeks, in)
		if best == nil || attempt.daysInWellFormedWeeks > best.daysInWellFormedWeeks {
			best = &attempt
		}
	}
	result := best.rows
	return result
}
