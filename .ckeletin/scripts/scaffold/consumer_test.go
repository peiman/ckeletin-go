// ckeletin:keep-upstream-names — the generated project must retain upstream links.
package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWriteConsumerFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.MkdirAll("docs/adr", 0700))
	require.NoError(t, os.MkdirAll(".github/workflows", 0700))
	require.NoError(t, os.WriteFile("AGENTS.md", []byte("Acorn is a Go CLI scaffold.\nLocal instructions."), 0600))
	const adr = "- [ADR-100](100-plugin-architecture.md) - Plugin/Extension Architecture (Deferred)"
	require.NoError(t, os.WriteFile("docs/adr/README.md", []byte("# Decisions\n"+adr), 0600))

	require.NoError(t, writeConsumerFiles("Acorn"))
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		return string(data)
	}
	const upstream = "https://github.com/peiman/ckeletin-go"
	require.Contains(t, read("README.md"), "# Acorn\n")
	require.Contains(t, read("README.md"), upstream)
	require.Contains(t, read("docs/framework-updates.md"), upstream)
	require.Equal(t, "Acorn is a Go CLI application.\nLocal instructions.", read("AGENTS.md"))
	require.Equal(t, "# Decisions\nNo project decisions recorded yet.", read("docs/adr/README.md"))
	gate := read(".github/workflows/reusable-conformance.yml")
	require.Contains(t, gate, "workflow_call:")
	require.Contains(t, gate, "permissions: {}")
	require.NotContains(t, gate, "task conform")

	require.NoError(t, os.Remove("AGENTS.md"))
	require.ErrorIs(t, writeConsumerFiles("Acorn"), os.ErrNotExist)
}
