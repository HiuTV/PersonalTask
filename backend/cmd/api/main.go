package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/HiuTV/PersonalTask/backend/internal/httpapi"
	"github.com/HiuTV/PersonalTask/backend/internal/postgres"
	"github.com/HiuTV/PersonalTask/backend/internal/task"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed ui/*
var assets embed.FS

func routes(api http.Handler) http.Handler {
	files, err := fs.Sub(assets, "ui")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		api.ServeHTTP(w, r)
	}))
	static := http.FileServer(http.FS(files))
	for _, path := range []string{"/{$}", "/style.css", "/app.js", "/hills.svg"} {
		mux.Handle("GET "+path, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache")
			static.ServeHTTP(w, r)
		}))
	}
	mux.Handle("/", api)
	return mux
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	cfg, err := pgxpool.ParseConfig(env("DATABASE_URL", "host=/var/run/postgresql dbname=personal_task_dev"))
	if err != nil {
		log.Fatal("invalid database configuration")
	}
	max, err := strconv.ParseInt(env("DB_MAX_CONNS", "4"), 10, 32)
	if err != nil || max < 1 {
		log.Fatal("invalid DB_MAX_CONNS")
	}
	cfg.MaxConns = int32(max)
	cfg.ConnConfig.RuntimeParams["application_name"] = "personal_task_api"
	timeout, err := time.ParseDuration(env("DB_TIMEOUT", "2s"))
	if err != nil || timeout <= 0 || timeout >= 10*time.Second {
		log.Fatal("DB_TIMEOUT must be positive and below the 10s HTTP write timeout")
	}
	port, err := strconv.ParseUint(env("PORT", "8080"), 10, 16)
	if err != nil || port == 0 {
		log.Fatal("invalid PORT")
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal("cannot initialize database pool")
	}
	defer pool.Close()
	var version int
	err = pool.QueryRow(ctx, "SELECT version FROM task.schema_migrations WHERE version=1").Scan(&version)
	cancel()
	if err != nil {
		log.Fatal("database unavailable or migration 001 missing")
	}
	// Local single-user mode only. Never accept an owner from client headers.
	store := &postgres.Store{Pool: pool, Owner: "local-demo", Timeout: timeout}
	server := http.Server{Addr: "127.0.0.1:" + strconv.Itoa(int(port)), Handler: routes(httpapi.New(task.Service{Store: store})), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(server.ListenAndServe())
}
