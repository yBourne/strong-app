package service

import (
	"context"
	"errors"
	"strings"

	internalauth "strong-app-api/internal/auth"
	"strong-app-api/internal/domain"
	"strong-app-api/internal/repository"
)

var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrDuplicateEmail    = errors.New("email already exists")
	ErrInvalidCredential = errors.New("invalid email or password")
)

type UserStore interface {
	CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error)
	FindUserByEmail(ctx context.Context, email string) (*domain.User, error)
	FindUserByID(ctx context.Context, userID string) (*domain.User, error)
}

type AuthResponse struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

type AuthService struct {
	users     UserStore
	jwtSecret string
}

func NewAuthService(users UserStore, jwtSecret string) *AuthService {
	return &AuthService{users: users, jwtSecret: jwtSecret}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (AuthResponse, error) {
	email = NormalizeEmail(email)
	if email == "" || strings.TrimSpace(password) == "" {
		return AuthResponse{}, ErrInvalidInput
	}

	hash, err := internalauth.HashPassword(password)
	if err != nil {
		return AuthResponse{}, err
	}

	user, err := s.users.CreateUser(ctx, email, hash)
	if errors.Is(err, repository.ErrConflict) {
		return AuthResponse{}, ErrDuplicateEmail
	}
	if err != nil {
		return AuthResponse{}, err
	}

	return s.responseFor(user)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (AuthResponse, error) {
	email = NormalizeEmail(email)
	if email == "" || strings.TrimSpace(password) == "" {
		return AuthResponse{}, ErrInvalidInput
	}

	user, err := s.users.FindUserByEmail(ctx, email)
	if err != nil {
		return AuthResponse{}, ErrInvalidCredential
	}
	if err := internalauth.CheckPassword(user.PasswordHash, password); err != nil {
		return AuthResponse{}, ErrInvalidCredential
	}
	return s.responseFor(*user)
}

func (s *AuthService) CurrentUser(ctx context.Context, userID string) (*domain.User, error) {
	user, err := s.users.FindUserByID(ctx, userID)
	if err != nil {
		return nil, repository.ErrNotFound
	}
	return user, nil
}

func (s *AuthService) responseFor(user domain.User) (AuthResponse, error) {
	token, err := internalauth.CreateToken(s.jwtSecret, user.ID, user.Email)
	if err != nil {
		return AuthResponse{}, err
	}
	return AuthResponse{
		Token: token,
		User:  user,
	}, nil
}
