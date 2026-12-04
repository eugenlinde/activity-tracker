package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"activitytracker/internal/web"
)

type harness struct {
	t       *testing.T
	s       *Server
	handler http.Handler
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	s := testServer(t, now)
	secret := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	tokens, err := web.NewTokens(secret, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	s.Tokens = tokens
	s.Config.TokenLifetime = time.Hour
	s.Config.MaxUploadBytes = 10 << 20
	result := &harness{t: t, s: s, handler: s.Routes()}
	return result
}

func (h *harness) token(id int64, role string) string {
	h.t.Helper()
	token, err := h.s.Tokens.Issue(id, role, time.Hour)
	if err != nil {
		h.t.Fatal(err)
	}
	return token
}

type call struct {
	method, path, token, contentType string
	body                             []byte
}

func (h *harness) do(c call) *httptest.ResponseRecorder {
	h.t.Helper()
	req := httptest.NewRequest(c.method, c.path, bytes.NewReader(c.body))
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	contentType := c.contentType
	if contentType == "" && c.body != nil {
		contentType = "application/json"
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	return rec
}

func (h *harness) expect(c call, status int) *httptest.ResponseRecorder {
	h.t.Helper()
	rec := h.do(c)
	if rec.Code != status {
		h.t.Fatalf("%s %s: status %d, want %d, body %q", c.method, c.path, rec.Code, status, rec.Body.String())
	}
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("body %q: %v", rec.Body.String(), err)
	}
	return v
}

func TestLoginHandler(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse"), bcrypt.MinCost)
	_, err := h.s.DB.Exec(ctx, `insert into users (first_name, last_name, email, password, enabled, role) values
		('Ann', '', 'ann@example.test', $1, true, 'USER'), ('Off', '', 'off@example.test', $1, false, 'USER')`, string(hash))
	if err != nil {
		t.Fatal(err)
	}
	login := func(email, password string) call {
		body, _ := json.Marshal(map[string]string{"email": email, "password": password})
		result := call{method: "POST", path: "/api/auth/login", body: body}
		return result
	}
	rec := h.expect(login(" ANN@example.test ", "correct-horse"), 200)
	got := decode[map[string]string](t, rec)
	p, err := h.s.Tokens.Verify(got["token"])
	if err != nil || got["role"] != "USER" || !p.HasRole("USER") {
		t.Fatalf("login answer %v, token %v", got, err)
	}
	h.expect(login("ann@example.test", "wrong-password"), 401)
	h.expect(login("off@example.test", "correct-horse"), 401)
	h.expect(login("nobody@example.test", "correct-horse"), 401)
	h.expect(login("ann@example.test", "short"), 400)
}

func TestEntriesBelongToTheirOwner(t *testing.T) {
	h := newHarness(t)
	ann := h.token(addUser(t, h.s, "ann@example.test", "USER"), "USER")
	bob := h.token(addUser(t, h.s, "bob@example.test", "USER"), "USER")
	h.expect(call{method: "PUT", path: "/api/weights/2026-12-01", token: ann, body: []byte(`{"weightKg":81.3}`)}, 200)
	h.expect(call{method: "PUT", path: "/api/steps/2026-12-01", token: ann, body: []byte(`{"steps":9000}`)}, 200)
	h.expect(call{method: "PUT", path: "/api/weights/2026-12-10", token: ann, body: []byte(`{"weightKg":81.3}`)}, 400)

	rec := h.expect(call{method: "GET", path: "/api/weights/2026-12-01", token: ann}, 200)
	if !strings.Contains(rec.Body.String(), `"weightKg":81.3`) {
		t.Errorf("own weight: %s", rec.Body.String())
	}
	h.expect(call{method: "GET", path: "/api/weights/2026-12-01", token: bob}, 404)
	h.expect(call{method: "DELETE", path: "/api/weights/2026-12-01", token: bob}, 404)
	h.expect(call{method: "DELETE", path: "/api/steps/2026-12-01", token: bob}, 404)

	list := h.expect(call{method: "GET", path: "/api/weights?from=2026-11-01&to=2026-12-04", token: bob}, 200)
	if strings.TrimSpace(list.Body.String()) != "[]" {
		t.Errorf("bob sees weights: %s", list.Body.String())
	}
	h.expect(call{method: "DELETE", path: "/api/weights/2026-12-01", token: ann}, 204)
	h.expect(call{method: "GET", path: "/api/weights/2026-12-01", token: ann}, 404)
}

func TestActivitiesAndShares(t *testing.T) {
	h := newHarness(t)
	annID := addUser(t, h.s, "ann@example.test", "USER")
	ann := h.token(annID, "USER")
	bob := h.token(addUser(t, h.s, "bob@example.test", "USER"), "USER")
	owner := "/api/activities?ownerId=" + strconv.FormatInt(annID, 10)

	body := []byte(`{"activityType":"RUNNING","startedAt":"2026-12-02T06:30:00Z","duration":"PT30M","notes":"easy"}`)
	created := decode[map[string]any](t, h.expect(call{method: "POST", path: "/api/activities", token: ann, body: body}, 201))
	path := "/api/activities/" + strconv.FormatFloat(created["id"].(float64), 'f', 0, 64)

	h.expect(call{method: "GET", path: path, token: ann}, 200)
	h.expect(call{method: "GET", path: path, token: bob}, 404)
	h.expect(call{method: "PUT", path: path, token: bob, body: body}, 404)
	h.expect(call{method: "DELETE", path: path, token: bob}, 404)
	h.expect(call{method: "GET", path: owner, token: bob}, 403)

	share := decode[map[string]any](t, h.expect(call{method: "POST", path: "/api/shares", token: ann,
		body: []byte(`{"email":"Viewer@Example.test","name":"Vi"}`)}, 201))
	if share["email"] != "viewer@example.test" || share["password"] == nil {
		t.Fatalf("share answer %v", share)
	}
	h.expect(call{method: "POST", path: "/api/shares", token: ann, body: []byte(`{"email":"viewer@example.test"}`)}, 409)
	h.expect(call{method: "POST", path: "/api/shares", token: ann, body: []byte(`{"email":"bob@example.test"}`)}, 400)
	h.expect(call{method: "POST", path: "/api/shares", token: ann, body: []byte(`{"email":"ann@example.test"}`)}, 400)

	var viewerID int64
	if err := h.s.DB.QueryRow(context.Background(), `select id from users where email = 'viewer@example.test'`).Scan(&viewerID); err != nil {
		t.Fatal(err)
	}
	viewer := h.token(viewerID, "VIEWER")
	seen := decode[[]map[string]any](t, h.expect(call{method: "GET", path: owner, token: viewer}, 200))
	if len(seen) != 1 || seen[0]["notes"] != "easy" {
		t.Errorf("viewer sees %v", seen)
	}
	h.expect(call{method: "GET", path: path, token: viewer}, 403)
	h.expect(call{method: "POST", path: "/api/activities", token: viewer, body: body}, 403)
	h.expect(call{method: "GET", path: "/api/shares", token: viewer}, 403)

	shareID := strconv.FormatFloat(share["id"].(float64), 'f', 0, 64)
	h.expect(call{method: "DELETE", path: "/api/shares/" + shareID, token: bob}, 404)
	h.expect(call{method: "DELETE", path: "/api/shares/" + shareID, token: ann}, 204)
	var left int
	_ = h.s.DB.QueryRow(context.Background(), `select count(*) from users where id = $1`, viewerID).Scan(&left)
	if left != 0 {
		t.Error("viewer account kept after its last share was removed")
	}
	h.expect(call{method: "GET", path: owner, token: viewer}, 403)

	h.expect(call{method: "DELETE", path: path, token: ann}, 204)
	h.expect(call{method: "GET", path: path, token: ann}, 404)
}

func TestActivitiesListNewestFirst(t *testing.T) {
	h := newHarness(t)
	annID := addUser(t, h.s, "ann@example.test", "USER")
	ann := h.token(annID, "USER")
	bobID := addUser(t, h.s, "bob@example.test", "USER")
	bob := h.token(bobID, "USER")
	owner := "/api/activities?ownerId=" + strconv.FormatInt(annID, 10)

	create := func(token, startedAt, notes string) int64 {
		body := []byte(`{"activityType":"RUNNING","startedAt":"` + startedAt + `","duration":"PT30M","notes":"` + notes + `"}`)
		got := decode[map[string]any](t, h.expect(call{method: "POST", path: "/api/activities", token: token, body: body}, 201))
		return int64(got["id"].(float64))
	}
	middleFirst := create(ann, "2026-12-01T06:00:00Z", "middle-first")
	newest := create(ann, "2026-12-03T06:00:00Z", "newest")
	oldest := create(ann, "2026-11-20T06:00:00Z", "oldest")
	middleSecond := create(ann, "2026-12-01T06:00:00Z", "middle-second")
	wantIDs := []int64{newest, middleSecond, middleFirst, oldest}
	wantNotes := []string{"newest", "middle-second", "middle-first", "oldest"}

	read := func(path, token string) ([]int64, []string) {
		list := decode[[]map[string]any](t, h.expect(call{method: "GET", path: path, token: token}, 200))
		ids := []int64{}
		notes := []string{}
		for _, a := range list {
			ids = append(ids, int64(a["id"].(float64)))
			notes = append(notes, a["notes"].(string))
		}
		return ids, notes
	}

	ids, notes := read("/api/activities", ann)
	if !reflect.DeepEqual(ids, wantIDs) || !reflect.DeepEqual(notes, wantNotes) {
		t.Fatalf("own list ids %v notes %v", ids, notes)
	}
	again, _ := read("/api/activities", ann)
	if !reflect.DeepEqual(again, ids) {
		t.Errorf("second read %v, first %v", again, ids)
	}

	h.expect(call{method: "POST", path: "/api/shares", token: ann,
		body: []byte(`{"email":"viewer@example.test","name":"Vi"}`)}, 201)
	var viewerID int64
	if err := h.s.DB.QueryRow(context.Background(), `select id from users where email = 'viewer@example.test'`).Scan(&viewerID); err != nil {
		t.Fatal(err)
	}
	viewer := h.token(viewerID, "VIEWER")

	bobActivity := create(bob, "2026-12-03T09:00:00Z", "bobs")

	shared, _ := read(owner, viewer)
	if !reflect.DeepEqual(shared, wantIDs) {
		t.Errorf("shared list %v, want %v", shared, wantIDs)
	}
	own, _ := read("/api/activities", ann)
	if !reflect.DeepEqual(own, wantIDs) {
		t.Errorf("ann sees %v after bob's create", own)
	}
	bobs, _ := read("/api/activities", bob)
	if !reflect.DeepEqual(bobs, []int64{bobActivity}) {
		t.Errorf("bob sees %v", bobs)
	}
	h.expect(call{method: "GET", path: owner, token: bob}, 403)
}

func multipartImage(t *testing.T, data []byte) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", `form-data; name="file"; filename="a.jpg"`)
	header.Set("Content-Type", "image/jpeg")
	part, err := mw.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(data)
	_ = mw.Close()
	return buf.Bytes(), mw.FormDataContentType()
}

func TestMediaBelongsToTheActivityOwner(t *testing.T) {
	h := newHarness(t)
	ann := h.token(addUser(t, h.s, "ann@example.test", "USER"), "USER")
	bob := h.token(addUser(t, h.s, "bob@example.test", "USER"), "USER")
	body := []byte(`{"activityType":"RUNNING","startedAt":"2026-12-02T06:30:00Z","duration":"PT30M"}`)
	created := decode[map[string]any](t, h.expect(call{method: "POST", path: "/api/activities", token: ann, body: body}, 201))
	activity := "/api/activities/" + strconv.FormatFloat(created["id"].(float64), 'f', 0, 64)

	jpeg := []byte{0xff, 0xd8, 0xff, 0xe0, 'J', 'F', 'I', 'F', 0, 1, 2, 3}
	form, contentType := multipartImage(t, jpeg)
	h.expect(call{method: "POST", path: activity + "/media", token: bob, body: form, contentType: contentType}, 404)
	uploaded := decode[map[string]any](t, h.expect(call{method: "POST", path: activity + "/media", token: ann, body: form, contentType: contentType}, 201))
	media := "/api/media/" + strconv.FormatFloat(uploaded["id"].(float64), 'f', 0, 64)

	got := h.expect(call{method: "GET", path: media, token: ann}, 200)
	if !bytes.Equal(got.Body.Bytes(), jpeg) || got.Header().Get("Content-Type") != "image/jpeg" {
		t.Errorf("download: %q %q", got.Header().Get("Content-Type"), got.Body.Bytes())
	}
	h.expect(call{method: "GET", path: media, token: bob}, 403)
	h.expect(call{method: "GET", path: activity + "/media", token: bob}, 403)
	h.expect(call{method: "DELETE", path: media, token: bob}, 403)

	files, _ := filepath.Glob(filepath.Join(h.s.Config.StorageRoot, "*", "*"))
	if len(files) == 0 {
		files, _ = filepath.Glob(filepath.Join(h.s.Config.StorageRoot, "*"))
	}
	if len(files) == 0 {
		t.Fatal("no stored file")
	}
	h.expect(call{method: "DELETE", path: activity, token: ann}, 204)
	for _, f := range files {
		if info, err := os.Stat(f); err == nil && info.Mode().IsRegular() {
			t.Errorf("file %s left after the activity was deleted", f)
		}
	}
	h.expect(call{method: "GET", path: media, token: ann}, 403)
}
