package pkg

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

func ConnectDB() (*bun.DB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	connector := pgdriver.NewConnector(pgdriver.WithDSN(os.Getenv("DSN")))
	sqlDB := sql.OpenDB(connector)
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	// Inicializa la instancia Bun con la configuración anterior
	db := bun.NewDB(sqlDB, pgdialect.New())

	// Verifica la conexión
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("fallo al conectar con la base de datos: %w", err)
	}

	// Ejecutar migraciones automáticamente
	if err := runMigrations(ctx, db); err != nil {
		return nil, fmt.Errorf("fallo al ejecutar migraciones: %w", err)
	}

	fmt.Println()
	fmt.Println("---------------------------------------------------------")
	fmt.Println("|      Conexión Establecida y Migraciones Ejecutadas    |")
	fmt.Println("---------------------------------------------------------")
	fmt.Println()

	return db, nil
}

// runMigrations ejecuta las migraciones de la base de datos
func runMigrations(ctx context.Context, db *bun.DB) error {
	// Crear tabla urls con SQL directo para evitar problemas con bun
	query := `
	CREATE TABLE IF NOT EXISTS urls (
		id BIGSERIAL PRIMARY KEY,
		short_url TEXT NOT NULL UNIQUE,
		original_url TEXT NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	);
	
	CREATE INDEX IF NOT EXISTS idx_urls_short_url ON urls(short_url);
	`

	_, err := db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("error creando tabla urls: %w", err)
	}

	fmt.Println("✅ Tabla 'urls' creada/verificada correctamente")
	return nil
}
