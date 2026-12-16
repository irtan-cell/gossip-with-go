package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/irtan-cell/gossip-with-go/backend/internal/api"
	"github.com/irtan-cell/gossip-with-go/backend/internal/config"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("could not load .env file: %v", err)
	}

	if _, err := config.Load(); err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	router := api.NewRouter()

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
