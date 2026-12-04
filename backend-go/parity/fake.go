package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
)

const (
	tableAnswer   = `{"kind":"TABLE","table":{"headerRows":1,"dateColumn":0,"dateOrder":"DMY","weightColumn":1,"stepsColumn":2},"dayGrid":null}`
	dayGridAnswer = `{"kind":"DAY_GRID","table":null,"dayGrid":{"labelColumn":0,"dateLabel":"Date","weightLabel":"Weight","stepsLabel":"Steps","dateOrder":"DMY"}}`
	workoutAnswer = `{"kind":"WORKOUT_GRID","table":null,"dayGrid":null}`
	unknownAnswer = `{"kind":"UNKNOWN","table":null,"dayGrid":null}`
	gridAnswer    = `{"nameColumn":0,"targetRepsColumn":null,"videoColumn":null,"weeks":[{"label":"Week 1","weightColumn":1,"repsColumn":2,"repsInReserveColumn":null,"commentColumn":null},{"label":"Week 2","weightColumn":3,"repsColumn":4,"repsInReserveColumn":null,"commentColumn":null}],"workouts":[{"label":"Day A","firstRow":4,"lastRow":5}]}`
)

type chatRequest struct {
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
	ResponseFormat struct {
		JSONSchema struct {
			Name string `json:"name"`
		} `json:"json_schema"`
	} `json:"response_format"`
}

func answerFor(req chatRequest) string {
	if req.ResponseFormat.JSONSchema.Name == "grid_layout" {
		return gridAnswer
	}
	content := ""
	if len(req.Messages) > 1 {
		content = req.Messages[1].Content
	}
	switch {
	case strings.Contains(content, "BrokenModel"):
		return `{"kind":"TABLE","table":null}`
	case strings.Contains(content, "Date,Weight,Steps"):
		return tableAnswer
	case strings.Contains(content, "Date;"):
		return dayGridAnswer
	case strings.Contains(content, "Week 1"):
		return workoutAnswer
	}
	return unknownAnswer
}

func startFakeOpenRouter() *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || r.URL.Path != "/chat/completions" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		body := map[string]any{
			"choices": []any{map[string]any{
				"message":       map[string]any{"role": "assistant", "content": answerFor(req)},
				"finish_reason": "stop",
			}},
			"usage": map[string]any{"prompt_tokens": 10, "completion_tokens": 10, "total_tokens": 20},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	return server
}
