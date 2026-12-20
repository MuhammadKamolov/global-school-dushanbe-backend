package auth

import (
	"context"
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
}

type Service struct {
	users userRepository
}

func New(users userRepository) *Service {
	return &Service{users: users}
}

func (s *Service) CreateAdmin(ctx context.Context, in models.CreateAdminInput) (*models.User, error) {
	cleanedEmail := strings.ToLower(strings.TrimSpace(in.Email))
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
