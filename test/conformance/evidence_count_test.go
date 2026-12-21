package conformance

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// hardcodedRequirementCount is the phrase the ENF-008 drift guard rejects.
// A handwritten total rots when a requirement is added. The completeness
// line computed from the mapping is the count.
var hardcodedRequirementCount = regexp.MustCompile(`all [0-9]+ requirement`)

func TestMappingEvidenceDoesNotHardcodeRequirementCount(t *testing.T) {
	root := conformanceRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "conformance-mapping.yaml"))
	require.NoError(t, err)

	if loc := hardcodedRequirementCount.Find(data); loc != nil {
		t.Fatalf("conformance evidence hardcodes a requirement count %q; the mapped total is computed and must not be restated", loc)
	}
}

func TestEvidenceCountDriftRejectsMatchingCount(t *testing.T) {
	root := conformanceRoot(t)
	dir := t.TempDir()
	mapping := filepath.Join(dir, "mapping.yaml")
	content := []byte("requirements:\n  ONLY:\n    evidence: task conform validates all 1 requirement IDs\n")
	require.NoError(t, os.WriteFile(mapping, content, 0o644))

	out := evidenceCountDrift(t, root, mapping, "1")
	assert.Contains(t, out, "all 1 requirement")
	assert.Contains(t, out, "ENF-008")
}

func TestEvidenceCountDriftAllowsProseWithoutCount(t *testing.T) {
	root := conformanceRoot(t)
	dir := t.TempDir()
	mapping := filepath.Join(dir, "mapping.yaml")
	content := []byte("requirements:\n  ONLY:\n    evidence: task conform validates every requirement ID\n")
	require.NoError(t, os.WriteFile(mapping, content, 0o644))

	out := evidenceCountDrift(t, root, mapping, "1")
	assert.Empty(t, out)
}

func conformanceRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	return root
}

func evidenceCountDrift(t *testing.T, root, mapping, total string) string {
	t.Helper()
	script := filepath.Join(root, ".ckeletin", "scripts", "lib", "evidence-drift.sh")
	cmd := exec.Command("bash", "-c", "source \"$1\" && evidence_count_drift \"$2\" \"$3\"", "evidence-drift", script, mapping, total)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "evidence_count_drift failed: %s", out)
	return strings.TrimSpace(string(out))
}

// A synchronized report can still declare an unmet requirement. Run the real
// gate on one row with a local spec response, independent of GitHub and CI.
func TestConformRequiresCurrentDeclarations(t *testing.T) {
	for _, tc := range []struct {
		version, status string
		ok              bool
	}{
		{"1.0.0", "declared", true}, {"1.0.0", "met", false}, {"1.0.0", "not-met", false}, {"1.0.0", "deferred", false}, {"0.9.0", "declared", false},
	} {
		checkDeclaration(t, tc.version, tc.status, "Fixture", tc.ok)
	}
	checkDeclaration(t, "1.0.0", "declared", "'   '", false)
}

func checkDeclaration(t *testing.T, version, status, proof string, ok bool) {
	t.Helper()
	if _, err := exec.LookPath("yq"); err != nil {
		t.Skip("conform requires yq")
	}
	root, dir := conformanceRoot(t), t.TempDir()
	write := func(name, body string) {
		t.Helper()
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(body), 0o755))
	}
	script := filepath.Join(root, ".ckeletin", "scripts", "conform.sh")
	// Init replaces this literal together with the reference module in the script.
	write("go.mod", "module github.com/peiman/ckeletin-go\n")
	// The fixture must not depend on PATH winning over Windows' curl.exe.
	manifest := `{"spec_version":"1.0.0","content_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","requirements":[{"id":"CKSPEC-OUT-002"}]}`
	write("spec.json", manifest)
	// An older mapping may match its own target but must still fail the live check.
	write("conformance/requirements.json", strings.Replace(manifest, "1.0.0", version, 1))
	generator := ".ckeletin/scripts/gen-conformance-report.sh"
	body, err := os.ReadFile(filepath.Join(root, generator))
	require.NoError(t, err)
	write(generator, string(body))
	write("conformance-mapping.yaml", "spec_version: "+version+"\nspec_sha256: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nrequirements:\n  CKSPEC-OUT-002:\n    title: Output\n    status: "+status+"\n    checks: ['test -f go.mod']\n    enforcement_level: script\n    violation_evidence: "+proof+"\n")
	gen := exec.Command("bash", generator)
	gen.Dir = dir
	var diagnostic strings.Builder
	gen.Stderr = &diagnostic
	report, err := gen.Output()
	if proof == "Fixture" {
		require.NoError(t, err, diagnostic.String())
		write("conformance-report.json", string(report))
	} else {
		require.Error(t, err)
		assert.Empty(t, report)
		assert.Contains(t, diagnostic.String(), "no violation test or evidence")
		write("conformance-report.json", "{}")
	}
	cmd := exec.Command("bash", "-c", `curl() { cat spec.json; }; source "$1" --json`, "fixture", filepath.ToSlash(script))
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if ok {
		require.NoError(t, err, string(out))
		assert.Contains(t, string(out), "PASSED")
	} else {
		assert.Error(t, err, string(out))
		if proof != "Fixture" {
			assert.Contains(t, string(out), "no violation test or evidence")
			assert.Contains(t, string(out), "could not generate the conformance report")
		}
		assert.NotContains(t, string(out), "PASSED")
		assert.NotContains(t, string(out), "\"passed\": true")
	}
}

// The report generator runs before the live gate. It must refuse broken
// declarations on its own and leave stdout empty on every refusal.
func TestGeneratorRejectsInvalidProof(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "project")
	require.NoError(t, os.Mkdir(dir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(parent, "outside.go"), []byte("package proof\nfunc ExistingTest() {}\n"), 0600))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "conformance"), 0700))
	manifest := `{"spec_version":"1.0.0","content_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","requirements":[{"id":"A"}]}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "conformance", "requirements.json"), []byte(manifest), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "proof.go"), []byte("package proof\n// func Removed() {}\nfunc ExistingTest() {}\n"), 0600))
	for _, tc := range []struct{ name, proof, problem string }{
		{"missing", "", "no violation test or evidence"},
		{"blank", "violation_evidence: '   '", "no violation test or evidence"},
		{"file", "violation_tests: [missing.go::Test]", "missing.go"},
		{"symbol", "violation_tests: [proof.go::Removed]", "Removed"},
		{"prefix", "violation_tests: [proof.go::Existing]", "Existing"},
		{"empty symbol", "violation_tests: ['proof.go::']", "proof.go::"},
		{"directory", "violation_tests: [conformance]", "conformance"},
		{"outside", "violation_tests: [../outside.go::ExistingTest]", "../outside.go"},
		{"control", "violation_tests: [proof.go::ExistingTest]", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mapping := "spec_version: '1.0.0'\nspec_sha256: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nrequirements:\n  A:\n    status: declared\n    enforcement_level: script\n    checks: ['true']\n    " + tc.proof + "\n"
			require.NoError(t, os.WriteFile(filepath.Join(dir, "conformance-mapping.yaml"), []byte(mapping), 0600))
			cmd := exec.Command("bash", filepath.ToSlash(filepath.Join(conformanceRoot(t), ".ckeletin", "scripts", "gen-conformance-report.sh")))
			cmd.Dir = dir
			var diagnostic strings.Builder
			cmd.Stderr = &diagnostic
			data, err := cmd.Output()
			if tc.problem == "" {
				require.NoError(t, err, diagnostic.String())
				require.NotEmpty(t, data)
				return
			}
			require.Error(t, err)
			require.Empty(t, data)
			require.Contains(t, diagnostic.String(), "A:")
			require.Contains(t, diagnostic.String(), tc.problem)
		})
	}
}
