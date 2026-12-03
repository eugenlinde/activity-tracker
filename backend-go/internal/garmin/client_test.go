package garmin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchAccessToken(t *testing.T) {
	cases := []struct {
		name, body string
		status     int
		want       string
		wantErr    string
	}{
		{"plain text", "  tok-1 \n", 200, "tok-1", ""},
		{"json", `{"access_token":" tok-2 "}`, 200, "tok-2", ""},
		{"json without token", `{"other":1}`, 200, "", "no access token"},
		{"broken json", `{"access_token":`, 200, "", "could not be read"},
		{"empty", "", 200, "", "no access token"},
		{"rejected", "nope", 401, "", "status: 401"},
	}
	for _, c := range cases {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != tokenPath || r.Header.Get("Authorization") != "ApiKey key" {
				w.WriteHeader(http.StatusTeapot)
				return
			}
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		}))
		got, err := New(server.URL, time.Second).FetchAccessToken(context.Background(), "key")
		server.Close()
		if got != c.want || (c.wantErr == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), c.wantErr)) {
			t.Errorf("%s: %q %v", c.name, got, err)
		}
	}
}

func TestFetchDailySteps(t *testing.T) {
	cases := []struct {
		name, body string
		want       *int64
		wantErr    bool
	}{
		{"steps", `{"totalSteps":9870}`, ptr(9870), false},
		{"fraction truncated", `{"totalSteps":12.9}`, ptr(12), false},
		{"huge clamped", `{"totalSteps":1e12}`, ptr(2147483647), false},
		{"missing", `{"x":1}`, nil, false},
		{"not a number", `{"totalSteps":"9"}`, nil, false},
		{"empty body", ``, nil, false},
		{"broken", `{`, nil, true},
	}
	for _, c := range cases {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("calendarDate") != "2026-12-01" || r.Header.Get("Authorization") != "Bearer tok" {
				w.WriteHeader(http.StatusTeapot)
				return
			}
			_, _ = w.Write([]byte(c.body))
		}))
		got, err := New(server.URL, time.Second).FetchDailySteps(context.Background(), "tok", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
		server.Close()
		if (err != nil) != c.wantErr || !same(got, c.want) {
			t.Errorf("%s: %v %v", c.name, got, err)
		}
	}
}

func TestUnreachable(t *testing.T) {
	_, err := New("http://127.0.0.1:9", 200*time.Millisecond).FetchAccessToken(context.Background(), "k")
	if err == nil || !strings.Contains(err.Error(), "Garmin request failed") {
		t.Fatalf("%v", err)
	}
}

func ptr(v int64) *int64 {
	return &v
}

func same(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
