package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"activitytracker/internal/javafmt"
	"activitytracker/internal/web"
)

type syncCounts struct {
	Saved     int `json:"saved"`
	Unchanged int `json:"unchanged"`
	Skipped   int `json:"skipped"`
}

type appleHealthLastSync struct {
	At      string     `json:"at"`
	Weights syncCounts `json:"weights"`
	BodyFat syncCounts `json:"bodyFat"`
}

type appleHealthStatus struct {
	TokenExists    bool                 `json:"tokenExists"`
	TokenCreatedAt *string              `json:"tokenCreatedAt"`
	LastSync       *appleHealthLastSync `json:"lastSync"`
}

func intOrZero(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

func (s *Server) loadAppleHealthStatus(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, user int64) (appleHealthStatus, error) {
	var created time.Time
	var lastSync *time.Time
	var ws, wu, wk, bs, bu, bk *int
	err := q.QueryRow(ctx, `
		select token_created_at, last_sync_at, last_weights_saved, last_weights_unchanged, last_weights_skipped,
		       last_body_fat_saved, last_body_fat_unchanged, last_body_fat_skipped
		from apple_health_connections where user_id = $1`, user).Scan(&created, &lastSync, &ws, &wu, &wk, &bs, &bu, &bk)
	if isNoRows(err) {
		return appleHealthStatus{}, nil
	}
	if err != nil {
		return appleHealthStatus{}, err
	}
	status := appleHealthStatus{TokenExists: true, TokenCreatedAt: instantPtr(&created)}
	if lastSync != nil {
		status.LastSync = &appleHealthLastSync{
			At:      javafmt.Instant(*lastSync),
			Weights: syncCounts{intOrZero(ws), intOrZero(wu), intOrZero(wk)},
			BodyFat: syncCounts{intOrZero(bs), intOrZero(bu), intOrZero(bk)},
		}
	}
	return status, nil
}

func (s *Server) appleHealthStatus(w http.ResponseWriter, r *http.Request) error {
	status, err := s.loadAppleHealthStatus(r.Context(), s.DB, userID(r))
	if err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, status)
	return nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	result := hex.EncodeToString(sum[:])
	return result
}

func (s *Server) appleHealthCreateToken(w http.ResponseWriter, r *http.Request) error {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	token := base64.RawURLEncoding.EncodeToString(b)
	now := s.Now().UTC().Round(time.Microsecond)
	var status appleHealthStatus
	err := s.inTx(r.Context(), func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			insert into apple_health_connections (user_id, token_hash, token_created_at) values ($1, $2, $3)
			on conflict (user_id) do update set token_hash = excluded.token_hash, token_created_at = excluded.token_created_at`,
			userID(r), hashToken(token), now)
		if err != nil {
			return err
		}
		status, err = s.loadAppleHealthStatus(r.Context(), tx, userID(r))
		return err
	})
	if err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusCreated, map[string]any{"token": token, "status": status})
	return nil
}

func (s *Server) appleHealthRemoveToken(w http.ResponseWriter, r *http.Request) error {
	tag, err := s.DB.Exec(r.Context(), `delete from apple_health_connections where user_id = $1`, userID(r))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return web.Text(http.StatusNotFound, "Sync token not found")
	}
	web.NoContent(w)
	return nil
}

var (
	plainDecimal  = regexp.MustCompile(`^[+-]?\d+(?:[.,]\d+)?$`)
	weightMin     = javafmt.MustDecimal("20.0")
	weightMax     = javafmt.MustDecimal("400.0")
	bodyFatMin    = javafmt.MustDecimal("3.0")
	bodyFatMax    = javafmt.MustDecimal("60.0")
	hundred       = javafmt.DecimalFromInt(100)
	one           = javafmt.DecimalFromInt(1)
	syncNotRead   = web.Text(http.StatusBadRequest, "Sync body is not readable")
	syncTooMany   = web.Text(http.StatusBadRequest, "A sync carries at most 1000 entries")
	syncUnauthErr = web.Text(http.StatusUnauthorized, "Unauthorized")
)

type sample struct {
	day   time.Time
	clock time.Duration
	value javafmt.Decimal
}

func normaliseWeight(v javafmt.Decimal) *javafmt.Decimal {
	result := inRange(v.Rescale(1, true), weightMin, weightMax)
	return result
}

func normaliseBodyFat(v javafmt.Decimal) *javafmt.Decimal {
	if v.Cmp(one) < 0 {
		v = v.Mul(hundred)
	}
	result := inRange(v.Rescale(1, true), bodyFatMin, bodyFatMax)
	return result
}

func inRange(v, lo, hi javafmt.Decimal) *javafmt.Decimal {
	if v.Cmp(lo) < 0 || v.Cmp(hi) > 0 {
		return nil
	}
	return &v
}

func readMoment(text string) (time.Time, bool) {
	if len(text) < 10 {
		return time.Time{}, false
	}
	if len(text) == 10 {
		t, err := time.Parse(time.DateOnly, text)
		return t, err == nil
	}
	if t, err := time.Parse(time.RFC3339Nano, text); err == nil {
		_, offset := t.Zone()
		local := t.UTC().Add(time.Duration(offset) * time.Second)
		return local, true
	}
	for _, layout := range []string{"2006-01-02T15:04:05.999999999", "2006-01-02T15:04"} {
		if t, err := time.Parse(layout, text); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func readNumber(raw json.RawMessage) *javafmt.Decimal {
	var number json.Number
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) != nil {
		return nil
	}
	switch v := value.(type) {
	case json.Number:
		number = v
		text := string(number)
		if strings.ContainsAny(text, ".eE") {
			f, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return nil
			}
			d := javafmt.DecimalFromDouble(f)
			return &d
		}
		d, err := javafmt.ParseDecimal(text)
		if err != nil {
			return nil
		}
		return &d
	case string:
		if !plainDecimal.MatchString(v) {
			return nil
		}
		d, err := javafmt.ParseDecimal(strings.Replace(v, ",", ".", 1))
		if err != nil {
			return nil
		}
		return &d
	}
	return nil
}

func readSample(raw json.RawMessage, normalise func(javafmt.Decimal) *javafmt.Decimal) *sample {
	var entry map[string]json.RawMessage
	if json.Unmarshal(raw, &entry) != nil || entry == nil {
		return nil
	}
	var dateText string
	if json.Unmarshal(entry["date"], &dateText) != nil {
		return nil
	}
	moment, ok := readMoment(dateText)
	if !ok {
		return nil
	}
	valueRaw, present := entry["value"]
	if !present {
		return nil
	}
	value := readNumber(valueRaw)
	if value == nil {
		return nil
	}
	normalised := normalise(*value)
	if normalised == nil {
		return nil
	}
	day := time.Date(moment.Year(), moment.Month(), moment.Day(), 0, 0, 0, 0, time.UTC)
	result := &sample{day: day, clock: moment.Sub(day), value: *normalised}
	return result
}

func readList(root map[string]json.RawMessage, field string) ([]json.RawMessage, error) {
	raw, present := root[field]
	if !present || string(bytes.TrimSpace(raw)) == "null" {
		return nil, nil
	}
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) != nil {
		return nil, syncNotRead
	}
	return list, nil
}

type sampleSaver func(ctx context.Context, tx pgx.Tx, user int64, day time.Time, value javafmt.Decimal) (bool, error)

func applySamples(ctx context.Context, tx pgx.Tx, user int64, entries []json.RawMessage, normalise func(javafmt.Decimal) *javafmt.Decimal, latest time.Time, save sampleSaver) (syncCounts, error) {
	var counts syncCounts
	perDay := map[time.Time]sample{}
	for _, raw := range entries {
		smp := readSample(raw, normalise)
		if smp == nil || smp.day.After(latest) {
			counts.Skipped++
			continue
		}
		if earlier, ok := perDay[smp.day]; !ok || smp.clock >= earlier.clock {
			perDay[smp.day] = *smp
		}
	}
	days := make([]time.Time, 0, len(perDay))
	for d := range perDay {
		days = append(days, d)
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Before(days[j]) })
	for _, d := range days {
		saved, err := save(ctx, tx, user, d, perDay[d].value)
		if err != nil {
			return counts, err
		}
		if saved {
			counts.Saved++
		} else {
			counts.Unchanged++
		}
	}
	return counts, nil
}

func appleSaver(table, column string) sampleSaver {
	return func(ctx context.Context, tx pgx.Tx, user int64, day time.Time, value javafmt.Decimal) (bool, error) {
		var source, stored string
		err := tx.QueryRow(ctx, `select source, `+column+`::text from `+table+` where user_id = $1 and entry_date = $2`, user, day).
			Scan(&source, &stored)
		if isNoRows(err) {
			_, err := tx.Exec(ctx, `insert into `+table+` (user_id, entry_date, `+column+`, source, created_at, updated_at)
				values ($1, $2, $3::numeric, 'APPLE_HEALTH', now(), now())`, user, day, value.PlainString())
			return err == nil, err
		}
		if err != nil {
			return false, err
		}
		if source != "APPLE_HEALTH" || javafmt.MustDecimal(stored).Cmp(value) == 0 {
			return false, nil
		}
		_, err = tx.Exec(ctx, `update `+table+` set `+column+` = $3::numeric, updated_at = now() where user_id = $1 and entry_date = $2`,
			user, day, value.PlainString())
		return err == nil, err
	}
}

func (s *Server) appleHealthSync(w http.ResponseWriter, r *http.Request) error {
	header := r.Header.Get("Authorization")
	if len(header) < 7 || !strings.EqualFold(header[:7], "Bearer ") || web.Blank(header[7:]) {
		return syncUnauthErr
	}
	var user int64
	err := s.DB.QueryRow(r.Context(), `select user_id from apple_health_connections where token_hash = $1`, hashToken(header[7:])).Scan(&user)
	if isNoRows(err) {
		return syncUnauthErr
	}
	if err != nil {
		return err
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20))
	if err != nil || web.Blank(string(body)) {
		return syncNotRead
	}
	var root map[string]json.RawMessage
	if json.Unmarshal(body, &root) != nil || root == nil {
		return syncNotRead
	}
	weights, err := readList(root, "weights")
	if err != nil {
		return err
	}
	bodyFat, err := readList(root, "bodyFat")
	if err != nil {
		return err
	}
	if len(weights)+len(bodyFat) > 1000 {
		return syncTooMany
	}
	latest := s.latestAllowedDate()
	var weightCounts, bodyFatCounts syncCounts
	err = s.inTx(r.Context(), func(tx pgx.Tx) error {
		var err error
		weightCounts, err = applySamples(r.Context(), tx, user, weights, normaliseWeight, latest, appleSaver("weight_entries", "weight_kg"))
		if err != nil {
			return err
		}
		bodyFatCounts, err = applySamples(r.Context(), tx, user, bodyFat, normaliseBodyFat, latest, appleSaver("body_fat_entries", "body_fat_percent"))
		if err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(), `
			update apple_health_connections set last_sync_at = $2,
				last_weights_saved = $3, last_weights_unchanged = $4, last_weights_skipped = $5,
				last_body_fat_saved = $6, last_body_fat_unchanged = $7, last_body_fat_skipped = $8
			where user_id = $1`, user, s.Now().UTC().Round(time.Microsecond),
			weightCounts.Saved, weightCounts.Unchanged, weightCounts.Skipped,
			bodyFatCounts.Saved, bodyFatCounts.Unchanged, bodyFatCounts.Skipped)
		return err
	})
	if err != nil {
		return err
	}
	slog.Info("Apple Health sync", "user", user, "weights", weightCounts, "bodyFat", bodyFatCounts)
	web.WriteJSON(w, http.StatusOK, map[string]syncCounts{"weights": weightCounts, "bodyFat": bodyFatCounts})
	return nil
}
