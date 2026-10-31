package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Module collaboration belongs in app, using interfaces owned by the consumer.
// A direct import of another module's implementation would bypass that boundary.
func TestModuleBoundaries(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel := filepath.ToSlash(path)
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		owner := ""
		if strings.HasPrefix(rel, "modules/") {
			owner = strings.Split(rel, "/")[1]
		}
		for _, imported := range file.Imports {
			dependency, err := strconv.Unquote(imported.Path.Value)
			if err != nil {
				return err
			}
			if strings.HasPrefix(dependency, "GeoBingo/internal/repository") || strings.HasPrefix(dependency, "GeoBingo/internal/service") {
				t.Errorf("%s: obsolete application-wide layer %s", rel, dependency)
			}
			const modulePrefix = "GeoBingo/internal/modules/"
			if owner != "" && strings.HasPrefix(dependency, modulePrefix) {
				other := strings.Split(strings.TrimPrefix(dependency, modulePrefix), "/")[0]
				if other != owner {
					t.Errorf("%s: module %s imports module %s; inject a consumer interface in app", rel, owner, other)
				}
			}
			first := strings.Split(rel, "/")[0]
			if first == "engine" || first == "models" || first == "game" {
				if strings.HasPrefix(dependency, "GeoBingo/internal/") && dependency != "GeoBingo/internal/engine" && dependency != "GeoBingo/internal/models" && dependency != "GeoBingo/internal/game" {
					t.Errorf("%s: shared game values depend on application/infrastructure %s", rel, dependency)
				}
			}
			if first == "database" || first == "cache" || first == "observability" {
				if strings.HasPrefix(dependency, modulePrefix) {
					t.Errorf("%s: infrastructure imports business module %s", rel, dependency)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
