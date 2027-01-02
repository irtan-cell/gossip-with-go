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

// Authentication errors returned by Service.
var (
	ErrInvalidUsernameLength = errors.New("username must be between 3 and 30 characters")
	ErrInvalidUsernameFormat = errors.New(
		"username may only contain letters, digits, and underscores",
	)

	ErrPasswordTooShort = errors.New("password must be at least 8 characters")
	ErrPasswordTooLong  = errors.New("password is too long")

	ErrInvalidCredentials = errors.New("invalid username or password")
)

// UserRepository provides the user operations required by authentication.
type UserRepository interface {
	Create(
		ctx context.Context,
		username string,
		passwordHash string,
	) (user.User, error)

	FindByUsername(
		ctx context.Context,
		username string,
	) (user.Account, error)

	FindByID(
		ctx context.Context,
		id uint64,
	) (user.User, error)
}

// Service provides authentication operations.
type Service struct {
	userRepository UserRepository
}

// NewService creates an authentication service.
func NewService(userRepository UserRepository) *Service {
	return &Service{
		userRepository: userRepository,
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

	createdUser, err := s.userRepository.Create(ctx, username, string(hashed))
	if err != nil {
		return user.User{}, err
	}

	return createdUser, nil
}

// Login verifies the given credentials and returns the authenticated user.
func (s *Service) Login(
	ctx context.Context,
	username string,
	password string,
) (user.User, error) {
	username = normaliseUsername(username)

	if len(password) > bcryptMaxPasswordBytes {
		return user.User{}, ErrInvalidCredentials
	}

	account, err := s.userRepository.FindByUsername(ctx, username)
	if errors.Is(err, user.ErrUserNotFound) {
		return user.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return user.User{}, fmt.Errorf("find user for login: %w", err)
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(account.PasswordHash),
		[]byte(password),
	)
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return user.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return user.User{}, fmt.Errorf("compare password: %w", err)
	}

	return account.User, nil
}

// CurrentUser retrieves the user associated with the given ID.
func (s *Service) CurrentUser(ctx context.Context, id uint64) (user.User, error) {
	return s.userRepository.FindByID(ctx, id)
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
