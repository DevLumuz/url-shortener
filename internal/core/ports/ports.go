package ports

import (
	"context"
	"url-shortener/internal/core/domain"
)

type PostgresRepository interface {
	Save(ctx context.Context, url domain.Url) (int64, error)
	Get(ctx context.Context, urlID int64) (domain.Url, error)
	Delete(ctx context.Context, urlID int64) error
	SetShortUrl(ctx context.Context, urlID int64, shortUrl string) error
}

type RedisRepository interface {
	Save(ctx context.Context, url domain.RedisUrl) error
	Get(ctx context.Context, shortUrl string) (domain.RedisUrl, error)
	Remove(ctx context.Context, shortUrl string) error
}
