package user

import (
	"context"
	"errors"
	"fmt"
	"global/internal/models"
	"global/internal/repository/sqlc"

	"github.com/jackc/pgx/v5"
)

type Repository struct {
	q *sqlc.Queries
}

func New(q *sqlc.Queries) *Repository {
	return &Repository{q: q}
}

func toModel(m sqlc.User) *models.User {
	return &models.User{
		ID:           m.ID,
		Email:        m.Email,
		PasswordHash: m.PasswordHash,
		FullName:     m.FullName,
		Grade:        m.Grade.String,
		Role:         m.Role,
		IsVerified:   m.IsVerified,
		CreatedAt:    m.CreatedAt,
	}
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get user by email: %w", err)
	}

	return toModel(row), nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*models.User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return &models.User{
		ID:         row.ID,
		Email:      row.Email,
		FullName:   row.FullName,
		Grade:      row.Grade.String,
		Role:       row.Role,
		IsVerified: row.IsVerified,
		CreatedAt:  row.CreatedAt,
	}, nil
}
