package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"activitytracker/internal/importer"
	"activitytracker/internal/javafmt"
	"activitytracker/internal/web"
	"activitytracker/internal/workout"
)

type ImportMapper interface {
	Analyse(ctx context.Context, head string) (importer.FileAnalysis, error)
	GridLayout(ctx context.Context, rows [][]string) (importer.GridLayout, error)
}

const mappingFailed = "Could not read this file. Trying again may help; if it keeps failing, the sheet is laid out in a way the import does not understand."

type previewLimiter struct {
	mu    sync.Mutex
	limit int
	day   string
	used  map[int64]int
}

func newPreviewLimiter(limit int) *previewLimiter {
	result := &previewLimiter{limit: limit, used: map[int64]int{}}
	return result
}

func (l *previewLimiter) acquire(user int64, today time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	day := dateString(today)
	if day != l.day {
		l.day = day
		l.used = map[int64]int{}
	}
	if l.used[user] >= l.limit {
		return web.Text(http.StatusTooManyRequests, "Import limit reached: "+strconv.Itoa(l.limit)+" files a day. Try again tomorrow.")
	}
	l.used[user]++
	return nil
}

type workoutImport struct {
	StartedAt web.Instant      `json:"startedAt"`
	Details   *workout.Session `json:"details"`
	Notes     web.String       `json:"notes"`
}

type weightImport struct {
	Date     web.Date    `json:"date"`
	WeightKg web.Decimal `json:"weightKg"`
}

type stepsImport struct {
	Date  web.Date `json:"date"`
	Steps web.Int  `json:"steps"`
}

type confirmRequest struct {
	Workouts []workoutImport `json:"workouts"`
	Weights  []weightImport  `json:"weights"`
	Steps    []stepsImport   `json:"steps"`
}

func (s *Server) validateConfirm(req confirmRequest) error {
	v := web.Violations{}
	listSize := func(field string, n int, isNil bool, max int) {
		if isNil {
			v.Add(field, web.MsgNotNull)
		} else if n > max {
			v.Add(field, web.SizeMessage(0, max))
		}
	}
	listSize("workouts", len(req.Workouts), req.Workouts == nil, 200)
	listSize("weights", len(req.Weights), req.Weights == nil, 5000)
	listSize("steps", len(req.Steps), req.Steps == nil, 5000)
	now := s.Now()
	for i, w := range req.Workouts {
		p := "workouts[" + strconv.Itoa(i) + "]."
		if w.StartedAt.V == nil {
			v.Add(p+"startedAt", web.MsgNotNull)
		}
		web.CheckPastOrPresent(v, p+"startedAt", w.StartedAt.V, now)
		if w.Details == nil {
			v.Add(p+"details", web.MsgNotNull)
		}
		workout.Validate(v, p+"details.", w.Details)
		web.CheckSize(v, p+"notes", w.Notes.V, 0, 255)
	}
	for i, w := range req.Weights {
		p := "weights[" + strconv.Itoa(i) + "]."
		if w.Date.V == nil {
			v.Add(p+"date", web.MsgNotNull)
		}
		web.CheckDecimal(v, p+"weightKg", w.WeightKg.V, weightKind.rule)
	}
	for i, st := range req.Steps {
		p := "steps[" + strconv.Itoa(i) + "]."
		if st.Date.V == nil {
			v.Add(p+"date", web.MsgNotNull)
		}
		switch {
		case st.Steps.V == nil:
			v.Add(p+"steps", web.MsgNotNull)
		case *st.Steps.V < 0:
			v.Add(p+"steps", web.MinMessage(0))
		case *st.Steps.V > 100000:
			v.Add(p+"steps", web.MaxMessage(100000))
		}
	}
	return v.Err()
}

func (s *Server) importConfirm(w http.ResponseWriter, r *http.Request) error {
	var req confirmRequest
	if err := web.DecodeJSON(r, &req); err != nil {
		return err
	}
	if err := s.validateConfirm(req); err != nil {
		return err
	}
	user := userID(r)
	err := s.inTx(r.Context(), func(tx pgx.Tx) error {
		for _, wk := range req.Workouts {
			details, err := DetailsJSON(wk.Details)
			if err != nil {
				return err
			}
			_, err = tx.Exec(r.Context(), `
				insert into activities (user_id, activity_type, started_at, details, notes, import_fingerprint, created_at, updated_at)
				values ($1, 'WEIGHTS', $2, $3::jsonb, $4, $5, now(), now())`,
				user, wk.StartedAt.V.Round(time.Microsecond), string(details), wk.Notes.V, importer.Fingerprint(*wk.Details))
			if err != nil {
				return err
			}
		}
		for _, wt := range req.Weights {
			if err := s.requireNotInFuture(*wt.Date.V); err != nil {
				return err
			}
			_, err := tx.Exec(r.Context(), `
				insert into weight_entries (user_id, entry_date, weight_kg, source, created_at, updated_at)
				values ($1, $2, $3::numeric, 'MANUAL', now(), now())
				on conflict (user_id, entry_date) do update set weight_kg = excluded.weight_kg, source = 'MANUAL', updated_at = now()`,
				user, *wt.Date.V, wt.WeightKg.V.PlainString())
			if err != nil {
				return err
			}
		}
		for _, st := range req.Steps {
			if err := s.requireNotInFuture(*st.Date.V); err != nil {
				return err
			}
			_, err := tx.Exec(r.Context(), `
				insert into step_entries (user_id, entry_date, steps, source, created_at, updated_at)
				values ($1, $2, $3, 'MANUAL', now(), now())
				on conflict (user_id, entry_date) do update set steps = excluded.steps, source = 'MANUAL', updated_at = now()`,
				user, *st.Date.V, *st.Steps.V)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, map[string]int{"workouts": len(req.Workouts), "weights": len(req.Weights), "steps": len(req.Steps)})
	return nil
}

type workoutPreview struct {
	Label           string          `json:"label"`
	Details         workout.Session `json:"details"`
	AlreadyImported bool            `json:"alreadyImported"`
}

type weightPreview struct {
	Date             string     `json:"date"`
	WeightKg         rawNumber  `json:"weightKg"`
	ExistingWeightKg *rawNumber `json:"existingWeightKg"`
}

type stepsPreview struct {
	Date          string `json:"date"`
	Steps         int    `json:"steps"`
	ExistingSteps *int   `json:"existingSteps"`
}

type skippedPreview struct {
	Row      int     `json:"row"`
	Workout  string  `json:"workout"`
	Exercise *string `json:"exercise"`
}

type previewResponse struct {
	Kind             string           `json:"kind"`
	Workouts         []workoutPreview `json:"workouts"`
	Weights          []weightPreview  `json:"weights"`
	Steps            []stepsPreview   `json:"steps"`
	UnchangedWeights int              `json:"unchangedWeights"`
	UnchangedSteps   int              `json:"unchangedSteps"`
	UnreadableRows   int              `json:"unreadableRows"`
	SkippedEntries   []skippedPreview `json:"skippedEntries"`
	AssumedYear      *int             `json:"assumedYear"`
}

func emptyPreview(kind string) previewResponse {
	result := previewResponse{Kind: kind, Workouts: []workoutPreview{}, Weights: []weightPreview{}, Steps: []stepsPreview{}, SkippedEntries: []skippedPreview{}}
	return result
}

func yearHint(filename string) *int {
	years := map[int]bool{}
	for i := 0; i+4 <= len(filename); i++ {
		if !strings.HasPrefix(filename[i:], "20") {
			continue
		}
		chunk := filename[i : i+4]
		if !isDigits(chunk) || (i > 0 && isDigit(filename[i-1])) || (i+4 < len(filename) && isDigit(filename[i+4])) {
			continue
		}
		n, _ := strconv.Atoi(chunk)
		years[n] = true
	}
	if len(years) != 1 {
		return nil
	}
	for y := range years {
		return &y
	}
	return nil
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}

func head(text string, limit int) string {
	normalised := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	var lines []string
	for _, line := range strings.Split(strings.TrimSuffix(normalised, "\n"), "\n") {
		if strings.TrimFunc(line, isWhitespaceRune) == "" {
			continue
		}
		lines = append(lines, line)
		if len(lines) == limit {
			break
		}
	}
	result := strings.Join(lines, "\n")
	return result
}

func isWhitespaceRune(r rune) bool {
	result := importer.Strip(string(r)) == ""
	return result
}

func (s *Server) importPreview(w http.ResponseWriter, r *http.Request) error {
	contentType := r.Header.Get("Content-Type")
	if !strings.HasPrefix(strings.ToLower(contentType), "multipart/form-data") {
		ct := contentType
		if ct == "" {
			ct = "application/octet-stream"
		}
		return web.Problem(http.StatusUnsupportedMediaType, "Content-Type '"+ct+"' is not supported.")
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
	var year *int
	if values := r.MultipartForm.Value["year"]; len(values) > 0 && strings.TrimSpace(values[0]) != "" {
		n, err := strconv.Atoi(strings.TrimSpace(values[0]))
		if err != nil {
			return web.ConvertFailed("year", values[0])
		}
		year = &n
	} else if q := r.URL.Query().Get("year"); strings.TrimSpace(q) != "" {
		n, err := strconv.Atoi(strings.TrimSpace(q))
		if err != nil {
			return web.ConvertFailed("year", q)
		}
		year = &n
	}
	if year != nil && (*year < 2000 || *year > 2100) {
		return web.Text(http.StatusBadRequest, "The year must be between 2000 and 2100.")
	}
	header := files[0]
	filename := header.Filename
	if filename == "" || !strings.HasSuffix(strings.ToLower(filename), ".csv") {
		return web.Text(http.StatusUnsupportedMediaType, "Only .csv files can be imported. Save the sheet as CSV first.")
	}
	file, err := header.Open()
	if err != nil {
		return err
	}
	data, err := io.ReadAll(file)
	file.Close()
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return web.Text(http.StatusBadRequest, "The file is empty.")
	}
	for _, b := range data {
		if b == 0 {
			return web.Text(http.StatusUnsupportedMediaType, "This is not a text CSV file. Save the sheet as CSV first.")
		}
	}
	text := importer.Decode(data)
	if len(text) > s.Config.ImportMaxText {
		return web.Text(http.StatusRequestEntityTooLarge, "The file is too large to read: the limit is "+strconv.Itoa(s.Config.ImportMaxText/1000)+" kB of text.")
	}
	rows := importer.Parse(text)
	if allBlank(rows) {
		return web.Text(http.StatusBadRequest, "The file is empty.")
	}
	user := userID(r)
	if err := s.limiter.acquire(user, s.today()); err != nil {
		return err
	}
	if s.Mapper == nil {
		return mappingError(&importer.MappingError{Reason: "no model configured"})
	}
	analysis, err := s.Mapper.Analyse(r.Context(), head(text, s.Config.ImportAnalysisRow))
	if err != nil {
		return mappingError(err)
	}
	var response previewResponse
	switch analysis.Kind {
	case importer.KindTable:
		response, err = s.tablePreview(r.Context(), user, importer.ReadTable(rows, *analysis.Table), nil)
	case importer.KindDayGrid:
		grid := importer.ReadDayGrid(rows, *analysis.DayGrid, year, yearHint(filename), s.today())
		response, err = s.tablePreview(r.Context(), user, grid.Table, grid.AssumedYear)
	case importer.KindWorkoutGrid:
		response, err = s.workoutPreview(r.Context(), user, rows)
	default:
		response = emptyPreview(importer.KindUnknown)
	}
	if err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, response)
	return nil
}

func mappingError(err error) error {
	var mapping *importer.MappingError
	if errors.As(err, &mapping) {
		return &web.Error{Status: http.StatusBadGateway, Message: mappingFailed, Cause: err}
	}
	return err
}

func allBlank(rows [][]string) bool {
	for _, row := range rows {
		for _, cell := range row {
			if strings.TrimFunc(cell, isWhitespaceRune) != "" {
				return false
			}
		}
	}
	return true
}

func (s *Server) workoutPreview(ctx context.Context, user int64, rows [][]string) (previewResponse, error) {
	layout, err := s.Mapper.GridLayout(ctx, rows)
	if err != nil {
		return previewResponse{}, mappingError(err)
	}
	if len(layout.Weeks) == 0 || len(layout.Workouts) == 0 {
		return emptyPreview(importer.KindUnknown), nil
	}
	grid := importer.ReadGrid(rows, layout)
	if len(grid.Drafts) > 200 {
		return previewResponse{}, web.Text(http.StatusRequestEntityTooLarge, "This file holds more than 200 workouts. Split it into smaller files.")
	}
	remaining := map[string]int64{}
	dbRows, err := s.DB.Query(ctx, `select import_fingerprint, count(*) from activities where user_id = $1 and import_fingerprint is not null group by import_fingerprint`, user)
	if err != nil {
		return previewResponse{}, err
	}
	for dbRows.Next() {
		var fp string
		var n int64
		if err := dbRows.Scan(&fp, &n); err != nil {
			dbRows.Close()
			return previewResponse{}, err
		}
		remaining[fp] = n
	}
	dbRows.Close()
	response := emptyPreview(importer.KindWorkoutGrid)
	for _, draft := range grid.Drafts {
		session := importer.ToSession(draft)
		v := web.Violations{}
		workout.Validate(v, "", &session)
		if len(v) > 0 {
			return previewResponse{}, web.Text(http.StatusRequestEntityTooLarge, `"`+draft.Label+`" has more exercises than the app can store in one workout.`)
		}
		fp := importer.Fingerprint(session)
		already := remaining[fp] > 0
		if already {
			remaining[fp]--
		}
		response.Workouts = append(response.Workouts, workoutPreview{Label: draft.Label, Details: session, AlreadyImported: already})
	}
	for _, skipped := range grid.Skipped {
		response.SkippedEntries = append(response.SkippedEntries, skippedPreview{Row: skipped.Row, Workout: skipped.Workout, Exercise: skipped.Exercise})
	}
	response.UnreadableRows = len(response.SkippedEntries)
	return response, nil
}

func (s *Server) tablePreview(ctx context.Context, user int64, table importer.TableRows, assumedYear *int) (previewResponse, error) {
	latest := s.latestAllowedDate()
	unreadable := table.Unreadable
	var weights []importer.WeightRow
	for _, row := range table.Weights {
		if !row.Date.After(latest) {
			weights = append(weights, row)
		}
	}
	var steps []importer.StepsRow
	for _, row := range table.Steps {
		if !row.Date.After(latest) {
			steps = append(steps, row)
		}
	}
	unreadable += len(table.Weights) - len(weights) + len(table.Steps) - len(steps)
	storedWeights := map[string]string{}
	if len(weights) > 0 {
		from, to := weights[0].Date, weights[0].Date
		for _, row := range weights {
			from, to = minDate(from, row.Date), maxDate(to, row.Date)
		}
		rows, err := s.DB.Query(ctx, `select entry_date, weight_kg::text from weight_entries where user_id = $1 and entry_date between $2 and $3`, user, from, to)
		if err != nil {
			return previewResponse{}, err
		}
		for rows.Next() {
			var d time.Time
			var value string
			if err := rows.Scan(&d, &value); err != nil {
				rows.Close()
				return previewResponse{}, err
			}
			storedWeights[dateString(d)] = value
		}
		rows.Close()
	}
	storedSteps := map[string]int{}
	if len(steps) > 0 {
		from, to := steps[0].Date, steps[0].Date
		for _, row := range steps {
			from, to = minDate(from, row.Date), maxDate(to, row.Date)
		}
		rows, err := s.DB.Query(ctx, `select entry_date, steps from step_entries where user_id = $1 and entry_date between $2 and $3`, user, from, to)
		if err != nil {
			return previewResponse{}, err
		}
		for rows.Next() {
			var d time.Time
			var n int
			if err := rows.Scan(&d, &n); err != nil {
				rows.Close()
				return previewResponse{}, err
			}
			storedSteps[dateString(d)] = n
		}
		rows.Close()
	}
	response := emptyPreview(importer.KindTable)
	for _, row := range weights {
		stored, ok := storedWeights[dateString(row.Date)]
		if ok && javafmt.MustDecimal(stored).Cmp(row.WeightKg) == 0 {
			response.UnchangedWeights++
			continue
		}
		item := weightPreview{Date: dateString(row.Date), WeightKg: rawNumber(row.WeightKg.String())}
		if ok {
			existing := rawNumber(stored)
			item.ExistingWeightKg = &existing
		}
		response.Weights = append(response.Weights, item)
	}
	for _, row := range steps {
		stored, ok := storedSteps[dateString(row.Date)]
		if ok && stored == row.Steps {
			response.UnchangedSteps++
			continue
		}
		item := stepsPreview{Date: dateString(row.Date), Steps: row.Steps}
		if ok {
			existing := stored
			item.ExistingSteps = &existing
		}
		response.Steps = append(response.Steps, item)
	}
	response.UnreadableRows = unreadable
	response.AssumedYear = assumedYear
	return response, nil
}

func minDate(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

func maxDate(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
