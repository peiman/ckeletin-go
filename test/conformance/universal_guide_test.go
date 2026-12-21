package conformance

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

func hasUniversalGuide(root string) bool {
	text, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	return err == nil && utf8.Valid(text) && len(bytes.TrimSpace(text)) != 0
}

func TestUniversalGuide(t *testing.T) {
	require.True(t, hasUniversalGuide(conformanceRoot(t)), "AGENT-001: expected a readable, nonblank AGENTS.md")
}

// Run the actual check without renaming the working copy's AGENTS.md.
func TestViolation_AGENT001_MissingOrBlankGuide(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "test", "conformance")
	require.NoError(t, os.MkdirAll(dir, 0700))
	binary, err := os.Executable()
	require.NoError(t, err)
	for _, tc := range []struct {
		name, content string
		valid         bool
	}{
		{"missing", "", false},
		{"present", "## Usage\nRun task check.", true},
		{"empty", "", false},
		{"spaces", " \t\r\n", false},
		{"unicode", "\u00a0\u2003", false},
		{"restored", "Start here.", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name != "missing" {
				require.NoError(t, os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(tc.content), 0600))
			}
			cmd := exec.Command(binary, "-test.run=^TestUniversalGuide$", "-test.v")
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			require.Contains(t, string(out), "RUN   TestUniversalGuide")
			if tc.valid {
				require.NoError(t, err, "%s", out)
				return
			}
			require.Error(t, err)
			require.Contains(t, string(out), "AGENT-001")
			require.Contains(t, string(out), "AGENTS.md")
		})
	}
}
