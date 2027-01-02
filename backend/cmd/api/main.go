package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/irtan-cell/gossip-with-go/backend/internal/api"
	"github.com/irtan-cell/gossip-with-go/backend/internal/api/handler"
	"github.com/irtan-cell/gossip-with-go/backend/internal/auth"
	"github.com/irtan-cell/gossip-with-go/backend/internal/config"
	"github.com/irtan-cell/gossip-with-go/backend/internal/database"
	"github.com/irtan-cell/gossip-with-go/backend/internal/user"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("could not load .env file: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	db, err := database.Open(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	userRepository := user.NewRepository(db)
	authService := auth.NewService(userRepository)
	tokenService := auth.NewTokenService(cfg.JWTSecret)
	authHandler := handler.NewAuthHandler(
		authService,
		tokenService,
	)

	router := api.NewRouter(authHandler)

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
