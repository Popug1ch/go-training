package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
)

func uploadStreamHandler(mc *minio.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Body == nil {
			http.Error(w, "Тело запроса пустое", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		objectName := fmt.Sprintf("cats/%s.png", uuid.NewString())

		_, err := mc.PutObject(context.Background(), "images", objectName, r.Body, -1, minio.PutObjectOptions{
			ContentType: "image/png",
		})
		if err != nil {
			http.Error(w, "Ошибка загрузки в MinIO: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
			"bucket": "images",
			"path":   objectName,
		})
	}
}

func uploadMultipartHandler(mc *minio.Client, pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			http.Error(w, "Ошибка парсинга формы: "+err.Error(), http.StatusBadRequest)
			return
		}

		name := r.FormValue("name")
		ageStr := r.FormValue("age")
		if name == "" || ageStr == "" {
			http.Error(w, "Поля name и age обязательны", http.StatusBadRequest)
			return
		}

		age, err := strconv.Atoi(ageStr)
		if err != nil {
			http.Error(w, "Возраст должен быть числом", http.StatusBadRequest)
			return
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "Файл не найден в форме", http.StatusBadRequest)
			return
		}
		defer file.Close()

		ext := strings.ToLower(filepath.Ext(header.Filename))
		if ext == "" {
			ext = ".png"
		}
		objectName := fmt.Sprintf("cats/%s%s", uuid.NewString(), ext)

		_, err = mc.PutObject(context.Background(), "images", objectName, file, header.Size, minio.PutObjectOptions{
			ContentType: header.Header.Get("Content-Type"),
		})
		if err != nil {
			http.Error(w, "Ошибка загрузки в MinIO: "+err.Error(), http.StatusInternalServerError)
			return
		}

		_, err = pool.Exec(r.Context(), `
			INSERT INTO cats (name, age, bucket, path)
			VALUES ($1, $2, $3, $4)
		`, name, age, "images", objectName)
		if err != nil {
			http.Error(w, "Ошибка БД: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{
			"status": "ok",
			"name":   name,
			"age":    age,
			"bucket": "images",
			"path":   objectName,
		})
	}
}
