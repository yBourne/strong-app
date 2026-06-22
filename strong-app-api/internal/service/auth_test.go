package service_test

import (
	"context"
	"testing"

	"strong-app-api/internal/domain"
	"strong-app-api/internal/repository"
	"strong-app-api/internal/service"
)

func TestAuthServiceRegisterNormalizesEmail(t *testing.T) {
	users := &fakeUsers{}
	authService := service.NewAuthService(users, "test-secret")

	response, err := authService.Register(context.Background(), " User@Example.COM ", "secret123")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if response.User.Email != "user@example.com" {
		t.Fatalf("expected normalized email, got %q", response.User.Email)
	}
	if response.Token == "" {
		t.Fatal("expected token")
	}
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
