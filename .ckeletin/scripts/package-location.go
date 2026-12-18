//go:build ignore

// Run from the project root via validate-package-organization.sh.
package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile(".package-organization-allow")
	if err != nil && !os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var exceptions []string
	for _, line := range strings.Split(string(data), "\n") {
		prefix := strings.TrimSpace(line)
		if prefix != "" && !strings.HasPrefix(prefix, "#") {
			exceptions = append(exceptions, strings.TrimSuffix(prefix, "/")+"/")
		}
	}

	failed := false
	err = filepath.WalkDir(".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if name != "." && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "vendor") {
				return filepath.SkipDir
			}
			if name != "." {
				for _, marker := range []string{".git", "go.mod"} {
					_, err := os.Lstat(filepath.Join(name, marker))
					if err == nil {
						return filepath.SkipDir
					}
					if !os.IsNotExist(err) {
						return err
					}
				}
			}
			return nil
		}
		if filepath.Ext(name) != ".go" || name == "main.go" || name == "main_test.go" {
			return nil
		}
		path := filepath.ToSlash(name)
		top, _, _ := strings.Cut(path, "/")
		switch top {
		case "cmd", "internal", "scripts", "test", "testdata":
			return nil
		case "pkg":
			if strings.HasSuffix(path, "_test.go") {
				return nil
			}
			for _, prefix := range exceptions {
				if strings.HasPrefix(path, prefix) {
					return nil
				}
			}
			// Parse all build variants. Comments and string literals are not imports.
			file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, imp := range file.Imports {
				dep, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					return fmt.Errorf("%s: %w", path, err)
				}
				if strings.Contains("/"+dep+"/", "/internal/") {
					fmt.Printf("%s: public package imports private %s\n", path, dep)
					failed = true
				}
			}
		default:
			fmt.Printf("%s: outside designated Go directories\n", path)
			failed = true
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if failed {
		os.Exit(1)
	}
}
