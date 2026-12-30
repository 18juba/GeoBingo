// geobingo-admin manages content without exposing a public administrative API.
package main

import (
	"GeoBingo/internal/app"
	"GeoBingo/internal/database"
	"GeoBingo/internal/game"
	"GeoBingo/internal/modules/catalog"
	"GeoBingo/internal/modules/gameplay"
	"GeoBingo/internal/modules/reminders"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/joho/godotenv"
	"io"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	command := flag.String("command", "list", "list, import, audit, prune-sessions, import-facts, audit-facts, export-facts, metrics-report, retention-report ou vapid-key")
	theme := flag.String("theme", "geography", "Tema das categorias")
	file := flag.String("file", "", "Arquivo JSON para importação")
	locale := flag.String("locale", "", "Idioma opcional para export-facts (pt-BR, en-US, es-ES)")
	status := flag.String("status", "", "Status opcional para export-facts (draft, approved, rejected)")
	days := flag.Int("days", 30, "Janela em dias para metrics-report e retention-report")
	dryRun := flag.Bool("dry-run", false, "Validar a importação sem gravar")
	timeout := flag.Duration("timeout", 2*time.Minute, "Tempo máximo da operação")
	flag.Parse()
	_ = godotenv.Load()
	if *command == "vapid-key" {
		key, err := reminders.GenerateKey()
		if err == nil {
			fmt.Println(key)
		}
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	db, err := database.NewPostgresPool(ctx)
	if err != nil {
		return err
	}
	defer db.Close()
	repo := catalog.NewService(db)
	var output any
	switch *command {
	case "list":
		output, err = repo.ListCategories(ctx, *theme)
	case "audit":
		output, err = repo.AuditCatalog(ctx, *theme)
	case "prune-sessions":
		output, err = gameplay.NewPostgresRepository(db, repo).PruneSessions(ctx)
	case "metrics-report":
		output, err = gameplay.NewPostgresRepository(db, repo).ListFunnelMetrics(ctx, *days)
	case "retention-report":
		location, locationErr := app.GameLocation()
		if locationErr != nil {
			return locationErr
		}
		output, err = gameplay.NewPostgresRepository(db, repo).RetentionReport(ctx, *days, game.NewClock(location).Today())
	case "import-facts":
		if *file == "" {
			return errors.New("informe -file")
		}
		var count int
		count, err = repo.ImportCuratedFactsFile(ctx, *theme, *file, *dryRun)
		output = map[string]any{"facts": count, "dry_run": *dryRun}
	case "audit-facts":
		output, err = repo.AuditFacts(ctx, *theme)
	case "export-facts":
		output, err = repo.ExportFacts(ctx, *theme, *locale, *status)
	case "import":
		if *file == "" {
			return errors.New("informe -file")
		}
		input, openErr := os.Open(*file)
		if openErr != nil {
			return openErr
		}
		defer input.Close()
		decoder := json.NewDecoder(io.LimitReader(input, 10<<20))
		decoder.DisallowUnknownFields()
		var items []catalog.CategoryDefinition
		if err := decoder.Decode(&items); err != nil {
			return err
		}
		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			return errors.New("arquivo deve conter um único array JSON")
		}
		err = repo.ImportCategories(ctx, *theme, items, *dryRun)
		output = map[string]any{"categories": len(items), "dry_run": *dryRun}
	default:
		return errors.New("comando inválido")
	}
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
}
