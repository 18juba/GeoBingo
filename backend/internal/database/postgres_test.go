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
	config, err = postgresConfig("postgres://user:password@localhost/test?connect_timeout=7&statement_timeout=60000&lock_timeout=500")
	if err != nil {
		t.Fatal(err)
	}
	if config.ConnConfig.RuntimeParams["statement_timeout"] != "60000" || config.ConnConfig.RuntimeParams["lock_timeout"] != "500" || config.ConnConfig.ConnectTimeout.Seconds() != 7 {
		t.Fatal("URL overrides lost")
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
