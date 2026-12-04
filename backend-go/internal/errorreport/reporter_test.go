package errorreport

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeGitHub struct {
	mu     sync.Mutex
	posted []map[string]any
	open   []map[string]any
}

func (f *fakeGitHub) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" || !strings.HasPrefix(r.URL.Path, "/repos/me/app/issues") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(f.open)
			return
		}
		var issue map[string]any
		_ = json.NewDecoder(r.Body).Decode(&issue)
		f.posted = append(f.posted, issue)
		f.open = append(f.open, issue)
		w.WriteHeader(http.StatusCreated)
	})
}

func newReporter(url string, max int) *Reporter {
	result := &Reporter{Token: "tok", Repo: "me/app", APIURL: url, MaxPerHour: max, HTTP: http.DefaultClient, Now: time.Now}
	return result
}

func TestBrowserReportOpensOneIssuePerFingerprint(t *testing.T) {
	gh := &fakeGitHub{}
	server := httptest.NewServer(gh.handler(t))
	defer server.Close()
	r := newReporter(server.URL, 5)
	draftFor := func(name string) draftFn {
		return func(now time.Time) draft {
			return draft{fingerprint: hash(name), title: name, body: "Fingerprint: " + hash(name)}
		}
	}
	r.openOnce(draftFor("TypeError"))
	r.openOnce(draftFor("TypeError"))
	r.openOnce(draftFor("RangeError"))
	if len(gh.posted) != 2 {
		t.Fatalf("posted %d issues", len(gh.posted))
	}
	labels, _ := gh.posted[0]["labels"].([]any)
	if len(labels) != 1 || labels[0] != Label {
		t.Errorf("labels %v", gh.posted[0]["labels"])
	}
}

func TestHourlyLimit(t *testing.T) {
	gh := &fakeGitHub{}
	server := httptest.NewServer(gh.handler(t))
	defer server.Close()
	r := newReporter(server.URL, 2)
	for i := range 4 {
		name := string(rune('a' + i))
		r.openOnce(func(now time.Time) draft { return draft{fingerprint: name, title: name, body: name} })
	}
	if len(gh.posted) != 2 {
		t.Fatalf("posted %d, want 2", len(gh.posted))
	}
}

func TestDisabledAndBadRepo(t *testing.T) {
	gh := &fakeGitHub{}
	server := httptest.NewServer(gh.handler(t))
	defer server.Close()
	disabled := &Reporter{APIURL: server.URL, HTTP: http.DefaultClient, Now: time.Now, MaxPerHour: 5}
	disabled.Report(errors.New("x"), "GET", "/api/x")
	bad := newReporter(server.URL, 5)
	bad.Repo = "not a repo"
	bad.openOnce(func(now time.Time) draft { return draft{fingerprint: "f"} })
	time.Sleep(50 * time.Millisecond)
	if len(gh.posted) != 0 {
		t.Fatalf("posted %d", len(gh.posted))
	}
}

func TestReportBodiesCarryNoMessage(t *testing.T) {
	gh := &fakeGitHub{}
	server := httptest.NewServer(gh.handler(t))
	defer server.Close()
	r := newReporter(server.URL, 5)
	r.Report(errors.New("secret detail"), "GET", "/api/weights")
	r.ReportBrowser("TypeError", []string{"assets/a.js:1:2"}, "/log")
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		gh.mu.Lock()
		n := len(gh.posted)
		gh.mu.Unlock()
		if n == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	gh.mu.Lock()
	defer gh.mu.Unlock()
	if len(gh.posted) != 2 {
		t.Fatalf("posted %d", len(gh.posted))
	}
	for _, issue := range gh.posted {
		body, _ := issue["body"].(string)
		if strings.Contains(body, "secret detail") || !strings.Contains(body, "Fingerprint: ") {
			t.Errorf("body: %s", body)
		}
	}
}
