package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"activitytracker/internal/javafmt"
	"activitytracker/internal/web"
	"activitytracker/internal/workout"
)

var activityTypes = []string{"RUNNING", "WEIGHTS", "WALKING", "AEROBIC", "CYCLING", "SWIMMING", "ROWING", "TREADMILL"}

type activityRequest struct {
	ActivityType web.Enum         `json:"activityType"`
	StartedAt    web.Instant      `json:"startedAt"`
	Duration     web.Duration     `json:"duration"`
	Details      *workout.Session `json:"details"`
	Notes        web.String       `json:"notes"`
}

type activityResponse struct {
	ID           int64           `json:"id"`
	OwnerID      int64           `json:"ownerId"`
	ActivityType string          `json:"activityType"`
	StartedAt    string          `json:"startedAt"`
	Duration     *string         `json:"duration"`
	Details      json.RawMessage `json:"details"`
	Notes        *string         `json:"notes"`
	CreatedAt    string          `json:"createdAt"`
	UpdatedAt    string          `json:"updatedAt"`
}

func (s *Server) decodeActivity(r *http.Request) (activityRequest, error) {
	var req activityRequest
	if err := web.DecodeJSON(r, &req); err != nil {
		return req, err
	}
	if !req.ActivityType.Check(activityTypes...) {
		return req, web.NotReadable()
	}
	v := web.Violations{}
	if req.ActivityType.V == nil {
		v.Add("activityType", web.MsgNotNull)
	}
	if req.StartedAt.V == nil {
		v.Add("startedAt", web.MsgNotNull)
	}
	web.CheckPastOrPresent(v, "startedAt", req.StartedAt.V, s.Now())
	workout.Validate(v, "details.", req.Details)
	web.CheckSize(v, "notes", req.Notes.V, 0, 255)
	return req, v.Err()
}

func DetailsJSON(details *workout.Session) ([]byte, error) {
	if details == nil {
		return nil, nil
	}
	result, err := json.Marshal(details)
	return result, err
}

func durationText(nanos *int64) *string {
	if nanos == nil {
		return nil
	}
	text := javafmt.Duration(*nanos)
	return &text
}

func detailsOrNull(raw []byte) json.RawMessage {
	if raw == nil {
		return json.RawMessage("null")
	}
	var session workout.Session
	if json.Unmarshal(raw, &session) != nil {
		return json.RawMessage("null")
	}
	out, err := json.Marshal(session)
	if err != nil {
		return json.RawMessage("null")
	}
	return out
}

const activityColumns = `id, user_id, activity_type, started_at, duration::text, details::text, notes, created_at, updated_at`

func scanActivity(row pgx.Row) (activityResponse, error) {
	var a activityResponse
	var startedAt, createdAt, updatedAt time.Time
	var duration, details *string
	err := row.Scan(&a.ID, &a.OwnerID, &a.ActivityType, &startedAt, &duration, &details, &a.Notes, &createdAt, &updatedAt)
	if err != nil {
		return a, err
	}
	a.StartedAt = javafmt.Instant(startedAt)
	a.CreatedAt = javafmt.Instant(createdAt)
	a.UpdatedAt = javafmt.Instant(updatedAt)
	if duration != nil {
		nanos, err := strconv.ParseInt(strings.SplitN(*duration, ".", 2)[0], 10, 64)
		if err == nil {
			a.Duration = durationText(&nanos)
		}
	}
	var raw []byte
	if details != nil {
		raw = []byte(*details)
	}
	a.Details = detailsOrNull(raw)
	return a, nil
}

func (s *Server) canRead(ctx context.Context, ownerID, viewerID int64) (bool, error) {
	if ownerID == viewerID {
		return true, nil
	}
	var exists bool
	err := s.DB.QueryRow(ctx,
		`select exists(select 1 from shares where owner_id = $1 and viewer_id = $2 and deleted_at is null)`,
		ownerID, viewerID).Scan(&exists)
	return exists, err
}

func (s *Server) listActivities(w http.ResponseWriter, r *http.Request) error {
	ownerID := userID(r)
	if values, ok := r.URL.Query()["ownerId"]; ok && strings.TrimSpace(values[0]) != "" {
		parsed, err := strconv.ParseInt(strings.TrimSpace(values[0]), 10, 64)
		if err != nil {
			return web.ConvertFailed("ownerId", values[0])
		}
		ownerID = parsed
	}
	allowed, err := s.canRead(r.Context(), ownerID, userID(r))
	if err != nil {
		return err
	}
	if !allowed {
		return web.AccessDenied()
	}
	rows, err := s.DB.Query(r.Context(), `select `+activityColumns+` from activities where user_id = $1 order by started_at desc, id desc`, ownerID)
	if err != nil {
		return err
	}
	defer rows.Close()
	list := []activityResponse{}
	for rows.Next() {
		a, err := scanActivity(rows)
		if err != nil {
			return err
		}
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, list)
	return nil
}

func (s *Server) echoActivity(a activityResponse, req activityRequest) activityResponse {
	a.StartedAt = javafmt.Instant(*req.StartedAt.V)
	return a
}

func (s *Server) createActivity(w http.ResponseWriter, r *http.Request) error {
	req, err := s.decodeActivity(r)
	if err != nil {
		return err
	}
	details, err := DetailsJSON(req.Details)
	if err != nil {
		return err
	}
	row := s.DB.QueryRow(r.Context(), `
		insert into activities (user_id, activity_type, started_at, duration, details, notes, created_at, updated_at)
		values ($1, $2, $3, $4, $5::jsonb, $6, now(), now())
		returning `+activityColumns,
		userID(r), *req.ActivityType.V, req.StartedAt.V.Round(time.Microsecond), req.Duration.V, nullableText(details), req.Notes.V)
	a, err := scanActivity(row)
	if err != nil {
		return conflict(err)
	}
	w.Header().Set("Location", "/api/activities/"+strconv.FormatInt(a.ID, 10))
	web.WriteJSON(w, http.StatusCreated, s.echoActivity(a, req))
	return nil
}

func nullableText(b []byte) *string {
	if b == nil {
		return nil
	}
	text := string(b)
	return &text
}

func (s *Server) getActivity(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathID(r, "id")
	if err != nil {
		return err
	}
	a, err := scanActivity(s.DB.QueryRow(r.Context(),
		`select `+activityColumns+` from activities where id = $1 and user_id = $2`, id, userID(r)))
	if isNoRows(err) {
		return web.Text(http.StatusNotFound, "Activity does not exist")
	}
	if err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, a)
	return nil
}

func (s *Server) updateActivity(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathID(r, "id")
	if err != nil {
		return err
	}
	req, err := s.decodeActivity(r)
	if err != nil {
		return err
	}
	details, err := DetailsJSON(req.Details)
	if err != nil {
		return err
	}
	a, err := scanActivity(s.DB.QueryRow(r.Context(), `
		update activities set activity_type = $3, started_at = $4, duration = $5, details = $6::jsonb, notes = $7, updated_at = now()
		where id = $1 and user_id = $2
		returning `+activityColumns,
		id, userID(r), *req.ActivityType.V, req.StartedAt.V.Round(time.Microsecond), req.Duration.V, nullableText(details), req.Notes.V))
	if isNoRows(err) {
		return web.Text(http.StatusNotFound, "Activity does not exist")
	}
	if err != nil {
		return conflict(err)
	}
	web.WriteJSON(w, http.StatusOK, s.echoActivity(a, req))
	return nil
}

func (s *Server) deleteActivity(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathID(r, "id")
	if err != nil {
		return err
	}
	var keys []string
	err = s.inTx(r.Context(), func(tx pgx.Tx) error {
		var owner int64
		err := tx.QueryRow(r.Context(), `select user_id from activities where id = $1 and user_id = $2 for update`, id, userID(r)).Scan(&owner)
		if isNoRows(err) {
			return web.Text(http.StatusNotFound, "Activity does not exist")
		}
		if err != nil {
			return err
		}
		keys, err = deleteMediaOf(r.Context(), tx, id)
		if err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(), `delete from activities where id = $1`, id)
		return err
	})
	if err != nil {
		return err
	}
	s.removeFiles(keys)
	web.NoContent(w)
	return nil
}
