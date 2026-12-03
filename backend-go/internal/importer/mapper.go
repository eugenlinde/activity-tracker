package importer

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"activitytracker/internal/web"
)

var (
	//go:embed llm/import-analysis-prompt.txt
	analysisPrompt string
	//go:embed llm/import-analysis-schema.json
	analysisSchema json.RawMessage
	//go:embed llm/import-grid-prompt.txt
	gridPrompt string
	//go:embed llm/import-grid-schema.json
	gridSchema json.RawMessage
)

const (
	maxAttempts       = 2
	analysisMaxTokens = 1000
	gridMaxTokens     = 8000
	finishCutOff      = "length"
	notRequiredShape  = "the answer was not JSON of the required shape"
)

type Mapper struct {
	BaseURL string
	APIKey  string
	Model   string
	HTTP    *http.Client
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type jsonSchemaFormat struct {
	Name   string          `json:"name"`
	Strict bool            `json:"strict"`
	Schema json.RawMessage `json:"schema"`
}

type responseFormat struct {
	Type       string           `json:"type"`
	JSONSchema jsonSchemaFormat `json:"json_schema"`
}

type chatRequest struct {
	Model          string         `json:"model"`
	Messages       []chatMessage  `json:"messages"`
	ResponseFormat responseFormat `json:"response_format"`
	Temperature    float64        `json:"temperature"`
	MaxTokens      int            `json:"max_tokens"`
}

type chatResponse struct {
	Choices []struct {
		Message *struct {
			Content *string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     *int `json:"prompt_tokens"`
		CompletionTokens *int `json:"completion_tokens"`
	} `json:"usage"`
}

type question struct {
	prompt     string
	schemaName string
	schema     json.RawMessage
	content    string
	maxTokens  int
}

func (m *Mapper) Analyse(ctx context.Context, head string) (FileAnalysis, error) {
	q := question{prompt: analysisPrompt, schemaName: "file_analysis", schema: analysisSchema, content: head, maxTokens: analysisMaxTokens}
	var result FileAnalysis
	err := m.ask(ctx, q, func(content string) []string {
		analysis, problems := parseAnalysis(content)
		result = analysis
		return problems
	})
	return result, err
}

func (m *Mapper) GridLayout(ctx context.Context, rows [][]string) (GridLayout, error) {
	q := question{prompt: gridPrompt, schemaName: "grid_layout", schema: gridSchema, content: GridText(rows), maxTokens: gridMaxTokens}
	var result GridLayout
	err := m.ask(ctx, q, func(content string) []string {
		layout, problems := parseLayout(content)
		if len(problems) == 0 {
			problems = LayoutProblems(rows, layout)
		}
		result = layout
		return problems
	})
	return result, err
}

func (m *Mapper) ask(ctx context.Context, q question, check func(string) []string) error {
	messages := []chatMessage{{Role: "system", Content: q.prompt}, {Role: "user", Content: q.content}}
	var problems []string
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		content, err := m.complete(ctx, q, messages)
		if err != nil {
			return err
		}
		problems = check(content)
		if len(problems) == 0 {
			return nil
		}
		slog.Warn("Import mapping attempt rejected", "schema", q.schemaName, "attempt", attempt, "problems", problems)
		messages = append(messages,
			chatMessage{Role: "assistant", Content: content},
			chatMessage{Role: "user", Content: "That answer was rejected. Fix these problems and answer again with the complete JSON:\n" + strings.Join(problems, "\n")})
	}
	reason := "The model's answer was still unusable after " + strconv.Itoa(maxAttempts) + " attempts: " + strings.Join(problems, "; ")
	return &MappingError{Reason: reason}
}

func (m *Mapper) complete(ctx context.Context, q question, messages []chatMessage) (string, error) {
	request := chatRequest{
		Model:          m.Model,
		Messages:       messages,
		ResponseFormat: responseFormat{Type: "json_schema", JSONSchema: jsonSchemaFormat{Name: q.schemaName, Strict: true, Schema: q.schema}},
		Temperature:    0.0,
		MaxTokens:      q.maxTokens,
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return "", err
	}
	endpoint := strings.TrimRight(m.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", &MappingError{Reason: "The model could not be reached (" + err.Error() + ")"}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+m.APIKey)
	resp, err := m.HTTP.Do(req)
	if err != nil {
		return "", &MappingError{Reason: "The model could not be reached (" + transportReason(err) + ")"}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", &MappingError{Reason: "The model could not be reached (read failed)"}
	}
	if resp.StatusCode >= 400 {
		return "", &MappingError{Reason: fmt.Sprintf("The model could not be reached (upstream status %d)", resp.StatusCode)}
	}
	var parsed chatResponse
	if json.Unmarshal(body, &parsed) != nil {
		return "", &MappingError{Reason: "The model could not be reached (unreadable response)"}
	}
	if len(parsed.Choices) == 0 || parsed.Choices[0].Message == nil || parsed.Choices[0].Message.Content == nil {
		return "", &MappingError{Reason: "The model returned no answer"}
	}
	choice := parsed.Choices[0]
	slog.Info("Import mapping attempt", "schema", q.schemaName, "model", m.Model)
	if choice.FinishReason == finishCutOff {
		return "", &MappingError{Reason: "The model's answer was cut off before it was complete"}
	}
	content := *choice.Message.Content
	return content, nil
}

func transportReason(err error) string {
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.Timeout() {
		return "timeout"
	}
	return "request failed"
}

type rawTable struct {
	HeaderRows   web.Int  `json:"headerRows"`
	DateColumn   web.Int  `json:"dateColumn"`
	DateOrder    web.Enum `json:"dateOrder"`
	WeightColumn web.Int  `json:"weightColumn"`
	StepsColumn  web.Int  `json:"stepsColumn"`
}

type rawDayGrid struct {
	LabelColumn web.Int    `json:"labelColumn"`
	DateLabel   web.String `json:"dateLabel"`
	WeightLabel web.String `json:"weightLabel"`
	StepsLabel  web.String `json:"stepsLabel"`
	DateOrder   web.Enum   `json:"dateOrder"`
}

type rawAnalysis struct {
	Kind    web.Enum    `json:"kind"`
	Table   *rawTable   `json:"table"`
	DayGrid *rawDayGrid `json:"dayGrid"`
}

type rawWeek struct {
	Label               web.String `json:"label"`
	WeightColumn        web.Int    `json:"weightColumn"`
	RepsColumn          web.Int    `json:"repsColumn"`
	RepsInReserveColumn web.Int    `json:"repsInReserveColumn"`
	CommentColumn       web.Int    `json:"commentColumn"`
}

type rawWorkout struct {
	Label    web.String `json:"label"`
	FirstRow web.Int    `json:"firstRow"`
	LastRow  web.Int    `json:"lastRow"`
}

type rawLayout struct {
	NameColumn       web.Int        `json:"nameColumn"`
	TargetRepsColumn web.Int        `json:"targetRepsColumn"`
	VideoColumn      web.Int        `json:"videoColumn"`
	Weeks            *[]*rawWeek    `json:"weeks"`
	Workouts         *[]*rawWorkout `json:"workouts"`
}

func decodeObject(content string, target any) bool {
	trimmed := strings.TrimSpace(content)
	if !strings.HasPrefix(trimmed, "{") {
		return false
	}
	result := json.Unmarshal([]byte(trimmed), target) == nil
	return result
}

type problemList struct {
	items []string
}

func (p *problemList) add(path, message string) {
	p.items = append(p.items, path+": "+message)
}

func (p *problemList) between(path string, value *int64, bounds [2]int64) {
	if value == nil {
		return
	}
	if *value < bounds[0] {
		p.add(path, web.MinMessage(bounds[0]))
	}
	if *value > bounds[1] {
		p.add(path, web.MaxMessage(bounds[1]))
	}
}

func (p *problemList) notBlank(path string, value *string, maxLength int) {
	if value == nil || isBlank(*value) {
		p.add(path, web.MsgNotBlank)
	}
	p.size(path, value, maxLength)
}

func (p *problemList) size(path string, value *string, maxLength int) {
	if value != nil && javaLength(*value) > maxLength {
		p.add(path, web.SizeMessage(0, maxLength))
	}
}

func validOrder(e web.Enum) bool {
	result := e.Check(string(DMY), string(MDY), string(YMD))
	return result
}

func intValue(v web.Int) int {
	if v.V == nil {
		return 0
	}
	return int(*v.V)
}

func intPointer(v web.Int) *int {
	if v.V == nil {
		return nil
	}
	n := int(*v.V)
	return &n
}

func parseAnalysis(content string) (FileAnalysis, []string) {
	var raw rawAnalysis
	if !decodeObject(content, &raw) || !raw.Kind.Check(KindWorkoutGrid, KindTable, KindDayGrid, KindUnknown) {
		return FileAnalysis{}, []string{notRequiredShape}
	}
	if (raw.Table != nil && !validOrder(raw.Table.DateOrder)) || (raw.DayGrid != nil && !validOrder(raw.DayGrid.DateOrder)) {
		return FileAnalysis{}, []string{notRequiredShape}
	}
	p := &problemList{}
	if raw.Kind.V == nil {
		p.add("kind", web.MsgNotNull)
	}
	var analysis FileAnalysis
	if raw.Kind.V != nil {
		analysis.Kind = *raw.Kind.V
	}
	if t := raw.Table; t != nil {
		p.between("table.headerRows", t.HeaderRows.V, [2]int64{0, 50})
		p.between("table.dateColumn", t.DateColumn.V, [2]int64{0, 200})
		if t.DateOrder.V == nil {
			p.add("table.dateOrder", web.MsgNotNull)
		}
		p.between("table.weightColumn", t.WeightColumn.V, [2]int64{0, 200})
		p.between("table.stepsColumn", t.StepsColumn.V, [2]int64{0, 200})
		analysis.Table = &TableMapping{
			HeaderRows: intValue(t.HeaderRows), DateColumn: intValue(t.DateColumn), DateOrder: enumOrder(t.DateOrder),
			WeightColumn: intPointer(t.WeightColumn), StepsColumn: intPointer(t.StepsColumn),
		}
	}
	if g := raw.DayGrid; g != nil {
		p.between("dayGrid.labelColumn", g.LabelColumn.V, [2]int64{0, 200})
		p.notBlank("dayGrid.dateLabel", g.DateLabel.V, 100)
		p.size("dayGrid.weightLabel", g.WeightLabel.V, 100)
		p.size("dayGrid.stepsLabel", g.StepsLabel.V, 100)
		if g.DateOrder.V == nil {
			p.add("dayGrid.dateOrder", web.MsgNotNull)
		}
		analysis.DayGrid = &DayGridMapping{
			LabelColumn: intValue(g.LabelColumn), DateLabel: g.DateLabel.Value(), WeightLabel: g.WeightLabel.V,
			StepsLabel: g.StepsLabel.V, DateOrder: enumOrder(g.DateOrder),
		}
	}
	if len(p.items) > 0 {
		return analysis, p.items
	}
	problems := analysisProblems(analysis)
	return analysis, problems
}

func javaValueOf(text *string) string {
	if text == nil {
		return "null"
	}
	return *text
}

func analysisProblems(analysis FileAnalysis) []string {
	if analysis.Kind == KindDayGrid {
		grid := analysis.DayGrid
		if grid == nil {
			return []string{"dayGrid: must be given when kind is DAY_GRID"}
		}
		if grid.WeightLabel == nil && grid.StepsLabel == nil {
			return []string{"dayGrid: weightLabel and stepsLabel are both null; a DAY_GRID needs at least one of them"}
		}
		dateLabel := strings.ToLower(Strip(grid.DateLabel))
		weightLabel := strings.ToLower(Strip(javaValueOf(grid.WeightLabel)))
		stepsLabel := strings.ToLower(Strip(javaValueOf(grid.StepsLabel)))
		if dateLabel == weightLabel || dateLabel == stepsLabel {
			return []string{"dayGrid: dateLabel is the same as weightLabel or stepsLabel; they are different rows"}
		}
		return nil
	}
	if analysis.Kind != KindTable {
		return nil
	}
	if analysis.Table == nil {
		return []string{"table: must be given when kind is TABLE"}
	}
	if analysis.Table.WeightColumn == nil && analysis.Table.StepsColumn == nil {
		return []string{"table: weightColumn and stepsColumn are both null; a TABLE needs at least one of them"}
	}
	return nil
}

func (p *problemList) positiveOrZero(path string, value *int64) {
	if value != nil && *value < 0 {
		p.add(path, web.MinMessage(0))
	}
}

func (p *problemList) positive(path string, value *int64) {
	if value == nil {
		p.add(path, web.MsgNotNull)
		return
	}
	if *value <= 0 {
		p.add(path, "must be greater than 0")
	}
}

func parseLayout(content string) (GridLayout, []string) {
	var raw rawLayout
	if !decodeObject(content, &raw) {
		return GridLayout{}, []string{notRequiredShape}
	}
	p := &problemList{}
	if raw.NameColumn.V == nil {
		p.add("nameColumn", web.MsgNotNull)
	}
	p.positiveOrZero("nameColumn", raw.NameColumn.V)
	p.positiveOrZero("targetRepsColumn", raw.TargetRepsColumn.V)
	p.positiveOrZero("videoColumn", raw.VideoColumn.V)
	layout := GridLayout{NameColumn: intValue(raw.NameColumn), TargetRepsColumn: intPointer(raw.TargetRepsColumn), VideoColumn: intPointer(raw.VideoColumn)}
	if raw.Weeks == nil {
		p.add("weeks", web.MsgNotNull)
	} else {
		if len(*raw.Weeks) > 60 {
			p.add("weeks", web.SizeMessage(0, 60))
		}
		for i, w := range *raw.Weeks {
			path := "weeks[" + strconv.Itoa(i) + "]"
			if w == nil {
				p.add(path+".<list element>", web.MsgNotNull)
				continue
			}
			p.notBlank(path+".label", w.Label.V, 100)
			p.positiveOrZero(path+".weightColumn", w.WeightColumn.V)
			if w.RepsColumn.V == nil {
				p.add(path+".repsColumn", web.MsgNotNull)
			}
			p.positiveOrZero(path+".repsColumn", w.RepsColumn.V)
			p.positiveOrZero(path+".repsInReserveColumn", w.RepsInReserveColumn.V)
			p.positiveOrZero(path+".commentColumn", w.CommentColumn.V)
			layout.Weeks = append(layout.Weeks, GridWeek{
				Label: w.Label.Value(), WeightColumn: intPointer(w.WeightColumn), RepsColumn: intValue(w.RepsColumn),
				RepsInReserveColumn: intPointer(w.RepsInReserveColumn), CommentColumn: intPointer(w.CommentColumn),
			})
		}
	}
	if raw.Workouts == nil {
		p.add("workouts", web.MsgNotNull)
	} else {
		if len(*raw.Workouts) > 30 {
			p.add("workouts", web.SizeMessage(0, 30))
		}
		for i, w := range *raw.Workouts {
			path := "workouts[" + strconv.Itoa(i) + "]"
			if w == nil {
				p.add(path+".<list element>", web.MsgNotNull)
				continue
			}
			p.notBlank(path+".label", w.Label.V, 100)
			p.positive(path+".firstRow", w.FirstRow.V)
			p.positive(path+".lastRow", w.LastRow.V)
			layout.Workouts = append(layout.Workouts, GridWorkout{Label: w.Label.Value(), FirstRow: intValue(w.FirstRow), LastRow: intValue(w.LastRow)})
		}
	}
	return layout, p.items
}

func enumOrder(e web.Enum) DateOrder {
	if e.V == nil {
		return ""
	}
	result := DateOrder(*e.V)
	return result
}
