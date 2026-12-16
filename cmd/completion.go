// cmd/completion.go
// ckeletin:allow-custom-command — emits cobra-generated shell scripts, not
// config-registry output; help text is computed lazily from the root command.

package cmd

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"

	"github.com/peiman/ckeletin-go/.ckeletin/pkg/output"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

// completionCmd generates shell completion scripts.
var completionCmd = &cobra.Command{
	Use:                   "completion",
	Short:                 "Generate the autocompletion script for the specified shell",
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.MaximumNArgs(1), cobra.OnlyValidArgs),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Default to bash when no shell is given (preserves prior behavior).
		shell := "bash"
		if len(args) > 0 {
			shell = args[0]
		}
		var script bytes.Buffer
		if err := generateCompletion(cmd.Root(), shell, &script); err != nil {
			return err
		}
		digest := sha256.Sum256(script.Bytes())
		n, err := script.WriteTo(cmd.OutOrStdout())
		if err != nil {
			return fmt.Errorf("write completion script: %w", err)
		}
		log.Debug().
			Str("command", output.CommandID(cmd)).
			Str("format", shell).
			Str("destination", "stdout").
			Int64("content_bytes", n).
			Hex("sha256", digest[:]).
			Msg("Completion delivered")
		return nil
	},
}

func generateCompletion(root *cobra.Command, shell string, out io.Writer) error {
	switch shell {
	case "bash":
		return root.GenBashCompletion(out)
	case "zsh":
		return root.GenZshCompletion(out)
	case "fish":
		return root.GenFishCompletion(out, true)
	case "powershell":
		return root.GenPowerShellCompletionWithDesc(out)
	default:
		return fmt.Errorf("unsupported shell %q (want bash, zsh, fish, or powershell)", shell)
	}
}

// completionLong renders the completion help text for the given binary name.
func completionLong(name string) string {
	return fmt.Sprintf(`To load completions:

Bash:
  source <(%s completion bash)
Zsh:
  source <(%s completion zsh)
Fish:
  %s completion fish | source
PowerShell:
  %s completion powershell | Out-String | Invoke-Expression
`, name, name, name, name)
}

func init() {
	// Long cannot be set at var-declaration time or here: binaryName is empty
	// until root.go's init() resolves it, and init() runs in file-name order
	// (completion.go before root.go). Render it lazily instead — both
	// `completion --help` and `help completion` go through HelpFunc.
	completionCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		cmd.Long = completionLong(cmd.Root().Name())
		cmd.Root().HelpFunc()(cmd, args)
	})
	output.ExemptFromEnvelope(completionCmd, "shell completion script")
	MustAddToRoot(completionCmd)
}
