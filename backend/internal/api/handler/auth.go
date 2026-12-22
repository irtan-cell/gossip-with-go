package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/irtan-cell/gossip-with-go/backend/internal/auth"
	"github.com/irtan-cell/gossip-with-go/backend/internal/user"
)

// UserRegistrar registers new users.
type UserRegistrar interface {
	Register(
		ctx context.Context,
		username string,
		password string,
	) (user.User, error)
}

// AuthHandler handles authentication requests.
type AuthHandler struct {
	userRegistrar UserRegistrar
}

// NewAuthHandler creates an authentication handler.
func NewAuthHandler(userRegistrar UserRegistrar) *AuthHandler {
	return &AuthHandler{
		userRegistrar: userRegistrar,
	}
}

type registerRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type registerResponse struct {
	ID        uint64    `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"createdAt"`
}

// Register handles user registration requests.
func (h *AuthHandler) Register(c *gin.Context) {
	var request registerRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	requestContext := c.Request.Context()

	createdUser, err := h.userRegistrar.Register(
		requestContext,
		request.Username,
		request.Password,
	)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrInvalidUsernameLength),
			errors.Is(err, auth.ErrInvalidUsernameFormat),
			errors.Is(err, auth.ErrPasswordTooShort),
			errors.Is(err, auth.ErrPasswordTooLong):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, user.ErrUsernameTaken):
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})

		default:
			log.Printf("failed to register user: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
		}
		return
	}

	c.JSON(http.StatusCreated, registerResponse{
		ID:        createdUser.ID,
		Username:  createdUser.Username,
		CreatedAt: createdUser.CreatedAt,
	})
}
