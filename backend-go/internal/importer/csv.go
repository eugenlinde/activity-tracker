package importer

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

const delimiterSampleLines = 20

var delimiters = []rune{'\t', ';', ','}

func Decode(b []byte) string {
	text := string(b)
	if !utf8.Valid(b) {
		decoded, err := charmap.Windows1257.NewDecoder().Bytes(b)
		if err == nil {
			text = string(decoded)
		}
	}
	result := strings.TrimPrefix(text, "\uFEFF")
	return result
}

func Parse(text string) [][]string {
	delimiter := guessDelimiter(text)
	rows := parseWith(text, delimiter)
	return rows
}

func javaLines(text string) []string {
	var lines []string
	start := 0
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if c != '\n' && c != '\r' {
			continue
		}
		lines = append(lines, string(runes[start:i]))
		if c == '\r' && i+1 < len(runes) && runes[i+1] == '\n' {
			i++
		}
		start = i + 1
	}
	if start < len(runes) {
		lines = append(lines, string(runes[start:]))
	}
	return lines
}

func guessDelimiter(text string) rune {
	lines := javaLines(text)
	if len(lines) > delimiterSampleLines {
		lines = lines[:delimiterSampleLines]
	}
	sample := strings.Join(lines, "\n")
	best := ','
	bestScore := 0
	for _, delimiter := range delimiters {
		rows := parseWith(sample, delimiter)
		score := consistentRows(rows)
		if score > bestScore {
			best = delimiter
			bestScore = score
		}
	}
	return best
}

func consistentRows(rows [][]string) int {
	perWidth := map[int]int{}
	for _, row := range rows {
		perWidth[len(row)]++
	}
	score := 0
	for width, count := range perWidth {
		if width >= 2 && count > score {
			score = count
		}
	}
	return score
}

func parseWith(text string, delimiter rune) [][]string {
	runes := []rune(text)
	rows := [][]string{}
	var row []string
	var cell strings.Builder
	quoted := false
	rowHasContent := false
	cellStart := true
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if quoted {
			switch {
			case c == '"' && i+1 < len(runes) && runes[i+1] == '"':
				cell.WriteRune('"')
				i++
			case c == '"':
				quoted = false
			default:
				cell.WriteRune(c)
			}
			continue
		}
		switch {
		case c == '"' && cellStart:
			quoted = true
			rowHasContent = true
			cellStart = false
		case c == delimiter:
			row = append(row, cell.String())
			cell.Reset()
			rowHasContent = true
			cellStart = true
		case c == '\n' || c == '\r':
			if c == '\r' && i+1 < len(runes) && runes[i+1] == '\n' {
				i++
			}
			if rowHasContent || cell.Len() > 0 {
				row = append(row, cell.String())
				rows = append(rows, row)
			}
			row = nil
			cell.Reset()
			rowHasContent = false
			cellStart = true
		default:
			cell.WriteRune(c)
			cellStart = false
		}
	}
	if rowHasContent || cell.Len() > 0 {
		row = append(row, cell.String())
		rows = append(rows, row)
	}
	return rows
}

func GridText(rows [][]string) string {
	var lines []string
	for number := 1; number <= len(rows); number++ {
		row := rows[number-1]
		var cells []string
		for column, raw := range row {
			text := javaWhitespace.ReplaceAllString(Strip(raw), " ")
			if text != "" {
				cells = append(cells, "["+itoa(column)+"] "+text)
			}
		}
		if len(cells) > 0 {
			lines = append(lines, itoa(number)+": "+strings.Join(cells, " | "))
		}
	}
	result := strings.Join(lines, "\n")
	return result
}
