package conformance

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConsumerAcceptancePR(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(conformanceRoot(t), ".github", "workflows", "consumer.yml"))
	require.NoError(t, err)
	workflow := string(body)
	assert.Contains(t, workflow, "pull_request:")
	for _, runner := range []string{"windows-latest", "macos-latest", "ubuntu-latest"} {
		assert.Contains(t, workflow, runner)
	}
	assert.Contains(t, workflow, "needs: native")
	assert.Contains(t, workflow, "needs.native.result != 'success'")
	assert.Contains(t, workflow, "consumer: true")
	// The patch rehearsal runs the full reference gate, including TEST-003.
	tools, acceptance := strings.Index(workflow, "pipx install semgrep=="), strings.Index(workflow, "uses: peiman/ckeletin/.github/actions/consumer@")
	require.NotEqual(t, -1, tools)
	assert.Less(t, tools, acceptance)
	matrix, err := os.ReadFile(filepath.Join(conformanceRoot(t), ".github", "workflows", "reusable-test-matrix.yml"))
	require.NoError(t, err)
	assert.Contains(t, string(matrix), "TestFrameworkLocalDiff_")
	// Renaming a fixture must break a stale selector at compile time.
	for _, fixture := range []func(*testing.T){TestConformRequiresCurrentDeclarations, TestGeneratorRejectsInvalidProof} {
		name := runtime.FuncForPC(reflect.ValueOf(fixture).Pointer()).Name()
		name = name[strings.LastIndexByte(name, '.')+1:]
		assert.Contains(t, string(matrix), "-run '^"+name+"$'")
		assert.Contains(t, string(matrix), "^--- PASS: "+name+" ")
	}
	assert.Contains(t, string(matrix), "--- PASS: TestGeneratorRejectsInvalidProof/control ")
	assert.Contains(t, string(matrix), "^--- PASS: TestFrameworkLocalDiff_")
	assert.Contains(t, workflow, "ref: ${{ github.event.pull_request.head.sha || github.sha }}")
	assert.Contains(t, workflow, "persist-credentials: false")
	runner := regexp.MustCompile(`(?m)^ +- uses: (peiman/ckeletin/\.github/actions/consumer@[0-9a-f]{40})$`)
	pin := runner.FindStringSubmatch(workflow)
	require.Len(t, pin, 2)
	assert.Contains(t, string(matrix), pin[1])
	assert.Contains(t, string(matrix), "suite: native")
}
