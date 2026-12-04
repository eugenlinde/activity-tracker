package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"activitytracker/internal/api"
	"activitytracker/internal/errorreport"
	"activitytracker/internal/garmin"
	"activitytracker/internal/importer"
	"activitytracker/internal/web"
)

func env(name, fallback string) string {
	if v, ok := os.LookupEnv(name); ok && v != "" {
		return v
	}
	return fallback
}

func envDuration(name string, fallback time.Duration) time.Duration {
	v := env(name, "")
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		slog.Error("invalid duration, using default", "name", name, "value", v)
		return fallback
	}
	return d
}

func envInt(name string, fallback int) int {
	v := env(name, "")
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func databaseURL() (string, error) {
	if v := env("DATABASE_URL", ""); v != "" {
		return v, nil
	}
	jdbc := env("SPRING_DATASOURCE_URL", "jdbc:postgresql://localhost:5432/tracker")
	rest, ok := strings.CutPrefix(jdbc, "jdbc:postgresql://")
	if !ok {
		return "", errors.New("SPRING_DATASOURCE_URL must start with jdbc:postgresql://")
	}
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(env("SPRING_DATASOURCE_USERNAME", "tracker"), env("SPRING_DATASOURCE_PASSWORD", "tracker")),
	}
	hostPath, query, _ := strings.Cut(rest, "?")
	host, path, _ := strings.Cut(hostPath, "/")
	u.Host = host
	u.Path = "/" + path
	u.RawQuery = query
	result := u.String()
	return result, nil
}

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("startup failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dsn, err := databaseURL()
	if err != nil {
		return err
	}
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return err
	}
	poolConfig.MaxConns = int32(envInt("DB_MAX_CONNECTIONS", 10))
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return err
	}
	defer pool.Close()

	tokens, err := web.NewTokens(os.Getenv("JWT_SECRET"), time.Now)
	if err != nil {
		return err
	}
	reporter := &errorreport.Reporter{
		Token:      env("ERROR_REPORT_GITHUB_TOKEN", ""),
		Repo:       env("ERROR_REPORT_GITHUB_REPO", ""),
		APIURL:     env("ERROR_REPORT_GITHUB_API_URL", "https://api.github.com"),
		MaxPerHour: envInt("ERROR_REPORT_MAX_PER_HOUR", 5),
		HTTP:       &http.Client{Timeout: 5 * time.Second},
		Now:        time.Now,
	}
	server := &api.Server{
		DB:       pool,
		Tokens:   tokens,
		Now:      time.Now,
		Reporter: reporter,
		Browser:  reporter,
		Garmin:   garmin.New(env("GARMIN_BASE_URL", "https://personal.connectapi.garmin.com"), envDuration("GARMIN_TIMEOUT", 10*time.Second)),
		Config: api.Config{
			TokenLifetime:     envDuration("JWT_EXPIRATION", 24*time.Hour),
			DemoTokenLifetime: envDuration("DEMO_TOKEN_EXPIRATION", 2*time.Hour),
			StorageRoot:       env("STORAGE_ROOT_PATH", "./storage"),
			MaxUploadBytes:    10 << 20,
			ImportMaxText:     envInt("IMPORT_MAX_TEXT_BYTES", 200000),
			ImportDailyLimit:  envInt("IMPORT_DAILY_PREVIEW_LIMIT", 20),
			ImportAnalysisRow: envInt("IMPORT_ANALYSIS_ROWS", 40),
		},
	}
	if key := env("OPENROUTER_API_KEY", ""); key != "" && env("OPENROUTER_BASE_URL", "") != "" {
		server.Mapper = &importer.Mapper{
			BaseURL: env("OPENROUTER_BASE_URL", ""),
			APIKey:  key,
			Model:   env("OPENROUTER_MODEL", ""),
			HTTP:    &http.Client{Timeout: envDuration("OPENROUTER_TIMEOUT", 60*time.Second)},
		}
	}
	if err := os.MkdirAll(server.Config.StorageRoot, 0o755); err != nil {
		return fmt.Errorf("unable to create storage directory: %w", err)
	}
	handler := server.Routes()

	if err := server.EnsureTestAccount(ctx, os.Getenv("E2E_PASSWORD")); err != nil {
		slog.Error("test account not created", "error", err)
	}
	if env("DEMO_ENABLED", "true") == "true" {
		if err := server.ResetDemo(ctx); err != nil {
			slog.Error("Demo reset at application start failed", "error", err)
		}
		go daily(ctx, 3, 30, time.Local, func() {
			if err := server.ResetDemo(ctx); err != nil {
				slog.Error("Demo reset failed", "error", err)
			}
		})
	}
	go hourly(ctx, func() { server.GarminSyncAll(ctx) })

	httpServer := &http.Server{
		Addr:              ":" + env("SERVER_PORT", "8080"),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdown)
	}()
	slog.Info("listening", "addr", httpServer.Addr)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func daily(ctx context.Context, hour, minute int, loc *time.Location, fn func()) {
	for {
		now := time.Now().In(loc)
		next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, loc)
		if !next.After(now) {
			next = next.AddDate(0, 0, 1)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
			fn()
		}
	}
}

func hourly(ctx context.Context, fn func()) {
	for {
		now := time.Now().UTC()
		next := now.Truncate(time.Hour).Add(time.Hour)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
			fn()
		}
	}
}
