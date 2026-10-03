// geobingo-admin manages content without exposing a public administrative API.
package main

import (
	"GeoBingo/internal/database"
	"GeoBingo/internal/repository"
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
	command := flag.String("command", "list", "list, import, audit ou prune-sessions")
	theme := flag.String("theme", "geography", "Tema das categorias")
	file := flag.String("file", "", "Arquivo JSON para importação")
	dryRun := flag.Bool("dry-run", false, "Validar a importação sem gravar")
	timeout := flag.Duration("timeout", 2*time.Minute, "Tempo máximo da operação")
	flag.Parse()
	_ = godotenv.Load()
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	db, err := database.NewPostgresPool(ctx)
	if err != nil {
		return err
	}
	defer db.Close()
	repo := repository.NewGameRepository(db)
	var output any
	switch *command {
	case "list":
		output, err = repo.ListCategories(ctx, *theme)
	case "audit":
		output, err = repo.AuditCatalog(ctx, *theme)
	case "prune-sessions":
		output, err = repo.PruneSessions(ctx)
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
		var items []repository.CategoryDefinition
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
