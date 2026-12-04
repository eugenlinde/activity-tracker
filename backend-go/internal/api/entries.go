package api

import (
	"net/http"
	"strings"
	"time"

	"activitytracker/internal/web"
)

type rawNumber string

func (n rawNumber) MarshalJSON() ([]byte, error) {
	return []byte(n), nil
}

type decimalEntryKind struct {
	table    string
	column   string
	field    string
	rule     web.DecimalRule
	notFound string
	weeks    int
}

var weightKind = decimalEntryKind{
	table: "weight_entries", column: "weight_kg", field: "weightKg",
	rule:     web.DecimalRule{Min: "20.0", Max: "400.0", Integer: 3, Fraction: 1},
	notFound: "Weight entry not found", weeks: 12,
}

var bodyFatKind = decimalEntryKind{
	table: "body_fat_entries", column: "body_fat_percent", field: "bodyFatPercent",
	rule:     web.DecimalRule{Min: "3.0", Max: "60.0", Integer: 2, Fraction: 1},
	notFound: "Body fat entry not found", weeks: 12,
}

func (s *Server) rangeFor(r *http.Request, weeks int) (time.Time, time.Time, error) {
	from, err := web.QueryDate(r, "from", false)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	to, err := web.QueryDate(r, "to", false)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	end := s.latestAllowedDate()
	if to != nil {
		end = *to
	}
	start := s.today().AddDate(0, 0, -7*weeks)
	if from != nil {
		start = *from
	}
	return start, end, nil
}

func (s *Server) listDecimalEntries(w http.ResponseWriter, r *http.Request, kind decimalEntryKind) error {
	from, to, err := s.rangeFor(r, kind.weeks)
	if err != nil {
		return err
	}
	rows, err := s.DB.Query(r.Context(),
		`select entry_date, `+kind.column+`::text from `+kind.table+`
		 where user_id = $1 and entry_date between $2 and $3 order by entry_date`, userID(r), from, to)
	if err != nil {
		return err
	}
	defer rows.Close()
	list := []map[string]any{}
	for rows.Next() {
		var date time.Time
		var value string
		if err := rows.Scan(&date, &value); err != nil {
			return err
		}
		list = append(list, map[string]any{"date": dateString(date), kind.field: rawNumber(value)})
	}
	if err := rows.Err(); err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, list)
	return nil
}

func (s *Server) getDecimalEntry(w http.ResponseWriter, r *http.Request, kind decimalEntryKind) error {
	date, err := web.PathDate(r, "date")
	if err != nil {
		return err
	}
	var value string
	err = s.DB.QueryRow(r.Context(),
		`select `+kind.column+`::text from `+kind.table+` where user_id = $1 and entry_date = $2`, userID(r), date).Scan(&value)
	if isNoRows(err) {
		return web.Text(http.StatusNotFound, kind.notFound)
	}
	if err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"date": dateString(date), kind.field: rawNumber(value)})
	return nil
}

func (s *Server) putDecimalEntry(w http.ResponseWriter, r *http.Request, kind decimalEntryKind) error {
	date, err := web.PathDate(r, "date")
	if err != nil {
		return err
	}
	var body map[string]web.Decimal
	if err := web.DecodeJSON(r, &body); err != nil {
		return err
	}
	value := body[kind.field].V
	v := web.Violations{}
	web.CheckDecimal(v, kind.field, value, kind.rule)
	if err := v.Err(); err != nil {
		return err
	}
	if err := s.requireNotInFuture(date); err != nil {
		return err
	}
	_, err = s.DB.Exec(r.Context(),
		`insert into `+kind.table+` (user_id, entry_date, `+kind.column+`, source, created_at, updated_at)
		 values ($1, $2, $3::numeric, 'MANUAL', now(), now())
		 on conflict (user_id, entry_date) do update set `+kind.column+` = excluded.`+kind.column+`,
		 source = 'MANUAL', updated_at = now()`, userID(r), date, value.PlainString())
	if err != nil {
		return conflict(err)
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"date": dateString(date), kind.field: rawNumber(value.String())})
	return nil
}

func (s *Server) deleteDateEntry(w http.ResponseWriter, r *http.Request, table, notFound string) error {
	date, err := web.PathDate(r, "date")
	if err != nil {
		return err
	}
	tag, err := s.DB.Exec(r.Context(), `delete from `+table+` where user_id = $1 and entry_date = $2`, userID(r), date)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return web.Text(http.StatusNotFound, notFound)
	}
	web.NoContent(w)
	return nil
}

func (s *Server) listWeights(w http.ResponseWriter, r *http.Request) error {
	return s.listDecimalEntries(w, r, weightKind)
}

func (s *Server) getWeight(w http.ResponseWriter, r *http.Request) error {
	return s.getDecimalEntry(w, r, weightKind)
}

func (s *Server) putWeight(w http.ResponseWriter, r *http.Request) error {
	return s.putDecimalEntry(w, r, weightKind)
}

func (s *Server) deleteWeight(w http.ResponseWriter, r *http.Request) error {
	return s.deleteDateEntry(w, r, weightKind.table, weightKind.notFound)
}

func (s *Server) listBodyFat(w http.ResponseWriter, r *http.Request) error {
	return s.listDecimalEntries(w, r, bodyFatKind)
}

func (s *Server) getBodyFat(w http.ResponseWriter, r *http.Request) error {
	return s.getDecimalEntry(w, r, bodyFatKind)
}

func (s *Server) putBodyFat(w http.ResponseWriter, r *http.Request) error {
	return s.putDecimalEntry(w, r, bodyFatKind)
}

func (s *Server) deleteBodyFat(w http.ResponseWriter, r *http.Request) error {
	return s.deleteDateEntry(w, r, bodyFatKind.table, bodyFatKind.notFound)
}

type stepsResponse struct {
	Date  string `json:"date"`
	Steps int64  `json:"steps"`
}

func (s *Server) queryStepEntries(r *http.Request, from, to time.Time) ([]stepsResponse, error) {
	rows, err := s.DB.Query(r.Context(),
		`select entry_date, steps from step_entries where user_id = $1 and entry_date between $2 and $3 order by entry_date`,
		userID(r), from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []stepsResponse{}
	for rows.Next() {
		var date time.Time
		var steps int64
		if err := rows.Scan(&date, &steps); err != nil {
			return nil, err
		}
		list = append(list, stepsResponse{Date: dateString(date), Steps: steps})
	}
	err = rows.Err()
	return list, err
}

func (s *Server) listSteps(w http.ResponseWriter, r *http.Request) error {
	from, to, err := s.rangeFor(r, 8)
	if err != nil {
		return err
	}
	list, err := s.queryStepEntries(r, from, to)
	if err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, list)
	return nil
}

type stepsSummary struct {
	From                string         `json:"from"`
	To                  string         `json:"to"`
	DaysLogged          int            `json:"daysLogged"`
	TotalSteps          int64          `json:"totalSteps"`
	AveragePerLoggedDay int64          `json:"averagePerLoggedDay"`
	BestDay             *stepsResponse `json:"bestDay"`
}

func requiredRange(r *http.Request, rangeWord string) (time.Time, time.Time, error) {
	from, err := web.QueryDate(r, "from", true)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	to, err := web.QueryDate(r, "to", true)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if from.After(*to) {
		return time.Time{}, time.Time{}, web.Text(http.StatusBadRequest, "'from' must not be after 'to'")
	}
	days := int(to.Sub(*from).Hours()/24) + 1
	if days > 366 {
		return time.Time{}, time.Time{}, web.Text(http.StatusBadRequest, "A "+rangeWord+" covers at most 366 days")
	}
	return *from, *to, nil
}

func (s *Server) stepsSummary(w http.ResponseWriter, r *http.Request) error {
	from, to, err := requiredRange(r, "summary")
	if err != nil {
		return err
	}
	entries, err := s.queryStepEntries(r, from, to)
	if err != nil {
		return err
	}
	summary := stepsSummary{From: dateString(from), To: dateString(to), DaysLogged: len(entries)}
	if len(entries) > 0 {
		best := entries[0]
		for _, e := range entries {
			summary.TotalSteps += e.Steps
			if e.Steps > best.Steps {
				best = e
			}
		}
		n := int64(len(entries))
		summary.AveragePerLoggedDay = (2*summary.TotalSteps + n) / (2 * n)
		summary.BestDay = &best
	}
	web.WriteJSON(w, http.StatusOK, summary)
	return nil
}

func (s *Server) putSteps(w http.ResponseWriter, r *http.Request) error {
	date, err := web.PathDate(r, "date")
	if err != nil {
		return err
	}
	var body struct {
		Steps web.Decimal `json:"steps"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		return err
	}
	v := web.Violations{}
	web.CheckDecimal(v, "steps", body.Steps.V, web.DecimalRule{Min: "0", Max: "100000", Integer: 6, Fraction: 0})
	if err := v.Err(); err != nil {
		return err
	}
	steps, _ := body.Steps.V.Int64()
	if err := s.requireNotInFuture(date); err != nil {
		return err
	}
	_, err = s.DB.Exec(r.Context(), `
		insert into step_entries (user_id, entry_date, steps, source, created_at, updated_at)
		values ($1, $2, $3, 'MANUAL', now(), now())
		on conflict (user_id, entry_date) do update set steps = excluded.steps, source = 'MANUAL', updated_at = now()`,
		userID(r), date, steps)
	if err != nil {
		return conflict(err)
	}
	web.WriteJSON(w, http.StatusOK, stepsResponse{Date: dateString(date), Steps: steps})
	return nil
}

func (s *Server) deleteSteps(w http.ResponseWriter, r *http.Request) error {
	return s.deleteDateEntry(w, r, "step_entries", "Steps entry not found")
}

func (s *Server) getStepsGoal(w http.ResponseWriter, r *http.Request) error {
	var goal int64
	err := s.DB.QueryRow(r.Context(), `select steps_goal from users where id = $1`, userID(r)).Scan(&goal)
	if isNoRows(err) {
		return web.Text(http.StatusNotFound, "User not found")
	}
	if err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, map[string]int64{"goal": goal})
	return nil
}

func (s *Server) putStepsGoal(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Goal web.Decimal `json:"goal"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		return err
	}
	v := web.Violations{}
	web.CheckDecimal(v, "goal", body.Goal.V, web.DecimalRule{Min: "1", Max: "100000", Integer: 6, Fraction: 0})
	if err := v.Err(); err != nil {
		return err
	}
	goal, _ := body.Goal.V.Int64()
	tag, err := s.DB.Exec(r.Context(), `update users set steps_goal = $2, updated_at = now() where id = $1`, userID(r), goal)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return web.Text(http.StatusNotFound, "User not found")
	}
	web.WriteJSON(w, http.StatusOK, map[string]int64{"goal": goal})
	return nil
}

var dietStatuses = []string{"ON_PLAN", "MORE", "LESS", "OUTSIDE"}

type dietResponse struct {
	Date    string  `json:"date"`
	Status  string  `json:"status"`
	Comment *string `json:"comment"`
}

func (s *Server) listDiet(w http.ResponseWriter, r *http.Request) error {
	from, to, err := requiredRange(r, "range")
	if err != nil {
		return err
	}
	rows, err := s.DB.Query(r.Context(),
		`select entry_date, status, comment from diet_entries where user_id = $1 and entry_date between $2 and $3 order by entry_date`,
		userID(r), from, to)
	if err != nil {
		return err
	}
	defer rows.Close()
	list := []dietResponse{}
	for rows.Next() {
		var date time.Time
		var item dietResponse
		if err := rows.Scan(&date, &item.Status, &item.Comment); err != nil {
			return err
		}
		item.Date = dateString(date)
		list = append(list, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	web.WriteJSON(w, http.StatusOK, list)
	return nil
}

func (s *Server) putDiet(w http.ResponseWriter, r *http.Request) error {
	date, err := web.PathDate(r, "date")
	if err != nil {
		return err
	}
	var body struct {
		Status  web.Enum   `json:"status"`
		Comment web.String `json:"comment"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		return err
	}
	if !body.Status.Check(dietStatuses...) {
		return web.NotReadable()
	}
	v := web.Violations{}
	if body.Status.V == nil {
		v.Add("status", web.MsgNotNull)
	}
	web.CheckSize(v, "comment", body.Comment.V, 0, 500)
	if err := v.Err(); err != nil {
		return err
	}
	if err := s.requireNotInFuture(date); err != nil {
		return err
	}
	comment := trimmedOrNil(body.Comment.V)
	_, err = s.DB.Exec(r.Context(), `
		insert into diet_entries (user_id, entry_date, status, comment, created_at, updated_at)
		values ($1, $2, $3, $4, now(), now())
		on conflict (user_id, entry_date) do update set status = excluded.status, comment = excluded.comment, updated_at = now()`,
		userID(r), date, *body.Status.V, comment)
	if err != nil {
		return conflict(err)
	}
	web.WriteJSON(w, http.StatusOK, dietResponse{Date: dateString(date), Status: *body.Status.V, Comment: comment})
	return nil
}

func (s *Server) deleteDiet(w http.ResponseWriter, r *http.Request) error {
	return s.deleteDateEntry(w, r, "diet_entries", "Diet entry not found")
}

func trimmedOrNil(text *string) *string {
	if text == nil {
		return nil
	}
	trimmed := strings.TrimFunc(*text, func(r rune) bool { return r <= ' ' })
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
