package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostBody struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Bio       string `json:"biography"`
}

type User struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Bio       string `json:"biography"`
}

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func sendJSON(w http.ResponseWriter, res Response, status int) {
	w.Header().Set("Content-Type", "application/json")

	data, err := json.Marshal(res)
	if err != nil {
		slog.Error("error to marshal JSON", "error", err)
		sendJSON(w, Response{Error: "internal server error"}, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Error("error to write response", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

func NewHandler(db *pgxpool.Pool) http.Handler {
	r := chi.NewMux()

	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	r.Post("/api/users/create", handlePost(db))
	r.Get("/api/users/list", handleList(db))
	r.Get("/api/users/retrieve/{id}", handleRetrieve(db))
	r.Put("/api/users/update/{id}", handleUpdate(db))
	r.Delete("/api/users/delete/{id}", handleDelete(db))

	return r
}

func handlePost(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body PostBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			sendJSON(w, Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
			return
		}

		statement := `INSERT INTO users (first_name, last_name, biography) VALUES ($1, $2, $3)`

		if _, err := db.Exec(context.Background(), statement, body.FirstName, body.LastName, body.Bio); err != nil {
			fmt.Println("error to create user", err)
			sendJSON(w, Response{Error: "internal server error"}, http.StatusInternalServerError)
			return
		}

		sendJSON(w, Response{Data: "user created"}, http.StatusCreated)
	}
}

func handleList(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var users = []User{}

		statement := `SELECT id, first_name, last_name, biography FROM users ORDER BY id`

		rows, err := db.Query(context.Background(), statement)
		if err != nil {
			fmt.Println("error to list users", err)
			sendJSON(w, Response{Error: "internal server error"}, http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var user User
			if err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Bio); err != nil {
				fmt.Println("error to list users", err)
				sendJSON(w, Response{Error: "internal server error"}, http.StatusInternalServerError)
				return
			}
			users = append(users, user)
		}

		sendJSON(w, Response{Data: users}, http.StatusOK)
	}
}

func handleRetrieve(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")

		statement := `SELECT id, first_name, last_name, biography FROM users WHERE id = $1`

		var user User
		if err := db.QueryRow(context.Background(), statement, id).Scan(&user.ID, &user.FirstName, &user.LastName, &user.Bio); err != nil {
			sendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}

		sendJSON(w, Response{Data: user}, http.StatusOK)
	}
}

func handleUpdate(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")

		statement := `UPDATE users SET first_name = $1, last_name = $2, biography = $3 WHERE id = $4`

		var body PostBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			sendJSON(w, Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
			return
		}

		if _, err := db.Exec(context.Background(), statement, body.FirstName, body.LastName, body.Bio, id); err != nil {
			sendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}

		sendJSON(w, Response{Data: "user updated"}, http.StatusOK)
	}
}

func handleDelete(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")

		statement := `DELETE FROM users WHERE id = $1`
		if _, err := db.Exec(context.Background(), statement, id); err != nil {
			sendJSON(w, Response{Error: "failed to delete user"}, http.StatusInternalServerError)
			return
		}

	}
}
