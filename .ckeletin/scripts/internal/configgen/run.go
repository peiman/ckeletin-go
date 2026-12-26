// Package configgen selects the registration sources for the Go generators.
package configgen

import (
	"os"
	"os/exec"
)

// Command preserves the single-file entry points used by installed updaters.
// Only a missing package is optional. Never retry a failed import without it.
func Command(generator string) *exec.Cmd {
	const dir = ".ckeletin/scripts/configgen/"
	args := []string{"run", dir + generator}
	if _, err := os.Lstat("internal/config/commands"); !os.IsNotExist(err) {
		args = append(args, dir+"project.go")
	}
	cmd := exec.Command("go", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd
}
