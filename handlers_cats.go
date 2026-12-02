package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func getCatHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")

		var name, bucket, path string
		var age int
		
		err := pool.QueryRow(r.Context(), `
			SELECT name, age, bucket, path FROM cats WHERE id = $1
		`, id).Scan(&name, &age, &bucket, &path)
		
		if err != nil {
			http.Error(w, "Котик не найден", http.StatusNotFound)
			return
		}

		baseURL := "http://127.0.0.1:9000"
		fullURL := fmt.Sprintf("%s/%s/%s", baseURL, bucket, path)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id":   id,
			"name": name,
			"age":  age,
			"url":  fullURL, 
		})
	}
}