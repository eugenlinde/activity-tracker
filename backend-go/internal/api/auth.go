package api

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"log/slog"
	"net/http"

	"golang.org/x/crypto/bcrypt"

	"activitytracker/internal/web"
)

const (
	DemoEmail       = "demo@demo.invalid"
	TestEmail       = "e2e@e2e.invalid"
	minTestPassword = 24
)

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), bcrypt.DefaultCost)

type loginRequest struct {
	Email    web.String `json:"email"`
	Password web.String `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
	Role  string `json:"role"`
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var req loginRequest
	if err := web.DecodeJSON(r, &req); err != nil {
		return err
	}
	email := web.NormalizeEmail(req.Email.V)
	v := web.Violations{}
	web.CheckEmail(v, "email", email)
	if req.Password.V == nil {
		v.Add("password", web.MsgNotNull)
	} else {
		web.CheckSize(v, "password", req.Password.V, 8, 2147483647)
	}
	if err := v.Err(); err != nil {
		return err
	}
	unauthorized := web.Text(http.StatusUnauthorized, "Unauthorized")
	var id int64
	var hash, role string
	var enabled bool
	err := s.DB.QueryRow(r.Context(),
		`select id, password, enabled, role from users where upper(email) = upper($1) order by id limit 1`, *email).
		Scan(&id, &hash, &enabled, &role)
	if isNoRows(err) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(*req.Password.V))
		return unauthorized
	}
	if err != nil {
		return err
	}
	if !enabled {
		return unauthorized
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(*req.Password.V)) != nil {
		return unauthorized
	}
	token, err := s.Tokens.Issue(id, role, s.Config.TokenLifetime)
	if err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, loginResponse{Token: token, Role: role})
	return nil
}

func (s *Server) demoLogin(w http.ResponseWriter, r *http.Request) error {
	var id int64
	var role string
	var enabled bool
	err := s.DB.QueryRow(r.Context(), `select id, role, enabled from users where email = $1`, DemoEmail).Scan(&id, &role, &enabled)
	if isNoRows(err) || (err == nil && (role != "DEMO" || !enabled)) {
		return web.Text(http.StatusNotFound, "Demo is not available")
	}
	if err != nil {
		return err
	}
	token, err := s.Tokens.Issue(id, role, s.Config.DemoTokenLifetime)
	if err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, loginResponse{Token: token, Role: role})
	return nil
}

func randomSecret(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	result := base64.StdEncoding.EncodeToString(b)
	return result
}

func (s *Server) EnsureTestAccount(ctx context.Context, password string) error {
	if password == "" {
		return nil
	}
	if len(password) < minTestPassword {
		slog.Error("E2E_PASSWORD is shorter than 24 characters; no test account")
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(ctx, `
		insert into users (first_name, last_name, email, password, enabled, role, created_at, updated_at)
		values ('E2E', '', $1, $2, true, 'USER', now(), now())
		on conflict (email) do update set first_name = 'E2E', last_name = '', password = excluded.password,
			enabled = true, role = 'USER', updated_at = now()`, TestEmail, string(hash))
	if err != nil {
		return err
	}
	slog.Warn("The test account " + TestEmail + " can sign in; this must never be a production or staging server")
	return nil
}
