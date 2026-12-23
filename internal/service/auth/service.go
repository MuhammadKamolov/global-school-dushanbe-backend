package auth

import (
	"context"
	"errors"
	"fmt"
	"global/internal/models"
	"net/mail"
	"strings"
	"unicode/utf8"
)

const minPasswordLen = 12
const roleAdmin = "admin"

type userRepository interface {
	Create(ctx context.Context, in models.CreateUserInput) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
}

type sessionStore interface {
	Create(ctx context.Context, userID int64) (string, error)
}

type Service struct {
	users    userRepository
	sessions sessionStore
}

func New(users userRepository, sessions sessionStore) *Service {
	return &Service{
		users:    users,
		sessions: sessions,
	}
}

func (s *Service) CreateAdmin(ctx context.Context, in models.CreateAdminInput) (*models.User, error) {
	cleanedEmail := normalizeEmail(in.Email)
	cleanedFullName := strings.TrimSpace(in.FullName)

	addr, err := mail.ParseAddress(cleanedEmail)
	if err != nil || addr.Address != cleanedEmail {
		return nil, fmt.Errorf("%w: email is invalid", models.ErrInvalidInput)
	}

	if cleanedFullName == "" {
		return nil, fmt.Errorf("%w: full name is required", models.ErrInvalidInput)
	}

	if utf8.RuneCountInString(in.Password) < minPasswordLen {
		return nil, fmt.Errorf("%w: password must be at least %d characters", models.ErrInvalidInput, minPasswordLen)
	}

	hashedPassword, err := hashPassword(in.Password)
	if err != nil {
		return nil, err
	}

	out := models.CreateUserInput{
		Email:        cleanedEmail,
		PasswordHash: hashedPassword,
		FullName:     cleanedFullName,
		Role:         roleAdmin,
	}

	user, err := s.users.Create(ctx, out)
	if err != nil {
		return nil, fmt.Errorf("create admin: %w", err)
	}

	return user, nil
}

func (s *Service) Login(ctx context.Context, in models.LoginInput) (string, error) {
	cleanedEmail := normalizeEmail(in.Email)

	user, err := s.users.GetByEmail(ctx, cleanedEmail)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return "", models.ErrInvalidCredentials
		}
		return "", fmt.Errorf("login: %w", err)
	}

	if err := checkPassword(user.PasswordHash, in.Password); err != nil {
		if errors.Is(err, models.ErrInvalidCredentials) {
			return "", models.ErrInvalidCredentials
		}
		return "", fmt.Errorf("login: check password: %w", err)
	}

	token, err := s.sessions.Create(ctx, user.ID)
	if err != nil {
		return "", fmt.Errorf("login: %w", err)
	}

	return token, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
