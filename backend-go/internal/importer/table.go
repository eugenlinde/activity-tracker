package importer

import (
	"math"
	"regexp"
	"strings"
	"time"

	"activitytracker/internal/javafmt"
)

var (
	minWeight        = javafmt.MustDecimal("20.0")
	maxWeight        = javafmt.MustDecimal("400.0")
	kgPattern        = regexp.MustCompile(`(?i)kg`)
	spacePattern     = regexp.MustCompile(`[ \t\n\x0B\f\r\x{00a0}\x{202f}]`)
	decimalPattern   = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?$`)
	plainNumber      = regexp.MustCompile(`^[0-9]+$`)
	spreadsheetWhole = regexp.MustCompile(`^([0-9]+)[.,]0+$`)
	groupedThousand  = regexp.MustCompile(`^[0-9]{1,3}(?:[ ,.\x{00a0}\x{202f}][0-9]{3})+$`)
	nonDigit         = regexp.MustCompile(`[^0-9]`)
)

const maxSteps = 100_000

var allOrders = []DateOrder{DMY, MDY, YMD}

func isBlank(s string) bool {
	result := Strip(s) == ""
	return result
}

func blankRow(row []string) bool {
	for _, c := range row {
		if !isBlank(c) {
			return false
		}
	}
	return true
}

func tableCell(row []string, column *int) string {
	if column == nil || *column < 0 || *column >= len(row) {
		return ""
	}
	result := Strip(row[*column])
	return result
}

func filledWidth(row []string) int {
	width := len(row)
	for width > 0 && isBlank(row[width-1]) {
		width--
	}
	return width
}

func parseWeight(cell string) (javafmt.Decimal, bool) {
	withoutUnit := kgPattern.ReplaceAllString(cell, "")
	dotted := strings.ReplaceAll(withoutUnit, ",", ".")
	number := spacePattern.ReplaceAllString(dotted, "")
	if !decimalPattern.MatchString(number) {
		return javafmt.Decimal{}, false
	}
	parsed := javafmt.MustDecimal(number)
	value := parsed.Rescale(1, true)
	if value.Cmp(minWeight) < 0 || value.Cmp(maxWeight) > 0 {
		return javafmt.Decimal{}, false
	}
	return value, true
}

func parseSteps(cell string) (int, bool) {
	var digits string
	switch {
	case plainNumber.MatchString(cell):
		digits = cell
	case groupedThousand.MatchString(cell):
		digits = nonDigit.ReplaceAllString(cell, "")
	case spreadsheetWhole.MatchString(cell):
		digits = spreadsheetWhole.FindStringSubmatch(cell)[1]
	default:
		return 0, false
	}
	if len(digits) > 7 {
		return 0, false
	}
	value := atoi(digits)
	if value > maxSteps {
		return 0, false
	}
	return value, true
}

type orderedWeights struct {
	keys   []time.Time
	values map[time.Time]javafmt.Decimal
}

func newOrderedWeights() *orderedWeights {
	result := &orderedWeights{values: map[time.Time]javafmt.Decimal{}}
	return result
}

func (o *orderedWeights) put(date time.Time, value javafmt.Decimal) {
	o.remove(date)
	o.keys = append(o.keys, date)
	o.values[date] = value
}

func (o *orderedWeights) remove(date time.Time) {
	if _, ok := o.values[date]; !ok {
		return
	}
	delete(o.values, date)
	for i, k := range o.keys {
		if k.Equal(date) {
			o.keys = append(o.keys[:i], o.keys[i+1:]...)
			break
		}
	}
}

func (o *orderedWeights) rows() []WeightRow {
	result := make([]WeightRow, 0, len(o.keys))
	for _, k := range o.keys {
		result = append(result, WeightRow{Date: k, WeightKg: o.values[k]})
	}
	return result
}

type orderedSteps struct {
	keys   []time.Time
	values map[time.Time]int
}

func newOrderedSteps() *orderedSteps {
	result := &orderedSteps{values: map[time.Time]int{}}
	return result
}

func (o *orderedSteps) put(date time.Time, value int) {
	if _, ok := o.values[date]; ok {
		for i, k := range o.keys {
			if k.Equal(date) {
				o.keys = append(o.keys[:i], o.keys[i+1:]...)
				break
			}
		}
	}
	o.keys = append(o.keys, date)
	o.values[date] = value
}

func (o *orderedSteps) rows() []StepsRow {
	result := make([]StepsRow, 0, len(o.keys))
	for _, k := range o.keys {
		result = append(result, StepsRow{Date: k, Steps: o.values[k]})
	}
	return result
}

func ReadTable(rows [][]string, mapping TableMapping) TableRows {
	weights := newOrderedWeights()
	steps := newOrderedSteps()
	unreadable := 0
	start := min(max(mapping.HeaderRows, 0), len(rows))
	var dataRows [][]string
	for _, row := range rows[start:] {
		if !blankRow(row) {
			dataRows = append(dataRows, row)
		}
	}
	order := tableDateOrder(dataRows, mapping)
	headerWidth := math.MaxInt
	if mapping.HeaderRows > 0 && mapping.HeaderRows <= len(rows) {
		headerWidth = len(rows[mapping.HeaderRows-1])
	}
	dateColumn := mapping.DateColumn
	for _, row := range dataRows {
		weightCell := tableCell(row, mapping.WeightColumn)
		stepsCell := tableCell(row, mapping.StepsColumn)
		if filledWidth(row) > headerWidth {
			unreadable++
			continue
		}
		date, ok := readDate(tableCell(row, &dateColumn), order)
		if !ok {
			unreadable++
			continue
		}
		if !isBlank(weightCell) {
			if weight, ok := parseWeight(weightCell); ok {
				weights.put(date, weight)
			} else {
				unreadable++
			}
		}
		if !isBlank(stepsCell) {
			if count, ok := parseSteps(stepsCell); ok {
				steps.put(date, count)
			} else {
				unreadable++
			}
		}
	}
	result := TableRows{Weights: weights.rows(), Steps: steps.rows(), Unreadable: unreadable}
	return result
}

func ordersWithFirst(given DateOrder) []DateOrder {
	orders := []DateOrder{given}
	for _, o := range allOrders {
		if o != given {
			orders = append(orders, o)
		}
	}
	return orders
}

func tableDateOrder(dataRows [][]string, mapping TableMapping) DateOrder {
	best := mapping.DateOrder
	bestCount := -1
	bestSpan := math.MaxInt
	dateColumn := mapping.DateColumn
	for _, order := range ordersWithFirst(mapping.DateOrder) {
		var dates []time.Time
		for _, row := range dataRows {
			if d, ok := readDate(tableCell(row, &dateColumn), order); ok {
				dates = append(dates, d)
			}
		}
		span := math.MaxInt
		if len(dates) > 0 {
			lo, hi := dates[0], dates[0]
			for _, d := range dates {
				if d.Before(lo) {
					lo = d
				}
				if d.After(hi) {
					hi = d
				}
			}
			span = daysBetween(lo, hi)
		}
		if len(dates) > bestCount || (len(dates) == bestCount && span < bestSpan) {
			best = order
			bestCount = len(dates)
			bestSpan = span
		}
	}
	return best
}
