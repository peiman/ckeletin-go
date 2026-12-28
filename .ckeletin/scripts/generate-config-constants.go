// scripts/generate-config-constants.go
//
// Code generator that creates type-safe constants for all configuration keys.
// This prevents typos and provides compile-time safety when referencing config keys.
//
// Usage: go run .ckeletin/scripts/generate-config-constants.go

//go:build ignore

package main

import (
	"fmt"
	"os"

	"github.com/peiman/ckeletin-go/.ckeletin/scripts/internal/configgen"
)

// CKELETIN_CONSTANTS_OUT is inherited by the generator for read-only checks.
func main() {
	if err := configgen.Command("constants.go").Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
