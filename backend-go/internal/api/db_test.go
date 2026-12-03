package api

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func testServer(t *testing.T, now time.Time) *Server {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; needs a database migrated by Liquibase")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	_, err = pool.Exec(ctx, `truncate shares, media, activities, weight_entries, body_fat_entries, step_entries, diet_entries, garmin_connections, apple_health_connections, users restart identity cascade`)
	if err != nil {
		t.Fatal(err)
	}
	result := &Server{DB: pool, Now: func() time.Time { return now }, Config: Config{StorageRoot: t.TempDir()}}
	return result
}

func addUser(t *testing.T, s *Server, email, role string) int64 {
	t.Helper()
	var id int64
	err := s.DB.QueryRow(context.Background(), `insert into users (first_name, last_name, email, password, enabled, role) values ('X', '', $1, 'x', true, $2) returning id`, email, role).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

type fakeGarmin struct {
	steps    map[string]int64
	tokenErr error
	calls    []string
}

func (f *fakeGarmin) FetchAccessToken(ctx context.Context, apiKey string) (string, error) {
	return "tok", f.tokenErr
}

func (f *fakeGarmin) FetchDailySteps(ctx context.Context, token string, date time.Time) (*int64, error) {
	day := date.Format(time.DateOnly)
	f.calls = append(f.calls, day)
	v, ok := f.steps[day]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

func TestGarminSync(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	s := testServer(t, now)
	ctx := context.Background()
	ann := addUser(t, s, "ann@example.test", "USER")
	bob := addUser(t, s, "bob@example.test", "USER")
	_, _ = s.DB.Exec(ctx, `insert into garmin_connections (user_id, api_key, created_at) values ($1, 'k', $2), ($3, 'k', $4)`,
		ann, now.AddDate(0, 0, -5), bob, now)
	_, _ = s.DB.Exec(ctx, `insert into step_entries (user_id, entry_date, steps, source, created_at, updated_at) values ($1, '2026-12-03', 111, 'MANUAL', now(), now())`, ann)
	fake := &fakeGarmin{steps: map[string]int64{"2026-12-03": 5000, "2026-12-04": 1_000_000}}
	s.Garmin = fake
	s.GarminSyncAll(ctx)
	var manual int
	_ = s.DB.QueryRow(ctx, `select steps from step_entries where user_id = $1 and entry_date = '2026-12-03'`, ann).Scan(&manual)
	if manual != 111 {
		t.Errorf("manual entry overwritten: %d", manual)
	}
	var count int
	_ = s.DB.QueryRow(ctx, `select count(*) from step_entries where user_id = $1`, bob).Scan(&count)
	if count != 0 {
		t.Errorf("bob got %d entries; yesterday is before his connection and today is above the cap", count)
	}
	if len(fake.calls) != 3 {
		t.Errorf("calls %v; bob's connection is from today so only today is fetched", fake.calls)
	}
	fake.tokenErr = errors.New("Garmin response status: 401")
	s.GarminSyncUser(ctx, ann)
	var status string
	_ = s.DB.QueryRow(ctx, `select last_sync_status from garmin_connections where user_id = $1`, ann).Scan(&status)
	if status != "FAILED" {
		t.Errorf("status %q", status)
	}
}

func TestResetDemoReplacesData(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	s := testServer(t, now)
	ctx := context.Background()
	for range 2 {
		if err := s.ResetDemo(ctx); err != nil {
			t.Fatal(err)
		}
	}
	var weights, activities, users int
	_ = s.DB.QueryRow(ctx, `select count(*) from weight_entries`).Scan(&weights)
	_ = s.DB.QueryRow(ctx, `select count(*) from activities`).Scan(&activities)
	_ = s.DB.QueryRow(ctx, `select count(*) from users where role = 'DEMO'`).Scan(&users)
	if weights != 90 || activities == 0 || users != 1 {
		t.Errorf("weights %d activities %d demo users %d", weights, activities, users)
	}
}

func TestResetDemoLeavesForeignAccountAlone(t *testing.T) {
	s := testServer(t, time.Now())
	addUser(t, s, DemoEmail, "USER")
	if err := s.ResetDemo(context.Background()); err != nil {
		t.Fatal(err)
	}
	var weights int
	_ = s.DB.QueryRow(context.Background(), `select count(*) from weight_entries`).Scan(&weights)
	if weights != 0 {
		t.Errorf("demo data written to a USER account: %d", weights)
	}
}

func TestEnsureTestAccount(t *testing.T) {
	s := testServer(t, time.Now())
	ctx := context.Background()
	if err := s.EnsureTestAccount(ctx, "short"); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = s.DB.QueryRow(ctx, `select count(*) from users`).Scan(&n)
	if n != 0 {
		t.Fatalf("short password created an account")
	}
	for range 2 {
		if err := s.EnsureTestAccount(ctx, "a-long-enough-password-1234"); err != nil {
			t.Fatal(err)
		}
	}
	_ = s.DB.QueryRow(ctx, `select count(*) from users where email = $1 and role = 'USER' and enabled`, TestEmail).Scan(&n)
	if n != 1 {
		t.Fatalf("test accounts: %d", n)
	}
}
