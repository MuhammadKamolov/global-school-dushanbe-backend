package repository

import (
	"global/internal/repository/inquiry"
	"global/internal/repository/sqlc"
)

type Repositories struct {
	Inquiry *inquiry.Repository
}

func New(q *sqlc.Queries) *Repositories {
	return &Repositories{
		Inquiry: inquiry.New(q),
	}
}
