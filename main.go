package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/minio/minio-go/v7"
    "github.com/minio/minio-go/v7/pkg/credentials"
)

func main() {
	ctx := context.Background()

	pool, err := connectDB(ctx)
	if err != nil {
		log.Fatalf("DB: %v", err)
	}
	defer pool.Close()
	fmt.Println("PostgreSQL подключен")
	endpoint := "127.0.0.1:9000"
	accessKeyID := "minioadmin"
	secretAccessKey := "minioadmin"
	useSSL := false

	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatalf("Ошибка MinIO: %v", err)
	}
	fmt.Println("MinIO клиент инициализирован")
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Сервер работает!"))
	})
	r.Get("/cats/{id}", getCatHandler(pool))

	r.Post("/users", createUserHandler(pool))
	r.Post("/upload/stream", uploadStreamHandler(minioClient))
	r.Post("/upload/multipart", uploadMultipartHandler(minioClient, pool))

	fmt.Println("Сервер запущен на :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}
