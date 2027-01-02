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

type fakeAuthService struct {
	registerCalled   bool
	registerUsername string
	registerPassword string
	registerUser     user.User
	registerErr      error

	loginCalled   bool
	loginUsername string
	loginPassword string
	loginUser     user.User
	loginErr      error

	currentUserCalled bool
	currentUserID     uint64
	currentUser       user.User
	currentUserErr    error
}

func (f *fakeAuthService) Register(
	_ context.Context,
	username string,
	password string,
) (user.User, error) {
	f.registerCalled = true
	f.registerUsername = username
	f.registerPassword = password

	return f.registerUser, f.registerErr
}

func (f *fakeAuthService) Login(
	_ context.Context,
	username string,
	password string,
) (user.User, error) {
	f.loginCalled = true
	f.loginUsername = username
	f.loginPassword = password

	return f.loginUser, f.loginErr
}

func (f *fakeAuthService) CurrentUser(
	_ context.Context,
	id uint64,
) (user.User, error) {
	f.currentUserCalled = true
	f.currentUserID = id

	return f.currentUser, f.currentUserErr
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

	fake := &fakeAuthService{
		registerUser: user.User{
			ID:        1,
			Username:  "alice",
			CreatedAt: createdAt,
		},
	}
	authHandler := NewAuthHandler(
		fake,
		auth.NewTokenService("test-secret"),
	)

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

	if !fake.registerCalled {
		t.Fatal("Register was not called")
	}
	if fake.registerUsername != "Alice" {
		t.Errorf("username = %q, want %q", fake.registerUsername, "Alice")
	}
	if fake.registerPassword != "secret123" {
		t.Errorf("password = %q, want %q", fake.registerPassword, "secret123")
	}

	var got userResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := userResponse{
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
			fake := &fakeAuthService{}
			authHandler := NewAuthHandler(
				fake,
				auth.NewTokenService("test-secret"),
			)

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

			if fake.registerCalled {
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
			fake := &fakeAuthService{
				registerErr: test.errToReturn,
			}
			authHandler := NewAuthHandler(
				fake,
				auth.NewTokenService("test-secret"),
			)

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

			if !fake.registerCalled {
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
	fake := &fakeAuthService{
		registerErr: user.ErrUsernameTaken,
	}
	authHandler := NewAuthHandler(
		fake,
		auth.NewTokenService("test-secret"),
	)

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

	if !fake.registerCalled {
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
	fake := &fakeAuthService{
		registerErr: errors.New("unexpected error"),
	}
	authHandler := NewAuthHandler(
		fake,
		auth.NewTokenService("test-secret"),
	)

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

	if !fake.registerCalled {
		t.Error("Register was not called")
	}

	var got errorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := errorResponse{
		Error: internalServerErrorMessage,
	}
	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}

func TestLoginSuccess(t *testing.T) {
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

	tokenService := auth.NewTokenService("test-secret")
	fake := &fakeAuthService{
		loginUser: user.User{
			ID:        1,
			Username:  "alice",
			CreatedAt: createdAt,
		},
	}
	authHandler := NewAuthHandler(fake, tokenService)

	recorder := httptest.NewRecorder()
	router := gin.New()
	router.POST("/login", authHandler.Login)

	request := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader(`{
			"username": "alice",
			"password": "secret123"
		}`),
	)
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"status = %d, want %d; body = %s",
			recorder.Code,
			http.StatusOK,
			recorder.Body.String(),
		)
	}

	if !fake.loginCalled {
		t.Fatal("Login was not called")
	}
	if fake.loginUsername != "alice" {
		t.Errorf("username = %q, want %q", fake.loginUsername, "alice")
	}
	if fake.loginPassword != "secret123" {
		t.Errorf("password = %q, want %q", fake.loginPassword, "secret123")
	}

	var got userResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := userResponse{
		ID:        1,
		Username:  "alice",
		CreatedAt: createdAt,
	}

	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}

	cookies := recorder.Result().Cookies()

	if len(cookies) != 1 {
		t.Fatalf("cookies = %d, want 1", len(cookies))
	}

	cookie := cookies[0]

	if cookie.Name != authCookieName {
		t.Errorf("cookie name = %q, want %q", cookie.Name, authCookieName)
	}

	if cookie.Value == "" {
		t.Error("authentication cookie has an empty value")
	}

	if cookie.MaxAge != authCookieMaxAge {
		t.Errorf("cookie MaxAge = %d, want %d", cookie.MaxAge, authCookieMaxAge)
	}

	if cookie.Path != "/" {
		t.Errorf("cookie path = %q, want %q", cookie.Path, "/")
	}

	if !cookie.HttpOnly {
		t.Error("authentication cookie is not HttpOnly")
	}
}

func TestLoginRejectsInvalidRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "malformed JSON",
			body: `{"username": "alice"`,
		},
		{
			name: "missing username",
			body: `{"password": "secret123"}`,
		},
		{
			name: "missing password",
			body: `{"username": "alice"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := &fakeAuthService{}
			authHandler := NewAuthHandler(
				fake,
				auth.NewTokenService("test-secret"),
			)

			recorder := httptest.NewRecorder()
			router := gin.New()
			router.POST("/login", authHandler.Login)

			request := httptest.NewRequest(
				http.MethodPost,
				"/login",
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

			if fake.loginCalled {
				t.Error("Login was called for invalid request")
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

func TestLoginReturnsUnauthorizedForInvalidCredentials(t *testing.T) {
	fake := &fakeAuthService{
		loginErr: auth.ErrInvalidCredentials,
	}

	authHandler := NewAuthHandler(
		fake,
		auth.NewTokenService("test-secret"),
	)

	recorder := httptest.NewRecorder()
	router := gin.New()
	router.POST("/login", authHandler.Login)

	request := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader(`{
			"username": "alice",
			"password": "wrongpassword"
		}`),
	)
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"status = %d, want %d; body = %s",
			recorder.Code,
			http.StatusUnauthorized,
			recorder.Body.String(),
		)
	}

	if !fake.loginCalled {
		t.Fatal("Login was not called")
	}

	var got errorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := errorResponse{
		Error: auth.ErrInvalidCredentials.Error(),
	}

	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}

	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == authCookieName {
			t.Error("authentication cookie was set for invalid credentials")
		}
	}
}

func TestLoginReturnsInternalServerError(t *testing.T) {
	fake := &fakeAuthService{
		loginErr: errors.New("unexpected error"),
	}

	authHandler := NewAuthHandler(
		fake,
		auth.NewTokenService("test-secret"),
	)

	recorder := httptest.NewRecorder()
	router := gin.New()
	router.POST("/login", authHandler.Login)

	request := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader(`{
			"username": "alice",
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

	if !fake.loginCalled {
		t.Fatal("Login was not called")
	}

	var got errorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := errorResponse{
		Error: internalServerErrorMessage,
	}

	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}

	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == authCookieName {
			t.Error("authentication cookie was set after an internal error")
		}
	}
}

func TestLogoutClearsAuthenticationCookie(t *testing.T) {
	authHandler := NewAuthHandler(
		&fakeAuthService{},
		auth.NewTokenService("test-secret"),
	)

	recorder := httptest.NewRecorder()
	router := gin.New()
	router.POST("/logout", authHandler.Logout)

	request := httptest.NewRequest(
		http.MethodPost,
		"/logout",
		nil,
	)

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf(
			"status = %d, want %d; body = %s",
			recorder.Code,
			http.StatusNoContent,
			recorder.Body.String(),
		)
	}

	cookies := recorder.Result().Cookies()

	if len(cookies) != 1 {
		t.Fatalf("cookies = %d, want 1", len(cookies))
	}

	cookie := cookies[0]

	if cookie.Name != authCookieName {
		t.Errorf("cookie name = %q, want %q", cookie.Name, authCookieName)
	}

	if cookie.Value != "" {
		t.Errorf("cookie value = %q, want empty value", cookie.Value)
	}

	if cookie.MaxAge >= 0 {
		t.Errorf("cookie MaxAge = %d, want a negative value", cookie.MaxAge)
	}

	if cookie.Path != "/" {
		t.Errorf("cookie path = %q, want %q", cookie.Path, "/")
	}

	if !cookie.HttpOnly {
		t.Error("authentication cookie is not HttpOnly")
	}
}

func TestMeReturnsCurrentUser(t *testing.T) {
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

	tokenService := auth.NewTokenService("test-secret")
	tokenString, err := tokenService.Create(1)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	fake := &fakeAuthService{
		currentUser: user.User{
			ID:        1,
			Username:  "alice",
			CreatedAt: createdAt,
		},
	}

	authHandler := NewAuthHandler(fake, tokenService)

	recorder := httptest.NewRecorder()
	router := gin.New()
	router.GET("/me", authHandler.Me)

	request := httptest.NewRequest(
		http.MethodGet,
		"/me",
		nil,
	)
	request.AddCookie(&http.Cookie{
		Name:  authCookieName,
		Value: tokenString,
	})

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"status = %d, want %d; body = %s",
			recorder.Code,
			http.StatusOK,
			recorder.Body.String(),
		)
	}

	if !fake.currentUserCalled {
		t.Fatal("CurrentUser was not called")
	}
	if fake.currentUserID != 1 {
		t.Errorf("user ID = %d, want %d", fake.currentUserID, 1)
	}

	var got userResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := userResponse{
		ID:        1,
		Username:  "alice",
		CreatedAt: createdAt,
	}

	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}

func TestMeRejectsMissingCookie(t *testing.T) {
	fake := &fakeAuthService{}
	authHandler := NewAuthHandler(
		fake,
		auth.NewTokenService("test-secret"),
	)

	recorder := httptest.NewRecorder()
	router := gin.New()
	router.GET("/me", authHandler.Me)

	request := httptest.NewRequest(
		http.MethodGet,
		"/me",
		nil,
	)

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"status = %d, want %d; body = %s",
			recorder.Code,
			http.StatusUnauthorized,
			recorder.Body.String(),
		)
	}

	if fake.currentUserCalled {
		t.Error("CurrentUser was called without an authentication cookie")
	}

	var got errorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := errorResponse{
		Error: notAuthenticatedMessage,
	}

	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}

func TestMeRejectsInvalidToken(t *testing.T) {
	fake := &fakeAuthService{}
	authHandler := NewAuthHandler(
		fake,
		auth.NewTokenService("test-secret"),
	)

	recorder := httptest.NewRecorder()
	router := gin.New()
	router.GET("/me", authHandler.Me)

	request := httptest.NewRequest(
		http.MethodGet,
		"/me",
		nil,
	)
	request.AddCookie(&http.Cookie{
		Name:  authCookieName,
		Value: "not-a-valid-token",
	})

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"status = %d, want %d; body = %s",
			recorder.Code,
			http.StatusUnauthorized,
			recorder.Body.String(),
		)
	}

	if fake.currentUserCalled {
		t.Error("CurrentUser was called with an invalid token")
	}

	var got errorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := errorResponse{
		Error: notAuthenticatedMessage,
	}

	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}

func TestMeRejectsMissingUser(t *testing.T) {
	const userID uint64 = 1

	fake := &fakeAuthService{
		currentUserErr: user.ErrUserNotFound,
	}
	tokenService := auth.NewTokenService("test-secret")
	tokenString, err := tokenService.Create(userID)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	authHandler := NewAuthHandler(fake, tokenService)

	recorder := httptest.NewRecorder()
	router := gin.New()
	router.GET("/me", authHandler.Me)

	request := httptest.NewRequest(
		http.MethodGet,
		"/me",
		nil,
	)
	request.AddCookie(&http.Cookie{
		Name:  authCookieName,
		Value: tokenString,
	})

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"status = %d, want %d; body = %s",
			recorder.Code,
			http.StatusUnauthorized,
			recorder.Body.String(),
		)
	}

	if !fake.currentUserCalled {
		t.Fatal("CurrentUser was not called")
	}

	var got errorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := errorResponse{
		Error: notAuthenticatedMessage,
	}

	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}

func TestMeReturnsInternalServerError(t *testing.T) {
	const userID uint64 = 1

	tokenService := auth.NewTokenService("test-secret")
	tokenString, err := tokenService.Create(userID)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	fake := &fakeAuthService{
		currentUserErr: errors.New("unexpected error"),
	}

	authHandler := NewAuthHandler(fake, tokenService)

	recorder := httptest.NewRecorder()
	router := gin.New()
	router.GET("/me", authHandler.Me)

	request := httptest.NewRequest(
		http.MethodGet,
		"/me",
		nil,
	)
	request.AddCookie(&http.Cookie{
		Name:  authCookieName,
		Value: tokenString,
	})

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"status = %d, want %d; body = %s",
			recorder.Code,
			http.StatusInternalServerError,
			recorder.Body.String(),
		)
	}

	if !fake.currentUserCalled {
		t.Fatal("CurrentUser was not called")
	}

	var got errorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := errorResponse{
		Error: internalServerErrorMessage,
	}

	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}
