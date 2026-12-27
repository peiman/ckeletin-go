// .ckeletin/pkg/config/log_path_test.go

package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResolveLogFilePath(t *testing.T) {
	homeVar, stateVar, fallback := "HOME", "XDG_STATE_HOME", filepath.Join(".local", "state")
	if runtime.GOOS == "windows" {
		homeVar, stateVar, fallback = "USERPROFILE", "LOCALAPPDATA", filepath.Join("AppData", "Local")
	}
	root := t.TempDir()
	t.Setenv(homeVar, root)
	t.Setenv(stateVar, "relative-state")
	path, err := ResolveLogFilePath(DefaultLogFilePath)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(root, fallback, "ckeletin-go", "logs", "app.log"), path)
	require.NoDirExists(t, filepath.Dir(path))

	t.Setenv(homeVar, "relative-home")
	_, err = ResolveLogFilePath(DefaultLogFilePath)
	require.ErrorContains(t, err, stateVar)
	for _, explicit := range []string{"./logs/ckeletin-go.log", "auto", filepath.Join(root, "override.log")} {
		path, err = ResolveLogFilePath(explicit)
		require.NoError(t, err)
		require.Equal(t, explicit, path)
	}

	t.Setenv(stateVar, root)
	path, err = ResolveLogFilePath(DefaultLogFilePath)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(root, "ckeletin-go", "logs", "app.log"), path)
	if runtime.GOOS != "windows" {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.Symlink(filepath.Join(root, "other.log"), path))
		_, err = ResolveLogFilePath(DefaultLogFilePath)
		require.ErrorContains(t, err, "symlink")
	}
}
