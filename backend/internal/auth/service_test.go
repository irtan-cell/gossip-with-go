package auth

import (
	"context"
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
	ctx context.Context,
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
