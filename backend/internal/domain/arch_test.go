package domain_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInnerLayersDoNotImportFrameworksOrOuterLayers(t *testing.T) {
	forbidden := []string{
		"github.com/gin-gonic/gin",
		"github.com/jackc/pgx",
		"database/sql",
		"github.com/redis/go-redis",
		"github.com/rabbitmq/amqp091-go",
		"internal/delivery",
		"internal/repository",
		"internal/infrastructure",
		"internal/config",
	}

	innerDirs := []string{
		filepath.Join("..", "domain"),
		filepath.Join("..", "usecase"),
	}

	fset := token.NewFileSet()
	for _, dir := range innerDirs {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			file, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
			require.NoError(t, parseErr)

			for _, imp := range file.Imports {
				impPath := strings.Trim(imp.Path.Value, `"`)
				for _, bad := range forbidden {
					assert.NotContains(t, impPath, bad, "file %s must not import %s", path, bad)
				}
			}
			return nil
		})
		require.NoError(t, err)
	}
}
