package main

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
)

type MigrationManager struct {
	m *migrate.Migrate
}

func NewMigrationManager(dsn, migrationsPath string) (*MigrationManager, error) {
	absolutePath, err := filepath.Abs(migrationsPath)
	if err != nil {
		return nil, fmt.Errorf("erro ao resolver caminho das migrations: %w", err)
	}

	migrationsURL := (&url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(absolutePath),
	}).String()
	m, err := migrate.New(migrationsURL, dsn)
	if err != nil {
		return nil, fmt.Errorf("erro ao inicializar migrate: %w", err)
	}
	return &MigrationManager{m: m}, nil
}

func now() string {
	return time.Now().Format("02/01/2006 15:04:05")
}

func fmtDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}

func (mm *MigrationManager) Up() error {
	fmt.Printf("[%s] Executando up...\n", now())
	start := time.Now()

	err := mm.m.Up()
	elapsed := time.Since(start)

	if err == migrate.ErrNoChange {
		fmt.Printf("[%s] Nenhuma migration pendente.\n", now())
		return nil
	}
	if err != nil {
		return fmt.Errorf("erro ao executar up: %w", err)
	}

	version, _, _ := mm.m.Version()
	fmt.Printf("[%s] ✓ Up concluído em %s. Versão atual: %d\n", now(), fmtDuration(elapsed), version)
	return nil
}

func (mm *MigrationManager) Down(steps int) error {
	if steps <= 0 {
		fmt.Printf("[%s] Executando down (tudo)...\n", now())
	} else {
		fmt.Printf("[%s] Executando down (%d step(s))...\n", now(), steps)
	}
	start := time.Now()

	var err error
	if steps <= 0 {
		err = mm.m.Down()
	} else {
		err = mm.m.Steps(-steps)
	}
	elapsed := time.Since(start)

	if err == migrate.ErrNoChange {
		fmt.Printf("[%s] Nenhuma migration para reverter.\n", now())
		return nil
	}
	if err != nil {
		return fmt.Errorf("erro ao executar down: %w", err)
	}

	version, _, _ := mm.m.Version()
	fmt.Printf("[%s] ✓ Down concluído em %s. Versão atual: %d\n", now(), fmtDuration(elapsed), version)
	return nil
}

func (mm *MigrationManager) Status() error {
	version, dirty, err := mm.m.Version()
	if err == migrate.ErrNilVersion {
		fmt.Printf("[%s] Nenhuma migration aplicada\n", now())
		return nil
	}
	if err != nil {
		return fmt.Errorf("erro ao obter status: %w", err)
	}

	state := "limpo ✓"
	if dirty {
		state = "sujo ✗ (última migration incompleta — use 'force' para corrigir)"
	}

	fmt.Printf("[%s] Versão: %d | Estado: %s\n", now(), version, state)
	return nil
}

func (mm *MigrationManager) Version() error {
	version, dirty, err := mm.m.Version()
	if err == migrate.ErrNilVersion {
		fmt.Printf("[%s] Versão: nenhuma\n", now())
		return nil
	}
	if err != nil {
		return fmt.Errorf("erro ao obter versão: %w", err)
	}

	suffix := ""
	if dirty {
		suffix = " (sujo)"
	}
	fmt.Printf("[%s] Versão: %d%s\n", now(), version, suffix)
	return nil
}

func (mm *MigrationManager) Goto(targetVersion uint) error {
	fmt.Printf("[%s] Indo para versão %d...\n", now(), targetVersion)
	start := time.Now()

	err := mm.m.Migrate(targetVersion)
	elapsed := time.Since(start)

	if err == migrate.ErrNoChange {
		fmt.Printf("[%s] Já está na versão %d.\n", now(), targetVersion)
		return nil
	}
	if err != nil {
		return fmt.Errorf("erro ao ir para versão %d: %w", targetVersion, err)
	}

	fmt.Printf("[%s] ✓ Goto concluído em %s. Versão atual: %d\n", now(), fmtDuration(elapsed), targetVersion)
	return nil
}

func (mm *MigrationManager) Steps(steps int) error {
	fmt.Printf("[%s] Executando %d step(s)...\n", now(), steps)
	start := time.Now()

	err := mm.m.Steps(steps)
	elapsed := time.Since(start)

	if err == migrate.ErrNoChange {
		fmt.Printf("[%s] Nenhuma migration para executar.\n", now())
		return nil
	}
	if err != nil {
		return fmt.Errorf("erro ao executar %d steps: %w", steps, err)
	}

	version, _, _ := mm.m.Version()
	fmt.Printf("[%s] ✓ %d step(s) concluído(s) em %s. Versão atual: %d\n", now(), steps, fmtDuration(elapsed), version)
	return nil
}

func (mm *MigrationManager) Drop() error {
	fmt.Printf("[%s] Descartando todas as migrations...\n", now())
	start := time.Now()

	if err := mm.m.Drop(); err != nil {
		return fmt.Errorf("erro ao descartar migrations: %w", err)
	}

	fmt.Printf("[%s] ✓ Todas as migrations descartadas em %s\n", now(), fmtDuration(time.Since(start)))
	return nil
}

func (mm *MigrationManager) Force(version int) error {
	fmt.Printf("[%s] Forçando versão para %d...\n", now(), version)
	if err := mm.m.Force(version); err != nil {
		return fmt.Errorf("erro ao forçar versão %d: %w", version, err)
	}
	fmt.Printf("[%s] ✓ Versão forçada para %d\n", now(), version)
	return nil
}

func (mm *MigrationManager) Close() {
	if mm.m != nil {
		mm.m.Close()
	}
}

func loadDSN() (string, error) {
	if err := godotenv.Load(); err != nil {
		fmt.Fprintln(os.Stderr, "Aviso: .env não encontrado, usando variáveis de ambiente")
	}

	if dsn := strings.TrimSpace(os.Getenv("DATABASE_URL")); dsn != "" {
		return dsn, nil
	}

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	if host == "" || port == "" || user == "" || dbname == "" {
		return "", fmt.Errorf("variáveis de banco de dados incompletas")
	}
	query := url.Values{}
	query.Set("sslmode", "disable")
	dsnURL := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + dbname,
		RawQuery: query.Encode(),
	}
	return dsnURL.String(), nil
}

func getMigrationsPath() string {
	if p := os.Getenv("MIGRATIONS_PATH"); p != "" {
		return p
	}
	ex, err := os.Executable()
	if err == nil {
		p := filepath.Join(filepath.Dir(ex), "db", "migrations")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	cwd, _ := os.Getwd()
	return filepath.Join(cwd, "db", "migrations")
}

func printUsage() {
	fmt.Println("Uso: ./geobingo-migrate <comando> [argumento]")
	fmt.Println()
	fmt.Println("Comandos:")
	fmt.Println("  up                  Aplicar todas as migrations pendentes")
	fmt.Println("  down [steps|all]    Reverter 1 migration, N migrations ou todas")
	fmt.Println("  status              Mostrar versão e estado atual")
	fmt.Println("  version             Mostrar número da versão atual")
	fmt.Println("  goto <version>      Migrar para uma versão específica")
	fmt.Println("  steps <n>           N steps (positivo = up, negativo = down)")
	fmt.Println("  drop                Descartar todas as migrations")
	fmt.Println("  force <version>     Forçar versão sem executar migrations")
	fmt.Println("  help, ?             Exibir esta ajuda")
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Erro: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 {
		printUsage()
		return nil
	}

	cmd := os.Args[1]

	if cmd == "help" || cmd == "?" || cmd == "-h" || cmd == "--help" {
		printUsage()
		return nil
	}

	dsn, err := loadDSN()
	if err != nil {
		return fmt.Errorf("ao carregar DSN: %w", err)
	}

	mm, err := NewMigrationManager(dsn, getMigrationsPath())
	if err != nil {
		return fmt.Errorf("ao criar migration manager: %w", err)
	}
	defer mm.Close()

	switch cmd {
	case "up":
		if err := mm.Up(); err != nil {
			return err
		}
	case "down":
		steps := 1
		if len(os.Args) > 2 {
			if strings.EqualFold(os.Args[2], "all") {
				steps = 0
			} else {
				s, err := strconv.Atoi(os.Args[2])
				if err != nil || s <= 0 {
					return fmt.Errorf("steps deve ser um inteiro positivo ou 'all'")
				}
				steps = s
			}
		}
		if err := mm.Down(steps); err != nil {
			return err
		}
	case "status":
		if err := mm.Status(); err != nil {
			return err
		}
	case "version":
		if err := mm.Version(); err != nil {
			return err
		}
	case "goto":
		if len(os.Args) < 3 {
			return fmt.Errorf("uso: ./geobingo-migrate goto <version>")
		}
		v, err := strconv.ParseUint(os.Args[2], 10, 32)
		if err != nil {
			return fmt.Errorf("versão inválida: %w", err)
		}
		if err := mm.Goto(uint(v)); err != nil {
			return err
		}
	case "steps":
		if len(os.Args) < 3 {
			return fmt.Errorf("uso: ./geobingo-migrate steps <n>")
		}
		steps, err := strconv.Atoi(os.Args[2])
		if err != nil {
			return fmt.Errorf("número inválido: %w", err)
		}
		if err := mm.Steps(steps); err != nil {
			return err
		}
	case "drop":
		fmt.Fprint(os.Stderr, "⚠️  Descartar TODAS as migrations? Digite 'confirmar': ")
		var confirm string
		fmt.Scanln(&confirm)
		if confirm != "confirmar" {
			fmt.Println("Operação cancelada")
			return nil
		}
		if err := mm.Drop(); err != nil {
			return err
		}
	case "force":
		if len(os.Args) < 3 {
			return fmt.Errorf("uso: ./geobingo-migrate force <version>")
		}
		v, err := strconv.Atoi(os.Args[2])
		if err != nil {
			return fmt.Errorf("versão inválida: %w", err)
		}
		if err := mm.Force(v); err != nil {
			return err
		}
	default:
		fmt.Fprintf(os.Stderr, "Comando desconhecido: %s\n", cmd)
		printUsage()
		return fmt.Errorf("comando desconhecido: %s", cmd)
	}

	return nil
}
