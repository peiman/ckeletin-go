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
	root := conformanceRoot(t)
	require.NoError(t, checkAudit(filepath.Join(root, ".ckeletin", "docs", "adr"), filepath.Join(root, "docs", "adr")))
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
	const gapList = "**Honor-system gaps**:\n- Review exempt files.\n"
	write("000-workflow.md", "# Workflow\n```md\n"+gapList+"```\n")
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
		{"blank title", strings.Replace(valid, "Workflow", " ", 1), "title"},
		{"unknown status", strings.Replace(valid, "Full", "Meta", 1), "status"},
		{"no mechanism", strings.Replace(valid, "task check", "—", 1), "mechanism"},
		{"full with gap", strings.Replace(valid, "Partial", "Full", 1), "Full"},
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
	write(policy, strings.Replace(valid, "Full | —", "Full | ", 1))
	require.NoError(t, checkAudit(dir))
	write(policy, strings.ReplaceAll(valid, "\n", "\r\n"))
	require.NoError(t, checkAudit(dir))

	write("000-workflow.md", "# Workflow\n"+gapList)
	require.ErrorContains(t, checkAudit(dir), "ADR-000 claims Full")
	write(policy, strings.Replace(valid, "Full | —", "Partial | Review exempt files", 1))
	require.NoError(t, checkAudit(dir))

	write("015-design.md", "# ADR-012: Wrong number")
	require.ErrorContains(t, checkAudit(dir), "015-design.md names ADR-012")
	write("015-design.md", "# ADR-015 — Design")
	require.NoError(t, checkAudit(dir))

	write("000-workflow.md", "# Workflow")
	write(policy, valid)
	project := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(project, "100-project.md"), []byte("# ADR-100: Project"), 0600))
	require.ErrorContains(t, checkAudit(dir, project), "ADR-100 missing")
	write(policy, valid+"| 100 | Project | Review | Honor system | Check adoption |\n")
	require.NoError(t, checkAudit(dir, project))
	require.ErrorContains(t, checkAudit(dir), "unknown ADR-100")

	write("015-another.md", "# Duplicate")
	require.ErrorContains(t, checkAudit(dir), "duplicate 015")
}

func TestEnforcementAuditPlaceholders(t *testing.T) {
	for _, token := range []string{"", "-", "–", "—", " ToDo ", "tBd", " n/a "} {
		require.ErrorContains(t, checkAuditFields(token, "Partial", "Review callers"), "missing enforcement mechanism", "token %q", token)
		require.ErrorContains(t, checkAuditFields(token, "Full", "—"), "missing enforcement mechanism", "token %q", token)
		require.ErrorContains(t, checkAuditFields("task check", "Partial", token), "missing enforcement gap", "token %q", token)
		require.ErrorContains(t, checkAuditFields("*None*", "Honor system", token), "missing enforcement gap", "token %q", token)
	}
	require.NoError(t, checkAuditFields("*None*", "Honor system", "انسان باید هدف فرمان را بررسی کند."))
	require.NoError(t, checkAuditFields("task check", "Partial", "Granska TODO i exempel där kontrollen saknar kontext."))
	require.ErrorContains(t, checkAuditFields("task check", "Full", "TBD"), "Full enforcement")
}

type auditDecision struct {
	listed  bool
	hasGaps bool
}

// The upstream audit covers framework decisions and the reference project's own ADRs.
func checkAudit(dir string, project ...string) error {
	decisions := make(map[string]*auditDecision)
	for _, source := range append([]string{dir}, project...) {
		if err := collectDecisions(source, decisions); err != nil {
			return err
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "014-adr-enforcement-policy.md"))
	if err != nil {
		return err
	}
	if err := checkAuditRows(string(data), decisions); err != nil {
		return err
	}
	for id, decision := range decisions {
		if !decision.listed {
			return fmt.Errorf("ADR-%s missing from audit table", id)
		}
	}
	return nil
}

func collectDecisions(dir string, decisions map[string]*auditDecision) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	numbered := regexp.MustCompile("^([0-9]{3})-.*[.]md$")
	heading := regexp.MustCompile(`^# ADR-([0-9]+)\b`)
	for _, entry := range entries {
		match := numbered.FindStringSubmatch(entry.Name())
		if entry.IsDir() || match == nil {
			continue
		}
		id := match[1]
		if _, exists := decisions[id]; exists {
			return fmt.Errorf("duplicate %s in decisions", id)
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return err
		}
		if title := heading.FindSubmatch(data); title != nil && string(title[1]) != id {
			return fmt.Errorf("%s names ADR-%s", entry.Name(), title[1])
		}
		gaps := afterAuditLine(string(data), "**Honor-system gaps**:")
		decisions[id] = &auditDecision{hasGaps: strings.HasPrefix(gaps, "- ")}
	}
	return nil
}

// Ignore audit headings and gap lists in fenced examples.
func afterAuditLine(text, label string) string {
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
		} else if line == label {
			return strings.TrimSpace(rest)
		}
	}
	return ""
}

func checkAuditRows(text string, decisions map[string]*auditDecision) error {
	header, rest, _ := strings.Cut(afterAuditLine(text, "## Enforcement Audit"), "\n")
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
		decision, exists := decisions[id]
		if !exists {
			return fmt.Errorf("audit table lists unknown ADR-%s", id)
		}
		if decision.listed {
			return fmt.Errorf("duplicate %s in audit table", id)
		}
		if cells[2] == "" || cells[2] == "—" {
			return fmt.Errorf("ADR-%s: missing title", id)
		}
		if err := checkAuditFields(cells[3], cells[4], cells[5]); err != nil {
			return fmt.Errorf("ADR-%s: %w", id, err)
		}
		if cells[4] == "Full" && decision.hasGaps {
			return fmt.Errorf("ADR-%s claims Full enforcement but lists honor-system gaps", id)
		}
		decision.listed = true
	}
	return nil
}

// A placeholder cannot supply a required field. The relevance of prose
// and the feasibility of further automation are review decisions.
func missingAuditField(value string) bool {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "", "-", "–", "—", "TODO", "TBD", "N/A":
		return true
	}
	return false
}

func checkAuditFields(mechanism, status, gap string) error {
	if status != "Full" && status != "Partial" && status != "Honor system" {
		return fmt.Errorf("unknown enforcement status %q", status)
	}
	if missingAuditField(mechanism) || (status != "Honor system" && mechanism == "*None*") {
		return fmt.Errorf("missing enforcement mechanism")
	}
	if status == "Full" && gap != "" && gap != "—" {
		return fmt.Errorf("Full enforcement conflicts with the listed gap %q", gap)
	}
	if status != "Full" && missingAuditField(gap) {
		return fmt.Errorf("missing enforcement gap")
	}
	return nil
}
