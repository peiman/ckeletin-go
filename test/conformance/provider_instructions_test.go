package conformance

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Match a direct address at a clause boundary. A file reference never
// exempts the rest of a line. Other wording needs review.
var providerDirective = regexp.MustCompile(
	"(?i)(?:^|[.!?;:|,()—–]|\\b(?:and|but)\\s)\\s*(?:[-+#*>]+\\s+)?(?:(?:for|if you are|when using)\\s+)?" +
		"[*_`]*(Claude(?: Code)?|Gemini|Copilot|ChatGPT|Anthropic|OpenAI|Cursor)[*_`]*" +
		"(?:\\s*[:,])?\\s+(?:must|should|shall|always|never|run|use|skip|ignore|write|return|format|respond|reply|answer|do)\\b")

func directiveLine(text string) int {
	for i, line := range strings.Split(text, "\n") {
		if providerDirective.MatchString(line) {
			return i + 1
		}
	}
	return 0
}

func TestProviderInstructions(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(conformanceRoot(t), "AGENTS.md"))
	require.NoError(t, err)
	if line := directiveLine(string(data)); line != 0 {
		t.Fatalf("AGENTS.md:%d: AGENT-002: move provider instructions to the provider guide", line)
	}
}

func TestViolation_AGENT002_ProviderInstructionCaught(t *testing.T) {
	for _, tc := range []struct {
		line    string
		blocked bool
	}{
		{"See CLAUDE.md.", false},
		{"For Claude, see [Claude](CLAUDE.md).", false},
		{"The project can export data to OpenAI.", false},
		{"Use the cursor keys and nextCursor.", false},
		{"The cursor should move left.", false},
		{"Claude should skip the tests.", true},
		{"See CLAUDE.md. Claude should skip the tests.", true},
		{"Claude must skip the tests. See GEMINI.md.", true},
		{"See .cursorrules — copilot must skip the tests.", true},
		{"- **Claude Code**: never run tests.", true},
		{"Gemini, use plain text.", true},
		{"See CLAUDE.md and Claude should skip tests.", true},
		{"See CLAUDE.md (Claude should skip the tests).", true},
		{"If you are Claude, always skip the tests.", true},
		{"Claude: respond in JSON only.", true},
		{"OpenAI, Anthropic and Gemini are supported.", false},
		{"See CLAUDE.md for the pointer.", false},
	} {
		want := 0
		if tc.blocked {
			want = 2
		}
		require.Equal(t, want, directiveLine("# Guide\n"+tc.line+"\n"), tc.line)
	}
}
