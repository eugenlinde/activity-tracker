package api

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"activitytracker/internal/web"
)

type mediaResponse struct {
	ID int64 `json:"id"`
}

func (s *Server) listMedia(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathID(r, "id")
	if err != nil {
		return err
	}
	var owner int64
	err = s.DB.QueryRow(r.Context(), `select user_id from activities where id = $1`, id).Scan(&owner)
	if isNoRows(err) {
		return web.AccessDenied()
	}
	if err != nil {
		return err
	}
	allowed, err := s.canRead(r.Context(), owner, userID(r))
	if err != nil {
		return err
	}
	if !allowed {
		return web.AccessDenied()
	}
	rows, err := s.DB.Query(r.Context(), `select id from media where activity_id = $1`, id)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (mediaResponse, error) {
		var m mediaResponse
		err := row.Scan(&m.ID)
		return m, err
	})
	if err != nil {
		return err
	}
	if list == nil {
		list = []mediaResponse{}
	}
	web.WriteJSON(w, http.StatusOK, list)
	return nil
}

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	result := fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
	return result
}

func (s *Server) storagePath(key string) (string, error) {
	if strings.TrimSpace(key) == "" {
		return "", web.Text(http.StatusInternalServerError, "Storage key missing: "+key)
	}
	root, err := filepath.Abs(s.Config.StorageRoot)
	if err != nil {
		return "", err
	}
	file := filepath.Clean(filepath.Join(root, key))
	if filepath.Dir(file) != root {
		return "", web.Text(http.StatusInternalServerError, "Invalid storage key: "+key)
	}
	return file, nil
}

func (s *Server) uploadMedia(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathID(r, "id")
	if err != nil {
		return err
	}
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/") {
		return errors.New("current request is not a multipart request")
	}
	r.Body = http.MaxBytesReader(w, r.Body, s.Config.MaxUploadBytes)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return web.Problem(http.StatusRequestEntityTooLarge, "Maximum upload size exceeded")
		}
		return err
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		return web.Problem(http.StatusBadRequest, "Required part 'file' is not present.")
	}
	header := files[0]
	var exists bool
	err = s.DB.QueryRow(r.Context(), `select exists(select 1 from activities where id = $1 and user_id = $2)`, id, userID(r)).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return web.Text(http.StatusNotFound, "Activity does not exist")
	}
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		return web.Text(http.StatusUnsupportedMediaType, "Content type missing")
	}
	if contentType != "image/jpeg" {
		return web.Text(http.StatusUnsupportedMediaType, "Only images can be uploaded")
	}
	key := newUUID()
	path, err := s.storagePath(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return web.Text(http.StatusInternalServerError, "Unable to create storage directory")
	}
	src, err := header.Open()
	if err != nil {
		return web.Text(http.StatusInternalServerError, err.Error())
	}
	defer src.Close()
	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return web.Text(http.StatusInternalServerError, "Failed to store "+key)
	}
	_, copyErr := io.Copy(dst, src)
	closeErr := dst.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(path)
		return web.Text(http.StatusInternalServerError, "Failed to store "+key)
	}
	var mediaID int64
	err = s.DB.QueryRow(r.Context(),
		`insert into media (activity_id, storage_key, content_type) values ($1, $2, $3) returning id`,
		id, key, contentType).Scan(&mediaID)
	if err != nil {
		_ = os.Remove(path)
		return conflict(err)
	}
	w.Header().Set("Location", "/api/media/"+strconv.FormatInt(mediaID, 10))
	web.WriteJSON(w, http.StatusCreated, mediaResponse{ID: mediaID})
	return nil
}

type mediaRow struct {
	key, contentType string
	owner            int64
}

func (s *Server) findMedia(ctx context.Context, id int64) (*mediaRow, error) {
	var m mediaRow
	err := s.DB.QueryRow(ctx, `
		select m.storage_key, m.content_type, a.user_id from media m join activities a on a.id = m.activity_id where m.id = $1`, id).
		Scan(&m.key, &m.contentType, &m.owner)
	if isNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Server) getMedia(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathID(r, "id")
	if err != nil {
		return err
	}
	m, err := s.findMedia(r.Context(), id)
	if err != nil {
		return err
	}
	if m == nil {
		return web.AccessDenied()
	}
	allowed, err := s.canRead(r.Context(), m.owner, userID(r))
	if err != nil {
		return err
	}
	if !allowed {
		return web.AccessDenied()
	}
	path, err := s.storagePath(m.key)
	if err != nil {
		return err
	}
	file, err := os.Open(path)
	if err != nil {
		return web.Text(http.StatusInternalServerError, "Unable to load: "+m.key)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return web.Text(http.StatusInternalServerError, "Unable to load: "+m.key)
	}
	w.Header().Set("Content-Type", m.contentType)
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, file)
	return nil
}

func (s *Server) deleteMedia(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathID(r, "id")
	if err != nil {
		return err
	}
	m, err := s.findMedia(r.Context(), id)
	if err != nil {
		return err
	}
	if m == nil || m.owner != userID(r) {
		return web.AccessDenied()
	}
	if _, err := s.DB.Exec(r.Context(), `delete from media where id = $1`, id); err != nil {
		return err
	}
	s.removeFiles([]string{m.key})
	web.NoContent(w)
	return nil
}

func deleteMediaOf(ctx context.Context, tx pgx.Tx, activityID int64) ([]string, error) {
	rows, err := tx.Query(ctx, `delete from media where activity_id = $1 returning storage_key`, activityID)
	if err != nil {
		return nil, err
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	return keys, err
}

func (s *Server) removeFiles(keys []string) {
	for _, key := range keys {
		path, err := s.storagePath(key)
		if err != nil {
			slog.Error("Error deleting storage key", "key", key)
			continue
		}
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			slog.Error("Error deleting storage key", "key", key, "error", err)
		}
	}
}
