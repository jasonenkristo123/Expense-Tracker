package main

import (
	"context"
	"database/sql"
	"gofund/internal/handler"
	"gofund/internal/repository"
	"gofund/internal/service"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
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

	repo := repository.NewPostgresRepo(db)
	authSvc := service.NewAuthService(repo, jwtSecret)
	healthHandler := handler.NewHealthHandler(db)
	authHandler := handler.NewAuthHandler(authSvc)
	trackerService := service.NewTrackerService(repo)
	trackerHandler := handler.NewTrackerHandler(trackerService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler.Health)
	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)
	mux.HandleFunc("POST /auth/refresh", authHandler.Refresh)
	mux.HandleFunc("POST /auth/logout", authHandler.Logout)
	mux.Handle("GET /me", authHandler.AuthMiddleware(http.HandlerFunc(authHandler.Me)))
	mux.Handle("POST /transactions", authHandler.AuthMiddleware(http.HandlerFunc(trackerHandler.CreateTransaction)))
	mux.Handle("GET /transactions", authHandler.AuthMiddleware(http.HandlerFunc(trackerHandler.ListTransactionsByUserID)))
	mux.Handle("GET /wallet", authHandler.AuthMiddleware(http.HandlerFunc(trackerHandler.GetWalletByUserID)))

	log.Println("Server listening on :8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("server error: %v", err)
	}

}
