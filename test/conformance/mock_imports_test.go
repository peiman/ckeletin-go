package conformance

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Semgrep skips test files by default. Parse imports even in platform-specific
// tests, without resolving their dependencies or relying on a particular alias.
func TestMockImports(t *testing.T) {
	root := conformanceRoot(t)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", "vendor", "testdata", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, "_test.go") || entry.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			module, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if mockImport(module) {
				t.Errorf("%s: TEST-003 mock import %s", fset.Position(spec.Pos()), module)
			}
		}
		return nil
	})
	require.NoError(t, err)
}

func mockImport(module string) bool {
	switch module {
	case "go.uber.org/mock/gomock", "github.com/golang/mock/gomock", "github.com/stretchr/testify/mock", "github.com/vektra/mockery":
		return true
	}
	return strings.HasPrefix(module, "github.com/vektra/mockery/")
}

func TestMockImportNames(t *testing.T) {
	for _, tc := range mockImportCases {
		require.Equal(t, tc.forbidden, mockImport(tc.module), tc.module)
	}
}

var mockImportCases = []struct {
	path, module string
	forbidden    bool
}{
	{"cmd/mock_test.go", "go.uber.org/mock/gomock", true},
	{"internal/legacy_test.go", "github.com/golang/mock/gomock", true},
	{"test/conformance/mock_test.go", "github.com/stretchr/testify/mock", true},
	{"pkg/generator_test.go", "github.com/vektra/mockery/v2/pkg", true},
	{"root_test.go", "github.com/vektra/mockery", true},
	{"allowed_test.go", "github.com/stretchr/testify/assert", false},
	{"similar_test.go", "github.com/vektra/mockerytools", false},
}
