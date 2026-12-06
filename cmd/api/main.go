package main

import (
	"context"
	"database/sql"
	"gofund/internal/handler"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		log.Fatal("DATABAS URL is required")
	}

	db, err := sql.Open("pgx", dsn)

	if err != nil {
		log.Fatalf("gagal membuka koneksi db: %v", err)
	}

	defer db.Close()


	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("gagal ping database: %v", err)
	}
	
	log.Println("Database Connected!")

	h := handler.NewHandler(db)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)

	log.Println("Server listening on :8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("server error: %v", err)
	}




}