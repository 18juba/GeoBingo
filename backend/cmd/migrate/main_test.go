package main

import (
	"net/url"
	"testing"
)

func TestLoadDSNEscapesSpecialCharactersInCredentials(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_HOST", "db.internal")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USER", "geo:user")
	t.Setenv("DB_PASSWORD", "p@ss/w#rd?100%")
	t.Setenv("DB_NAME", "geobingo_prod")

	dsn, err := loadDSN()
	if err != nil {
		t.Fatalf("loadDSN falhou: %v", err)
	}
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("DSN gerada é inválida (%q): %v", dsn, err)
	}
	if parsed.User.Username() != "geo:user" {
		t.Fatalf("usuário inesperado: %q", parsed.User.Username())
	}
	password, _ := parsed.User.Password()
	if password != "p@ss/w#rd?100%" {
		t.Fatalf("senha inesperada após escape: %q", password)
	}
	if parsed.Host != "db.internal:5432" || parsed.Path != "/geobingo_prod" || parsed.Query().Get("sslmode") != "disable" {
		t.Fatalf("componentes DSN inesperados: %s", dsn)
	}
}
