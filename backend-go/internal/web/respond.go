package web

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
)

type Error struct {
	Status  int
	Message string
	Problem bool
	Fields  map[string][]string
	Header  map[string]string
	Cause   error
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Cause
}

func Text(status int, message string) *Error {
	result := &Error{Status: status, Message: message}
	return result
}

func Problem(status int, detail string) *Error {
	result := &Error{Status: status, Message: detail, Problem: true}
	return result
}

func Invalid(fields map[string][]string) *Error {
	result := &Error{Status: http.StatusBadRequest, Fields: fields}
	return result
}

func NotReadable() *Error {
	result := Problem(http.StatusBadRequest, "Failed to read request")
	return result
}

func ConvertFailed(name, value string) *Error {
	result := Problem(http.StatusBadRequest, "Failed to convert '"+name+"' with value: '"+value+"'")
	return result
}

func MissingParam(name string) *Error {
	result := Problem(http.StatusBadRequest, "Required parameter '"+name+"' is not present.")
	return result
}

func AccessDenied() *Error {
	result := Text(http.StatusForbidden, "Access Denied")
	return result
}

var statusTitles = map[int]string{
	400: "Bad Request",
	401: "Unauthorized",
	403: "Forbidden",
	404: "Not Found",
	405: "Method Not Allowed",
	413: "Content Too Large",
	415: "Unsupported Media Type",
	500: "Internal Server Error",
}

type problemBody struct {
	Detail   string `json:"detail"`
	Instance string `json:"instance"`
	Status   int    `json:"status"`
	Title    string `json:"title"`
}

type Reporter interface {
	Report(err error, method, route string)
}

func WriteError(w http.ResponseWriter, r *http.Request, err error, reporter Reporter) {
	var webErr *Error
	if !errors.As(err, &webErr) {
		slog.Error("unexpected error", "method", r.Method, "path", r.URL.Path, "error", err)
		if reporter != nil {
			reporter.Report(err, r.Method, RoutePattern(r))
		}
		WriteText(w, r, http.StatusInternalServerError, "Internal server error")
		return
	}
	for k, v := range webErr.Header {
		w.Header().Set(k, v)
	}
	switch {
	case webErr.Fields != nil:
		WriteJSON(w, webErr.Status, webErr.Fields)
	case webErr.Problem:
		body := problemBody{Detail: webErr.Message, Instance: r.URL.Path, Status: webErr.Status, Title: statusTitles[webErr.Status]}
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(webErr.Status)
		_ = json.NewEncoder(w).Encode(body)
	default:
		WriteText(w, r, webErr.Status, webErr.Message)
	}
}

func WriteText(w http.ResponseWriter, r *http.Request, status int, message string) {
	w.Header().Set("Content-Type", textContentType(r.Header.Get("Accept")))
	w.WriteHeader(status)
	_, _ = w.Write([]byte(message))
}

func textContentType(accept string) string {
	for part := range strings.SplitSeq(accept, ",") {
		media := strings.TrimSpace(strings.SplitN(part, ";", 2)[0])
		switch {
		case media == "" || media == "*/*" || strings.HasSuffix(media, "/*"):
			continue
		case media == "application/json":
			return "application/json"
		case strings.HasPrefix(media, "text/"):
			return media + ";charset=UTF-8"
		}
	}
	return "text/plain;charset=UTF-8"
}

func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func SecurityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-XSS-Protection", "0")
	h.Set("Cache-Control", "no-cache, no-store, max-age=0, must-revalidate")
	h.Set("Pragma", "no-cache")
	h.Set("Expires", "0")
	h.Set("X-Frame-Options", "DENY")
}
