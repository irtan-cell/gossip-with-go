package auth

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/irtan-cell/gossip-with-go/backend/internal/user"
	"golang.org/x/crypto/bcrypt"
)

const bcryptMaxPasswordBytes = 72

var validUsernamePattern = regexp.MustCompile(`^[a-z0-9_]+$`)

// Registration validation errors returned by Service.Register.
var (
	ErrInvalidUsernameLength = errors.New("username must be between 3 and 30 characters")
	ErrInvalidUsernameFormat = errors.New(
		"username may only contain letters, digits, and underscores",
	)

	ErrPasswordTooShort = errors.New("password must be at least 8 characters")
	ErrPasswordTooLong  = errors.New("password is too long")
)

// UserCreator creates users during registration.
type UserCreator interface {
	Create(
		ctx context.Context,
		username string,
		passwordHash string,
	) (user.User, error)
}

// Service provides authentication operations.
type Service struct {
	userCreator UserCreator
}

// NewService creates an authentication service.
func NewService(userCreator UserCreator) *Service {
	return &Service{
		userCreator: userCreator,
	}
}

// Register validates the given credentials and creates a user.
func (s *Service) Register(
	ctx context.Context,
	username string,
	password string,
) (user.User, error) {
	username = normaliseUsername(username)

	if err := validateUsername(username); err != nil {
		return user.User{}, err
	}

	if err := validatePassword(password); err != nil {
		return user.User{}, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return user.User{}, fmt.Errorf("hash password: %w", err)
	}

	createdUser, err := s.userCreator.Create(ctx, username, string(hashed))
	if err != nil {
		return user.User{}, err
	}

	return createdUser, nil
}

func normaliseUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func validateUsername(username string) error {
	length := utf8.RuneCountInString(username)
	if length < 3 || length > 30 {
		return ErrInvalidUsernameLength
	}
	if !validUsernamePattern.MatchString(username) {
		return ErrInvalidUsernameFormat
	}
	return nil
}

func validatePassword(password string) error {
	if utf8.RuneCountInString(password) < 8 {
		return ErrPasswordTooShort
	}
	if len(password) > bcryptMaxPasswordBytes {
		return ErrPasswordTooLong
	}
	return nil
}
