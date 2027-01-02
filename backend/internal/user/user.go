package user

import "time"

// User represents the public information associated with an account.
type User struct {
	ID        uint64
	Username  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Account contains the user information required for authentication.
type Account struct {
	User
	PasswordHash string `json:"-"`
}
