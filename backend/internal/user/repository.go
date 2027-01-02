package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
)

var (
	// ErrUsernameTaken indicates that the username already exists.
	ErrUsernameTaken = errors.New("username is already taken")

	// ErrUserNotFound indicates that no user matched the lookup.
	ErrUserNotFound = errors.New("user not found")
)

// Repository provides access to user data in the database.
type Repository struct {
	db *sql.DB
}

// NewRepository creates a user repository using the given database connection.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Create inserts a new user with the given username and bcrypt password hash
// and returns the created user.
func (r *Repository) Create(ctx context.Context, username, passwordHash string) (User, error) {
	now := time.Now().UTC()

	result, err := r.db.ExecContext(ctx,
		`INSERT INTO users (username, password_hash, created_at, updated_at)
		VALUES (?, ?, ?, ?)`,
		username, passwordHash, now, now)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return User{}, ErrUsernameTaken
		}

		return User{}, fmt.Errorf("create user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return User{}, fmt.Errorf("get last insert id: %w", err)
	}

	return User{
		ID:        uint64(id),
		Username:  username,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// FindByUsername retrieves an account with the given username.
func (r *Repository) FindByUsername(ctx context.Context, username string) (Account, error) {
	var account Account

	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, username, password_hash, created_at, updated_at
		FROM users
		WHERE username = ?`,
		username,
	)

	err := row.Scan(
		&account.ID,
		&account.Username,
		&account.PasswordHash,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrUserNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("find user by username: %w", err)
	}

	return account, nil
}

// FindByID retrieves a user with the given ID.
func (r *Repository) FindByID(ctx context.Context, id uint64) (User, error) {
	var user User

	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, username, created_at, updated_at
		FROM users
		WHERE id = ?`,
		id,
	)

	err := row.Scan(
		&user.ID,
		&user.Username,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find user by ID: %w", err)
	}

	return user, nil
}
