package auth

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/irtan-cell/gossip-with-go/backend/internal/user"
	"golang.org/x/crypto/bcrypt"
)

type fakeUserRepository struct {
	createCalled       bool
	createUsername     string
	createPasswordHash string
	createUser         user.User
	createErr          error

	findCalled   bool
	findUsername string
	findAccount  user.Account
	findErr      error
}

func (f *fakeUserRepository) Create(
	_ context.Context,
	username string,
	passwordHash string,
) (user.User, error) {
	f.createCalled = true
	f.createUsername = username
	f.createPasswordHash = passwordHash

	return f.createUser, f.createErr
}

func (f *fakeUserRepository) FindByUsername(
	_ context.Context,
	username string,
) (user.Account, error) {
	f.findCalled = true
	f.findUsername = username

	return f.findAccount, f.findErr
}

func TestRegisterSuccess(t *testing.T) {
	fake := &fakeUserRepository{
		createUser: user.User{
			ID:       1,
			Username: "alice",
		},
	}
	svc := NewService(fake)

	got, err := svc.Register(context.Background(), "   Alice   ", "secret123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !fake.createCalled {
		t.Fatal("Create was not called")
	}
	if fake.createUsername != "alice" {
		t.Errorf("username = %q, want %q", fake.createUsername, "alice")
	}
	if err := bcrypt.CompareHashAndPassword(
		[]byte(fake.createPasswordHash),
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
			fake := &fakeUserRepository{}
			svc := NewService(fake)

			got, err := svc.Register(context.Background(), test.username, test.password)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("err = %v, want %v", err, test.wantErr)
			}

			if fake.createCalled {
				t.Error("Create was called for invalid credentials")
			}

			if got != (user.User{}) {
				t.Errorf("returned user = %+v, want empty user", got)
			}
		})
	}
}

func TestRegisterReturnsUserRepositoryError(t *testing.T) {
	fake := &fakeUserRepository{
		createErr: user.ErrUsernameTaken,
	}
	svc := NewService(fake)

	got, err := svc.Register(context.Background(), "   Alice   ", "secret123")
	if !errors.Is(err, user.ErrUsernameTaken) {
		t.Errorf("err = %v, want %v", err, user.ErrUsernameTaken)
	}

	if !fake.createCalled {
		t.Error("Create was not called")
	}

	if got != (user.User{}) {
		t.Errorf("returned user = %+v, want empty user", got)
	}
}
