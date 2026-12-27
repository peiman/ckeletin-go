// ckeletin:keep-upstream-names — attribution and update links always point upstream.
package main

import (
	"fmt"
	"os"
	"strings"
)

// Write project-owned files after the general rename so the framework
// attribution and the real upstream remote keep their original names.
func writeConsumerFiles(name string) error {
	readme := fmt.Sprintf("# %s\n\n", name) +
		"Run `go run . --help` to explore the CLI. Use `task build` to build it and `task check` to validate changes.\n\n" +
		fmt.Sprintf("Audit logs default to `%s/logs/app.log` under `$XDG_STATE_HOME` (fallback `~/.local/state`) or `%%LOCALAPPDATA%%` on Windows. Use `--log-file-path` to choose another file.\n\n", name) +
		"See [AGENTS.md](AGENTS.md) for the application layout and [framework updates](docs/framework-updates.md) for upgrade instructions.\n\n" +
		"[![Built with ckeletin-go](logo/built-with-ckeletin-go.svg)](https://github.com/peiman/ckeletin-go)\n"
	const updates = "# Framework updates\n\n" +
		"The application owns the code outside `.ckeletin/`. Commit your changes before updating. " +
		"The updater replaces the framework from [ckeletin-go](https://github.com/peiman/ckeletin-go).\n\n" +
		"Run `task ckeletin:check-update` to check availability and `task ckeletin:update` to apply the update. " +
		"Review the changes and run `task check`.\n"
	// The release job needs a successful job, even in a consumer. It must
	// not depend on installing reference-only conformance tools.
	const gate = `name: Framework conformance
on:
  workflow_call: {}
permissions: {}
jobs:
  conformance:
    runs-on: ubuntu-latest
    steps:
      - run: echo "This derived project does not run the ckeletin-go reference conformance gate."
`
	for path, text := range map[string]string{
		"README.md":                 readme,
		"docs/framework-updates.md": updates,
		".github/workflows/reusable-conformance.yml": gate,
	} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			return err
		}
	}

	for path, change := range map[string][2]string{
		"AGENTS.md":          {"is a Go CLI scaffold.", "is a Go CLI application."},
		"docs/adr/README.md": {"- [ADR-100](100-plugin-architecture.md) - Plugin/Extension Architecture (Deferred)", "No project decisions recorded yet."},
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := strings.ReplaceAll(string(data), change[0], change[1])
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			return err
		}
	}
	return nil
}
