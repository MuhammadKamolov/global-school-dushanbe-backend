package user

import (
	"context"
	"errors"
	"fmt"
	"global/internal/models"
	"global/internal/repository/sqlc"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const uniqueViolation = "23505"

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

func (r *Repository) Create(ctx context.Context, in models.CreateUserInput) (*models.User, error) {
	args := sqlc.CreateUserParams{
		Email:        in.Email,
		PasswordHash: in.PasswordHash,
		FullName:     in.FullName,
		Grade:        pgtype.Text{String: in.Grade, Valid: in.Grade != ""},
		Role:         in.Role,
	}

	row, err := r.q.CreateUser(ctx, args)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return nil, models.ErrEmailTaken
		}
		return nil, fmt.Errorf("create user: %w", err)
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
