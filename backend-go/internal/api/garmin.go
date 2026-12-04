package api

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"activitytracker/internal/javafmt"
	"activitytracker/internal/web"
)

type GarminClient interface {
	FetchAccessToken(ctx context.Context, apiKey string) (string, error)
	FetchDailySteps(ctx context.Context, accessToken string, date time.Time) (*int64, error)
}

type garminStatus struct {
	Connected      bool    `json:"connected"`
	ConnectedAt    *string `json:"connectedAt"`
	LastSyncAt     *string `json:"lastSyncAt"`
	LastSyncStatus *string `json:"lastSyncStatus"`
}

func instantPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	text := javafmt.Instant(*t)
	return &text
}

func (s *Server) loadGarminStatus(ctx context.Context, user int64) (garminStatus, error) {
	var createdAt time.Time
	var lastSyncAt *time.Time
	var lastStatus *string
	err := s.DB.QueryRow(ctx, `select created_at, last_sync_at, last_sync_status from garmin_connections where user_id = $1`, user).
		Scan(&createdAt, &lastSyncAt, &lastStatus)
	if isNoRows(err) {
		return garminStatus{}, nil
	}
	if err != nil {
		return garminStatus{}, err
	}
	result := garminStatus{Connected: true, ConnectedAt: instantPtr(&createdAt), LastSyncAt: instantPtr(lastSyncAt), LastSyncStatus: lastStatus}
	return result, nil
}

func (s *Server) garminStatus(w http.ResponseWriter, r *http.Request) error {
	status, err := s.loadGarminStatus(r.Context(), userID(r))
	if err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, status)
	return nil
}

func (s *Server) garminAdd(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		APIKey web.String `json:"apiKey"`
	}
	if err := web.DecodeJSON(r, &req); err != nil {
		return err
	}
	v := web.Violations{}
	if req.APIKey.V == nil || web.Blank(*req.APIKey.V) {
		v.Add("apiKey", "Key is required")
	}
	if req.APIKey.V != nil && web.Length(*req.APIKey.V) > 4096 {
		v.Add("apiKey", "Key is too long")
	}
	if err := v.Err(); err != nil {
		return err
	}
	var exists bool
	if err := s.DB.QueryRow(r.Context(), `select exists(select 1 from garmin_connections where user_id = $1)`, userID(r)).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return web.Text(http.StatusConflict, "A Garmin key is already added. Remove it first.")
	}
	key := strings.TrimFunc(*req.APIKey.V, func(r rune) bool { return r <= ' ' })
	now := s.Now().UTC().Round(time.Microsecond)
	if _, err := s.DB.Exec(r.Context(),
		`insert into garmin_connections (user_id, api_key, created_at) values ($1, $2, $3)`, userID(r), key, now); err != nil {
		return conflict(err)
	}
	status := garminStatus{Connected: true, ConnectedAt: instantPtr(&now)}
	web.WriteJSON(w, http.StatusCreated, status)
	return nil
}

func (s *Server) garminRemove(w http.ResponseWriter, r *http.Request) error {
	tag, err := s.DB.Exec(r.Context(), `delete from garmin_connections where user_id = $1`, userID(r))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return web.Text(http.StatusNotFound, "Garmin key not found")
	}
	web.NoContent(w)
	return nil
}

const maxGarminSteps = 999_999

func (s *Server) GarminSyncAll(ctx context.Context) {
	rows, err := s.DB.Query(ctx, `select user_id from garmin_connections order by id`)
	if err != nil {
		slog.Warn("Garmin sync could not list connections", "error", err)
		return
	}
	var users []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			users = append(users, id)
		}
	}
	rows.Close()
	for _, id := range users {
		s.GarminSyncUser(ctx, id)
	}
}

func (s *Server) GarminSyncUser(ctx context.Context, user int64) {
	var apiKey string
	var createdAt time.Time
	err := s.DB.QueryRow(ctx, `select api_key, created_at from garmin_connections where user_id = $1`, user).Scan(&apiKey, &createdAt)
	if err != nil {
		return
	}
	status := "OK"
	if err := s.garminFetchAndSave(ctx, user, apiKey, createdAt); err != nil {
		slog.Warn("Garmin sync failed", "user", user, "error", err.Error())
		status = "FAILED"
	}
	if _, err := s.DB.Exec(ctx, `update garmin_connections set last_sync_status = $2, last_sync_at = $3 where user_id = $1`,
		user, status, s.Now().UTC().Round(time.Microsecond)); err != nil {
		slog.Warn("Garmin sync result not recorded", "user", user)
	}
}

func (s *Server) garminFetchAndSave(ctx context.Context, user int64, apiKey string, createdAt time.Time) error {
	token, err := s.Garmin.FetchAccessToken(ctx, apiKey)
	if err != nil {
		return err
	}
	today := s.today()
	c := createdAt.UTC()
	firstAllowed := time.Date(c.Year(), c.Month(), c.Day(), 0, 0, 0, 0, time.UTC)
	for _, date := range []time.Time{today.AddDate(0, 0, -1), today} {
		if date.Before(firstAllowed) {
			continue
		}
		steps, err := s.Garmin.FetchDailySteps(ctx, token, date)
		if err != nil {
			return err
		}
		if steps == nil || *steps <= 0 || *steps > maxGarminSteps {
			continue
		}
		if _, err := s.DB.Exec(ctx, `
			insert into step_entries (user_id, entry_date, steps, source, created_at, updated_at)
			values ($1, $2, $3, 'GARMIN', now(), now())
			on conflict (user_id, entry_date) do update set steps = excluded.steps, updated_at = now()
			where step_entries.source = 'GARMIN'`, user, date, *steps); err != nil {
			return err
		}
	}
	return nil
}
