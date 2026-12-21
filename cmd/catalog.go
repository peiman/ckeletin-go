// cmd/catalog.go
//
// ckeletin:allow-custom-command — a framework introspection command whose
// cobra-specific walk cannot live in internal/ (cobra is the commands layer
// only, CKSPEC-ARCH-003) and is not config-registry-driven, so it does not
// follow the NewCommand/metadata pattern. Same exemption as cmd/config.go.
//
// `catalog` command — emits the machine-readable command catalog
// (CKSPEC-AGENT-006), derived from the SAME cobra command tree the parser uses
// (RootCmd). Because the catalog and the parser read one tree, the catalog
// cannot drift from the actual command set: anti-drift is structural, not
// tested-in.
//
// The Catalog *types* are the framework's shared schema (.ckeletin/pkg/catalog);
// this file is the cobra-specific walk — the only implementation-dependent part.
// cobra is confined to the commands layer (CKSPEC-ARCH-003), so the walk lives
// here, not in business/infrastructure, mirroring ckeletin-rust where the clap
// walk lives in the cli crate.

package cmd

import (
	"strings"

	"github.com/peiman/ckeletin-go/.ckeletin/pkg/catalog"
	"github.com/peiman/ckeletin-go/.ckeletin/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var catalogCmd = &cobra.Command{
	Use:   "catalog",
	Short: "Emit the machine-readable command catalog",
	Long: `Emit the CLI's own command surface as structured data (CKSPEC-AGENT-006).

The catalog enumerates every command, its subcommands, and flags — which are
required and which take a value. Commands can also describe positional
arguments. Use command help when positional metadata is absent.
With --output json the catalog is the data of a success envelope.`,
	Args:         cobra.NoArgs,
	SilenceUsage: true,
	RunE:         runCatalog,
}

func init() {
	MustAddToRoot(catalogCmd)
}

func runCatalog(cmd *cobra.Command, _ []string) error {
	cat := buildCatalog(cmd.Root())

	if output.IsJSONMode() {
		return output.RenderJSON(cmd.OutOrStdout(), output.JSONEnvelope{
			Status:  "success",
			Command: output.CommandName(),
			Data:    cat,
		})
	}

	_, err := output.Result(cmd).Write([]byte(cat.String()))
	return err
}

// buildCatalog derives the catalog from a cobra command tree. Global (persistent)
// flags are collected once at the top level, not duplicated into each command.
func buildCatalog(root *cobra.Command) catalog.Catalog {
	return catalog.Catalog{
		Name:        root.Name(),
		Description: root.Short,
		GlobalFlags: catalogFlags(root.PersistentFlags()),
		Commands:    walkCommands(root.Commands()),
	}
}

func walkCommands(cmds []*cobra.Command) []catalog.Command {
	out := make([]catalog.Command, 0, len(cmds))
	for _, c := range cmds {
		if !includeInCatalog(c) {
			continue
		}
		out = append(out, catalog.Command{
			Name:           c.Name(),
			Description:    c.Short,
			Flags:          catalogFlags(c.LocalNonPersistentFlags()),
			PositionalArgs: catalogPositionals(c),
			Commands:       walkCommands(c.Commands()),
		})
	}
	return out
}

const (
	requiredArg = "ckeletin.positional.required"
	optionalArg = "ckeletin.positional.optional"
)

// withPositional registers a single argument. Cobra validators are opaque,
// so the catalog must not infer arity from a usage string or run a validator.
func withPositional(cmd *cobra.Command, name string, required bool) *cobra.Command {
	if cmd.Args != nil || name == "" || strings.ContainsAny(name, " \t\n") {
		panic("withPositional requires one name and an unset Args validator")
	}
	if cmd.Annotations == nil {
		cmd.Annotations = make(map[string]string)
	}
	label := strings.ToUpper(name)
	if required {
		cmd.Annotations[requiredArg] = name
		cmd.Use += " " + label
		cmd.Args = cobra.ExactArgs(1)
	} else {
		cmd.Annotations[optionalArg] = name
		cmd.Use += " [" + label + "]"
		cmd.Args = cobra.MaximumNArgs(1)
	}
	cmd.Args = cobra.MatchAll(cmd.Args, cobra.OnlyValidArgs)
	return cmd
}

func catalogPositionals(cmd *cobra.Command) []catalog.Positional {
	name, required := cmd.Annotations[requiredArg]
	if !required {
		name = cmd.Annotations[optionalArg]
	}
	if name == "" {
		return nil
	}
	// Match cobra.OnlyValidArgs, which strips tab-separated descriptions.
	arg := catalog.Positional{Name: name, Required: required}
	for _, choice := range cmd.ValidArgs {
		value, _, _ := strings.Cut(choice, "\t")
		arg.PossibleValues = append(arg.PossibleValues, value)
	}
	return []catalog.Positional{arg}
}

// includeInCatalog drops cobra's auto-generated `help` command and any hidden or
// otherwise-unavailable command; the application's own surface stays — including
// the catalog command itself (self-referential) and the completion command.
func includeInCatalog(c *cobra.Command) bool {
	if c.Name() == "help" {
		return false
	}
	return c.IsAvailableCommand()
}

func catalogFlags(fs *pflag.FlagSet) []catalog.Flag {
	out := make([]catalog.Flag, 0)
	fs.VisitAll(func(f *pflag.Flag) {
		// --help / --version are universal cobra scaffolding, not part of the
		// application's surface; hidden flags MAY be excluded (R2).
		if f.Name == "help" || f.Name == "version" || f.Hidden {
			return
		}
		out = append(out, catalogFlag(f))
	})
	return out
}

func catalogFlag(f *pflag.Flag) catalog.Flag {
	// A boolean switch reports value type "bool"; everything else consumes a value.
	takesValue := f.Value.Type() != "bool"

	cf := catalog.Flag{
		Long:        f.Name,
		Required:    flagRequired(f),
		TakesValue:  takesValue,
		Short:       f.Shorthand,
		Description: f.Usage,
	}
	// Emit a default only for value flags with a real default — a switch's "false"
	// default is noise (mirrors the rust hygiene). possible_values is always
	// omitted: cobra cannot derive enumerated flag values structurally.
	if takesValue && f.DefValue != "" {
		cf.Default = f.DefValue
	}
	return cf
}

// flagRequired reports whether MarkFlagRequired was called on the flag. cobra
// stores required-ness as the BashCompOneRequiredFlag annotation, not a getter.
func flagRequired(f *pflag.Flag) bool {
	vals, ok := f.Annotations[cobra.BashCompOneRequiredFlag]
	return ok && len(vals) == 1 && vals[0] == "true"
}
