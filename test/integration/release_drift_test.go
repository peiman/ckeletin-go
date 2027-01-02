package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// driftProjectRoot returns the absolute path to the project root (two levels up
// from test/integration). Named distinctly to avoid colliding with the
// scaffold-tagged helpers when both compile under `-tags scaffold`.
func driftProjectRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	require.NoError(t, err, "failed to resolve project root")
	return root
}

// driftRunGit runs a git command in dir and fails the test on error.
func driftRunGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := gitCmd(dir, args...)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "git %v failed.\nOutput:\n%s", args, string(out))
}

// driftScriptPath returns the absolute path to check-release-drift.sh.
func driftScriptPath(t *testing.T) string {
	t.Helper()
	p := filepath.Join(driftProjectRoot(t), ".ckeletin", "scripts", "check-release-drift.sh")
	require.FileExists(t, p, "release-drift script must exist")
	return p
}

// runDrift executes the release-drift script in dir and returns its combined
// output and exit code.
func runDrift(t *testing.T, dir string) (string, int) {
	t.Helper()
	cmd := exec.Command("bash", driftScriptPath(t))
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); ok {
		return string(out), ee.ExitCode()
	}
	require.NoError(t, err, "failed to run drift script.\nOutput:\n%s", string(out))
	return string(out), 0
}

// TestReleaseDrift_CleanFrameworkPasses guards against the framework's own
// release infrastructure regressing (e.g. reintroducing a deprecated GoReleaser
// property, a stale token name, or orphan tags). It must exit 0.
func TestReleaseDrift_CleanFrameworkPasses(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping release-drift integration test in short mode")
	}
	out, code := runDrift(t, driftProjectRoot(t))
	assert.Equal(t, 0, code, "framework release infrastructure should be clean.\nOutput:\n%s", out)
	assert.Contains(t, out, "No release-infrastructure drift detected")
}

// TestReleaseDrift_DetectsStaleConfig asserts the three deterministic drift
// signals (stale CI token, outdated cosign flags, orphan tag) are each flagged
// and the script exits non-zero. The GoReleaser config check is intentionally
// not asserted here: it requires a git remote (absent in this temp fixture) and
// is covered by TestReleaseDrift_CleanFrameworkPasses.
func TestReleaseDrift_DetectsStaleConfig(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping release-drift integration test in short mode")
	}
	dir := t.TempDir()

	// .goreleaser.yml carrying the OUTDATED cosign flags.
	goreleaser := "version: 2\n" +
		"signs:\n" +
		"  - cmd: cosign\n" +
		"    args:\n" +
		"      - \"--output-signature=${signature}\"\n" +
		"      - \"--output-certificate=${certificate}\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".goreleaser.yml"), []byte(goreleaser), 0o644))

	// A workflow with the stale CKELETIN_GITHUB_TOKEN secret name.
	wfDir := filepath.Join(dir, ".github", "workflows")
	require.NoError(t, os.MkdirAll(wfDir, 0o755))
	ci := "jobs:\n  release:\n    env:\n      GITHUB_TOKEN: ${{ secrets.CKELETIN_GITHUB_TOKEN }}\n"
	require.NoError(t, os.WriteFile(filepath.Join(wfDir, "ci.yml"), []byte(ci), 0o644))

	// A git repo with an ORPHAN v* tag (points at a commit unreachable from HEAD).
	driftRunGit(t, dir, "init")
	driftRunGit(t, dir, "config", "user.email", "test@ckeletin-go.example")
	driftRunGit(t, dir, "config", "user.name", "Test User")
	driftRunGit(t, dir, "add", ".")
	driftRunGit(t, dir, "commit", "-m", "init")
	// Annotated tag avoids environments that reject lightweight tags without a message.
	driftRunGit(t, dir, "tag", "-a", "v0.0.1", "-m", "old release")
	// Amend HEAD so the tagged commit is no longer reachable from HEAD.
	driftRunGit(t, dir, "commit", "--amend", "-m", "amended", "--allow-empty")

	out, code := runDrift(t, dir)
	assert.Equal(t, 1, code, "drift should be detected (exit 1).\nOutput:\n%s", out)
	assert.Contains(t, out, "CKELETIN_GITHUB_TOKEN", "should flag the stale CI token name")
	assert.Contains(t, out, "Outdated cosign", "should flag the outdated cosign flags")
	assert.Contains(t, out, "orphan tags", "should flag the orphan tag")
}

const goreleaserStub = `#!/bin/sh
printf '%s\n' "$GR_FAKE_OUT"
exit "${GR_FAKE_CODE:-0}"
`

func runDriftWithGoreleaser(t *testing.T, code, output string) (string, int) {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".goreleaser.yml"), []byte("version: 2\n"), 0o644))
	driftRunGit(t, dir, "init")
	driftRunGit(t, dir, "config", "user.email", "test@ckeletin-go.example")
	driftRunGit(t, dir, "config", "user.name", "Test User")
	driftRunGit(t, dir, "remote", "add", "origin", "https://example.invalid/ckeletin.git")

	bin := t.TempDir()
	writeExec(t, bin, "goreleaser", goreleaserStub)

	cmd := exec.Command("bash", driftScriptPath(t))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GR_FAKE_CODE="+code,
		"GR_FAKE_OUT="+output,
	)
	out, err := cmd.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); ok {
		return string(out), ee.ExitCode()
	}
	require.NoError(t, err, "failed to run drift script.\nOutput:\n%s", string(out))
	return string(out), 0
}

func TestReleaseDrift_DeprecatedButValidIsNotCalledInvalid(t *testing.T) {
	out, code := runDriftWithGoreleaser(t, "1",
		"  • .goreleaser.yml   error=configuration is valid, but uses deprecated properties")
	assert.Equal(t, 1, code, out)
	assert.Contains(t, out, "GoReleaser config uses deprecated properties")
	assert.NotContains(t, out, "GoReleaser config is invalid")
}

func TestReleaseDrift_RealConfigErrorStaysInvalid(t *testing.T) {
	out, code := runDriftWithGoreleaser(t, "1",
		"yaml: unmarshal errors:\n  line 1: field notfound not found in type config.Project")
	assert.Equal(t, 1, code, out)
	assert.Contains(t, out, "GoReleaser config is invalid")
	assert.NotContains(t, out, "uses deprecated properties")
}

func TestReleaseDrift_ExitZeroDeprecationIsStillReported(t *testing.T) {
	out, code := runDriftWithGoreleaser(t, "0",
		"DEPRECATED: archives.format should not be used anymore")
	assert.Equal(t, 1, code, out)
	assert.Contains(t, out, "GoReleaser config uses deprecated properties")
	assert.NotContains(t, out, "GoReleaser config is invalid")
}

func TestReleaseDrift_CleanGoreleaserPasses(t *testing.T) {
	out, code := runDriftWithGoreleaser(t, "0", "configuration is valid")
	assert.Equal(t, 0, code, out)
	assert.Contains(t, out, "GoReleaser config valid")
}

// Render the actual release footer with the repository and release URLs
// kept distinct. GoReleaser's ReleaseURL already includes /releases/tag/….
func TestReleaseChangelogLink(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(driftProjectRoot(t), ".goreleaser.yml"))
	require.NoError(t, err)
	_, footer, ok := strings.Cut(string(body), "  footer: |")
	require.True(t, ok)
	tmpl, err := template.New("footer").Parse(footer)
	require.NoError(t, err)

	const server = "https://github.com"
	const repo = "example/demo"
	const root = server + "/" + repo
	for _, tc := range []struct {
		name, previous, repository string
	}{
		{"release", "v1.2.3", repo},
		{"first release", "", repo},
		{"outside GitHub Actions", "v1.2.3", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			err := tmpl.Execute(&out, map[string]any{
				"ReleaseURL": root + "/releases/tag/v1.2.4",
				"Tag":        "v1.2.4", "PreviousTag": tc.previous,
				"Env": map[string]string{"GITHUB_SERVER_URL": server, "GITHUB_REPOSITORY": tc.repository},
			})
			require.NoError(t, err)
			if tc.previous == "" || tc.repository == "" {
				assert.NotContains(t, out.String(), "/compare/")
				return
			}
			assert.Contains(t, out.String(), root+"/compare/v1.2.3...v1.2.4")
			assert.NotContains(t, out.String(), "/releases/tag/v1.2.4/compare/")
		})
	}
}

func TestReleaseIgnoresFrameworkTags(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(driftProjectRoot(t), ".goreleaser.yml"))
	require.NoError(t, err)
	// A framework tag can be newer than the CLI tag on the same commit.
	// GoReleaser passes the selected tag to incpatch for snapshot builds.
	assert.Regexp(t, `(?m)^git:\s+ignore_tags:\s+-\s+['"]?framework-v\*['"]?\s*$`, string(body),
		"exclude framework tags when choosing the CLI version")
}

// A release created with GITHUB_TOKEN does not start a second release workflow.
// The job that built the archives must attest its own outputs.
func TestReleaseAttestsBuildOutputs(t *testing.T) {
	workflow := viper.New()
	workflow.SetConfigFile(filepath.Join(driftProjectRoot(t), ".github", "workflows", "ci.yml"))
	require.NoError(t, workflow.ReadInConfig())

	var release struct {
		Permissions map[string]string
		Steps       []struct {
			Uses string
			With map[string]string
		}
	}
	require.NoError(t, workflow.UnmarshalKey("jobs.release", &release))
	assert.Equal(t, "write", release.Permissions["id-token"])
	assert.Equal(t, "write", release.Permissions["attestations"])

	build, attest := -1, -1
	for i, step := range release.Steps {
		switch {
		case strings.HasPrefix(step.Uses, "goreleaser/goreleaser-action@"):
			build = i
		case strings.HasPrefix(step.Uses, "actions/attest@"):
			attest = i
			assert.Regexp(t, `^actions/attest@[a-f0-9]{40}$`, step.Uses)
			assert.ElementsMatch(t, []string{"dist/*.tar.gz", "dist/*.zip", "dist/checksums.txt"},
				strings.Fields(step.With["subject-path"]))
		}
	}
	require.GreaterOrEqual(t, build, 0, "missing release build")
	assert.Greater(t, attest, build, "attest the local archives after GoReleaser")
}

func TestReleaseVerifiesPublishedArtifacts(t *testing.T) {
	root := driftProjectRoot(t)
	workflow := viper.New()
	workflow.SetConfigFile(filepath.Join(root, ".github", "workflows", "ci.yml"))
	require.NoError(t, workflow.ReadInConfig())

	const verifier = "./.github/workflows/slsa-provenance.yml"
	assert.Equal(t, "release", workflow.GetString("jobs.verify-provenance.needs"))
	assert.Equal(t, verifier, workflow.GetString("jobs.verify-provenance.uses"))
	assert.Equal(t, map[string]string{"contents": "read", "attestations": "read"},
		workflow.GetStringMapString("jobs.verify-provenance.permissions"))

	body, err := os.ReadFile(filepath.Join(root, verifier))
	require.NoError(t, err)
	assert.Regexp(t, `(?m)^on:\s+workflow_call\s*$`, string(body))
	assert.Contains(t, string(body), "gh release download")
	assert.Contains(t, string(body), "gh attestation verify")
	assert.NotContains(t, string(body), "attestations: write")
}

// Run the actual extraction step against a tagged changelog, without publishing.
func TestReleaseUsesTaggedChangelog(t *testing.T) {
	workflow := viper.New()
	workflow.SetConfigFile(filepath.Join(driftProjectRoot(t), ".github", "workflows", "ci.yml"))
	require.NoError(t, workflow.ReadInConfig())
	var steps []struct {
		ID, Uses, Run string
		With          map[string]string
	}
	require.NoError(t, workflow.UnmarshalKey("jobs.release.steps", &steps))
	var extract string
	found := false
	for _, step := range steps {
		if step.ID == "release_notes" {
			extract = step.Run
		}
		if strings.HasPrefix(step.Uses, "goreleaser/goreleaser-action@") {
			require.NotEmpty(t, extract, "prepare notes before publishing")
			require.Contains(t, step.With["args"], "--release-notes ${{ runner.temp }}/release-notes.md")
			found = true
		}
	}
	require.True(t, found, "missing GoReleaser step")

	const header = "## [1.2.3-rc.1+build] - 2026-01-02\n"
	const changes = "### Fixed\n\n- Preserve $HOME and `literal` text.\n\n### Added\n\n- Better output.\n"
	for _, tc := range []struct{ name, input, want string }{
		{"exact tag", "## [Unreleased]\n- Future.\n" + header + changes + "## [1.2.3] - 2026-01-01\n- Older.",
			"## What changed\n\n" + changes},
		{"first release", header + changes + "[Unreleased]: https://example.org/compare", "## What changed\n\n" + changes},
		{"missing", "## [1.2.3] - 2026-01-02\n" + changes, ""},
		{"duplicate", header + changes + header + changes, ""},
		{"empty", header + "### Fixed\n\n## [1.2.2] - 2026-01-01\n- Older.", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "CHANGELOG.md"), []byte(tc.input), 0o600))
			cmd := exec.Command("bash", "-ec", extract)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GITHUB_REF_NAME=v1.2.3-rc.1+build", "RUNNER_TEMP=.")
			output, err := cmd.CombinedOutput()
			if tc.want == "" {
				require.Error(t, err)
				require.Contains(t, string(output), "CHANGELOG.md")
				return
			}
			require.NoError(t, err, "%s", output)
			body, err := os.ReadFile(filepath.Join(dir, "release-notes.md"))
			require.NoError(t, err)
			require.Equal(t, tc.want, string(body))
		})
	}
}
