package main

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

func TestLiteralConfigKeys(t *testing.T) {
	for _, call := range []string{
		`getConfigValueWithFlags[string](cmd, "msg", "app.mesage")`,
		"getConfigValueWithFlags[bool](cmd, flag, `app.debug`)",
		`(getConfigValueWithFlags[string])(cmd, flag, ("app.msg"))`,
		`getConfigValueWithFlags /* key */ [string](
			cmd, "msg", "app.msg",
		)`,
	} {
		src := "package cmd\nfunc run() { _ = " + call + " }"
		err := check(fstest.MapFS{"cmd/run.go": {Data: []byte(src)}})
		require.ErrorContains(t, err, "cmd/run.go:", "%s", call)
		require.ErrorContains(t, err, "generated config.Key", "%s", call)
	}
}

func TestOtherArgumentsAndLookups(t *testing.T) {
	const valid = `package cmd
func run() {
	_ = getConfigValueWithFlags[string](cmd, "msg", config.KeyAppMsg)
	_ = getConfigValueWithFlags[string](cmd, "msg", key)
	_ = other.getConfigValueWithFlags[string](cmd, "msg", "app.msg")
	// _ = getConfigValueWithFlags[string](cmd, "msg", "app.msg")
	getConfigValueWithFlags := func(c, key, fallback string) string { return fallback }
	_ = getConfigValueWithFlags("name", "color", "blue")
}`
	files := fstest.MapFS{
		"cmd/run.go":      {Data: []byte(valid)},
		"cmd/run_test.go": {Data: []byte("ignored")},
		"cmd/nested/a.go": {Data: []byte("ignored")},
		"cmd/_demo.go":    {Data: []byte("ignored")},
	}
	require.NoError(t, check(files))
	files["cmd/broken.go"] = &fstest.MapFile{Data: []byte("package")}
	require.ErrorContains(t, check(files), "cmd/broken.go:")
}

func TestUnreadableCommandSource(t *testing.T) {
	files := fstest.MapFS{
		"cmd/run.go": {Mode: fs.ModeSymlink, Data: []byte("missing.go")},
	}
	require.ErrorIs(t, check(files), fs.ErrNotExist)
}
