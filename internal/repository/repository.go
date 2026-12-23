package repository

import (
	"global/internal/repository/inquiry"
	"global/internal/repository/session"
	"global/internal/repository/sqlc"
	"global/internal/repository/user"
	"time"

	"github.com/redis/go-redis/v9"
)

type Repositories struct {
	Inquiry *inquiry.Repository
	User    *user.Repository
	Session *session.Repository
}

func New(q *sqlc.Queries, client *redis.Client, ttl time.Duration) *Repositories {
	return &Repositories{
		Inquiry: inquiry.New(q),
		User:    user.New(q),
		Session: session.New(client, ttl),
	}
}
