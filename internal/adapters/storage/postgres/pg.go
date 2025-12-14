package postgres

import (
	"context"
	"errors"
	"log"
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/ports"

	"github.com/uptrace/bun"
)

// validacion de interface
var _ ports.PostgresRepository = (*PostgresRepository)(nil)

type PostgresRepository struct {
	db *bun.DB
}

func NewRepo(db *bun.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (pg *PostgresRepository) Save(ctx context.Context, url domain.Url) (int64, error) {
	log.Printf("[POSTGRES] Save - Iniciando guardado de URL: %+v", url)

	err := pg.db.NewInsert().
		Model(&url).
		Returning("id").
		Scan(ctx)

	if err != nil {
		log.Printf("[POSTGRES] Save - Error al insertar URL: %v", err)
		return 0, err
	}

	if url.Id == nil {
		log.Printf("[POSTGRES] Save - Error: ID es nil después de insertar")
		return 0, errors.New("no se recibió el ID generado")
	}

	log.Printf("[POSTGRES] Save - URL guardada exitosamente con ID: %d", *url.Id)
	return *url.Id, nil
}

func (pg *PostgresRepository) Get(ctx context.Context, urlID int64) (domain.Url, error) {
	log.Printf("[POSTGRES] Get - Buscando URL con ID: %d", urlID)

	var url domain.Url
	err := pg.db.NewSelect().
		Model(&url).
		Where("id = ?", urlID).
		Scan(ctx)

	if err != nil {
		log.Printf("[POSTGRES] Get - Error al buscar URL con ID %d: %v", urlID, err)
		return domain.Url{}, err
	}

	if url.Id == nil {
		log.Printf("[POSTGRES] Get - URL no encontrada con ID: %d", urlID)
		return domain.Url{}, domain.ErrNotFound
	}

	log.Printf("[POSTGRES] Get - URL encontrada: %+v", url)
	return url, nil
}

func (pg *PostgresRepository) Delete(ctx context.Context, urlID int64) error {
	log.Printf("[POSTGRES] Delete - Eliminando URL con ID: %d", urlID)

	result, err := pg.db.NewDelete().
		Model((*domain.Url)(nil)).
		Where("id = ?", urlID).
		Exec(ctx)

	if err != nil {
		log.Printf("[POSTGRES] Delete - Error al eliminar URL ID %d: %v", urlID, err)
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	log.Printf("[POSTGRES] Delete - Filas eliminadas: %d para URL ID %d", rowsAffected, urlID)

	return nil
}

func (pg *PostgresRepository) SetShortUrl(ctx context.Context, urlID int64, shortUrl string) error {
	log.Printf("[POSTGRES] SetShortUrl - Actualizando URL ID %d con shortUrl: %s", urlID, shortUrl)

	result, err := pg.db.NewUpdate().
		Model((*domain.Url)(nil)).
		Set("short_url = ?", shortUrl).
		Set("updated_at = NOW()").
		Where("id = ?", urlID).
		Exec(ctx)

	if err != nil {
		log.Printf("[POSTGRES] SetShortUrl - Error al actualizar URL ID %d: %v", urlID, err)
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	log.Printf("[POSTGRES] SetShortUrl - Filas afectadas: %d para URL ID %d", rowsAffected, urlID)

	if rowsAffected == 0 {
		log.Printf("[POSTGRES] SetShortUrl - Advertencia: No se actualizó ninguna fila para ID %d", urlID)
	}

	return nil
}
