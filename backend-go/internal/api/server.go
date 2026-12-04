package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"activitytracker/internal/web"
)

type Config struct {
	TokenLifetime     time.Duration
	DemoTokenLifetime time.Duration
	StorageRoot       string
	MaxUploadBytes    int64
	ImportMaxText     int
	ImportDailyLimit  int
	ImportAnalysisRow int
}

type Server struct {
	DB       *pgxpool.Pool
	Tokens   *web.Tokens
	Now      func() time.Time
	Config   Config
	Reporter web.Reporter
	Garmin   GarminClient
	Mapper   ImportMapper
	Browser  BrowserReporter
	limiter  *previewLimiter
}

func (s *Server) Routes() http.Handler {
	s.limiter = newPreviewLimiter(s.Config.ImportDailyLimit)
	rt := web.NewRouter(s.Tokens, s.Reporter)
	rt.Handle("GET", "/actuator/health", s.health)
	rt.Handle("POST", "/api/auth/login", s.login)
	rt.Handle("POST", "/api/auth/demo", s.demoLogin)

	rt.Handle("GET", "/api/activities", s.listActivities)
	rt.Handle("POST", "/api/activities", s.createActivity)
	rt.Handle("GET", "/api/activities/{id}", s.getActivity)
	rt.Handle("PUT", "/api/activities/{id}", s.updateActivity)
	rt.Handle("DELETE", "/api/activities/{id}", s.deleteActivity)
	rt.Handle("GET", "/api/activities/{id}/media", s.listMedia)
	rt.Handle("POST", "/api/activities/{id}/media", s.uploadMedia)
	rt.Handle("GET", "/api/media/{id}", s.getMedia)
	rt.Handle("DELETE", "/api/media/{id}", s.deleteMedia)

	rt.Handle("POST", "/api/shares", s.createShare)
	rt.Handle("GET", "/api/shares", s.listShares)
	rt.Handle("GET", "/api/shares/received", s.listReceivedShares)
	rt.Handle("DELETE", "/api/shares/{id}", s.deleteShare)

	rt.Handle("GET", "/api/weights", s.listWeights)
	rt.Handle("GET", "/api/weights/{date}", s.getWeight)
	rt.Handle("PUT", "/api/weights/{date}", s.putWeight)
	rt.Handle("DELETE", "/api/weights/{date}", s.deleteWeight)

	rt.Handle("GET", "/api/body-fat", s.listBodyFat)
	rt.Handle("GET", "/api/body-fat/{date}", s.getBodyFat)
	rt.Handle("PUT", "/api/body-fat/{date}", s.putBodyFat)
	rt.Handle("DELETE", "/api/body-fat/{date}", s.deleteBodyFat)

	rt.Handle("GET", "/api/steps", s.listSteps)
	rt.Handle("GET", "/api/steps/summary", s.stepsSummary)
	rt.Handle("GET", "/api/steps/goal", s.getStepsGoal)
	rt.Handle("PUT", "/api/steps/goal", s.putStepsGoal)
	rt.Handle("PUT", "/api/steps/{date}", s.putSteps)
	rt.Handle("DELETE", "/api/steps/{date}", s.deleteSteps)

	rt.Handle("GET", "/api/diet", s.listDiet)
	rt.Handle("PUT", "/api/diet/{date}", s.putDiet)
	rt.Handle("DELETE", "/api/diet/{date}", s.deleteDiet)

	rt.Handle("GET", "/api/garmin", s.garminStatus)
	rt.Handle("POST", "/api/garmin", s.garminAdd)
	rt.Handle("DELETE", "/api/garmin", s.garminRemove)

	rt.Handle("GET", "/api/apple-health", s.appleHealthStatus)
	rt.Handle("POST", "/api/apple-health/token", s.appleHealthCreateToken)
	rt.Handle("DELETE", "/api/apple-health/token", s.appleHealthRemoveToken)
	rt.Handle("POST", "/api/apple-health/sync", s.appleHealthSync)

	rt.Handle("POST", "/api/imports/preview", s.importPreview)
	rt.Handle("POST", "/api/imports/confirm", s.importConfirm)

	rt.Handle("POST", "/api/client-errors", s.clientError)
	return rt
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.DB.Ping(ctx); err != nil {
		writeHealth(w, http.StatusServiceUnavailable, "DOWN")
		return nil
	}
	writeHealth(w, http.StatusOK, "UP")
	return nil
}

func writeHealth(w http.ResponseWriter, status int, state string) {
	w.Header().Set("Content-Type", "application/vnd.spring-boot.actuator.v3+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"groups": []string{"liveness", "readiness"}, "status": state})
}

func (s *Server) today() time.Time {
	now := s.Now().UTC()
	result := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return result
}

func (s *Server) latestAllowedDate() time.Time {
	result := s.today().AddDate(0, 0, 1)
	return result
}

func (s *Server) requireNotInFuture(date time.Time) error {
	if date.After(s.latestAllowedDate()) {
		return web.Text(http.StatusBadRequest, "Entry date cannot be in the future")
	}
	return nil
}

func isNoRows(err error) bool {
	result := errors.Is(err, pgx.ErrNoRows)
	return result
}

func conflict(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23505" || pgErr.Code == "23503" || pgErr.Code == "23514") {
		return &web.Error{Status: http.StatusConflict, Message: "Request conflicts with existing data", Cause: err}
	}
	return err
}

func (s *Server) inTx(ctx context.Context, fn func(pgx.Tx) error) error {
	err := pgx.BeginFunc(ctx, s.DB, fn)
	return conflict(err)
}

func userID(r *http.Request) int64 {
	result := web.PrincipalOf(r).UserID
	return result
}

func dateString(t time.Time) string {
	result := t.Format(time.DateOnly)
	return result
}
