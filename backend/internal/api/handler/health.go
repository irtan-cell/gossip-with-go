package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Health reports whether the API server is running.
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
