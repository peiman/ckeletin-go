package conformance

import (
	"os"
	"path/filepath"
	"regexp"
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
	matrix, err := os.ReadFile(filepath.Join(conformanceRoot(t), ".github", "workflows", "reusable-test-matrix.yml"))
	require.NoError(t, err)
	assert.Contains(t, string(matrix), "TestFrameworkLocalDiff_")
	assert.Contains(t, string(matrix), "TestConformRequiresEveryStatusMet")
	assert.Contains(t, workflow, "ref: ${{ github.event.pull_request.head.sha || github.sha }}")
	assert.Contains(t, workflow, "persist-credentials: false")
	runner := regexp.MustCompile(`(?m)^ +- uses: (peiman/ckeletin/\.github/actions/consumer@[0-9a-f]{40})$`)
	pin := runner.FindStringSubmatch(workflow)
	require.Len(t, pin, 2)
	assert.Contains(t, string(matrix), pin[1])
	assert.Contains(t, string(matrix), "suite: native")
}
