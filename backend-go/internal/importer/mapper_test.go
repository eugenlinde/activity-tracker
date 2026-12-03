package importer

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type reply struct {
	status  int
	content string
	finish  string
}

type fakeModel struct {
	mu       sync.Mutex
	replies  []reply
	requests []map[string]any
}

func (f *fakeModel) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	if r.URL.Path != "/api/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-key" {
		w.WriteHeader(http.StatusTeapot)
		return
	}
	f.requests = append(f.requests, body)
	next := f.replies[0]
	if len(f.replies) > 1 {
		f.replies = f.replies[1:]
	}
	if next.status != 0 {
		w.WriteHeader(next.status)
		_, _ = w.Write([]byte("flagged input: Kükk kangiga 100 kg"))
		return
	}
	answer := map[string]any{
		"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": next.content}, "finish_reason": next.finish}},
		"usage":   map[string]any{"prompt_tokens": 10, "completion_tokens": 5},
	}
	_ = json.NewEncoder(w).Encode(answer)
}

func newMapper(t *testing.T, replies ...reply) (*Mapper, *fakeModel) {
	fake := &fakeModel{replies: replies}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	mapper := &Mapper{BaseURL: server.URL + "/api/v1", APIKey: "test-key", Model: "test-model", HTTP: server.Client()}
	return mapper, fake
}

func ok(content string) reply {
	return reply{content: content, finish: "stop"}
}

const (
	tableAnswer   = `{"kind":"TABLE","table":{"headerRows":1,"dateColumn":0,"dateOrder":"DMY","weightColumn":1,"stepsColumn":null}}`
	tableNoValues = `{"kind":"TABLE","table":{"headerRows":1,"dateColumn":0,"dateOrder":"DMY","weightColumn":null,"stepsColumn":null}}`
	layoutAnswer  = `{"nameColumn":1,"targetRepsColumn":0,"videoColumn":2,"weeks":[{"label":"Nädal 1","weightColumn":4,"repsColumn":6,"repsInReserveColumn":5,"commentColumn":7},{"label":"Nädal 2","weightColumn":10,"repsColumn":12,"repsInReserveColumn":11,"commentColumn":13}],"workouts":[{"label":"Treening 1","firstRow":4,"lastRow":5},{"label":"Treening 2","firstRow":8,"lastRow":8}]}`
)

func message(req map[string]any, i int) map[string]any {
	messages := req["messages"].([]any)
	result := messages[i].(map[string]any)
	return result
}

func TestAnalyseSendsStrictSchema(t *testing.T) {
	mapper, fake := newMapper(t, ok(tableAnswer))
	analysis, err := mapper.Analyse(context.Background(), "Kuupäev;Kaal\n01.11.2026;81,3")
	if err != nil || analysis.Kind != KindTable || analysis.Table.HeaderRows != 1 || *analysis.Table.WeightColumn != 1 || analysis.Table.StepsColumn != nil {
		t.Fatalf("%+v %v", analysis, err)
	}
	req := fake.requests[0]
	format := req["response_format"].(map[string]any)
	schema := format["json_schema"].(map[string]any)
	if req["model"] != "test-model" || req["temperature"] != 0.0 || req["max_tokens"] != 1000.0 || format["type"] != "json_schema" || schema["strict"] != true || schema["name"] != "file_analysis" {
		t.Fatalf("request %v", req)
	}
	if message(req, 0)["role"] != "system" || message(req, 1)["content"] != "Kuupäev;Kaal\n01.11.2026;81,3" {
		t.Fatalf("messages %v", req["messages"])
	}
}

func TestAnalyseRetries(t *testing.T) {
	cases := []struct {
		name, first, fragment string
	}{
		{"table without values", tableNoValues, "weightColumn"},
		{"day grid without labels", `{"kind":"DAY_GRID","table":null,"dayGrid":null}`, "dayGrid"},
		{"day grid neither", `{"kind":"DAY_GRID","table":null,"dayGrid":{"labelColumn":0,"dateLabel":"Kuupäev","weightLabel":null,"stepsLabel":null,"dateOrder":"DMY"}}`, "weightLabel"},
		{"same labels", `{"kind":"DAY_GRID","table":null,"dayGrid":{"labelColumn":0,"dateLabel":"Kaal","weightLabel":" kaal ","stepsLabel":null,"dateOrder":"DMY"}}`, "dateLabel"},
		{"out of range", `{"kind":"TABLE","table":{"headerRows":99,"dateColumn":0,"dateOrder":"DMY","weightColumn":1,"stepsColumn":null}}`, "table.headerRows: must be less than or equal to 50"},
		{"not json", "Here is your answer!", "not JSON"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mapper, fake := newMapper(t, ok(c.first), ok(tableAnswer))
			analysis, err := mapper.Analyse(context.Background(), "x")
			if err != nil || analysis.Kind != KindTable {
				t.Fatalf("%+v %v", analysis, err)
			}
			second := fake.requests[1]
			if len(second["messages"].([]any)) != 4 || message(second, 2)["role"] != "assistant" || !strings.Contains(message(second, 3)["content"].(string), c.fragment) {
				t.Fatalf("follow-up %v", second["messages"])
			}
		})
	}
}

func TestAnalyseDayGridAndUnknown(t *testing.T) {
	mapper, _ := newMapper(t, ok(`{"kind":"DAY_GRID","table":null,"dayGrid":{"labelColumn":0,"dateLabel":"Kuupäev","weightLabel":"Tühikaal","stepsLabel":null,"dateOrder":"DMY"}}`))
	analysis, err := mapper.Analyse(context.Background(), "x")
	if err != nil || analysis.DayGrid == nil || *analysis.DayGrid.WeightLabel != "Tühikaal" || analysis.DayGrid.DateOrder != DMY {
		t.Fatalf("%+v %v", analysis, err)
	}
	unknown, _ := newMapper(t, ok(`{"kind":"UNKNOWN","table":null}`))
	result, err := unknown.Analyse(context.Background(), "x")
	if err != nil || result.Kind != KindUnknown || result.Table != nil {
		t.Fatalf("%+v %v", result, err)
	}
}

func TestGridLayout(t *testing.T) {
	rows := Parse(liftSheet)
	mapper, fake := newMapper(t, ok(layoutAnswer))
	layout, err := mapper.GridLayout(context.Background(), rows)
	if err != nil || len(layout.Weeks) != 2 || layout.Workouts[1].FirstRow != 8 || *layout.VideoColumn != 2 {
		t.Fatalf("%+v %v", layout, err)
	}
	req := fake.requests[0]
	if req["max_tokens"] != 8000.0 || message(req, 1)["content"] != GridText(rows) {
		t.Fatalf("request %v", req)
	}

	empty, _ := newMapper(t, ok(`{"nameColumn":0,"targetRepsColumn":null,"videoColumn":null,"weeks":[],"workouts":[]}`))
	none, err := empty.GridLayout(context.Background(), rows)
	if err != nil || len(none.Weeks) != 0 {
		t.Fatalf("%+v %v", none, err)
	}

	backwards := strings.Replace(layoutAnswer, `"firstRow":4,"lastRow":5`, `"firstRow":5,"lastRow":4`, 1)
	fixed, fake2 := newMapper(t, ok(backwards), ok(layoutAnswer))
	if _, err := fixed.GridLayout(context.Background(), rows); err != nil || !strings.Contains(message(fake2.requests[1], 3)["content"].(string), "firstRow") {
		t.Fatalf("fixed: %v", err)
	}

	missing, fake3 := newMapper(t, ok(`{"nameColumn":null,"targetRepsColumn":null,"videoColumn":null,"weeks":[null],"workouts":null}`), ok(layoutAnswer))
	if _, err := missing.GridLayout(context.Background(), rows); err != nil || !strings.Contains(message(fake3.requests[1], 3)["content"].(string), "nameColumn") {
		t.Fatalf("missing: %v", err)
	}
}

func TestGridLayoutFailures(t *testing.T) {
	rows := Parse(liftSheet)
	backwards := strings.Replace(layoutAnswer, `"firstRow":4,"lastRow":5`, `"firstRow":5,"lastRow":4`, 1)
	cases := []struct {
		name     string
		replies  []reply
		calls    int
		contains string
		absent   string
	}{
		{"invalid twice", []reply{ok(backwards)}, 2, "after 2 attempts", ""},
		{"not json twice", []reply{ok("Here is your layout!")}, 2, "not JSON", ""},
		{"cut off", []reply{{content: `{"nameColumn":1,`, finish: "length"}}, 1, "cut off", ""},
		{"upstream 500", []reply{{status: 500}}, 1, "500", "Kükk"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mapper, fake := newMapper(t, c.replies...)
			_, err := mapper.GridLayout(context.Background(), rows)
			var mapping *MappingError
			if !errors.As(err, &mapping) || !strings.Contains(err.Error(), c.contains) || (c.absent != "" && strings.Contains(err.Error(), c.absent)) {
				t.Fatalf("err %v", err)
			}
			if len(fake.requests) != c.calls {
				t.Fatalf("calls %d", len(fake.requests))
			}
		})
	}
}

func TestNoChoices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[]}`))
	}))
	defer server.Close()
	mapper := &Mapper{BaseURL: server.URL, APIKey: "k", HTTP: server.Client()}
	_, err := mapper.Analyse(context.Background(), "x")
	var mapping *MappingError
	if !errors.As(err, &mapping) || !strings.Contains(err.Error(), "no answer") {
		t.Fatalf("%v", err)
	}
}
