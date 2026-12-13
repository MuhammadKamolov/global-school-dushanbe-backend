package inquiry

import (
	"context"
	"fmt"
	"global/internal/models"
	"global/internal/repository/sqlc"

	"github.com/jackc/pgx/v5/pgtype"
)

type Repository struct {
	q *sqlc.Queries
}

func New(q *sqlc.Queries) *Repository {
	return &Repository{q: q}
}

func toModel(m sqlc.Inquiry) *models.Inquiry {
	return &models.Inquiry{
		ID:         m.ID,
		ParentName: m.ParentName,
		Phone:      m.Phone,
		ChildGrade: m.ChildGrade.String,
		Source:     m.Source,
		Status:     m.Status,
		AdminNote:  m.AdminNote.String,
		CreatedAt:  m.CreatedAt,
	}
}

func (r *Repository) Create(ctx context.Context, in models.CreateInquiryInput) (*models.Inquiry, error) {
	args := sqlc.CreateInquiryParams{
		ParentName: in.ParentName,
		Phone:      in.Phone,
		ChildGrade: pgtype.Text{String: in.ChildGrade, Valid: in.ChildGrade != ""},
		Source:     in.Source,
	}

	row, err := r.q.CreateInquiry(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("create inquiry: %w", err)
	}

	return toModel(row), nil
}
