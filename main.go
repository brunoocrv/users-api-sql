package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"
	"users-api-sql/api"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		slog.Error("service failed", "error", err)
		os.Exit(1)
	}

	slog.Info("all systems offline")
}

func run() error {
	connStr := "postgres://pg:password@localhost:8541/tests"
	conn, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		panic(err)
	}

	if err := conn.Ping(context.Background()); err != nil {
		panic(err)
	}

	seed := `
	CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    biography TEXT NOT NULL
    );
	`
	if _, err := conn.Exec(context.Background(), seed); err != nil {
		panic(err)
	}

	handler := api.NewHandler(conn)

	svr := http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	if err := svr.ListenAndServe(); err != nil {
		return err
	}

	return nil
}
