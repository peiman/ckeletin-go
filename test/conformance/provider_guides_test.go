package conformance

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProviderGuides(t *testing.T) {
	require.FileExists(t, filepath.Join(conformanceRoot(t), "CLAUDE.md"))
	require.Empty(t, providerViolations(t, conformanceRoot(t)), "AGENT-003: invalid AGENTS.md pointer")
}

func TestViolation_AGENT003_BrokenProviderPointer(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(root, name), []byte(text), 0600))
	}
	write("AGENTS.md", "# Project")
	require.Empty(t, providerViolations(t, root))
	for _, tc := range []struct {
		text  string
		valid bool
	}{
		{"[AGENTS.md](https://example.org/project/AGENTS.md)", true},
		{"@AGENTS.md\n\n```\n[AGENTS.md](retired.md)\n```", true},
		{"[Guide](AGENTS.md)\n<!-- [AGENTS.md](retired.md) -->", true},
		{"[Guide](./AGENTS.md#commands)", true},
		{"[AGENTS.md](old.md)", false},
		{"@AGENTS.md\n[AGENTS.md](old.md)", false},
		{"[AGENTS.md][x]\n\n[x]: old.md", false},
		{"[Guide][x]\n\n[x]: <AGENTS.md> \"Guide\"", true},
		{"See the project guide", false},
		{"@AGENTS.md", true},
	} {
		write("CLAUDE.md", tc.text)
		require.Equal(t, tc.valid, len(providerViolations(t, root)) == 0, tc.text)
	}
	require.NoError(t, os.Mkdir(filepath.Join(root, ".github"), 0700))
	const nested = ".github/copilot-instructions.md"
	write(nested, "[AGENTS.md](AGENTS.md)")
	require.Equal(t, []string{nested}, providerViolations(t, root))
	write(nested, "[Guide](../AGENTS.md)")
	require.Empty(t, providerViolations(t, root))
	require.NoError(t, os.Remove(filepath.Join(root, "AGENTS.md")))
	require.NotEmpty(t, providerViolations(t, root))
}

// Check the direct links, reference links and imports used by provider files.
// Leave other ways of citing the guide and the quality of the prose to review.
var (
	guideExample    = regexp.MustCompile(`(?s)<!--.*?-->|\x60{3}.*?\x60{3}|~~~.*?~~~`)
	guideDefinition = regexp.MustCompile(`(?m)^ {0,3}\[([^\]\n]+)\]:[ \t]*<?([^>\s]+)`)
	guideLink       = regexp.MustCompile(`(?m)\[([^\]\n]*)\](?:\([ \t]*<?([^>\s)]*)|\[([^\]\n]*)\])|^\s*@([^\s]+)`)
)

func brokenGuidePointer(text, expected string) bool {
	if !strings.Contains(text, "AGENTS.md") {
		return true
	}
	text = guideExample.ReplaceAllString(text, "")
	refs := map[string]string{}
	for _, def := range guideDefinition.FindAllStringSubmatch(text, -1) {
		key := strings.ToLower(def[1])
		if _, ok := refs[key]; !ok {
			refs[key] = def[2]
		}
	}
	for _, link := range guideLink.FindAllStringSubmatch(text, -1) {
		label, target := link[1], link[2]
		switch {
		case link[4] != "":
			target = link[4]
		case strings.HasSuffix(link[0], "]"):
			id := link[3]
			if id == "" {
				id = label
			}
			target = refs[strings.ToLower(id)]
		}
		file, _, _ := strings.Cut(target, "#")
		if strings.Contains(file, "://") || strings.HasPrefix(file, "//") {
			continue
		}
		if strings.Trim(label, "`") == "AGENTS.md" || filepath.Base(file) == "AGENTS.md" {
			if strings.TrimPrefix(file, "./") != expected {
				return true
			}
		}
	}
	return false
}

func providerViolations(t *testing.T, root string) []string {
	t.Helper()
	guide, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil || len(bytes.TrimSpace(guide)) == 0 {
		return []string{"AGENTS.md"}
	}
	var failures []string
	for _, name := range []string{"CLAUDE.md", "GEMINI.md", ".cursorrules", ".github/copilot-instructions.md"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if os.IsNotExist(err) {
			continue
		}
		require.NoError(t, err)
		expected := "AGENTS.md"
		if strings.HasPrefix(name, ".github/") {
			expected = "../AGENTS.md"
		}
		if brokenGuidePointer(string(data), expected) {
			failures = append(failures, name)
		}
	}
	return failures
}
