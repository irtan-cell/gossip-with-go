package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/irtan-cell/gossip-with-go/backend/internal/auth"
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

type errorResponse struct {
	Error string `json:"error"`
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
			"status = %d, want %d; body = %s",
			recorder.Code,
			http.StatusCreated,
			recorder.Body.String(),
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

func TestRegisterRejectsInvalidRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "malformed JSON",
			body: `{"username":"alice","password":"secret123"`,
		},
		{
			name: "missing username",
			body: `{"password":"secret123"}`,
		},
		{
			name: "missing password",
			body: `{"username":"alice"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := &fakeUserRegistrar{}
			authHandler := NewAuthHandler(fake)

			recorder := httptest.NewRecorder()

			router := gin.New()
			router.POST("/register", authHandler.Register)

			request := httptest.NewRequest(
				http.MethodPost,
				"/register",
				strings.NewReader(test.body),
			)

			request.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf(
					"status = %d, want %d; body = %s",
					recorder.Code,
					http.StatusBadRequest,
					recorder.Body.String(),
				)
			}

			if fake.called {
				t.Error("Register was called for an invalid request")
			}

			var got errorResponse
			if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			want := errorResponse{
				Error: "invalid request body",
			}
			if got != want {
				t.Errorf("response = %+v, want %+v", got, want)
			}
		})
	}
}

func TestRegisterReturnsValidationError(t *testing.T) {
	tests := []struct {
		name        string
		errToReturn error
	}{
		{
			name:        "invalid username length",
			errToReturn: auth.ErrInvalidUsernameLength,
		},
		{
			name:        "invalid username format",
			errToReturn: auth.ErrInvalidUsernameFormat,
		},
		{
			name:        "password too short",
			errToReturn: auth.ErrPasswordTooShort,
		},
		{
			name:        "password too long",
			errToReturn: auth.ErrPasswordTooLong,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := &fakeUserRegistrar{
				errToReturn: test.errToReturn,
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

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf(
					"status = %d, want %d; body = %s",
					recorder.Code,
					http.StatusBadRequest,
					recorder.Body.String(),
				)
			}

			if !fake.called {
				t.Error("Register was not called")
			}

			var got errorResponse
			if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			want := errorResponse{
				Error: test.errToReturn.Error(),
			}
			if got != want {
				t.Errorf("response = %+v, want %+v", got, want)
			}
		})
	}
}

func TestRegisterReturnsConflictForTakenUsername(t *testing.T) {
	fake := &fakeUserRegistrar{
		errToReturn: user.ErrUsernameTaken,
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

	if recorder.Code != http.StatusConflict {
		t.Fatalf(
			"status = %d, want %d; body = %s",
			recorder.Code,
			http.StatusConflict,
			recorder.Body.String(),
		)
	}

	if !fake.called {
		t.Error("Register was not called")
	}

	var got errorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := errorResponse{
		Error: user.ErrUsernameTaken.Error(),
	}
	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}

func TestRegisterReturnsInternalServerError(t *testing.T) {
	fake := &fakeUserRegistrar{
		errToReturn: errors.New("unexpected error"),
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

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"status = %d, want %d; body = %s",
			recorder.Code,
			http.StatusInternalServerError,
			recorder.Body.String(),
		)
	}

	if !fake.called {
		t.Error("Register was not called")
	}

	var got errorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := errorResponse{
		Error: "internal server error",
	}
	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}
