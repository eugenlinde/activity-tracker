package api

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"activitytracker/internal/demo"
	"activitytracker/internal/web"
	"activitytracker/internal/workout"
)

const demoStepsGoal = 8000

func demoSession(exercises []demo.Exercise) *workout.Session {
	version := "1"
	targetReps := "8-10"
	reserve := "1-2"
	targetSets := int64(3)
	list := make([]workout.Exercise, 0, len(exercises))
	for _, e := range exercises {
		name := e.Name
		sets := make([]workout.WorkoutSet, 0, len(e.Sets))
		for _, set := range e.Sets {
			weight := set.Weight
			reps := int64(set.Reps)
			sets = append(sets, workout.WorkoutSet{Weight: web.Double{V: &weight}, Reps: web.Int{V: &reps}})
		}
		list = append(list, workout.Exercise{
			Name:           web.String{V: &name},
			TargetReps:     web.String{V: &targetReps},
			RepsInReserve:  web.String{V: &reserve},
			TargetSets:     web.Int{V: &targetSets},
			WorkoutSetList: sets,
		})
	}
	result := &workout.Session{Version: web.String{V: &version}, ExerciseList: list}
	return result
}

func (s *Server) ResetDemo(ctx context.Context) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(randomSecret(32)), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	var keys []string
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		var id int64
		var role string
		err := tx.QueryRow(ctx, `select id, role from users where email = $1 for update`, DemoEmail).Scan(&id, &role)
		switch {
		case isNoRows(err):
			err = tx.QueryRow(ctx, `
				insert into users (first_name, last_name, email, password, enabled, role, steps_goal, created_at, updated_at)
				values ('Demo', '', $1, $2, true, 'DEMO', $3, now(), now()) returning id`, DemoEmail, string(hash), demoStepsGoal).Scan(&id)
			if err != nil {
				return err
			}
		case err != nil:
			return err
		case role != "DEMO":
			slog.Error("A user with the demo email exists without the role DEMO; the demo account is not created or reset")
			return nil
		default:
			if _, err := tx.Exec(ctx, `
				update users set role = 'DEMO', first_name = 'Demo', last_name = '', enabled = true, steps_goal = $2,
					password = $3, updated_at = now() where id = $1`, id, demoStepsGoal, string(hash)); err != nil {
				return err
			}
		}
		rows, err := tx.Query(ctx, `delete from media where activity_id in (select id from activities where user_id = $1) returning storage_key`, id)
		if err != nil {
			return err
		}
		keys, err = pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		for _, table := range []string{"activities", "weight_entries", "body_fat_entries", "step_entries", "diet_entries", "garmin_connections", "apple_health_connections"} {
			if _, err := tx.Exec(ctx, `delete from `+table+` where user_id = $1`, id); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `delete from shares where owner_id = $1 or viewer_id = $1`, id); err != nil {
			return err
		}
		return insertDemoData(ctx, tx, id, demo.Generate(s.today()))
	})
	if err != nil {
		return err
	}
	s.removeFiles(keys)
	return nil
}

func insertDemoData(ctx context.Context, tx pgx.Tx, id int64, data demo.Data) error {
	batch := &pgx.Batch{}
	for _, p := range data.Weights {
		batch.Queue(`insert into weight_entries (user_id, entry_date, weight_kg, source, created_at, updated_at) values ($1, $2, $3::numeric, 'MANUAL', now(), now())`, id, p.Date, p.Value.PlainString())
	}
	for _, p := range data.BodyFats {
		batch.Queue(`insert into body_fat_entries (user_id, entry_date, body_fat_percent, source, created_at, updated_at) values ($1, $2, $3::numeric, 'MANUAL', now(), now())`, id, p.Date, p.Value.PlainString())
	}
	for _, p := range data.Steps {
		batch.Queue(`insert into step_entries (user_id, entry_date, steps, source, created_at, updated_at) values ($1, $2, $3, 'MANUAL', now(), now())`, id, p.Date, p.Steps)
	}
	for _, p := range data.Diets {
		batch.Queue(`insert into diet_entries (user_id, entry_date, status, comment, created_at, updated_at) values ($1, $2, $3, $4, now(), now())`, id, p.Date, p.Status, p.Comment)
	}
	for _, a := range data.Activities {
		var details *string
		if a.Exercises != nil {
			raw, err := DetailsJSON(demoSession(a.Exercises))
			if err != nil {
				return err
			}
			text := string(raw)
			details = &text
		}
		nanos := int64(a.Minutes) * 60_000_000_000
		batch.Queue(`insert into activities (user_id, activity_type, started_at, duration, details, created_at, updated_at) values ($1, $2, $3, $4, $5::jsonb, now(), now())`,
			id, a.Type, a.StartedAt, nanos, details)
	}
	err := tx.SendBatch(ctx, batch).Close()
	return err
}
