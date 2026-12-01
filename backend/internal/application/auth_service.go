package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"image-processing-service/internal/domain"
	"image-processing-service/internal/ports"

	"github.com/google/uuid"
)

type AuthService struct {
	users  ports.UserRepository
	hasher ports.PasswordHasher
	tokens ports.TokenProvider
}

func NewAuthService(
	users ports.UserRepository,
	hasher ports.PasswordHasher,
	tokens ports.TokenProvider,
) *AuthService {
	return &AuthService{
		users:  users,
		hasher: hasher,
		tokens: tokens,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	username, password string,
) (string, error) {
	username = strings.TrimSpace(username)

	if username == "" || len(username) > 100 ||
		len(password) < 8 || len(password) > 72 {
		return "", domain.ErrInvalidInput
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		return "", err
	}

	user := domain.User{
		ID:           uuid.NewString(),
		Username:     username,
		PasswordHash: hash,
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.users.Create(ctx, user); err != nil {
		return "", err
	}

	return s.tokens.Generate(user.ID)
}

func (s *AuthService) Login(
	ctx context.Context,
	username, password string,
) (string, error) {

	username = strings.TrimSpace(username)

	if username == "" || password == "" {
		return "", domain.ErrInvalidInput
	}

	user, err := s.users.GetByUsername(ctx, username)

	if errors.Is(err, domain.ErrUserNotFound) {
		return "", domain.ErrInvalidCredentials
	}

	if err != nil {
		return "", err
	}

	if err := s.hasher.Verify(password, user.PasswordHash); err != nil {
		return "", domain.ErrInvalidCredentials
	}

	return s.tokens.Generate(user.ID)
}
