package importer

import (
	"regexp"
	"strconv"
	"time"
)

const ws = `[ \t\n\x0B\f\r]`

var (
	threeNumbers = regexp.MustCompile(`^` + ws + `*([0-9]{1,4})[./\-]([0-9]{1,2})[./\-]([0-9]{1,4})(?:[ T].*)?` + ws + `*$`)
	dayAndMonth  = regexp.MustCompile(`^` + ws + `*([0-9]{1,2})[./\-]([0-9]{1,2})\.?` + ws + `*$`)
)

const (
	earliestYear = 1990
	latestYear   = 2100
)

func itoa(n int) string {
	result := strconv.Itoa(n)
	return result
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func localDate(year, month, day int) (time.Time, bool) {
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return time.Time{}, false
	}
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	ok := t.Year() == year && int(t.Month()) == month && t.Day() == day
	return t, ok
}

func looksLikeDate(cell string) bool {
	result := threeNumbers.MatchString(cell)
	return result
}

func fullYear(year int) int {
	if year < 100 {
		return 2000 + year
	}
	return year
}

func readDate(cell string, order DateOrder) (time.Time, bool) {
	m := threeNumbers.FindStringSubmatch(cell)
	if m == nil {
		return time.Time{}, false
	}
	first, second, third := atoi(m[1]), atoi(m[2]), atoi(m[3])
	var date time.Time
	var ok bool
	switch order {
	case MDY:
		date, ok = localDate(fullYear(third), first, second)
	case YMD:
		date, ok = localDate(fullYear(first), second, third)
	default:
		date, ok = localDate(fullYear(third), second, first)
	}
	if !ok || date.Year() < earliestYear || date.Year() > latestYear {
		return time.Time{}, false
	}
	return date, true
}

func daysBetween(a, b time.Time) int {
	result := int(b.Sub(a).Hours() / 24)
	return result
}
