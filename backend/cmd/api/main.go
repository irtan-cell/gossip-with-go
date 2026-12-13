package main

import (
	"log"

	"github.com/irtan-cell/gossip-with-go/backend/internal/api"
)

func main() {
	router := api.NewRouter()

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
