// scripts/generate-config-schema.go
//
// Generates a JSON Schema from the config registry.
// This enables agents and tools to validate config.yaml files programmatically
// without reading Go source code.
//
// Usage: go run .ckeletin/scripts/generate-config-schema.go

//go:build ignore

package main

import (
	"fmt"
	"os"

	"github.com/peiman/ckeletin-go/.ckeletin/scripts/internal/configgen"
)

func main() {
	if err := configgen.Command("schema.go").Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
