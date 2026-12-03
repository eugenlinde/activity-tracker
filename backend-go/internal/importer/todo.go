package importer

import (
	"context"
	"net/http"
	"time"
)

func Decode(b []byte) string {
	return string(b)
}

func Parse(text string) [][]string {
	return nil
}

func ReadTable(rows [][]string, mapping TableMapping) TableRows {
	return TableRows{}
}

func ReadDayGrid(rows [][]string, mapping DayGridMapping, year, yearHint *int, today time.Time) DayGridRows {
	return DayGridRows{}
}

func ReadGrid(rows [][]string, layout GridLayout) GridRows {
	return GridRows{}
}

type Mapper struct {
	BaseURL string
	APIKey  string
	Model   string
	HTTP    *http.Client
}

func (m *Mapper) Analyse(ctx context.Context, head string) (FileAnalysis, error) {
	return FileAnalysis{}, &MappingError{Reason: "not ported"}
}

func (m *Mapper) GridLayout(ctx context.Context, rows [][]string) (GridLayout, error) {
	return GridLayout{}, &MappingError{Reason: "not ported"}
}
