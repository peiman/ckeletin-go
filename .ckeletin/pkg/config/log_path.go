// .ckeletin/pkg/config/log_path.go

package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const auditFile = "ckeletin-go/logs/app.log"

// DefaultLogFilePath keeps schemas and help independent of the build user's home.
// Only this exact default has special meaning. A configured relative path is literal.
const DefaultLogFilePath = "<user-state>/" + auditFile

// ResolveLogFilePath locates the audit file only when file logging is enabled.
func ResolveLogFilePath(path string) (string, error) {
	if path == DefaultLogFilePath {
		base, err := userStateDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(base, filepath.FromSlash(auditFile))
	}
	if err := ValidateLogFilePath()(path); err != nil {
		return "", err
	}
	return path, nil
}

func userStateDir() (string, error) {
	env, fallback := "XDG_STATE_HOME", filepath.Join(".local", "state")
	if runtime.GOOS == "windows" {
		env, fallback = "LOCALAPPDATA", filepath.Join("AppData", "Local")
	}
	if base := os.Getenv(env); filepath.IsAbs(base) {
		return base, nil
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return "", fmt.Errorf("cannot locate user state for log file: set an absolute %s or use --log-file-path", env)
	}
	return filepath.Join(home, fallback), nil
}
