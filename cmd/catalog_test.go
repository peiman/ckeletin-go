package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"testing"

	"github.com/peiman/ckeletin-go/.ckeletin/pkg/catalog"
	"github.com/peiman/ckeletin-go/.ckeletin/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findGlobal(flags []catalog.Flag, long string) *catalog.Flag {
	for i := range flags {
		if flags[i].Long == long {
			return &flags[i]
		}
	}
	return nil
}

// Check representative builder details separately from the emitted JSON.
func TestBuildCatalog_RealCommandTree(t *testing.T) {
	cat := buildCatalog(RootCmd)

	require.NotEmpty(t, cat.Name)

	names := map[string]bool{}
	for _, c := range cat.Commands {
		names[c.Name] = true
	}
	// Self-referential: the catalog command appears in its own catalog.
	assert.True(t, names["catalog"], "catalog should be self-referential")
	assert.True(t, names["config"], "config should be present")
	assert.True(t, names["completion"], "completion should be present")
	assert.False(t, names["help"], "cobra's auto help command must be excluded")

	// Recursion: config has the validate subcommand.
	for _, c := range cat.Commands {
		if c.Name == "config" {
			sub := map[string]bool{}
			for _, s := range c.Commands {
				sub[s.Name] = true
			}
			assert.True(t, sub["validate"], "config.validate should be walked recursively")
		}
	}

	// --output is a global, value-taking flag; help/version are excluded.
	out := findGlobal(cat.GlobalFlags, "output")
	require.NotNil(t, out, "--output should be a global flag")
	assert.True(t, out.TakesValue)
	assert.Nil(t, findGlobal(cat.GlobalFlags, "help"))
	assert.Nil(t, findGlobal(cat.GlobalFlags, "version"))

	// A boolean switch global → takes_value false.
	sw := findGlobal(cat.GlobalFlags, "log-file-enabled")
	require.NotNil(t, sw, "--log-file-enabled should be a global switch")
	assert.False(t, sw.TakesValue)
}

func TestCatalogFlags_RequiredTakesValueAndDefault(t *testing.T) {
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.StringP("name", "n", "", "the name")
	fs.Bool("force", false, "force it")
	fs.String("mode", "fast", "the mode")
	require.NoError(t, cobra.MarkFlagRequired(fs, "name"))

	byName := map[string]catalog.Flag{}
	for _, f := range catalogFlags(fs) {
		byName[f.Long] = f
	}

	// Required flag (via the BashCompOneRequiredFlag annotation), value-taking.
	assert.True(t, byName["name"].Required)
	assert.True(t, byName["name"].TakesValue)
	assert.Equal(t, "n", byName["name"].Short)

	// Boolean switch: not required, no value, false-default suppressed.
	assert.False(t, byName["force"].Required)
	assert.False(t, byName["force"].TakesValue)
	assert.Empty(t, byName["force"].Default, "a switch's false default is suppressed")

	// Value flag with a real default.
	assert.True(t, byName["mode"].TakesValue)
	assert.Equal(t, "fast", byName["mode"].Default)
}

func TestIncludeInCatalog_ExcludesHelpAndHidden(t *testing.T) {
	assert.False(t, includeInCatalog(&cobra.Command{Use: "help"}))
	assert.False(t, includeInCatalog(&cobra.Command{Use: "secret", Hidden: true,
		Run: func(*cobra.Command, []string) {}}))
	assert.True(t, includeInCatalog(&cobra.Command{Use: "ping",
		Run: func(*cobra.Command, []string) {}}))
}

func TestRunCatalog_JSONAndText(t *testing.T) {
	orig := output.OutputMode()
	defer output.SetOutputMode(orig)

	// JSON mode: a single success envelope whose data is the catalog.
	output.SetOutputMode("json")
	var jbuf bytes.Buffer
	catalogCmd.SetOut(&jbuf)
	require.NoError(t, runCatalog(catalogCmd, nil))

	var env map[string]any
	require.NoError(t, json.Unmarshal(jbuf.Bytes(), &env))
	assert.Equal(t, "success", env["status"])
	data, ok := env["data"].(map[string]any)
	require.True(t, ok, "envelope data should be the catalog object")
	assert.NotEmpty(t, data["name"])
	assert.Contains(t, data, "commands")

	// Text mode: human-readable listing.
	output.SetOutputMode("text")
	var tbuf bytes.Buffer
	catalogCmd.SetOut(&tbuf)
	require.NoError(t, runCatalog(catalogCmd, nil))
	assert.Contains(t, tbuf.String(), "Commands:")
}

func TestCatalogPositionals(t *testing.T) {
	root := &cobra.Command{Use: "demo"}
	parent := &cobra.Command{Use: "invoice"}
	child := &cobra.Command{Use: "validate", Run: func(*cobra.Command, []string) {}}
	parent.AddCommand(withPositional(child, "id", true))
	root.AddCommand(parent)
	require.Error(t, child.ValidateArgs(nil))
	require.NoError(t, child.ValidateArgs([]string{"123"}))
	require.Error(t, child.ValidateArgs([]string{"123", "456"}))
	assert.Equal(t, "validate ID", child.Use)
	commands := buildCatalog(root).Commands
	require.Len(t, commands, 1)
	require.Len(t, commands[0].Commands, 1)
	args := commands[0].Commands[0].PositionalArgs
	require.Len(t, args, 1)
	assert.Equal(t, "id", args[0].Name)
	assert.True(t, args[0].Required)
	raw, err := json.Marshal(commands[0].Commands[0])
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"positional_args":[{"name":"id","required":true}]`)
}

func TestCatalogCompletionChoices(t *testing.T) {
	require.NoError(t, completionCmd.ValidateArgs(nil))
	require.Error(t, completionCmd.ValidateArgs([]string{"unknown"}))
	require.Error(t, completionCmd.ValidateArgs([]string{"bash", "zsh"}))
	args := catalogPositionals(completionCmd)
	require.Len(t, args, 1)
	assert.Equal(t, "shell", args[0].Name)
	assert.False(t, args[0].Required)
	require.Equal(t, []string{"bash", "zsh", "fish", "powershell"}, args[0].PossibleValues)
	for _, shell := range args[0].PossibleValues {
		require.NoError(t, completionCmd.ValidateArgs([]string{shell}))
	}
}

func TestCatalogDoesNotGuessFromUsage(t *testing.T) {
	cmd := &cobra.Command{Use: "example ID", Args: cobra.NoArgs, Run: func(*cobra.Command, []string) {}}
	commands := walkCommands([]*cobra.Command{cmd})
	require.Len(t, commands, 1)
	raw, err := json.Marshal(commands[0])
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "positional_args")
	assert.Panics(t, func() { withPositional(cmd, "id", true) })
}

func TestCatalogDoesNotAdvertiseCompletionDescriptionsAsInput(t *testing.T) {
	cmd := withPositional(&cobra.Command{
		Use: "export", ValidArgs: []string{"json\tMachine output", "text"},
		Annotations: map[string]string{"other": "keep"},
	}, "format", true)
	values := catalogPositionals(cmd)[0].PossibleValues
	assert.Equal(t, []string{"json", "text"}, values)
	for _, value := range values {
		require.NoError(t, cmd.ValidateArgs([]string{value}))
	}
	require.Error(t, cmd.ValidateArgs([]string{"json\tMachine output"}))
	assert.Equal(t, "keep", cmd.Annotations["other"])
}

// Pointers distinguish an omitted JSON boolean from an explicit false.
type emittedFlag struct {
	Long       string
	Required   *bool
	TakesValue *bool `json:"takes_value"`
}

type emittedCommand struct {
	Name     string
	Commands []emittedCommand
	Flags    []emittedFlag
}

func TestViolation_AGENT006_MissingCatalogPath(t *testing.T) {
	root := &cobra.Command{Use: "demo"}
	parent := &cobra.Command{Use: "invoice"}
	parent.AddCommand(&cobra.Command{Use: "validate ID", Run: func(*cobra.Command, []string) {}})
	root.AddCommand(parent, &cobra.Command{Use: "secret", Hidden: true, Run: func(*cobra.Command, []string) {}})
	commands := []emittedCommand{{Name: "invoice"}}
	require.EqualError(t, checkCatalogPaths(root, commands, ""), "missing visible command invoice validate")
	commands[0].Commands = []emittedCommand{{Name: "validate"}}
	require.NoError(t, checkCatalogPaths(root, commands, ""))
}

func TestViolation_AGENT006_MissingLocalFlag(t *testing.T) {
	root := &cobra.Command{Use: "demo"}
	for _, name := range []string{"customer", "invoice"} {
		parent := &cobra.Command{Use: name}
		child := &cobra.Command{Use: "validate", Run: func(*cobra.Command, []string) {}}
		child.Flags().String("label", "", "")
		require.NoError(t, child.MarkFlagRequired("label"))
		child.Flags().Bool("secret", false, "")
		require.NoError(t, child.Flags().MarkHidden("secret"))
		parent.AddCommand(child)
		root.AddCommand(parent)
	}
	yes, no := true, false
	flag := emittedFlag{Long: "label", Required: &yes, TakesValue: &yes}
	commands := []emittedCommand{
		{Name: "customer", Commands: []emittedCommand{{Name: "validate", Flags: []emittedFlag{flag}}}},
		{Name: "invoice", Commands: []emittedCommand{{Name: "validate"}}},
	}
	leaf := &commands[1].Commands[0]
	for _, tc := range []struct {
		flags  []emittedFlag
		reason string
	}{
		{nil, "missing flag"},
		{[]emittedFlag{flag, flag}, "duplicate flag"},
		{[]emittedFlag{{Long: "label", Required: &no, TakesValue: &yes}}, "expected required=true"},
		{[]emittedFlag{{Long: "label", Required: &yes, TakesValue: &no}}, "expected takes_value=true"},
	} {
		leaf.Flags = tc.flags
		require.EqualError(t, checkCatalogPaths(root, commands, ""), "invoice validate --label: "+tc.reason)
	}
	leaf.Flags = []emittedFlag{flag}
	require.NoError(t, checkCatalogPaths(root, commands, ""))
}

func checkCatalogFlags(set *pflag.FlagSet, flags []emittedFlag, path string) error {
	var mismatch error
	set.VisitAll(func(f *pflag.Flag) {
		if mismatch != nil || f.Hidden || f.Name == "help" || f.Name == "version" {
			return
		}
		label := path + " --" + f.Name
		var match *emittedFlag
		for i := range flags {
			if flags[i].Long != f.Name {
				continue
			}
			if match != nil {
				mismatch = fmt.Errorf("%s: duplicate flag", label)
				return
			}
			match = &flags[i]
		}
		annotation := f.Annotations[cobra.BashCompOneRequiredFlag]
		required := len(annotation) > 0 && annotation[0] == "true"
		takesValue := f.NoOptDefVal == ""
		switch {
		case match == nil:
			mismatch = fmt.Errorf("%s: missing flag", label)
		case match.Required == nil || *match.Required != required:
			mismatch = fmt.Errorf("%s: expected required=%t", label, required)
		case match.TakesValue == nil || *match.TakesValue != takesValue:
			mismatch = fmt.Errorf("%s: expected takes_value=%t", label, takesValue)
		}
	})
	return mismatch
}

// Walk Cobra independently of the catalog builder and its inclusion filter.
func checkCatalogPaths(parent *cobra.Command, commands []emittedCommand, prefix string) error {
	byName := make(map[string]emittedCommand, len(commands))
	for _, command := range commands {
		if _, exists := byName[command.Name]; exists {
			return fmt.Errorf("duplicate catalog command %s%s", prefix, command.Name)
		}
		byName[command.Name] = command
	}
	for _, child := range parent.Commands() {
		if child.Name() == "help" || !child.IsAvailableCommand() {
			continue
		}
		path := prefix + child.Name()
		entry, found := byName[child.Name()]
		if !found {
			return fmt.Errorf("missing visible command %s", path)
		}
		if err := checkCatalogFlags(child.LocalNonPersistentFlags(), entry.Flags, path); err != nil {
			return err
		}
		if err := checkCatalogPaths(child, entry.Commands, path+" "); err != nil {
			return err
		}
		delete(byName, child.Name())
	}
	for name := range byName {
		return fmt.Errorf("unexpected catalog command %s%s", prefix, name)
	}
	return nil
}

func TestCatalogJSONMatchesParser(t *testing.T) {
	// Isolate global Cobra flags and capture only the CLI's actual stdout.
	const child = "CKELETIN_TEST_CATALOG_JSON"
	if os.Getenv(child) == "1" {
		RootCmd.SetArgs([]string{"--output", "json", "catalog"})
		require.NoError(t, Execute())
		os.Exit(0)
	}
	home := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCatalogJSONMatchesParser$")
	cmd.Dir = home
	cmd.Env = isolateSubprocessEnv(home, child+"=1")
	stdout, err := cmd.Output()
	require.NoError(t, err, "%s", stdout)
	var envelope struct {
		Status  string `json:"status"`
		Command string `json:"command"`
		Data    struct {
			Commands    []emittedCommand
			GlobalFlags []emittedFlag `json:"global_flags"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(stdout, &envelope))
	require.Equal(t, "success", envelope.Status)
	require.Equal(t, "catalog", envelope.Command)
	require.NoError(t, checkCatalogFlags(RootCmd.PersistentFlags(), envelope.Data.GlobalFlags, "global"))
	require.NoError(t, checkCatalogPaths(RootCmd, envelope.Data.Commands, ""))
}
