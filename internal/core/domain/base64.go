package domain

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/uptrace/bun"
)

// Struct para la db
type Url struct {
	bun.BaseModel `table:"urls"`
	Id            *int64    `bun:"id,notnull,pk,autoincrement"`
	ShortUrl      string    `bun:"short_url,notnull"`
	OriginalUrl   string    `bun:"original_url,notnull"`
	CreatedAT     time.Time `bun:"created_at,notnull,default:current_timestamp"`
	UpdateAT      time.Time `bun:"updated_at,notnull,default:current_timestamp"`
}

type RedisUrl struct {
	UrlID       int64  `json:"url_id"`
	ShortUrl    string `json:"short_url"`
	OriginalUrl string `json:"original_url"`
}

// MarshalBinary implementa encoding.BinaryMarshaler para Redis

func (r RedisUrl) MarshalBinary() ([]byte, error) {
	return json.Marshal(r)
}

// UnmarshalBinary implementa encoding.BinaryUnmarshaler para Redis

func (r *RedisUrl) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, r)
}

var ErrNotFound = errors.New("resource not found")
