package api

import (
	"github.com/gin-gonic/gin"
	"github.com/irtan-cell/gossip-with-go/backend/internal/api/handler"
)

// NewRouter creates and configures the application's HTTP router.
func NewRouter() *gin.Engine {
	router := gin.Default()

	v1 := router.Group("/api/v1")
	v1.GET("/health", handler.Health)

	return router
}
