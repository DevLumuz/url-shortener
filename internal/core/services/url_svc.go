package services

import (
	"context"
	"errors"
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/ports"
	"url-shortener/pkg"

	"github.com/redis/go-redis/v9"
)

type UrlService struct {
	Redis    ports.RedisRepository
	Postgres ports.PostgresRepository
}

func NewService(r ports.RedisRepository, p ports.PostgresRepository) *UrlService {
	return &UrlService{Redis: r, Postgres: p}
}
func (s *UrlService) Save(ctx context.Context, url domain.Url) (string, int64, error) {
	id, err := s.Postgres.Save(ctx, url)
	if err != nil {
		return "", 0, errors.New("guardando url en pg")
	}

	shortUrl := pkg.ToBase62(id)
	if err := s.Postgres.SetShortUrl(ctx, id, shortUrl); err != nil {
		return "", 0, errors.New("guardando shortUrl")
	}

	urlRedis := domain.RedisUrl{
		UrlID:       id,
		ShortUrl:    shortUrl,
		OriginalUrl: url.OriginalUrl,
	}
	if err := s.Redis.Save(ctx, urlRedis); err != nil {
		return "", 0, errors.New("guardando la url en la cache")
	}

	return shortUrl, id, nil
}

func (s *UrlService) Get(ctx context.Context, shortUrl string) (domain.RedisUrl, error) {
	urlRedis, err := s.Redis.Get(ctx, shortUrl)

	if err != nil {
		if errors.Is(err, redis.Nil) {
			// Cache miss - buscar en PostgreSQL
			id := pkg.FromBase62(shortUrl)

			postgresUrl, err := s.Postgres.Get(ctx, id)
			if err != nil {
				return domain.RedisUrl{}, domain.ErrNotFound
			}

			// Crear el objeto Redis y guardarlo en cache para próximas consultas
			redisUrl := domain.RedisUrl{
				UrlID:       *postgresUrl.Id,
				ShortUrl:    postgresUrl.ShortUrl,
				OriginalUrl: postgresUrl.OriginalUrl,
			}

			// Guardar en cache (opcional - para mejorar performance)
			s.Redis.Save(ctx, redisUrl)

			return redisUrl, nil
		}
		return domain.RedisUrl{}, err
	}

	return urlRedis, nil
}
