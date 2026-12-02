package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRequest struct {
	Name      string    `json:"name"`
	BirthDate time.Time `json:"birth_date"`
}

func createUserHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req UserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}

		now := time.Now().UTC()
		birth := req.BirthDate.UTC()

		_, err := pool.Exec(r.Context(), `
			INSERT INTO users (name, birth_date, created_at, updated_at)
			VALUES ($1, $2, $3, $4)
		`, req.Name, birth, now, now)
		if err != nil {
			http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		fmt.Printf("Создан пользователь: %s | birth=%s | created=%s\n",
			req.Name, birth.Format(time.RFC3339), now.Format(time.RFC3339))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{
			"status":     "ok",
			"name":       req.Name,
			"birth_date": birth,
			"created_at": now,
			"updated_at": now,
		})
	}
}
