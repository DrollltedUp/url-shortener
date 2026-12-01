package store

import (
	"context"
	"errors"
	"time"
)

type Link struct {
	Code       string
	Target     string
	Created_at time.Time
	Expired_at *time.Time
}

func (l *Link) expired(t time.Time) bool {
	return l.Expired_at != nil && !t.Before(*l.Expired_at)

}

var (
	ErrCodeTaken = errors.New("code already taken")
	ErrNotFound  = errors.New("not found")
)

type Store interface {
	Save(ctx context.Context, code, target string) error
	Get(ctx context.Context, code string) (string, error)
}

type Cleaner interface {
	DeleteExpired(ctx context.Context, before time.Time, limit int) (int64, error)
}
