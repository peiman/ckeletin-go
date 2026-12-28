package conformance

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnforcementAudit(t *testing.T) {
	require.NoError(t, checkAudit(filepath.Join(conformanceRoot(t), ".ckeletin", "docs", "adr")))
}

func TestEnforcementAuditInventory(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0600))
	}
	const policy = "014-adr-enforcement-policy.md"
	const intro = "# Policy\n\nKeep an enforcement audit table documenting gaps and partial checks.\n\n"
	const header = "## Enforcement Audit\n\n| ADR | Title | Enforcement | Status | Gap |\n|-----|-------|-------------|--------|-----|\n"
	const first = "| 000 | Workflow | task check | Full | — |\n"
	const rule = "| 014 | Audit | inventory check | Partial | Accuracy needs review |\n"
	const manual = "| 015 | Design | *None* | Honor system | Human judgment |\n"
	const valid = intro + header + first + rule + manual
	write("000-workflow.md", "# Workflow")
	write("015-design.md", "# Design")
	write("ARCHITECTURE.md", "# Index")
	write(policy, valid)
	require.NoError(t, checkAudit(dir))
	for _, tc := range []struct{ name, text, problem string }{
		{"prose only", intro, "audit table"},
		{"example only", "```md\n" + valid + "```\n", "audit table"},
		{"missing column", strings.Replace(valid, " | Gap", "", 1), "audit table"},
		{"broken row", strings.Replace(valid, " | Full", "", 1), "audit table"},
		{"missing row", intro + header + first + rule, "015"},
		{"same count", intro + header + first + rule + first, "duplicate 000"},
		{"stale row", valid + strings.Replace(first, "000", "099", 1), "099"},
		{"unknown status", strings.Replace(valid, "Full", "Meta", 1), "status"},
		{"no mechanism", strings.Replace(valid, "task check", "—", 1), "mechanism"},
		{"partial gap", strings.Replace(valid, "Accuracy needs review", "—", 1), "gap"},
		{"manual gap", strings.Replace(valid, "Human judgment", " ", 1), "gap"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			write(policy, tc.text)
			require.ErrorContains(t, checkAudit(dir), tc.problem)
		})
	}
	write(policy, valid)
	require.NoError(t, checkAudit(dir))
	write(policy, strings.ReplaceAll(valid, "\n", "\r\n"))
	require.NoError(t, checkAudit(dir))
	write("015-another.md", "# Duplicate")
	require.ErrorContains(t, checkAudit(dir), "duplicate 015")
}

// Compare framework files with ADR-014 by ID. The project owns its separate 100+ series.
func checkAudit(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	numbered := regexp.MustCompile("^([0-9]{3})-.*[.]md$")
	seen := make(map[string]bool)
	for _, entry := range entries {
		match := numbered.FindStringSubmatch(entry.Name())
		if entry.IsDir() || match == nil {
			continue
		}
		id := match[1]
		if _, exists := seen[id]; exists {
			return fmt.Errorf("duplicate %s in framework decisions", id)
		}
		seen[id] = false
	}
	data, err := os.ReadFile(filepath.Join(dir, "014-adr-enforcement-policy.md"))
	if err != nil {
		return err
	}
	if err := checkAuditRows(string(data), seen); err != nil {
		return err
	}
	for id, listed := range seen {
		if !listed {
			return fmt.Errorf("ADR-%s missing from audit table", id)
		}
	}
	return nil
}

// ADR-014 uses a single five-column table. Ignore headings in fenced examples.
func auditSection(text string) string {
	fence := ""
	for line, rest, more := strings.Cut(text, "\n"); more; line, rest, more = strings.Cut(rest, "\n") {
		line = strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(line, fence) && strings.Trim(line, fence) == "" {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			fence = line[:len(line)-len(strings.TrimLeft(line, line[:1]))]
		} else if line == "## Enforcement Audit" {
			return strings.TrimSpace(rest)
		}
	}
	return ""
}

func checkAuditRows(text string, seen map[string]bool) error {
	header, rest, _ := strings.Cut(auditSection(text), "\n")
	divider, rows, _ := strings.Cut(rest, "\n")
	columns := strings.Join(strings.Fields(header), "")
	separator := regexp.MustCompile(`^(\|\s*:?-+:?\s*){5}\|$`)
	if columns != "|ADR|Title|Enforcement|Status|Gap|" || !separator.MatchString(strings.TrimSpace(divider)) {
		return fmt.Errorf("missing ADR-014 enforcement audit table")
	}
	for line := range strings.SplitSeq(rows, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			break
		}
		cells := strings.Split(line, "|")
		if len(cells) != 7 || cells[6] != "" {
			return fmt.Errorf("invalid audit table row %q", line)
		}
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		id := cells[1]
		listed, exists := seen[id]
		if !exists {
			return fmt.Errorf("audit table lists unknown ADR-%s", id)
		}
		if listed {
			return fmt.Errorf("duplicate %s in audit table", id)
		}
		if err := checkAuditFields(cells[3], cells[4], cells[5]); err != nil {
			return fmt.Errorf("ADR-%s: %w", id, err)
		}
		seen[id] = true
	}
	return nil
}

func checkAuditFields(mechanism, status, gap string) error {
	if status != "Full" && status != "Partial" && status != "Honor system" {
		return fmt.Errorf("unknown enforcement status %q", status)
	}
	if mechanism == "" || mechanism == "—" || (status != "Honor system" && mechanism == "*None*") {
		return fmt.Errorf("missing enforcement mechanism")
	}
	if status != "Full" && (gap == "" || gap == "—") {
		return fmt.Errorf("missing enforcement gap")
	}
	return nil
}
