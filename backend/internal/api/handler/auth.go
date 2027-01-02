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

const (
	authCookieName   = "auth_token"
	authCookieMaxAge = 15 * 60

	notAuthenticatedMessage    = "not authenticated"
	internalServerErrorMessage = "internal server error"
)

// UserRegistrar registers new users.
type UserRegistrar interface {
	Register(
		ctx context.Context,
		username string,
		password string,
	) (user.User, error)
}

// UserAuthenticator verifies login credentials.
type UserAuthenticator interface {
	Login(
		ctx context.Context,
		username string,
		password string,
	) (user.User, error)
}

// CurrentUserFinder retrieves the user associated with an authenticated ID.
type CurrentUserFinder interface {
	CurrentUser(
		ctx context.Context,
		userID uint64,
	) (user.User, error)
}

// AuthService provides the authentication operations required by the handler.
type AuthService interface {
	UserRegistrar
	UserAuthenticator
	CurrentUserFinder
}

// AuthHandler handles authentication requests.
type AuthHandler struct {
	authService  AuthService
	tokenService *auth.TokenService
}

// NewAuthHandler creates an authentication handler.
func NewAuthHandler(
	authService AuthService,
	tokenService *auth.TokenService,
) *AuthHandler {
	return &AuthHandler{
		authService:  authService,
		tokenService: tokenService,
	}
}

type credentialsRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type userResponse struct {
	ID        uint64    `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"createdAt"`
}

// Register handles user registration requests.
func (h *AuthHandler) Register(c *gin.Context) {
	var request credentialsRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	requestContext := c.Request.Context()

	createdUser, err := h.authService.Register(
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
				"error": internalServerErrorMessage,
			})
		}
		return
	}

	c.JSON(http.StatusCreated, userResponse{
		ID:        createdUser.ID,
		Username:  createdUser.Username,
		CreatedAt: createdUser.CreatedAt,
	})
}

// Login handles user login requests.
func (h *AuthHandler) Login(c *gin.Context) {
	var request credentialsRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	requestContext := c.Request.Context()

	foundUser, err := h.authService.Login(
		requestContext,
		request.Username,
		request.Password,
	)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrInvalidCredentials):
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": err.Error(),
			})

		default:
			log.Printf("failed to log in user: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": internalServerErrorMessage,
			})
		}
		return
	}

	tokenString, err := h.tokenService.Create(foundUser.ID)
	if err != nil {
		log.Printf("failed to create authentication token: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": internalServerErrorMessage,
		})
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(
		authCookieName,
		tokenString,
		authCookieMaxAge,
		"/",
		"",
		false,
		true,
	)

	c.JSON(http.StatusOK, userResponse{
		ID:        foundUser.ID,
		Username:  foundUser.Username,
		CreatedAt: foundUser.CreatedAt,
	})
}

// Logout handles user logout requests.
func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(
		authCookieName,
		"",
		-1,
		"/",
		"",
		false,
		true,
	)

	c.Status(http.StatusNoContent)
}

// Me handles requests to retrieve the currently authenticated user's information.
func (h *AuthHandler) Me(c *gin.Context) {
	tokenString, err := c.Cookie(authCookieName)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": notAuthenticatedMessage,
		})
		return
	}

	userID, err := h.tokenService.Parse(tokenString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": notAuthenticatedMessage,
		})
		return
	}

	currentUser, err := h.authService.CurrentUser(
		c.Request.Context(),
		userID,
	)
	if errors.Is(err, user.ErrUserNotFound) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": notAuthenticatedMessage,
		})
		return
	}
	if err != nil {
		log.Printf("failed to retrieve current user: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": internalServerErrorMessage,
		})
		return
	}

	c.JSON(http.StatusOK, userResponse{
		ID:        currentUser.ID,
		Username:  currentUser.Username,
		CreatedAt: currentUser.CreatedAt,
	})
}
