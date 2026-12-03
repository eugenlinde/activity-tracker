package web

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"activitytracker/internal/javafmt"
)

var secret = base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))

func fixedTokens(t *testing.T, now time.Time) *Tokens {
	t.Helper()
	tokens, err := NewTokens(secret, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	return tokens
}

func TestNewTokensRejectsShortOrInvalidSecret(t *testing.T) {
	for _, s := range []string{"", "not base64!!", base64.StdEncoding.EncodeToString([]byte("short"))} {
		if _, err := NewTokens(s, time.Now); err == nil {
			t.Errorf("secret %q accepted", s)
		}
	}
}

func TestTokenRoundTripAndExpiry(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	tokens := fixedTokens(t, now)
	token, err := tokens.Issue(7, "USER", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	p, err := tokens.Verify(token)
	if err != nil || p.UserID != 7 || !p.HasRole("USER") || p.HasRole("DEMO") {
		t.Fatalf("verify: %+v %v", p, err)
	}
	cases := []struct {
		name string
		at   time.Time
		ok   bool
	}{
		{"inside lifetime", now.Add(59 * time.Minute), true},
		{"within clock skew", now.Add(time.Hour + 59*time.Second), true},
		{"past skew", now.Add(time.Hour + 61*time.Second), false},
	}
	for _, c := range cases {
		later := fixedTokens(t, c.at)
		_, err := later.Verify(token)
		if (err == nil) != c.ok {
			t.Errorf("%s: err=%v", c.name, err)
		}
	}
}

func TestVerifyRejectsTampering(t *testing.T) {
	tokens := fixedTokens(t, time.Now())
	token, _ := tokens.Issue(1, "USER", time.Hour)
	parts := strings.Split(token, ".")
	forged := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"2","authorities":["USER"]}`))
	none := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`))
	other, _ := NewTokens(base64.StdEncoding.EncodeToString([]byte("ffffffffffffffffffffffffffffffff")), time.Now)
	otherToken, _ := other.Issue(1, "USER", time.Hour)
	for name, bad := range map[string]string{
		"payload swapped": parts[0] + "." + forged + "." + parts[2],
		"alg none":        none + "." + parts[1] + ".",
		"other key":       otherToken,
		"two parts":       parts[0] + "." + parts[1],
		"garbage":         "abc.def.ghi",
	} {
		if _, err := tokens.Verify(bad); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestVerifyAcceptsSpringStyleToken(t *testing.T) {
	tokens := fixedTokens(t, time.Unix(1_796_334_466, 0))
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"kid":"x","typ":"JWT","alg":"HS256"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"5","exp":1796420866,"iat":1796334466,"authorities":["DEMO"]}`))
	token := header + "." + payload + "." + tokens.sign(header+"."+payload)
	p, err := tokens.Verify(token)
	if err != nil || p.UserID != 5 || !p.HasRole("DEMO") {
		t.Fatalf("%+v %v", p, err)
	}
}

func TestRuleFor(t *testing.T) {
	cases := []struct {
		method, path string
		permitAll    bool
		roles        string
	}{
		{"POST", "/api/auth/login", true, ""},
		{"GET", "/api/auth", true, ""},
		{"GET", "/actuator/health", true, ""},
		{"GET", "/api/shares/received", false, "USER,VIEWER"},
		{"DELETE", "/api/shares/received", false, "USER"},
		{"GET", "/api/shares", false, "USER"},
		{"POST", "/api/imports/preview", false, "USER"},
		{"GET", "/api/garmin", false, "USER"},
		{"POST", "/api/apple-health/token", false, "USER"},
		{"POST", "/api/activities/3/media", false, "USER"},
		{"GET", "/api/activities", false, "USER,DEMO,VIEWER"},
		{"GET", "/api/activities/3/media", false, "USER,DEMO,VIEWER"},
		{"GET", "/api/media/9", false, "USER,DEMO,VIEWER"},
		{"DELETE", "/api/media/9", false, "USER,DEMO"},
		{"GET", "/api/activities/3", false, "USER,DEMO"},
		{"POST", "/api/client-errors", false, "USER,DEMO,VIEWER"},
		{"PUT", "/api/weights/2026-01-01", false, "USER,DEMO"},
		{"GET", "/", false, ""},
	}
	for _, c := range cases {
		r := ruleFor(c.method, c.path)
		if r.permitAll != c.permitAll || strings.Join(r.roles, ",") != c.roles {
			t.Errorf("%s %s: got %+v", c.method, c.path, r)
		}
	}
}

func testRouter(t *testing.T) (*Router, *Tokens) {
	tokens := fixedTokens(t, time.Now())
	rt := NewRouter(tokens, nil)
	rt.Handle("GET", "/api/items/{id}", func(w http.ResponseWriter, r *http.Request) error {
		id, err := PathID(r, "id")
		if err != nil {
			return err
		}
		WriteJSON(w, http.StatusOK, map[string]int64{"id": id, "user": PrincipalOf(r).UserID})
		return nil
	})
	rt.Handle("GET", "/api/items/special", func(w http.ResponseWriter, r *http.Request) error {
		WriteJSON(w, http.StatusOK, "special")
		return nil
	})
	rt.Handle("GET", "/api/boom", func(w http.ResponseWriter, r *http.Request) error {
		panic("boom")
	})
	return rt, tokens
}

func TestRouter(t *testing.T) {
	rt, tokens := testRouter(t)
	user, _ := tokens.Issue(3, "USER", time.Hour)
	viewer, _ := tokens.Issue(4, "VIEWER", time.Hour)
	cases := []struct {
		name, method, path, token string
		status                    int
		body                      string
	}{
		{"no token", "GET", "/api/items/1", "", 401, ""},
		{"bad token", "GET", "/api/items/1", "x.y.z", 401, ""},
		{"wrong role", "GET", "/api/items/1", viewer, 403, ""},
		{"ok", "GET", "/api/items/12", user, 200, `{"id":12,"user":3}`},
		{"literal beats variable", "GET", "/api/items/special", user, 200, `"special"`},
		{"bad id", "GET", "/api/items/abc", user, 400, `Failed to convert 'id' with value: 'abc'`},
		{"wrong method", "DELETE", "/api/items/1", user, 405, `Method 'DELETE' is not supported.`},
		{"unknown", "GET", "/api/nothing", user, 404, `No static resource api/nothing.`},
		{"panic", "GET", "/api/boom", user, 500, "Internal server error"},
		{"head", "HEAD", "/api/items/12", user, 200, ""},
		{"options", "OPTIONS", "/api/items/12", user, 200, ""},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, c.path, nil)
		if c.token != "" {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		if rec.Code != c.status || !strings.Contains(rec.Body.String(), c.body) {
			t.Errorf("%s: %d %q", c.name, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("X-Frame-Options") != "DENY" {
			t.Errorf("%s: security headers missing", c.name)
		}
	}
}

func TestTextContentTypeFollowsAccept(t *testing.T) {
	cases := map[string]string{
		"":                                  "text/plain;charset=UTF-8",
		"*/*":                               "text/plain;charset=UTF-8",
		"application/json":                  "application/json",
		"text/html,application/xhtml+xml":   "text/html;charset=UTF-8",
		"application/json, text/plain, */*": "application/json",
	}
	for accept, want := range cases {
		if got := textContentType(accept); got != want {
			t.Errorf("%q: %q, want %q", accept, got, want)
		}
	}
}

func TestValidEmail(t *testing.T) {
	cases := map[string]bool{
		"":                               true,
		"ann@example.test":               true,
		"ann@x":                          true,
		"a.b+c@d-e.f":                    true,
		"not-an-email":                   false,
		"a@b@c":                          false,
		"a..b@c.d":                       false,
		"a@-b.c":                         false,
		"a@b.":                           false,
		"a@[127.0.0.1]":                  true,
		strings.Repeat("a", 65) + "@b.c": false,
	}
	for email, want := range cases {
		if got := ValidEmail(email); got != want {
			t.Errorf("%q: %v, want %v", email, got, want)
		}
	}
}

func TestCheckDecimal(t *testing.T) {
	rule := DecimalRule{Min: "20.0", Max: "400.0", Integer: 3, Fraction: 1}
	cases := []struct {
		in   string
		want []string
	}{
		{"81.3", nil},
		{"80.10", []string{DigitsMessage(3, 1)}},
		{"19.9", []string{"must be greater than or equal to 20.0"}},
		{"1000", []string{"must be less than or equal to 400.0", DigitsMessage(3, 1)}},
	}
	for _, c := range cases {
		v := Violations{}
		d := javafmt.MustDecimal(c.in)
		CheckDecimal(v, "w", &d, rule)
		if strings.Join(v["w"], "|") != strings.Join(c.want, "|") {
			t.Errorf("%s: %v", c.in, v["w"])
		}
	}
	v := Violations{}
	CheckDecimal(v, "w", nil, rule)
	if v["w"][0] != MsgNotNull {
		t.Errorf("nil: %v", v)
	}
}

func TestLenientScalars(t *testing.T) {
	var body struct {
		S String   `json:"s"`
		D Decimal  `json:"d"`
		F Double   `json:"f"`
		I Int      `json:"i"`
		T Instant  `json:"t"`
		U Duration `json:"u"`
		E Enum     `json:"e"`
	}
	raw := `{"s":12,"d":"80.5","f":"60","i":8.9,"t":"2026-11-01T12:00:00+02:00","u":90,"e":"RUNNING"}`
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		t.Fatal(err)
	}
	if *body.S.V != "12" || body.D.V.String() != "80.5" || *body.F.V != 60 || *body.I.V != 8 ||
		javafmt.Instant(*body.T.V) != "2026-11-01T10:00:00Z" || *body.U.V != 90e9 || *body.E.V != "RUNNING" {
		t.Fatalf("%+v", body)
	}
	for _, bad := range []string{`{"s":{}}`, `{"d":"abc"}`, `{"i":"8.5"}`, `{"i":3000000000}`, `{"u":"30m"}`, `{"e":1}`} {
		if err := json.Unmarshal([]byte(bad), &body); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
}

func TestDecodeJSONRejectsTrailingDataAndWrongType(t *testing.T) {
	cases := []struct {
		contentType, body string
		status            int
	}{
		{"application/json", `{"a":1} {"b":2}`, 400},
		{"application/json", `null`, 400},
		{"application/json", ``, 400},
		{"text/plain", `{}`, 415},
		{"", `{}`, 415},
		{"application/merge-patch+json", `{}`, 0},
	}
	for _, c := range cases {
		req := httptest.NewRequest("POST", "/", strings.NewReader(c.body))
		if c.contentType != "" {
			req.Header.Set("Content-Type", c.contentType)
		}
		var target map[string]any
		err := DecodeJSON(req, &target)
		status := 0
		if e, ok := err.(*Error); ok {
			status = e.Status
		}
		if status != c.status {
			t.Errorf("%q %q: status %d", c.contentType, c.body, status)
		}
	}
}
