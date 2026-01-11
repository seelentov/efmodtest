package main

import (
	"context"
	"fmt"
	"log"
	"time"

	_ "efmobtest/docs"

	"github.com/jackc/pgx/v5/pgxpool"

	"efmobtest/internal/config"
	"efmobtest/internal/handler"
	"efmobtest/internal/logger"
	"efmobtest/internal/repository/postgres"
	"efmobtest/internal/service"
)

// @contact.name Vladisalv Komkov
// @contact.email dev@example.com
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load config:", err)
	}

	logr := logger.New(cfg)

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		logr.Fatalf("failed to connect to DB: %v", err)
	}
	defer db.Close()

	// Ensure DB is ready
	if err := db.Ping(ctx); err != nil {
		logr.Fatalf("DB ping failed: %v", err)
	}

	repo := postgres.New(db)
	svc := service.New(repo)
	h := handler.New(svc, logr)

	router := h.InitRoutes()

	addr := fmt.Sprintf(":%d", cfg.ServerPort)
	logr.Infof("Starting server on %s", addr)
	if err := router.Run(addr); err != nil {
		logr.Fatalf("Server failed: %v", err)
	}
}
