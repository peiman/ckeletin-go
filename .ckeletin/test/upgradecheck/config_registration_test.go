package upgradecheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The installed updater calls the constants generator directly. Exercise that
// exact entry point even when the application never imports project options.
func TestFrameworkLocalDiff_OptionalProjectOptions(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles both configuration generators")
	}
	root, dir := localDiffRoot(t), t.TempDir()
	for _, name := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), data, 0o600))
	}
	for _, name := range []string{".ckeletin/pkg", ".ckeletin/scripts", "internal/projectdefaults"} {
		require.NoError(t, os.CopyFS(filepath.Join(dir, name), os.DirFS(filepath.Join(root, name))))
	}
	project := filepath.Join(dir, "internal/config/commands")
	keys := filepath.Join(dir, "keys.go")
	for _, tc := range []struct{ script, output, framework, custom string }{
		{"constants", keys, "KeyAppDocsOutputFormat", "KeyAppProbe"},
		{"schema", filepath.Join(dir, "config.schema.json"), `"output_format"`, `"probe"`},
	} {
		t.Run(tc.script, func(t *testing.T) {
			run := func() ([]byte, error) {
				cmd := exec.Command("go", "run", ".ckeletin/scripts/generate-config-"+tc.script+".go")
				cmd.Dir = dir
				cmd.Env = append(localDiffEnv(), "GOWORK=off", "CKELETIN_CONSTANTS_OUT="+keys)
				return cmd.CombinedOutput()
			}
			output, err := run()
			require.NoError(t, err, "%s", output)
			require.NoDirExists(t, project)
			data, err := os.ReadFile(tc.output)
			require.NoError(t, err)
			require.Contains(t, string(data), tc.framework)
			require.NotContains(t, string(data), tc.custom)
			require.NoError(t, os.MkdirAll(project, 0o750))
			t.Cleanup(func() { require.NoError(t, os.RemoveAll(project)) })
			file := filepath.Join(project, "probe.go")
			require.NoError(t, os.WriteFile(file, []byte("package commands\nvar _ = missingRegistration\n"), 0o600))
			output, err = run()
			require.Error(t, err)
			require.Contains(t, string(output), "missingRegistration")
			after, err := os.ReadFile(tc.output)
			require.NoError(t, err)
			require.Equal(t, data, after)

			list := exec.Command("go", "list", "-m")
			list.Dir, list.Env = root, localDiffEnv()
			moduleName, err := list.Output()
			require.NoError(t, err)
			module := strings.TrimSpace(string(moduleName))
			provider := `package commands
import "` + module + `/.ckeletin/pkg/config"
func init() {
    config.RegisterOptionsProvider(func() []config.ConfigOption {
        return []config.ConfigOption{{Key: "app.probe", Type: "string", DefaultValue: "example"}}
    })
}
`
			require.NoError(t, os.WriteFile(file, []byte(provider), 0o600))
			output, err = run()
			require.NoError(t, err, "%s", output)
			data, err = os.ReadFile(tc.output)
			require.NoError(t, err)
			require.Contains(t, string(data), tc.custom)
			require.Contains(t, string(data), tc.framework)
		})
	}
}
