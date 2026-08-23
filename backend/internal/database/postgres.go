package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func NewPostgresPool(ctx context.Context) (*pgxpool.Pool, error) {
	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		return nil, fmt.Errorf("variável DATABASE_URL não foi definida no .env")
	}

	if err := runMigrations(dbUrl); err != nil {
		return nil, fmt.Errorf("falha ao rodar migrations: %w", err)
	}

	pool, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar o pool: %w", err)
	}

	return pool, nil
}

func runMigrations(dbUrl string) error {
	sourceURL := "file://./db/migrations"
	m, err := migrate.New(sourceURL, dbUrl)
	if err != nil {
		return fmt.Errorf("erro ao instanciar migrate (verifique o caminho %s): %w", sourceURL, err)
	}

	err = m.Up()
	if err != nil {
		if err == migrate.ErrNoChange {
			fmt.Println("Nenhuma migration nova para aplicar.")
			return nil
		}
		return fmt.Errorf("erro ao executar m.Up(): %w", err)
	}

	fmt.Println("Migrations verificadas/aplicadas com sucesso.")
	return nil
}
