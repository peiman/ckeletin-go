package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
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
	fs.String("color", "", "optional value")
	fs.Lookup("color").NoOptDefVal = "auto"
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
	assert.False(t, byName["color"].TakesValue)
	require.NoError(t, fs.Parse([]string{"--color"}))
	assert.Equal(t, "auto", fs.Lookup("color").Value.String())
	assert.Equal(t, "fast", byName["mode"].Default)
}

func TestCatalogExcludesHiddenCommands(t *testing.T) {
	root := &cobra.Command{Use: "trial"}
	root.AddCommand(&cobra.Command{Use: "secret", Hidden: true, Run: func(*cobra.Command, []string) {}})
	got := buildCatalog(root)
	require.Empty(t, got.Commands)
	for _, row := range got.ParserExits {
		require.NotContains(t, row.Path, "secret")
	}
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
	root := &cobra.Command{Use: "trial"}
	root.AddCommand(cmd)
	commands := buildCatalog(root).Commands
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
	Short      string
	Required   *bool
	TakesValue *bool `json:"takes_value"`
}

type emittedExit struct {
	Path     []string
	Flags    []emittedFlag
	Commands []emittedCommand
}

type emittedCatalog struct {
	Name        string
	Commands    []emittedCommand
	GlobalFlags []emittedFlag `json:"global_flags"`
	RootFlags   []emittedFlag `json:"root_flags"`
	ParserExits []emittedExit `json:"parser_exits"`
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
	leaf.Flags = append(leaf.Flags, emittedFlag{Long: "invented"})
	require.ErrorContains(t, checkCatalogPaths(root, commands, ""), "unexpected flag")
	leaf.Flags = []emittedFlag{flag}
	commands = append(commands, emittedCommand{Name: "invented"})
	require.ErrorContains(t, checkCatalogPaths(root, commands, ""), "unexpected catalog command")
}

func checkCatalogFlags(set *pflag.FlagSet, flags []emittedFlag, path string) error {
	remaining := make(map[string]emittedFlag)
	for _, flag := range flags {
		if _, ok := remaining[flag.Long]; ok {
			return fmt.Errorf("%s --%s: duplicate flag", path, flag.Long)
		}
		remaining[flag.Long] = flag
	}
	var mismatch error
	set.VisitAll(func(f *pflag.Flag) {
		if mismatch != nil || f.Hidden {
			return
		}
		label := path + " --" + f.Name
		match, found := remaining[f.Name]
		delete(remaining, f.Name)
		annotation := f.Annotations[cobra.BashCompOneRequiredFlag]
		required := len(annotation) > 0 && annotation[0] == "true"
		takesValue := f.NoOptDefVal == ""
		switch {
		case !found:
			mismatch = fmt.Errorf("%s: missing flag", label)
		case match.Short != f.Shorthand:
			mismatch = fmt.Errorf("%s: expected short=%s", label, f.Shorthand)
		case match.Required == nil || *match.Required != required:
			mismatch = fmt.Errorf("%s: expected required=%t", label, required)
		case match.TakesValue == nil || *match.TakesValue != takesValue:
			mismatch = fmt.Errorf("%s: expected takes_value=%t", label, takesValue)
		}
	})
	if mismatch != nil {
		return mismatch
	}
	for name := range remaining {
		return fmt.Errorf("%s --%s: unexpected flag", path, name)
	}
	return nil
}

// Split the flag sets by how Cobra handles them at execution time.
func parserFlags(c *cobra.Command) (regular, controls *pflag.FlagSet) {
	c.InitDefaultHelpFlag()
	c.InitDefaultVersionFlag()
	regular = pflag.NewFlagSet("regular", pflag.ContinueOnError)
	controls = pflag.NewFlagSet("controls", pflag.ContinueOnError)
	c.LocalFlags().VisitAll(func(f *pflag.Flag) {
		switch {
		case !c.HasParent() && c.PersistentFlags().Lookup(f.Name) == f:
			return
		case f == c.Flags().Lookup("help"), c.Version != "" && f == c.Flags().Lookup("version"):
			controls.AddFlag(f)
		default:
			regular.AddFlag(f)
		}
	})
	return regular, controls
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
		if !child.IsAvailableCommand() {
			continue
		}
		path := prefix + child.Name()
		entry, found := byName[child.Name()]
		if !found {
			return fmt.Errorf("missing visible command %s", path)
		}
		regular, _ := parserFlags(child)
		if err := checkCatalogFlags(regular, entry.Flags, path); err != nil {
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
		Status  string         `json:"status"`
		Command string         `json:"command"`
		Data    emittedCatalog `json:"data"`
	}
	require.NoError(t, json.Unmarshal(stdout, &envelope))
	require.Equal(t, "success", envelope.Status)
	require.Equal(t, "catalog", envelope.Command)
	require.Equal(t, RootCmd.Name(), envelope.Data.Name)
	verifyCatalog(t, RootCmd, envelope.Data)

	// Callers decoding the original dispatch schema can still read this data.
	var legacy struct{ Data catalog.Catalog }
	require.NoError(t, json.Unmarshal(stdout, &legacy))
	require.Equal(t, envelope.Data.Name, legacy.Data.Name)
	require.Len(t, legacy.Data.Commands, len(envelope.Data.Commands))
	require.Len(t, legacy.Data.GlobalFlags, len(envelope.Data.GlobalFlags))
}

func verifyCatalog(t *testing.T, root *cobra.Command, data emittedCatalog) {
	t.Helper()
	root.InitDefaultHelpCmd()
	regular, _ := parserFlags(root)
	require.NoError(t, checkCatalogFlags(root.PersistentFlags(), data.GlobalFlags, "global"))
	require.NoError(t, checkCatalogFlags(regular, data.RootFlags, "root"))
	require.NoError(t, checkCatalogPaths(root, data.Commands, ""))

	rows := map[string]emittedExit{}
	for _, row := range data.ParserExits {
		require.NotNil(t, row.Path)
		key := strings.Join(row.Path, "\x00")
		require.NotContains(t, rows, key)
		rows[key] = row
	}
	var visit func(*cobra.Command, []string)
	visit = func(c *cobra.Command, path []string) {
		key := strings.Join(path, "\x00")
		row, found := rows[key]
		delete(rows, key)
		_, controls := parserFlags(c)
		var topics []string
		for _, child := range c.Commands() {
			if !child.IsAvailableCommand() {
				if child.Name() != "help" || child.Hidden || child.Deprecated != "" || !child.Runnable() {
					continue
				}
				topics = append(topics, child.Name())
			}
			visit(child, append(path, child.Name()))
		}
		if !controls.HasAvailableFlags() && len(topics) == 0 {
			require.False(t, found)
			return
		}
		require.True(t, found, "missing parser exits at %v", path)
		require.NotNil(t, row.Flags)
		require.NotNil(t, row.Commands)
		require.NoError(t, checkCatalogFlags(controls, row.Flags, c.CommandPath()))
		var reported []string
		for _, topic := range row.Commands {
			require.Empty(t, topic.Commands)
			require.Empty(t, topic.Flags)
			reported = append(reported, topic.Name)
		}
		require.ElementsMatch(t, topics, reported)
	}
	visit(root, nil)
	require.Empty(t, rows, "unexpected parser exits")
}

func TestCatalogRootScope(t *testing.T) {
	newRoot := func() *cobra.Command {
		root := &cobra.Command{Use: "trial", Version: "v1", SilenceErrors: true, SilenceUsage: true}
		root.Flags().String("region", "", "root only")
		root.Flags().Bool("private", false, "hidden")
		require.NoError(t, root.Flags().MarkHidden("private"))
		require.NoError(t, root.MarkFlagRequired("region"))
		child := &cobra.Command{Use: "child", Run: func(*cobra.Command, []string) {}}
		child.Flags().String("version", "", "a revision to read")
		root.AddCommand(child)
		return root
	}
	root := newRoot()
	data, err := json.Marshal(buildCatalog(root))
	require.NoError(t, err)
	var got emittedCatalog
	require.NoError(t, json.Unmarshal(data, &got))
	verifyCatalog(t, root, got)
	require.Len(t, got.RootFlags, 1)
	require.Equal(t, "region", got.RootFlags[0].Long)
	require.True(t, *got.RootFlags[0].Required)
	require.Empty(t, got.GlobalFlags)
	require.Len(t, got.Commands, 1)
	require.Len(t, got.Commands[0].Flags, 1)
	require.Equal(t, "version", got.Commands[0].Flags[0].Long)

	// A fresh parser prevents one invocation's flags from affecting the next.
	for _, test := range []struct {
		args     string
		output   string
		rejected bool
	}{
		{"--region east --version", "trial version v1", false},
		{"--region east child", "", true},
		{"child --region east", "", true},
		{"child --version rev", "", false},
		{"child --help", "trial child", false},
		{"help child", "trial child", false},
	} {
		c := newRoot()
		var out bytes.Buffer
		c.SetOut(&out)
		c.SetArgs(strings.Fields(test.args))
		err := c.Execute()
		if test.rejected {
			require.ErrorContains(t, err, "unknown flag: --region", test.args)
			continue
		}
		require.NoError(t, err, test.args)
		if test.output == "" {
			require.Empty(t, out.String())
		} else {
			require.Contains(t, out.String(), test.output)
		}
	}
}
