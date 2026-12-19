package session

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"global/internal/models"
	"time"

	"github.com/redis/go-redis/v9"
)

const keyPrefix = "session:"

type Repository struct {
	client *redis.Client
	ttl    time.Duration
}

func New(client *redis.Client, ttl time.Duration) *Repository {
	return &Repository{
		client: client,
		ttl:    ttl,
	}
}

func (r *Repository) Create(ctx context.Context, userID int64) (string, error) {
	token := rand.Text()
	if err := r.client.Set(ctx, keyPrefix+token, userID, r.ttl).Err(); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}

	return token, nil
}

func (r *Repository) Get(ctx context.Context, token string) (int64, error) {
	num, err := r.client.Get(ctx, keyPrefix+token).Int64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, models.ErrInvalidToken
		}
		return 0, fmt.Errorf("get session: %w", err)
	}

	return num, nil
}

func (r *Repository) Delete(ctx context.Context, token string) error {
	if err := r.client.Del(ctx, keyPrefix+token).Err(); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}
