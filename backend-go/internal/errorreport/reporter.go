package errorreport

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	Label     = "prod-error"
	maxFrames = 30
	queueSize = 10
	window    = time.Hour
)

var (
	repoPattern   = regexp.MustCompile(`^([A-Za-z0-9_.-]+)/([A-Za-z0-9_.-]+)$`)
	methodPattern = regexp.MustCompile(`^[A-Z]{1,10}$`)
)

type Reporter struct {
	Token      string
	Repo       string
	APIURL     string
	MaxPerHour int
	HTTP       *http.Client
	Now        func() time.Time

	mu     sync.Mutex
	opened []time.Time
	queue  chan draftFn
	once   sync.Once
}

type draft struct {
	fingerprint, title, body string
}

type draftFn func(now time.Time) draft

func (r *Reporter) Enabled() bool {
	result := strings.TrimSpace(r.Token) != "" && strings.TrimSpace(r.Repo) != ""
	return result
}

func (r *Reporter) start() {
	r.once.Do(func() {
		r.queue = make(chan draftFn, queueSize)
		go func() {
			for fn := range r.queue {
				r.openOnce(fn)
			}
		}()
	})
}

func (r *Reporter) enqueue(fn draftFn) {
	if !r.Enabled() {
		return
	}
	r.start()
	select {
	case r.queue <- fn:
	default:
		slog.Warn("Error report dropped: queue is full")
	}
}

func (r *Reporter) Report(err error, method, route string) {
	frames := stack()
	kind := typeName(err)
	r.enqueue(func(now time.Time) draft {
		place := "unknown"
		if len(frames) > 0 {
			place = frames[0]
		}
		fingerprint := hash(kind + "|" + place)
		if !methodPattern.MatchString(method) {
			method = "unknown"
		}
		if strings.TrimSpace(route) == "" {
			route = "unknown"
		}
		var b strings.Builder
		fmt.Fprintf(&b, "The backend answered 500 for an unexpected error at %s.\n\n", now.UTC().Format(time.RFC3339Nano))
		fmt.Fprintf(&b, "Request: %s %s\n\nException: %s\n\n```\n", method, route, kind)
		for _, f := range frames {
			b.WriteString(f + "\n")
		}
		b.WriteString("```\n\nFingerprint: " + fingerprint + "\n\n")
		b.WriteString("Find the cause, fix it, and add a test that reproduces it. The error's message is not shown here on purpose; it is in the server's log.")
		result := draft{fingerprint: fingerprint, title: "Prod error: " + kind + " at " + shortPlace(place), body: b.String()}
		return result
	})
}

func (r *Reporter) ReportBrowser(name string, frames []string, route string) {
	r.enqueue(func(now time.Time) draft {
		fingerprint := hash("browser|" + name + "|" + frames[0] + "|" + route)
		var b strings.Builder
		fmt.Fprintf(&b, "The browser hit an error nobody caught at %s. This report came from the frontend, not from the backend.\n\n", now.UTC().Format(time.RFC3339Nano))
		fmt.Fprintf(&b, "Page: %s\n\nError: %s\n\n```\n", route, name)
		for _, f := range frames {
			b.WriteString(f + "\n")
		}
		b.WriteString("```\n\nThe frames are file, line and column in the built bundle, not in the source files.\n\n")
		b.WriteString("Fingerprint: " + fingerprint + "\n\n")
		b.WriteString("Find the cause, fix it, and add a test that reproduces it. The error's message is not shown here on purpose; the browser never sends it.")
		result := draft{fingerprint: fingerprint, title: "Prod error (browser): " + name + " at " + frames[0], body: b.String()}
		return result
	})
}

func hash(input string) string {
	sum := sha256.Sum256([]byte(input))
	result := hex.EncodeToString(sum[:])[:16]
	return result
}

func typeName(err error) string {
	if err == nil {
		return "unknown"
	}
	result := reflect.TypeOf(err).String()
	return result
}

func shortPlace(place string) string {
	if i := strings.LastIndex(place, "/"); i >= 0 {
		return place[i+1:]
	}
	return place
}

func stack() []string {
	pcs := make([]uintptr, maxFrames)
	n := runtime.Callers(3, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	var out []string
	for {
		f, more := frames.Next()
		if strings.HasPrefix(f.Function, "activitytracker/") {
			out = append(out, fmt.Sprintf("%s:%d", f.Function, f.Line))
		}
		if !more {
			break
		}
	}
	return out
}

func (r *Reporter) limitReached(now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	boundary := now.Add(-window)
	kept := r.opened[:0]
	for _, t := range r.opened {
		if t.After(boundary) {
			kept = append(kept, t)
		}
	}
	r.opened = kept
	result := len(r.opened) >= r.MaxPerHour
	return result
}

func (r *Reporter) recordOpened(now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.opened = append(r.opened, now)
}

func (r *Reporter) request(method, path string, body any) (*http.Response, error) {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequest(method, strings.TrimRight(r.APIURL, "/")+path, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("Authorization", "Bearer "+r.Token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := r.HTTP.Do(req)
	return resp, err
}

func (r *Reporter) openOnce(fn draftFn) {
	m := repoPattern.FindStringSubmatch(strings.TrimSpace(r.Repo))
	if m == nil {
		slog.Warn("Error report skipped: ERROR_REPORT_GITHUB_REPO is not owner/name")
		return
	}
	now := r.Now()
	if r.limitReached(now) {
		slog.Warn("Error report skipped: hourly limit reached", "limit", r.MaxPerHour)
		return
	}
	d := fn(now)
	repoPath := "/repos/" + m[1] + "/" + m[2] + "/issues"
	resp, err := r.request(http.MethodGet, repoPath+"?state=open&labels="+Label+"&per_page=100", nil)
	if err != nil {
		slog.Warn("Error report failed", "error", err.Error())
		return
	}
	var issues []map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&issues)
	resp.Body.Close()
	for _, issue := range issues {
		if text, ok := issue["body"].(string); ok && strings.Contains(text, "Fingerprint: "+d.fingerprint) {
			return
		}
	}
	r.recordOpened(now)
	resp, err = r.request(http.MethodPost, repoPath, map[string]any{"title": d.title, "body": d.body, "labels": []string{Label}})
	if err != nil {
		slog.Warn("Error report failed", "error", err.Error())
		return
	}
	resp.Body.Close()
}
