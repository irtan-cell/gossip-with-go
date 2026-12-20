package auth

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/irtan-cell/gossip-with-go/backend/internal/user"
	"golang.org/x/crypto/bcrypt"
)

type fakeUserCreator struct {
	called       bool
	username     string
	passwordHash string

	userToReturn user.User
	errToReturn  error
}

func (f *fakeUserCreator) Create(
	_ context.Context,
	username string,
	passwordHash string,
) (user.User, error) {
	f.called = true
	f.username = username
	f.passwordHash = passwordHash

	return f.userToReturn, f.errToReturn
}

func TestRegisterSuccess(t *testing.T) {
	fake := &fakeUserCreator{
		userToReturn: user.User{
			ID:       1,
			Username: "alice",
		},
	}
	svc := NewService(fake)

	got, err := svc.Register(context.Background(), "   Alice   ", "secret123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !fake.called {
		t.Fatal("Create was not called")
	}
	if fake.username != "alice" {
		t.Errorf("username = %q, want %q", fake.username, "alice")
	}
	if err := bcrypt.CompareHashAndPassword(
		[]byte(fake.passwordHash),
		[]byte("secret123"),
	); err != nil {
		t.Errorf("hash does not match password: %v", err)
	}
	if got.ID != 1 || got.Username != "alice" {
		t.Errorf("returned user = %+v, want ID=1 Username=alice", got)
	}
}

func TestRegisterRejectsInvalidCredentials(t *testing.T) {
	tests := []struct {
		name     string
		username string
		password string
		wantErr  error
	}{
		{
			name:     "username too short",
			username: "al",
			password: "secret123",
			wantErr:  ErrInvalidUsernameLength,
		},
		{
			name:     "username too long",
			username: strings.Repeat("a", 31),
			password: "secret123",
			wantErr:  ErrInvalidUsernameLength,
		},
		{
			name:     "invalid username format",
			username: "alice@100",
			password: "secret123",
			wantErr:  ErrInvalidUsernameFormat,
		},
		{
			name:     "password too short",
			username: "Alice",
			password: "secret1",
			wantErr:  ErrPasswordTooShort,
		},
		{
			name:     "password too long",
			username: "Alice",
			password: strings.Repeat("a", bcryptMaxPasswordBytes+1),
			wantErr:  ErrPasswordTooLong,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := &fakeUserCreator{}
			svc := NewService(fake)

			got, err := svc.Register(context.Background(), test.username, test.password)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("err = %v, want %v", err, test.wantErr)
			}

			if fake.called {
				t.Error("Create was called for invalid credentials")
			}

			if got != (user.User{}) {
				t.Errorf("returned user = %+v, want empty user", got)
			}
		})
	}
}

func TestRegisterReturnsUserCreatorError(t *testing.T) {
	fake := &fakeUserCreator{
		errToReturn: user.ErrUsernameTaken,
	}
	svc := NewService(fake)

	got, err := svc.Register(context.Background(), "   Alice   ", "secret123")
	if !errors.Is(err, user.ErrUsernameTaken) {
		t.Errorf("err = %v, want %v", err, user.ErrUsernameTaken)
	}

	if !fake.called {
		t.Error("Create was not called")
	}

	if got != (user.User{}) {
		t.Errorf("returned user = %+v, want empty user", got)
	}
}
