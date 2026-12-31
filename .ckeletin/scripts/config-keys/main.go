// Command config-keys rejects direct literal keys at the command helper boundary.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"strings"
)

func check(root fs.FS) error {
	files, err := fs.ReadDir(root, "cmd")
	if err != nil {
		return err
	}
	for _, file := range files {
		name := file.Name()
		if file.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") ||
			strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			continue
		}
		path := "cmd/" + name
		src, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		if err := checkFile(path, src); err != nil {
			return err
		}
	}
	return nil
}

func checkFile(path string, src []byte) error {
	fset := token.NewFileSet()
	tree, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	for node := range ast.Preorder(tree) {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) != 3 {
			continue
		}
		// T only occurs in the result. The generic helper requires an explicit type.
		fn, ok := ast.Unparen(call.Fun).(*ast.IndexExpr)
		if !ok {
			continue
		}
		id, ok := ast.Unparen(fn.X).(*ast.Ident)
		if !ok || id.Name != "getConfigValueWithFlags" {
			continue
		}
		if lit, ok := ast.Unparen(call.Args[2]).(*ast.BasicLit); ok && lit.Kind == token.STRING {
			return fmt.Errorf("%s: use a generated config.Key constant for getConfigValueWithFlags (ADR-005)", fset.PositionFor(lit.Pos(), false))
		}
	}
	return nil
}

func main() {
	if err := check(os.DirFS(".")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
