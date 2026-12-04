package web

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
)

type Handler func(w http.ResponseWriter, r *http.Request) error

type route struct {
	method   string
	pattern  string
	segments []string
	handler  Handler
	vars     int
}

type Router struct {
	routes   []route
	tokens   *Tokens
	reporter Reporter
}

func NewRouter(tokens *Tokens, reporter Reporter) *Router {
	result := &Router{tokens: tokens, reporter: reporter}
	return result
}

func (rt *Router) Handle(method, pattern string, h Handler) {
	segments := strings.Split(strings.TrimPrefix(pattern, "/"), "/")
	vars := 0
	for _, s := range segments {
		if strings.HasPrefix(s, "{") {
			vars++
		}
	}
	rt.routes = append(rt.routes, route{method: method, pattern: pattern, segments: segments, handler: h, vars: vars})
}

type ctxKey int

const (
	principalKey ctxKey = iota
	patternKey
)

func PrincipalOf(r *http.Request) Principal {
	p, _ := r.Context().Value(principalKey).(Principal)
	return p
}

func RoutePattern(r *http.Request) string {
	p, _ := r.Context().Value(patternKey).(string)
	return p
}

func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	SecurityHeaders(w)
	defer func() {
		if recovered := recover(); recovered != nil {
			slog.Error("panic", "path", r.URL.Path, "value", recovered)
			WriteError(w, r, panicError{value: recovered}, rt.reporter)
		}
	}()
	principal, ok := rt.authorize(w, r)
	if !ok {
		return
	}
	ctx := context.WithValue(r.Context(), principalKey, principal)
	r = r.WithContext(ctx)
	path := strings.TrimPrefix(r.URL.Path, "/")
	segments := strings.Split(path, "/")
	method := r.Method
	if method == http.MethodHead {
		method = http.MethodGet
		w = headWriter{w}
	}
	var matched []route
	var allowed []string
	for _, candidate := range rt.routes {
		if !matches(candidate.segments, segments) {
			continue
		}
		if candidate.method == method {
			matched = append(matched, candidate)
		}
		if !slices.Contains(allowed, candidate.method) {
			allowed = append(allowed, candidate.method)
		}
	}
	if len(allowed) == 0 {
		WriteError(w, r, Problem(http.StatusNotFound, "No static resource "+strings.TrimSuffix(path, "/")+"."), rt.reporter)
		return
	}
	if r.Method == http.MethodOptions {
		if slices.Contains(allowed, http.MethodGet) {
			allowed = append(allowed, http.MethodHead)
		}
		allowed = append(allowed, http.MethodOptions)
		w.Header().Set("Allow", strings.Join(allowed, ","))
		w.WriteHeader(http.StatusOK)
		return
	}
	if len(matched) == 0 {
		w.Header().Set("Allow", strings.Join(allowed, ","))
		WriteError(w, r, Problem(http.StatusMethodNotAllowed, "Method '"+r.Method+"' is not supported."), rt.reporter)
		return
	}
	best := matched[0]
	for _, candidate := range matched[1:] {
		if candidate.vars < best.vars {
			best = candidate
		}
	}
	for i, s := range best.segments {
		if strings.HasPrefix(s, "{") {
			r.SetPathValue(strings.Trim(s, "{}"), segments[i])
		}
	}
	r = r.WithContext(context.WithValue(r.Context(), patternKey, best.pattern))
	if err := best.handler(w, r); err != nil {
		WriteError(w, r, err, rt.reporter)
	}
}

type headWriter struct {
	http.ResponseWriter
}

func (h headWriter) Write(b []byte) (int, error) {
	return len(b), nil
}

type panicError struct {
	value any
}

func (p panicError) Error() string {
	return "panic"
}

func matches(pattern, path []string) bool {
	if len(pattern) != len(path) {
		return false
	}
	for i, s := range pattern {
		if strings.HasPrefix(s, "{") {
			if path[i] == "" {
				return false
			}
			continue
		}
		if s != path[i] {
			return false
		}
	}
	return true
}

var bearerPattern = regexp.MustCompile(`(?i)^Bearer (?P<token>[a-zA-Z0-9\-._~+/]+=*)$`)

func (rt *Router) authorize(w http.ResponseWriter, r *http.Request) (Principal, bool) {
	path := r.URL.Path
	if path == "/api/apple-health/sync" {
		return Principal{}, true
	}
	header := r.Header.Get("Authorization")
	var principal Principal
	authenticated := false
	if len(header) >= 7 && strings.EqualFold(header[:7], "bearer ") {
		m := bearerPattern.FindStringSubmatch(header)
		if m == nil {
			unauthorized(w, `Bearer error="invalid_token", error_description="Bearer token is malformed", error_uri="https://tools.ietf.org/html/rfc6750#section-3.1"`)
			return Principal{}, false
		}
		p, err := rt.tokens.Verify(m[1])
		if err != nil {
			unauthorized(w, `Bearer error="invalid_token", error_description="An error occurred while attempting to decode the Jwt", error_uri="https://tools.ietf.org/html/rfc6750#section-3.1"`)
			return Principal{}, false
		}
		principal = p
		authenticated = true
	}
	rule := ruleFor(r.Method, path)
	if rule.permitAll {
		return principal, true
	}
	if !authenticated {
		unauthorized(w, `Bearer resource_metadata="`+scheme(r)+"://"+r.Host+`/.well-known/oauth-protected-resource"`)
		return Principal{}, false
	}
	if rule.roles != nil && !principal.HasRole(rule.roles...) {
		w.Header().Set("WWW-Authenticate", `Bearer error="insufficient_scope", error_description="The request requires higher privileges than provided by the access token.", error_uri="https://tools.ietf.org/html/rfc6750#section-3.1"`)
		w.WriteHeader(http.StatusForbidden)
		return Principal{}, false
	}
	return principal, true
}

func scheme(r *http.Request) string {
	if r.TLS != nil {
		return "https"
	}
	return "http"
}

func unauthorized(w http.ResponseWriter, challenge string) {
	w.Header().Set("WWW-Authenticate", challenge)
	w.WriteHeader(http.StatusUnauthorized)
}

type rule struct {
	permitAll bool
	roles     []string
}

func ruleFor(method, path string) rule {
	switch {
	case path == "/api/auth" || strings.HasPrefix(path, "/api/auth/"):
		return rule{permitAll: true}
	case path == "/actuator/health":
		return rule{permitAll: true}
	case method == http.MethodGet && path == "/api/shares/received":
		return rule{roles: []string{"USER", "VIEWER"}}
	case under(path, "/api/imports"), under(path, "/api/garmin"), under(path, "/api/apple-health"), under(path, "/api/shares"):
		return rule{roles: []string{"USER"}}
	case method == http.MethodPost && glob(path, "/api/activities/*/media"):
		return rule{roles: []string{"USER"}}
	case method == http.MethodGet && (path == "/api/activities" || glob(path, "/api/activities/*/media") || glob(path, "/api/media/*")):
		return rule{roles: []string{"USER", "DEMO", "VIEWER"}}
	case method == http.MethodPost && path == "/api/client-errors":
		return rule{roles: []string{"USER", "DEMO", "VIEWER"}}
	case under(path, "/api"):
		return rule{roles: []string{"USER", "DEMO"}}
	}
	return rule{}
}

func under(path, prefix string) bool {
	result := path == prefix || strings.HasPrefix(path, prefix+"/")
	return result
}

func glob(path, pattern string) bool {
	p := strings.Split(pattern, "/")
	s := strings.Split(path, "/")
	if len(p) != len(s) {
		return false
	}
	for i := range p {
		if p[i] != "*" && p[i] != s[i] {
			return false
		}
	}
	return true
}
