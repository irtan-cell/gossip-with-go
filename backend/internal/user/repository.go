package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
)

// ErrUsernameTaken indicates that the username already exists.
var ErrUsernameTaken = errors.New("username is already taken")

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
