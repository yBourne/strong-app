package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"strong-app-api/internal/api"
	"strong-app-api/internal/domain"
	"strong-app-api/internal/repository"
	"strong-app-api/internal/service"
)

func TestRegisterLoginAndMe(t *testing.T) {
	users := &fakeUsers{}
	authService := service.NewAuthService(users, "test-secret")
	server := httptest.NewServer(api.NewRouter(api.Dependencies{
		AuthService: authService,
		JWTSecret:   "test-secret",
	}))
	defer server.Close()

	register := postJSON(t, server.URL+"/api/auth/register", map[string]string{
		"email":    "User@Example.COM",
		"password": "secret123",
	})
	if register.StatusCode != http.StatusCreated {
		t.Fatalf("register status = %d", register.StatusCode)
	}
	auth := decodeAuth(t, register)

	me, err := http.NewRequest(http.MethodGet, server.URL+"/api/me", nil)
	if err != nil {
		t.Fatal(err)
	}
	me.Header.Set("Authorization", "Bearer "+auth.Token)
	resp, err := http.DefaultClient.Do(me)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("me status = %d", resp.StatusCode)
	}
}

func TestRouterAddsCORSHeaders(t *testing.T) {
	users := &fakeUsers{}
	authService := service.NewAuthService(users, "test-secret")
	server := httptest.NewServer(api.NewRouter(api.Dependencies{
		AuthService: authService,
		JWTSecret:   "test-secret",
	}))
	defer server.Close()

	req, err := http.NewRequest(http.MethodOptions, server.URL+"/api/auth/register", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "http://127.0.0.1:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://127.0.0.1:5173" {
		t.Fatalf("allow-origin header = %q", got)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight status = %d", resp.StatusCode)
	}
}

type authResponse struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

func postJSON(t *testing.T, url string, payload any) *http.Response {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = resp.Body.Close()
	})
	return resp
}

func decodeAuth(t *testing.T, resp *http.Response) authResponse {
	t.Helper()
	var decoded authResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Token == "" {
		t.Fatal("expected token")
	}
	return decoded
}

type fakeUsers struct {
	user *domain.User
}

func (f *fakeUsers) CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error) {
	if f.user != nil {
		return domain.User{}, repository.ErrConflict
	}
	f.user = &domain.User{ID: "user-1", Email: email, PasswordHash: passwordHash, CreatedAt: "now"}
	return *f.user, nil
}

func (f *fakeUsers) FindUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	if f.user == nil || f.user.Email != email {
		return nil, repository.ErrNotFound
	}
	return f.user, nil
}

func (f *fakeUsers) FindUserByID(ctx context.Context, userID string) (*domain.User, error) {
	if f.user == nil || f.user.ID != userID {
		return nil, repository.ErrNotFound
	}
	return f.user, nil
}
