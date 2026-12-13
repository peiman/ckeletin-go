package conformance

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConsumerAcceptancePR(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(conformanceRoot(t), ".github", "workflows", "consumer.yml"))
	require.NoError(t, err)
	workflow := string(body)
	assert.Contains(t, workflow, "pull_request:")
	assert.Contains(t, workflow, "ref: ${{ github.event.pull_request.head.sha || github.sha }}")
	assert.Contains(t, workflow, "persist-credentials: false")
	assert.Regexp(t, `(?m)^ +- uses: peiman/ckeletin/\.github/actions/consumer@[0-9a-f]{40}$`, workflow)
}
