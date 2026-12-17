package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/irtan-cell/gossip-with-go/backend/internal/api"
	"github.com/irtan-cell/gossip-with-go/backend/internal/config"
	"github.com/irtan-cell/gossip-with-go/backend/internal/database"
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

	router := api.NewRouter()

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
