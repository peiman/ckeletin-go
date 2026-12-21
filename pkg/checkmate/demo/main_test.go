package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Redirect to a file so the demo can emit more than a pipe buffer.
func TestPlainTextShowcase(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	path := filepath.Join(t.TempDir(), "showcase")
	out, err := os.Create(path)
	require.NoError(t, err)
	saved := os.Stdout
	func() {
		defer func() { os.Stdout = saved }()
		os.Stdout = out
		main()
	}()
	require.NoError(t, out.Close())
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	// Ignore padding, but preserve each row's label, bar and value together.
	rows := strings.Split(string(data), "\n")
	for i, row := range rows {
		rows[i] = strings.Join(strings.Fields(row), " ")
	}
	for _, bar := range []struct {
		label           string
		filled, percent int
	}{
		{"Build", 20, 100}, {"Test", 15, 75}, {"Deploy", 9, 45}, {"Verify", 4, 20},
	} {
		cells := strings.Repeat("█", bar.filled) + strings.Repeat("░", 20-bar.filled)
		require.Contains(t, rows, fmt.Sprintf("%s %s %d%%", bar.label, cells, bar.percent))
	}
	require.Contains(t, rows, "bubbles v0.18.0 ↑ Update")
	require.Contains(t, rows, "lipgloss v0.10.0 ✓ Latest")
	require.Contains(t, rows, "✗ Build binary")
	require.Contains(t, rows, "→ Deploy")
	require.Contains(t, string(data), "Tests passed (156/156)")
}
