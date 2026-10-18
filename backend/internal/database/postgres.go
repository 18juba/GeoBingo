package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const startupTimeout = 3 * time.Second

// URL parameters may override these defaults for each process (API or worker).
func postgresConfig(url string) (*pgxpool.Config, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("configuração PostgreSQL inválida: %w", err)
	}
	if config.ConnConfig.ConnectTimeout == 0 {
		config.ConnConfig.ConnectTimeout = startupTimeout
	}
	for key, value := range map[string]string{
		"statement_timeout":                   "30000",
		"lock_timeout":                        "2000",
		"idle_in_transaction_session_timeout": "15000",
	} {
		if _, configured := config.ConnConfig.RuntimeParams[key]; !configured {
			config.ConnConfig.RuntimeParams[key] = value
		}
	}
	return config, nil
}

func NewPostgresPool(ctx context.Context) (*pgxpool.Pool, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil, fmt.Errorf("variável DATABASE_URL não foi definida")
	}
	config, err := postgresConfig(url)
	if err != nil {
		return nil, err
	}
	startupContext, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(startupContext, config)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar o pool: %w", err)
	}
	if err := pool.Ping(startupContext); err != nil {
		pool.Close()
		return nil, fmt.Errorf("PostgreSQL indisponível na inicialização: %w", err)
	}
	return pool, nil
}
