package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net"
	"net/http"
	"net/textproto"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type options struct {
	springJar  string
	java       string
	goBinary   string
	adminURL   string
	baseDB     string
	report     string
	workDir    string
	springPort string
	goPort     string
}

func main() {
	var o options
	flag.StringVar(&o.springJar, "spring-jar", "../build/libs/activity-tracker-0.0.1-SNAPSHOT.jar", "Spring Boot jar")
	flag.StringVar(&o.java, "java", "java", "java binary (26+)")
	flag.StringVar(&o.goBinary, "go-binary", "", "built Go server binary")
	flag.StringVar(&o.adminURL, "admin-url", "postgres://tracker:tracker@localhost:5432/postgres", "admin connection")
	flag.StringVar(&o.baseDB, "base-db", "gopar_base", "database Liquibase already migrated")
	flag.StringVar(&o.report, "report", "parity/RESULT.md", "report file")
	flag.StringVar(&o.workDir, "work-dir", os.TempDir(), "scratch directory for logs and storage")
	flag.StringVar(&o.springPort, "spring-port", "18080", "Spring port")
	flag.StringVar(&o.goPort, "go-port", "18081", "Go port")
	flag.Parse()
	if err := run(o); err != nil {
		log.Fatal(err)
	}
}

const (
	jwtSecretText = "parity-secret-0123456789abcdef0123"
	e2ePassword   = "parity-e2e-password-0123456789"
	seedPassword  = "password123"
)

func run(o options) error {
	ctx := context.Background()
	fake := startFakeOpenRouter()
	defer fake.Close()
	for _, db := range []string{"gopar_spring", "gopar_go"} {
		if err := recreate(ctx, o.adminURL, db, o.baseDB); err != nil {
			return err
		}
		if err := seed(ctx, strings.Replace(o.adminURL, "/postgres", "/"+db, 1)); err != nil {
			return err
		}
	}
	secret := base64.StdEncoding.EncodeToString([]byte(jwtSecretText))
	common := []string{
		"JWT_SECRET=" + secret,
		"E2E_PASSWORD=" + e2ePassword,
		"OPENROUTER_API_KEY=fake-key",
		"OPENROUTER_BASE_URL=" + fake.URL,
		"OPENROUTER_MODEL=fake-model",
		"SPRING_DATASOURCE_USERNAME=tracker",
		"SPRING_DATASOURCE_PASSWORD=tracker",
		"SPRING_JPA_SHOW_SQL=false",
		"GARMIN_BASE_URL=http://127.0.0.1:9",
		"TZ=UTC",
	}
	springStorage := filepath.Join(o.workDir, "storage-spring")
	goStorage := filepath.Join(o.workDir, "storage-go")
	_ = os.RemoveAll(springStorage)
	_ = os.RemoveAll(goStorage)
	springEnv := append(append([]string{}, common...),
		"SPRING_DATASOURCE_URL=jdbc:postgresql://localhost:5432/gopar_spring",
		"SERVER_PORT="+o.springPort, "STORAGE_ROOT_PATH="+springStorage)
	goEnv := append(append([]string{}, common...),
		"SPRING_DATASOURCE_URL=jdbc:postgresql://localhost:5432/gopar_go",
		"SERVER_PORT="+o.goPort, "STORAGE_ROOT_PATH="+goStorage)
	spring, err := start(o.java, []string{"-jar", o.springJar}, springEnv, filepath.Join(o.workDir, "parity-spring.log"))
	if err != nil {
		return err
	}
	defer stopProcess(spring)
	goApp, err := start(o.goBinary, nil, goEnv, filepath.Join(o.workDir, "parity-go.log"))
	if err != nil {
		return err
	}
	defer stopProcess(goApp)
	springBase := "http://localhost:" + o.springPort
	goBase := "http://localhost:" + o.goPort
	if err := waitHealthy(springBase, 120*time.Second); err != nil {
		return fmt.Errorf("spring: %w", err)
	}
	if err := waitHealthy(goBase, 30*time.Second); err != nil {
		return fmt.Errorf("go: %w", err)
	}
	results := compareAll(steps(), springBase, goBase)
	return writeReport(o.report, results)
}

func recreate(ctx context.Context, adminURL, db, template string) error {
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "drop database if exists "+db+" with (force)"); err != nil {
		return err
	}
	_, err = conn.Exec(ctx, "create database "+db+" template "+template)
	return err
}

func seed(ctx context.Context, dbURL string) error {
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(seedPassword), bcrypt.MinCost)
	if err != nil {
		return err
	}
	hash := string(hashBytes)
	batch := []string{
		"truncate shares, media, activities, weight_entries, body_fat_entries, step_entries, diet_entries, garmin_connections, apple_health_connections, users restart identity cascade",
		fmt.Sprintf("insert into users (first_name, last_name, email, password, enabled, role) values ('Ann', 'A', 'ann@example.test', '%s', true, 'USER')", hash),
		fmt.Sprintf("insert into users (first_name, last_name, email, password, enabled, role) values ('Bob', 'B', 'bob@example.test', '%s', true, 'USER')", hash),
		fmt.Sprintf("insert into users (first_name, last_name, email, password, enabled, role) values ('Off', 'O', 'off@example.test', '%s', false, 'USER')", hash),
		fmt.Sprintf("insert into users (first_name, last_name, email, password, enabled, role) values ('E2E', '', 'e2e@e2e.invalid', '%s', true, 'USER')", hash),
		fmt.Sprintf("insert into users (first_name, last_name, email, password, enabled, role) values ('Demo', '', 'demo@demo.invalid', '%s', true, 'DEMO')", hash),
	}
	for _, q := range batch {
		if _, err := conn.Exec(ctx, q); err != nil {
			return fmt.Errorf("%s: %w", q[:30], err)
		}
	}
	return nil
}

func start(binary string, args, env []string, logFile string) (*exec.Cmd, error) {
	out, err := os.Create(logFile)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(binary, args...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = out
	cmd.Stderr = out
	err = cmd.Start()
	return cmd, err
}

func stopProcess(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	_ = cmd.Process.Signal(os.Interrupt)
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		_ = cmd.Process.Kill()
	}
}

func waitHealthy(base string, limit time.Duration) error {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		resp, err := http.Get(base + "/actuator/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	return errors.New("not healthy in time")
}

type part struct {
	field, filename, contentType string
	data                         []byte
}

type step struct {
	name        string
	method      string
	path        string
	as          string
	body        string
	contentType string
	headers     map[string]string
	parts       []part
	save        map[string]string
	ignore      []string
	note        string
}

type response struct {
	status      int
	contentType string
	body        []byte
}

type result struct {
	step          step
	spring, goApp response
	match         bool
	diff          string
}

type client struct {
	base string
	vars map[string]string
	http *http.Client
}

func expand(text string, vars map[string]string) string {
	for k, v := range vars {
		text = strings.ReplaceAll(text, "{{"+k+"}}", v)
	}
	return text
}

func (c *client) do(s step) response {
	var body io.Reader
	contentType := s.contentType
	if s.parts != nil {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		for _, p := range s.parts {
			if p.filename == "" {
				_ = mw.WriteField(p.field, string(p.data))
				continue
			}
			h := textproto.MIMEHeader{}
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, p.field, p.filename))
			if p.contentType != "" {
				h.Set("Content-Type", p.contentType)
			}
			w, _ := mw.CreatePart(h)
			_, _ = w.Write(p.data)
		}
		_ = mw.Close()
		body = &buf
		contentType = mw.FormDataContentType()
	} else if s.body != "" {
		body = strings.NewReader(expand(s.body, c.vars))
		if contentType == "" {
			contentType = "application/json"
		}
	}
	req, err := http.NewRequest(s.method, c.base+expand(s.path, c.vars), body)
	if err != nil {
		return response{status: -1, body: []byte(err.Error())}
	}
	if contentType != "" && contentType != "none" {
		req.Header.Set("Content-Type", contentType)
	}
	if s.as != "" {
		req.Header.Set("Authorization", "Bearer "+c.vars["token:"+s.as])
	}
	for k, v := range s.headers {
		req.Header.Set(k, expand(v, c.vars))
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return response{status: -1, body: []byte(err.Error())}
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	result := response{status: resp.StatusCode, contentType: resp.Header.Get("Content-Type"), body: data}
	return result
}

func (c *client) capture(s step, r response) {
	if len(s.save) == 0 {
		return
	}
	var parsed any
	if json.Unmarshal(r.body, &parsed) != nil {
		return
	}
	for name, path := range s.save {
		value := lookup(parsed, path)
		if value != nil {
			c.vars[name] = fmt.Sprint(value)
		}
	}
}

func lookup(v any, path string) any {
	for key := range strings.SplitSeq(path, ".") {
		switch t := v.(type) {
		case map[string]any:
			v = t[key]
		case []any:
			var i int
			if _, err := fmt.Sscan(key, &i); err != nil || i >= len(t) {
				return nil
			}
			v = t[i]
		default:
			return nil
		}
	}
	if f, ok := v.(float64); ok && f == float64(int64(f)) {
		return int64(f)
	}
	return v
}

func compareAll(list []step, springBase, goBase string) []result {
	httpClient := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext}}
	sc := &client{base: springBase, vars: map[string]string{}, http: httpClient}
	gc := &client{base: goBase, vars: map[string]string{}, http: httpClient}
	for _, c := range []*client{sc, gc} {
		for k, v := range dateVars() {
			c.vars[k] = v
		}
	}
	var results []result
	for _, s := range list {
		sr := sc.do(s)
		gr := gc.do(s)
		sc.capture(s, sr)
		gc.capture(s, gr)
		match, diff := same(s, sr, gr)
		results = append(results, result{step: s, spring: sr, goApp: gr, match: match, diff: diff})
	}
	return results
}

func dateVars() map[string]string {
	today := time.Now().UTC()
	result := map[string]string{
		"today":     today.Format(time.DateOnly),
		"yesterday": today.AddDate(0, 0, -1).Format(time.DateOnly),
		"tomorrow":  today.AddDate(0, 0, 1).Format(time.DateOnly),
		"future":    today.AddDate(0, 0, 2).Format(time.DateOnly),
		"weekAgo":   today.AddDate(0, 0, -7).Format(time.DateOnly),
		"yearAgo":   today.AddDate(-1, 0, 0).Format(time.DateOnly),
		"nowPlus":   today.Add(48 * time.Hour).Format(time.RFC3339),
	}
	return result
}

var volatileKeys = map[string]bool{
	"createdAt": true, "updatedAt": true, "token": true, "password": true,
	"connectedAt": true, "tokenCreatedAt": true, "lastSyncAt": true, "at": true,
}

func normalise(v any, ignore map[string]bool) any {
	switch t := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, val := range t {
			if volatileKeys[k] || ignore[k] {
				if val == nil {
					out[k] = nil
				} else {
					out[k] = "<set>"
				}
				continue
			}
			out[k] = normalise(val, ignore)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = normalise(val, ignore)
		}
		return out
	}
	return v
}

func sortedStrings(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	for k, val := range m {
		list, ok := val.([]any)
		if !ok {
			continue
		}
		allStrings := true
		strs := make([]string, 0, len(list))
		for _, item := range list {
			s, ok := item.(string)
			if !ok {
				allStrings = false
				break
			}
			strs = append(strs, s)
		}
		if allStrings {
			sort.Strings(strs)
			sorted := make([]any, len(strs))
			for i, s := range strs {
				sorted[i] = s
			}
			m[k] = sorted
		}
	}
	return m
}

func mainType(contentType string) string {
	result := strings.TrimSpace(strings.SplitN(contentType, ";", 2)[0])
	return result
}

func same(s step, a, b response) (bool, string) {
	if a.status != b.status {
		return false, fmt.Sprintf("status %d vs %d", a.status, b.status)
	}
	if mainType(a.contentType) != mainType(b.contentType) && len(a.body)+len(b.body) > 0 {
		return false, fmt.Sprintf("content-type %q vs %q", a.contentType, b.contentType)
	}
	ignore := map[string]bool{}
	for _, k := range s.ignore {
		ignore[k] = true
	}
	var ja, jb any
	if json.Unmarshal(a.body, &ja) == nil && json.Unmarshal(b.body, &jb) == nil {
		na := sortedStrings(normalise(ja, ignore))
		nb := sortedStrings(normalise(jb, ignore))
		if reflect.DeepEqual(na, nb) {
			return true, ""
		}
		x, _ := json.Marshal(na)
		y, _ := json.Marshal(nb)
		return false, fmt.Sprintf("body %s vs %s", clip(x), clip(y))
	}
	if bytes.Equal(a.body, b.body) {
		return true, ""
	}
	return false, fmt.Sprintf("body %q vs %q", clip(a.body), clip(b.body))
}

func clip(b []byte) string {
	if len(b) > 300 {
		return string(b[:300]) + "…"
	}
	return string(b)
}

func writeReport(path string, results []result) error {
	var b strings.Builder
	passed := 0
	for _, r := range results {
		if r.match {
			passed++
		}
	}
	fmt.Fprintf(&b, "# Parity run\n\nGenerated by `go run ./parity` on %s. %d of %d requests match.\n\n", time.Now().UTC().Format(time.RFC3339), passed, len(results))
	b.WriteString("| # | Request | Spring | Go | Result |\n|---|---|---|---|---|\n")
	for i, r := range results {
		verdict := "same"
		if !r.match {
			verdict = "DIFF: " + strings.ReplaceAll(r.diff, "|", "\\|")
		}
		if r.step.note != "" {
			verdict += " (" + r.step.note + ")"
		}
		fmt.Fprintf(&b, "| %d | %s `%s %s` | %d | %d | %s |\n", i+1, r.step.name, r.step.method, r.step.path, r.spring.status, r.goApp.status, verdict)
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("%d/%d match; report in %s\n", passed, len(results), path)
	for _, r := range results {
		if !r.match {
			fmt.Printf("DIFF %s %s %s: %s\n", r.step.name, r.step.method, r.step.path, r.diff)
		}
	}
	return nil
}
