package database

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	startupTimeout           = 3 * time.Second
	defaultPoolMaxConns      = 16
	defaultPoolMinConns      = 1
	defaultMaxConnLifetime   = 30 * time.Minute
	defaultMaxConnIdleTime   = 5 * time.Minute
	defaultHealthCheckPeriod = 30 * time.Second
)

// URL parameters may override these defaults for each process (API or worker).
func postgresConfig(dsn string) (*pgxpool.Config, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("configuração PostgreSQL inválida: %w", err)
	}
	var query url.Values
	if parsed, err := url.Parse(dsn); err == nil {
		query = parsed.Query()
	}
	if !query.Has("pool_max_conns") {
		config.MaxConns = defaultPoolMaxConns
	}
	if !query.Has("pool_min_conns") && config.MaxConns >= defaultPoolMinConns {
		config.MinConns = defaultPoolMinConns
	}
	if !query.Has("pool_max_conn_lifetime") {
		config.MaxConnLifetime = defaultMaxConnLifetime
	}
	if !query.Has("pool_max_conn_idle_time") {
		config.MaxConnIdleTime = defaultMaxConnIdleTime
	}
	if !query.Has("pool_health_check_period") {
		config.HealthCheckPeriod = defaultHealthCheckPeriod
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
