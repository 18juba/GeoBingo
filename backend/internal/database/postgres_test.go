package database

import (
	"context"
	"net"
	"testing"
)

func TestPostgresConfigDefaultsAndOverrides(t *testing.T) {
	config, err := postgresConfig("postgres://user:password@localhost/test?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	if config.ConnConfig.ConnectTimeout != startupTimeout || config.ConnConfig.RuntimeParams["lock_timeout"] != "2000" || config.ConnConfig.RuntimeParams["statement_timeout"] != "30000" {
		t.Fatal("missing timeout defaults")
	}
	if config.MaxConns != defaultPoolMaxConns || config.MinConns != defaultPoolMinConns || config.MaxConnLifetime != defaultMaxConnLifetime || config.MaxConnIdleTime != defaultMaxConnIdleTime {
		t.Fatalf("unexpected pool sizing defaults: max=%d min=%d lifetime=%s idle=%s", config.MaxConns, config.MinConns, config.MaxConnLifetime, config.MaxConnIdleTime)
	}
	config, err = postgresConfig("postgres://user:password@localhost/test?connect_timeout=7&statement_timeout=60000&lock_timeout=500&pool_max_conns=4&pool_min_conns=0")
	if err != nil {
		t.Fatal(err)
	}
	if config.ConnConfig.RuntimeParams["statement_timeout"] != "60000" || config.ConnConfig.RuntimeParams["lock_timeout"] != "500" || config.ConnConfig.ConnectTimeout.Seconds() != 7 || config.MaxConns != 4 || config.MinConns != 0 {
		t.Fatal("URL overrides lost")
	}
}

func TestResolveDSNEscapesSpecialCharacters(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_HOST", "db")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USER", "geo:user")
	t.Setenv("DB_PASSWORD", "p@ss/w#rd?100%&+")
	t.Setenv("DB_NAME", "geobingo")
	t.Setenv("DB_SSLMODE", "require")

	dsn, err := ResolveDSN()
	if err != nil {
		t.Fatal(err)
	}
	config, err := postgresConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if config.ConnConfig.User != "geo:user" || config.ConnConfig.Password != "p@ss/w#rd?100%&+" {
		t.Fatalf("credenciais incorretas após parse: user=%q", config.ConnConfig.User)
	}
	if config.ConnConfig.Host != "db" || config.ConnConfig.Port != 5432 || config.ConnConfig.Database != "geobingo" {
		t.Fatalf("destino inesperado: %s:%d/%s", config.ConnConfig.Host, config.ConnConfig.Port, config.ConnConfig.Database)
	}
}

func TestNewPostgresPoolRejectsUnreachableDatabase(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	t.Setenv("DATABASE_URL", "postgres://user:password@"+address+"/test?sslmode=disable")
	pool, err := NewPostgresPool(context.Background())
	if pool != nil {
		pool.Close()
		t.Fatal("unreachable pool accepted")
	}
	if err == nil {
		t.Fatal("missing startup error")
	}
}
