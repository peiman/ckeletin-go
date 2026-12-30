// cmd/catalog.go
//
// ckeletin:allow-custom-command — a framework introspection command whose
// cobra-specific walk cannot live in internal/ (cobra is the commands layer
// only, CKSPEC-ARCH-003) and is not config-registry-driven, so it does not
// follow the NewCommand/metadata pattern. Same exemption as cmd/config.go.
//
// `catalog` command — emits the machine-readable command catalog
// (CKSPEC-AGENT-006), derived from the SAME cobra command tree the parser uses
// (RootCmd). A traversal or rendering change can still omit a command or
// flag. TestCatalogJSONMatchesParser checks the emitted JSON against Cobra.
//
// The Catalog *types* are the framework's shared schema (.ckeletin/pkg/catalog);
// this file is the cobra-specific walk — the only implementation-dependent part.
// cobra is confined to the commands layer (CKSPEC-ARCH-003), so the walk lives
// here, not in business/infrastructure, mirroring ckeletin-rust where the clap
// walk lives in the cli crate.

package cmd

import (
	"slices"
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

// Keep parser controls out of the dispatch schema and the human-readable list.
// Existing applications own this command and can keep using catalog.Catalog.
type discovery struct {
	catalog.Catalog
	RootFlags   []catalog.Flag `json:"root_flags,omitempty"`
	ParserExits []parserExit   `json:"parser_exits,omitempty"`
}

type parserExit struct {
	Path     []string          `json:"path"`
	Flags    []catalog.Flag    `json:"flags"`
	Commands []catalog.Command `json:"commands"`
}

func buildCatalog(root *cobra.Command) discovery {
	root.InitDefaultHelpCmd()
	var result discovery
	entry := result.walk(root, []string{})
	result.Name, result.Description = entry.Name, entry.Description
	result.GlobalFlags = catalogFlags(root.PersistentFlags())
	result.RootFlags, result.Commands = entry.Flags, entry.Commands
	return result
}

// Cobra installs these flags lazily when executing a command. A child can
// have an ordinary --version option when it has no version of its own.
func (d *discovery) walk(c *cobra.Command, path []string) catalog.Command {
	c.InitDefaultHelpFlag()
	c.InitDefaultVersionFlag()
	entry := catalog.Command{
		Name: c.Name(), Description: c.Short,
		Flags: []catalog.Flag{}, Commands: []catalog.Command{},
		PositionalArgs: catalogPositionals(c),
	}
	exits := parserExit{Path: path, Flags: []catalog.Flag{}, Commands: []catalog.Command{}}
	local := c.LocalFlags()
	if !c.HasParent() {
		local = c.LocalNonPersistentFlags()
	}
	for _, flag := range catalogFlags(local) {
		if flag.Long == "help" || (flag.Long == "version" && c.Version != "") {
			exits.Flags = append(exits.Flags, flag)
		} else {
			entry.Flags = append(entry.Flags, flag)
		}
	}
	for _, child := range c.Commands() {
		commands := &entry.Commands
		if !child.IsAvailableCommand() {
			// Cobra's designated help command is runnable but unavailable
			// for ordinary dispatch. A user command called help can be available.
			if child.Hidden || child.Deprecated != "" || !child.Runnable() {
				continue
			}
			commands = &exits.Commands
		}
		childPath := append(slices.Clone(path), child.Name())
		*commands = append(*commands, d.walk(child, childPath))
	}
	if len(exits.Flags)+len(exits.Commands) != 0 {
		d.ParserExits = append(d.ParserExits, exits)
	}
	return entry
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

func catalogFlags(fs *pflag.FlagSet) []catalog.Flag {
	out := make([]catalog.Flag, 0)
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Hidden {
			return
		}
		out = append(out, catalogFlag(f))
	})
	return out
}

func catalogFlag(f *pflag.Flag) catalog.Flag {
	// pflag allows non-boolean options to supply a value when used bare.
	takesValue := f.NoOptDefVal == ""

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
	return ok && len(vals) > 0 && vals[0] == "true"
}
