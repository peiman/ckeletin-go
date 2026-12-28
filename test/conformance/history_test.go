package conformance

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

func TestPublishedDeclarations(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(conformanceRoot(t), "conformance-report.json"))
	require.NoError(t, err)
	var data struct {
		Scope        string         `json:"scope"`
		Digest       string         `json:"spec_sha256"`
		Summary      map[string]any `json:"summary"`
		Requirements map[string]struct {
			Status string `json:"status"`
		} `json:"requirements"`
	}
	require.NoError(t, json.Unmarshal(b, &data))
	require.Equal(t, "declarations", data.Scope)
	require.Regexp(t, "^[0-9a-f]{64}$", data.Digest)
	require.NotContains(t, data.Summary, "passed")
	require.NotEmpty(t, data.Requirements)
	require.EqualValues(t, len(data.Requirements), data.Summary["declared"])
	for id, row := range data.Requirements {
		require.Equal(t, "declared", row.Status, id)
	}
}

func checkChangelog(root string) error {
	body, err := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if err != nil {
		return err
	}
	if !utf8.Valid(body) {
		return errors.New("CHANGELOG.md is not valid UTF-8")
	}
	return validateHistory(string(body))
}

func TestChangelogContract(t *testing.T) {
	require.NoError(t, checkChangelog(conformanceRoot(t)))
}

func TestChangelogRequiresRoot(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "CHANGELOG.md")
	valid, err := os.ReadFile(filepath.Join(conformanceRoot(t), "CHANGELOG.md"))
	require.NoError(t, err)
	require.NoError(t, os.Mkdir(filepath.Join(root, "docs"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(root, "docs", "CHANGELOG.md"), valid, 0o600))
	require.ErrorIs(t, checkChangelog(root), os.ErrNotExist)
	require.NoError(t, os.WriteFile(path, []byte("  "), 0o600))
	require.Error(t, checkChangelog(root))
	require.NoError(t, os.WriteFile(path, append(valid, 0xff), 0o600))
	require.ErrorContains(t, checkChangelog(root), "UTF-8")
	require.NoError(t, os.WriteFile(path, valid, 0o600))
	require.NoError(t, checkChangelog(root))
}

func TestChangelogRejectsInvalidHistory(t *testing.T) {
	fixture := `Keep a Changelog and Semantic Versioning
## [Unreleased]
## [1.1.0] - 2024-02-29
### Fixed
## [1.0.0] - 2024-01-01
### Added
[Unreleased]: https://example.com/compare/v1.1.0...HEAD
[1.1.0]: https://example.com/compare/v1.0.0...v1.1.0
[1.0.0]: https://example.com/releases/tag/v1.0.0
`
	require.NoError(t, validateHistory(fixture))
	for _, tc := range []struct{ from, to string }{
		{"2024-02-29", "2024-02-30"}, {"2024-02-29", "29/02/2024"}, {"2024-01-01", "2025-01-01"},
		{"## [Unreleased]", ""}, {"## [Unreleased]", "## [Unreleased]\n## [Unreleased]"},
		{"...v1.1.0", "...v1.0.0"}, {"[1.1.0]:", "[2.0.0]:"}, {"### Added", "### Miscellaneous"},
		{"Semantic Versioning", "versions"}, {"## [Unreleased]\n## [1.1.0] - 2024-02-29", "## [1.1.0] - 2024-02-29\n## [Unreleased]"},
	} {
		require.Error(t, validateHistory(strings.Replace(fixture, tc.from, tc.to, 1)), tc.to)
	}
}

// validateHistory checks release headings and their relationships. Human
// review of the prose is a separate, revision-specific decision.
func validateHistory(body string) error {
	if !strings.Contains(body, "Keep a Changelog") || !strings.Contains(body, "Semantic Versioning") {
		return errors.New("missing changelog format or versioning policy")
	}
	version := regexp.MustCompile(`^## \[([0-9]+\.[0-9]+\.[0-9]+)\] - ([0-9]{4}-[0-9]{2}-[0-9]{2})$`)
	link := regexp.MustCompile(`^\[([^]]+)\]: (https?://\S+)$`)
	category := regexp.MustCompile(`^### (Added|Changed|Deprecated|Removed|Fixed|Security)$`)
	var releases []string
	var last time.Time
	links := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if m := link.FindStringSubmatch(line); m != nil {
			if links[m[1]] != "" {
				return fmt.Errorf("duplicate reference %s", m[1])
			}
			links[m[1]] = m[2]
		}
		if strings.HasPrefix(line, "### ") && !category.MatchString(line) {
			return fmt.Errorf("unknown change category %s", line)
		}
		if !strings.HasPrefix(line, "## ") {
			continue
		}
		if len(releases) == 0 && line == "## [Unreleased]" {
			releases = append(releases, "Unreleased")
			continue
		}
		m := version.FindStringSubmatch(line)
		if len(releases) == 0 || m == nil {
			return fmt.Errorf("expected a single leading Unreleased heading and dated releases, got %s", line)
		}
		d, err := time.Parse(time.DateOnly, m[2])
		if err != nil || (!last.IsZero() && d.After(last)) {
			return fmt.Errorf("invalid or out-of-order date at %s", line)
		}
		releases = append(releases, m[1])
		last = d
	}
	if len(releases) == 0 {
		return errors.New("missing Unreleased heading")
	}
	for i, name := range releases {
		if links[name] == "" {
			return fmt.Errorf("missing link for %s", name)
		}
		if i+1 < len(releases) {
			target := "v" + name
			if i == 0 {
				target = "HEAD"
			}
			if !strings.HasSuffix(links[name], "/compare/v"+releases[i+1]+"..."+target) {
				return fmt.Errorf("incorrect comparison for %s", name)
			}
		}
	}
	return nil
}
