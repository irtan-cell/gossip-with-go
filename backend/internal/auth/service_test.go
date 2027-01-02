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

	findByUsernameCalled  bool
	findByUsername        string
	findByUsernameAccount user.Account
	findByUsernameErr     error

	findByIDCalled bool
	findByID       uint64
	findByIDUser   user.User
	findByIDErr    error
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
	f.findByUsernameCalled = true
	f.findByUsername = username

	return f.findByUsernameAccount, f.findByUsernameErr
}

func (f *fakeUserRepository) FindByID(
	_ context.Context,
	id uint64,
) (user.User, error) {
	f.findByIDCalled = true
	f.findByID = id

	return f.findByIDUser, f.findByIDErr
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

	want := user.User{
		ID:       1,
		Username: "alice",
	}

	if got != want {
		t.Errorf("returned user = %+v, want %+v", got, want)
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

func TestLoginSuccess(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte("secret123"),
		bcrypt.DefaultCost,
	)
	if err != nil {
		t.Fatalf("generate password hash: %v", err)
	}

	fake := &fakeUserRepository{
		findByUsernameAccount: user.Account{
			User: user.User{
				ID:       1,
				Username: "alice",
			},
			PasswordHash: string(passwordHash),
		},
	}
	svc := NewService(fake)

	got, err := svc.Login(context.Background(), "   Alice   ", "secret123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !fake.findByUsernameCalled {
		t.Fatal("FindByUsername was not called")
	}
	if fake.findByUsername != "alice" {
		t.Errorf("username = %q, want %q", fake.findByUsername, "alice")
	}

	want := user.User{
		ID:       1,
		Username: "alice",
	}
	if got != want {
		t.Errorf("returned user = %+v, want %+v", got, want)
	}
}

func TestLoginRejectsIncorrectPassword(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte("secret123"),
		bcrypt.DefaultCost,
	)
	if err != nil {
		t.Fatalf("generate password hash: %v", err)
	}

	fake := &fakeUserRepository{
		findByUsernameAccount: user.Account{
			User: user.User{
				ID:       1,
				Username: "alice",
			},
			PasswordHash: string(passwordHash),
		},
	}
	svc := NewService(fake)

	got, err := svc.Login(context.Background(), "   Alice   ", "wrong-password")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("err = %v, want %v", err, ErrInvalidCredentials)
	}

	if !fake.findByUsernameCalled {
		t.Error("FindByUsername was not called")
	}

	if got != (user.User{}) {
		t.Errorf("returned user = %+v, want empty user", got)
	}
}

func TestLoginRejectsUnknownUsername(t *testing.T) {
	fake := &fakeUserRepository{
		findByUsernameErr: user.ErrUserNotFound,
	}
	svc := NewService(fake)

	got, err := svc.Login(context.Background(), "   Alice   ", "secret123")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("err = %v, want %v", err, ErrInvalidCredentials)
	}

	if !fake.findByUsernameCalled {
		t.Error("FindByUsername was not called")
	}

	if got != (user.User{}) {
		t.Errorf("returned user = %+v, want empty user", got)
	}
}

func TestLoginReturnsUserRepositoryError(t *testing.T) {
	repositoryErr := errors.New("database unavailable")

	fake := &fakeUserRepository{
		findByUsernameErr: repositoryErr,
	}
	svc := NewService(fake)

	got, err := svc.Login(context.Background(), "   Alice   ", "secret123")
	if !errors.Is(err, repositoryErr) {
		t.Errorf("err = %v, want %v", err, repositoryErr)
	}

	if !fake.findByUsernameCalled {
		t.Error("FindByUsername was not called")
	}

	if got != (user.User{}) {
		t.Errorf("returned user = %+v, want empty user", got)
	}
}

func TestLoginRejectsPasswordTooLong(t *testing.T) {
	fake := &fakeUserRepository{}
	svc := NewService(fake)

	got, err := svc.Login(
		context.Background(),
		"alice",
		strings.Repeat("a", bcryptMaxPasswordBytes+1),
	)
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("err = %v, want %v", err, ErrInvalidCredentials)
	}

	if fake.findByUsernameCalled {
		t.Error("FindByUsername was called for an oversized password")
	}

	if got != (user.User{}) {
		t.Errorf("returned user = %+v, want empty user", got)
	}
}

func TestLoginReturnsPasswordComparisonError(t *testing.T) {
	fake := &fakeUserRepository{
		findByUsernameAccount: user.Account{
			User: user.User{
				ID:       1,
				Username: "alice",
			},
			PasswordHash: "not-a-valid-bcrypt-hash",
		},
	}
	svc := NewService(fake)

	got, err := svc.Login(
		context.Background(),
		"alice",
		"secret123",
	)
	if !errors.Is(err, bcrypt.ErrHashTooShort) {
		t.Errorf("err = %v, want %v", err, bcrypt.ErrHashTooShort)
	}

	if !fake.findByUsernameCalled {
		t.Error("FindByUsername was not called")
	}

	if got != (user.User{}) {
		t.Errorf("returned user = %+v, want empty user", got)
	}
}
