package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"activitytracker/internal/javafmt"
)

const maxJSONBody = 10 << 20

func RequireJSON(r *http.Request) error {
	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		return Problem(http.StatusUnsupportedMediaType, "Content-Type 'application/octet-stream' is not supported.")
	}
	media, params, err := mime.ParseMediaType(contentType)
	if err != nil || !(media == "application/json" || (strings.HasPrefix(media, "application/") && strings.HasSuffix(media, "+json"))) {
		shown := contentType
		if _, ok := params["charset"]; !ok {
			shown += ";charset=UTF-8"
		}
		return Problem(http.StatusUnsupportedMediaType, "Content-Type '"+shown+"' is not supported.")
	}
	return nil
}

func DecodeJSON(r *http.Request, target any) error {
	if err := RequireJSON(r); err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, maxJSONBody))
	if err != nil {
		return NotReadable()
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return NotReadable()
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	if err := decoder.Decode(target); err != nil {
		return NotReadable()
	}
	if decoder.More() {
		return NotReadable()
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return NotReadable()
	}
	return nil
}

var errScalar = errors.New("unsupported JSON value")

func scalarText(data []byte) (string, bool, error) {
	if bytes.Equal(data, []byte("null")) {
		return "", false, nil
	}
	if len(data) > 0 && data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return "", false, err
		}
		return s, true, nil
	}
	if len(data) > 0 && (data[0] == '{' || data[0] == '[') {
		return "", false, errScalar
	}
	return string(data), true, nil
}

type String struct {
	V *string
}

func (s *String) UnmarshalJSON(data []byte) error {
	text, ok, err := scalarText(data)
	if err != nil || !ok {
		return err
	}
	s.V = &text
	return nil
}

func (s String) MarshalJSON() ([]byte, error) {
	result, err := json.Marshal(s.V)
	return result, err
}

func (s String) Value() string {
	if s.V == nil {
		return ""
	}
	return *s.V
}

type Decimal struct {
	V *javafmt.Decimal
}

func (d *Decimal) UnmarshalJSON(data []byte) error {
	text, ok, err := scalarText(data)
	if err != nil || !ok {
		return err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	parsed, err := javafmt.ParseDecimal(text)
	if err != nil {
		return err
	}
	d.V = &parsed
	return nil
}

type Double struct {
	V *float64
}

func (d *Double) UnmarshalJSON(data []byte) error {
	text, ok, err := scalarText(data)
	if err != nil || !ok {
		return err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	v, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return err
	}
	d.V = &v
	return nil
}

func (d Double) MarshalJSON() ([]byte, error) {
	if d.V == nil {
		return []byte("null"), nil
	}
	result := []byte(javafmt.Double(*d.V))
	return result, nil
}

type Int struct {
	V *int64
}

func (i *Int) UnmarshalJSON(data []byte) error {
	text, ok, err := scalarText(data)
	if err != nil || !ok {
		return err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if n, err := strconv.ParseInt(text, 10, 32); err == nil {
		i.V = &n
		return nil
	}
	if data[0] == '"' {
		return errScalar
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil || f > math.MaxInt32 || f < math.MinInt32 {
		return errScalar
	}
	n := int64(f)
	i.V = &n
	return nil
}

func (i Int) MarshalJSON() ([]byte, error) {
	result, err := json.Marshal(i.V)
	return result, err
}

type Instant struct {
	V *time.Time
}

func (t *Instant) UnmarshalJSON(data []byte) error {
	text, ok, err := scalarText(data)
	if err != nil || !ok {
		return err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if data[0] != '"' {
		nanos, err := javafmt.DurationFromSeconds(text)
		if err != nil {
			return err
		}
		v := time.Unix(0, nanos).UTC()
		t.V = &v
		return nil
	}
	v, err := javafmt.ParseInstant(text)
	if err != nil {
		return err
	}
	t.V = &v
	return nil
}

type Duration struct {
	V *int64
}

func (d *Duration) UnmarshalJSON(data []byte) error {
	text, ok, err := scalarText(data)
	if err != nil || !ok {
		return err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	var nanos int64
	if data[0] == '"' {
		nanos, err = javafmt.ParseDuration(text)
	} else {
		nanos, err = javafmt.DurationFromSeconds(text)
	}
	if err != nil {
		return err
	}
	d.V = &nanos
	return nil
}

type Date struct {
	V *time.Time
}

func (d *Date) UnmarshalJSON(data []byte) error {
	text, ok, err := scalarText(data)
	if err != nil || !ok {
		return err
	}
	if text == "" {
		return nil
	}
	if data[0] != '"' {
		return errScalar
	}
	v, err := ParseDate(text)
	if err != nil {
		return err
	}
	d.V = &v
	return nil
}

func ParseDate(text string) (time.Time, error) {
	if len(text) != 10 {
		return time.Time{}, errors.New("invalid date")
	}
	result, err := time.Parse(time.DateOnly, text)
	return result, err
}

type Enum struct {
	V *string
}

func (e *Enum) Check(allowed ...string) bool {
	if e.V == nil {
		return true
	}
	for _, a := range allowed {
		if a == *e.V {
			return true
		}
	}
	return false
}

func (e *Enum) UnmarshalJSON(data []byte) error {
	text, ok, err := scalarText(data)
	if err != nil || !ok {
		return err
	}
	if text == "" {
		return nil
	}
	if data[0] != '"' {
		return errScalar
	}
	e.V = &text
	return nil
}

func QueryDate(r *http.Request, name string, required bool) (*time.Time, error) {
	values, present := r.URL.Query()[name]
	if !present || strings.TrimSpace(values[0]) == "" {
		if required {
			return nil, MissingParam(name)
		}
		return nil, nil
	}
	v, err := ParseDate(strings.TrimSpace(values[0]))
	if err != nil {
		return nil, ConvertFailed(name, values[0])
	}
	return &v, nil
}

func PathDate(r *http.Request, name string) (time.Time, error) {
	value := r.PathValue(name)
	v, err := ParseDate(value)
	if err != nil {
		return time.Time{}, ConvertFailed(name, value)
	}
	return v, nil
}

func PathID(r *http.Request, name string) (int64, error) {
	value := r.PathValue(name)
	v, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return 0, ConvertFailed(name, value)
	}
	return v, nil
}
