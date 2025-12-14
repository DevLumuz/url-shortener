package redis

import (
	"context"
	"errors"
	"log"
	"time"
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/ports"

	"github.com/redis/go-redis/v9"
)

// validacion de interface
var _ ports.RedisRepository = (*RedisRepository)(nil)

type RedisRepository struct {
	rd *redis.Client
}

func NewRepo(r *redis.Client) *RedisRepository {
	return &RedisRepository{rd: r}
}

func (repo *RedisRepository) Save(ctx context.Context, url domain.RedisUrl) error {
	log.Printf("[REDIS] Save - Guardando en cache: key=%s, url=%+v", url.ShortUrl, url)

	err := repo.rd.Set(ctx, url.ShortUrl, url, time.Hour*24).Err()

	if err != nil {
		log.Printf("[REDIS] Save - Error al guardar en cache key=%s: %v", url.ShortUrl, err)
		return err
	}

	log.Printf("[REDIS] Save - Guardado exitoso en cache: key=%s", url.ShortUrl)
	return nil
}

func (repo *RedisRepository) Get(ctx context.Context, shortUrl string) (domain.RedisUrl, error) {
	log.Printf("[REDIS] Get - Buscando en cache: key=%s", shortUrl)

	var url domain.RedisUrl
	err := repo.rd.Get(ctx, shortUrl).Scan(&url)

	if err != nil {
		if errors.Is(err, redis.Nil) {
			log.Printf("[REDIS] Get - Cache miss: key=%s no encontrada", shortUrl)
			return domain.RedisUrl{}, err
		}
		log.Printf("[REDIS] Get - Error al buscar en cache key=%s: %v", shortUrl, err)
		return domain.RedisUrl{}, err
	}

	log.Printf("[REDIS] Get - Cache hit: key=%s, url=%+v", shortUrl, url)
	return url, nil
}

func (repo *RedisRepository) Remove(ctx context.Context, shortUrl string) error {
	log.Printf("[REDIS] Remove - Eliminando de cache: key=%s", shortUrl)

	result := repo.rd.Del(ctx, shortUrl)
	err := result.Err()

	if err != nil {
		log.Printf("[REDIS] Remove - Error al eliminar de cache key=%s: %v", shortUrl, err)
		return err
	}

	deleted := result.Val()
	log.Printf("[REDIS] Remove - Eliminado de cache: key=%s, elementos eliminados=%d", shortUrl, deleted)

	return nil
}
