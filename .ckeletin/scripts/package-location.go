//go:build ignore

// Run from the project root via validate-package-organization.sh.
package main

import (
	"errors"
	"fmt"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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

	public := make(map[string]bool)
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
			public[filepath.ToSlash(filepath.Dir(name))] = true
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
	if _, err := os.Stat("go.mod"); os.IsNotExist(err) || len(public) == 0 {
		return // Placement and direct imports also work in loose source trees.
	}
	// Keep the two graphs separate. Mutually exclusive files cannot form a path.
	for _, tags := range []string{"", "dev"} {
		if err := checkPrivatePaths(public, tags); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

// Ask Go which files are active and which packages belong to this module.
// Follow imports through framework helpers even though the placement walk
// deliberately skips hidden directories. Stop at other modules.
func checkPrivatePaths(public map[string]bool, tags string) error {
	// ./pkg/... would also inspect nested worktrees and exempt facades.
	// Skip directories with no active sources in this build. Let go list
	// diagnose other package errors instead of treating them as clean.
	context := build.Default
	if tags != "" {
		context.BuildTags = []string{tags}
	}
	var roots []string
	for _, dir := range slices.Sorted(maps.Keys(public)) {
		_, err := context.ImportDir(dir, 0)
		var excluded *build.NoGoError
		if !errors.As(err, &excluded) {
			roots = append(roots, "./"+dir)
		}
	}
	if len(roots) == 0 {
		return nil
	}
	const format = `{{if and .Module .Module.Main}}{{.Module.Path}} {{.ImportPath}} {{join .Imports " "}}{{end}}`
	args := []string{"list", "-deps", "-tags=" + tags, "-f", format}
	cmd := exec.Command("go", append(args, roots...)...)
	cmd.Env = append(os.Environ(), "GOWORK=off")
	data, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("cannot inspect public imports (tags=%q): %w: %s", tags, err, exit.Stderr)
		}
		return err
	}

	graph := make(map[string][]string)
	var queue [][]string
	seen := make(map[string]bool)
	for line := range strings.SplitSeq(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) < 2 {
			return fmt.Errorf("cannot inspect public imports: unexpected go list output %q", line)
		}
		prefix := fields[0] + "/"
		name := strings.TrimPrefix(fields[1], prefix)
		graph[name] = nil
		if public[name] {
			queue = append(queue, []string{name})
			seen[name] = true
		}
		for _, dep := range fields[2:] {
			if local, ok := strings.CutPrefix(dep, prefix); ok {
				graph[name] = append(graph[name], local)
			}
		}
	}
	if len(queue) == 0 {
		return fmt.Errorf("cannot inspect public imports: go list returned no public packages")
	}
	for len(queue) > 0 {
		chain := queue[0]
		queue = queue[1:]
		for _, dep := range graph[chain[len(chain)-1]] {
			if _, local := graph[dep]; !local || seen[dep] {
				continue
			}
			next := append(slices.Clone(chain), dep)
			if strings.Contains("/"+dep+"/", "/internal/") {
				return fmt.Errorf("public package reaches private code (tags=%q): %s", tags, strings.Join(next, " -> "))
			}
			seen[dep] = true
			queue = append(queue, next)
		}
	}
	return nil
}
