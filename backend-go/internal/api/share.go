package api

import (
	"crypto/rand"
	"math/big"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"activitytracker/internal/web"
)

const viewerAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

func viewerPassword() string {
	var b strings.Builder
	limit := big.NewInt(int64(len(viewerAlphabet)))
	for range 20 {
		n, _ := rand.Int(rand.Reader, limit)
		b.WriteByte(viewerAlphabet[n.Int64()])
	}
	result := b.String()
	return result
}

type shareCreated struct {
	ID       int64   `json:"id"`
	Email    string  `json:"email"`
	Name     *string `json:"name"`
	Password *string `json:"password"`
}

type shareResponse struct {
	ID      int64   `json:"id"`
	OwnerID int64   `json:"ownerId"`
	Email   string  `json:"email"`
	Name    *string `json:"name"`
}

func displayName(firstName string) *string {
	if web.Blank(firstName) {
		return nil
	}
	return &firstName
}

func (s *Server) createShare(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Email web.String `json:"email"`
		Name  web.String `json:"name"`
	}
	if err := web.DecodeJSON(r, &req); err != nil {
		return err
	}
	email := web.NormalizeEmail(req.Email.V)
	v := web.Violations{}
	web.CheckEmail(v, "email", email)
	web.CheckSize(v, "name", req.Name.V, 0, 100)
	if err := v.Err(); err != nil {
		return err
	}
	owner := userID(r)
	var created shareCreated
	err := s.inTx(r.Context(), func(tx pgx.Tx) error {
		var viewerID int64
		var role, firstName, viewerEmail string
		err := tx.QueryRow(r.Context(),
			`select id, role, first_name, email from users where upper(email) = upper($1) order by id limit 1`, *email).
			Scan(&viewerID, &role, &firstName, &viewerEmail)
		found := err == nil
		if err != nil && !isNoRows(err) {
			return err
		}
		if found && viewerID == owner {
			return web.Text(http.StatusBadRequest, "Cannot share a log with yourself")
		}
		if *email == DemoEmail {
			return web.Text(http.StatusBadRequest, "This address belongs to an account that cannot be a viewer")
		}
		if found {
			if role != "VIEWER" {
				return web.Text(http.StatusBadRequest, "This address belongs to an account that cannot be a viewer")
			}
			var exists bool
			if err := tx.QueryRow(r.Context(),
				`select exists(select 1 from shares where owner_id = $1 and viewer_id = $2 and deleted_at is null)`,
				owner, viewerID).Scan(&exists); err != nil {
				return err
			}
			if exists {
				return web.Text(http.StatusConflict, "Share already exists")
			}
		} else {
			password := viewerPassword()
			hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				return err
			}
			firstName = strings.TrimFunc(req.Name.Value(), func(r rune) bool { return r <= ' ' })
			viewerEmail = *email
			err = tx.QueryRow(r.Context(), `
				insert into users (first_name, last_name, email, password, enabled, role, created_at, updated_at)
				values ($1, '', $2, $3, true, 'VIEWER', now(), now()) returning id`,
				firstName, viewerEmail, string(hash)).Scan(&viewerID)
			if err != nil {
				return err
			}
			created.Password = &password
		}
		err = tx.QueryRow(r.Context(),
			`insert into shares (owner_id, viewer_id, created_at) values ($1, $2, now()) returning id`, owner, viewerID).
			Scan(&created.ID)
		if err != nil {
			return err
		}
		created.Email = viewerEmail
		created.Name = displayName(firstName)
		return nil
	})
	if err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusCreated, created)
	return nil
}

func (s *Server) listShares(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.DB.Query(r.Context(), `
		select s.id, s.owner_id, u.email, u.first_name from shares s join users u on u.id = s.viewer_id
		where s.owner_id = $1 and s.deleted_at is null order by s.id`, userID(r))
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (shareResponse, error) {
		var item shareResponse
		var firstName string
		err := row.Scan(&item.ID, &item.OwnerID, &item.Email, &firstName)
		item.Name = displayName(firstName)
		return item, err
	})
	if err != nil {
		return err
	}
	if list == nil {
		list = []shareResponse{}
	}
	web.WriteJSON(w, http.StatusOK, list)
	return nil
}

func (s *Server) listReceivedShares(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.DB.Query(r.Context(), `
		select s.id, s.owner_id, u.email from shares s join users u on u.id = s.owner_id
		where s.viewer_id = $1 and s.deleted_at is null order by s.id`, userID(r))
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (shareResponse, error) {
		var item shareResponse
		err := row.Scan(&item.ID, &item.OwnerID, &item.Email)
		return item, err
	})
	if err != nil {
		return err
	}
	if list == nil {
		list = []shareResponse{}
	}
	web.WriteJSON(w, http.StatusOK, list)
	return nil
}

func (s *Server) deleteShare(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathID(r, "id")
	if err != nil {
		return err
	}
	err = s.inTx(r.Context(), func(tx pgx.Tx) error {
		var viewerID int64
		var role string
		err := tx.QueryRow(r.Context(), `
			update shares s set deleted_at = now() from users u
			where s.id = $1 and s.owner_id = $2 and s.deleted_at is null and u.id = s.viewer_id
			returning s.viewer_id, u.role`, id, userID(r)).Scan(&viewerID, &role)
		if isNoRows(err) {
			return web.Text(http.StatusNotFound, "Share not found")
		}
		if err != nil {
			return err
		}
		if role != "VIEWER" {
			return nil
		}
		var active bool
		if err := tx.QueryRow(r.Context(),
			`select exists(select 1 from shares where viewer_id = $1 and deleted_at is null)`, viewerID).Scan(&active); err != nil {
			return err
		}
		if active {
			return nil
		}
		if _, err := tx.Exec(r.Context(), `delete from shares where viewer_id = $1`, viewerID); err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(), `delete from users where id = $1`, viewerID)
		return err
	})
	if err != nil {
		return err
	}
	web.NoContent(w)
	return nil
}
