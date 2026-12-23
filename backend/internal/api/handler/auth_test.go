package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/irtan-cell/gossip-with-go/backend/internal/user"
)

type fakeUserRegistrar struct {
	called   bool
	username string
	password string

	userToReturn user.User
	errToReturn  error
}

func (f *fakeUserRegistrar) Register(
	_ context.Context,
	username string,
	password string,
) (user.User, error) {
	f.called = true
	f.username = username
	f.password = password

	return f.userToReturn, f.errToReturn
}

func TestRegisterSuccess(t *testing.T) {
	createdAt := time.Date(
		2026,
		time.December,
		18,
		12,
		0,
		0,
		0,
		time.UTC,
	)

	fake := &fakeUserRegistrar{
		userToReturn: user.User{
			ID:        1,
			Username:  "alice",
			CreatedAt: createdAt,
		},
	}
	authHandler := NewAuthHandler(fake)

	recorder := httptest.NewRecorder()

	router := gin.New()
	router.POST("/register", authHandler.Register)

	request := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(`{
			"username": "Alice",
			"password": "secret123"
		}`),
	)

	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"status = %d, want %d",
			recorder.Code,
			http.StatusCreated,
		)
	}

	if !fake.called {
		t.Fatal("Register was not called")
	}
	if fake.username != "Alice" {
		t.Errorf("username = %q, want %q", fake.username, "Alice")
	}
	if fake.password != "secret123" {
		t.Errorf("password = %q, want %q", fake.password, "secret123")
	}

	var got registerResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := registerResponse{
		ID:        1,
		Username:  "alice",
		CreatedAt: createdAt,
	}
	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}
