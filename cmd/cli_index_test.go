package cmd

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func TestCommandIndex(t *testing.T) {
	tests := []struct {
		leaf  string
		setup func(c *cobra.Command)
		want  string
	}{
		{"get", func(c *cobra.Command) {
			c.Parent().PersistentFlags().String("db", "", "")
			_ = c.Parent().MarkPersistentFlagRequired("db")
		}, "get [--db (required)]"},
		{"get", func(c *cobra.Command) {
			c.Flags().Int("cpu", 0, "CPU (max 7)")
			_ = c.MarkFlagRequired("cpu")
			indexFlag(c, "cpu", "max 7")
		}, "get [--cpu (required; max 7)]"},
		{"get", func(c *cobra.Command) {
			c.Flags().String("a", "", "")
			c.Flags().String("b", "", "")
			c.MarkFlagsOneRequired("b", "a")
		}, "get [(one of --a, --b)]"},
		{"get", func(c *cobra.Command) {
			c.Flags().Bool("json", false, "")
			c.Flags().Bool("yaml", false, "")
		}, "get [*]"},
		{"get", func(c *cobra.Command) { c.Flags().Bool("json", false, "") }, "get [--json]"},
		{"get", func(c *cobra.Command) {
			c.Flags().String("name", "", "")
			c.Flags().String("project", "", "")
			c.Flags().String("hide", "", "")
			_ = c.Flags().MarkHidden("hide")
		}, "get [--name]"},
		{"list", func(c *cobra.Command) {
			c.Flags().String("from", "", "From (ISO 8601, default: 7 days ago)")
			c.Flags().Int("limit", 0, "Items per page (max 100)")
			indexFlag(c, "limit", "max 100")
		}, "list [--from --limit (max 100)]"},
		{"logs", func(c *cobra.Command) {
			c.Flags().String("since", "", "Look back (max 72h, e.g. 1h)")
			c.Flags().Bool("follow", false, "Stream")
			indexFlag(c, "since", "max 72h")
		}, "logs [--follow --since (max 72h)]"},
		{"get <id> [rev]", func(*cobra.Command) {}, "get <id> [rev]"},
		{"get <id>", func(c *cobra.Command) {
			c.Long = "Takes the id only; there is no --x flag."
			indexCommand(c, "no --x")
		}, "get <id> (no --x)"},
		{"get", func(c *cobra.Command) {
			c.Flags().Bool("force", false, "")
			c.Flags().String("env", "", "Replaces the env")
			indexFlag(c, "env", "replaces")
		}, "get [--env (replaces) --force]"},
		{"get", func(c *cobra.Command) {
			c.Flags().Bool("script", false, "")
			c.Flags().Bool("json", false, "")
			c.Flags().Bool("yaml", false, "")
			c.MarkFlagsMutuallyExclusive("json", "yaml", "script")
		}, "get [--script (only one of --json, --script, --yaml) *]"},
		{"get", func(c *cobra.Command) {
			c.Flags().Bool("watch", false, "")
			c.Flags().Bool("json", false, "")
			c.Flags().Bool("yaml", false, "")
			c.MarkFlagsMutuallyExclusive("json", "yaml")
			c.MarkFlagsMutuallyExclusive("watch", "json")
		}, "get [--watch *]"},
		{"get", func(c *cobra.Command) {
			c.Flags().String("a", "", "")
			c.Flags().String("b", "", "")
			c.MarkFlagsOneRequired("a", "b")
			c.MarkFlagsMutuallyExclusive("a", "b")
		}, "get [(exactly one of --a, --b)]"},
		{"get", func(c *cobra.Command) {
			for _, name := range []string{"a", "b", "old", "columns"} {
				c.Flags().String(name, "", "")
			}
			_ = c.Flags().MarkDeprecated("old", "use --a")
			c.MarkFlagsOneRequired("a", "b", "old")
			c.MarkFlagsMutuallyExclusive("a", "b", "columns")
		}, "get [(exactly one of --a, --b)]"},
		{"get", func(c *cobra.Command) {
			for _, name := range []string{"a", "b", "c", "d", "e"} {
				c.Flags().String(name, "", "")
			}
			c.MarkFlagsMutuallyExclusive("c", "a")
			c.MarkFlagsMutuallyExclusive("a", "b")
			c.MarkFlagsMutuallyExclusive("d", "e")
		}, "get [--a --b --c --d --e (--a excludes --b, --c) (only one of --d, --e)]"},
		{"get", func(c *cobra.Command) {
			for _, name := range []string{"a", "old", "summary", "columns"} {
				c.Flags().String(name, "", "")
			}
			_ = c.Flags().MarkDeprecated("old", "use --a")
			c.MarkFlagsMutuallyExclusive("a", "old")
			c.MarkFlagsMutuallyExclusive("summary", "columns")
		}, "get [--a --summary]"},
		{"get", func(c *cobra.Command) {
			for _, name := range []string{"script", "pyproject", "env"} {
				c.Flags().String(name, "", "")
			}
			c.MarkFlagsRequiredTogether("script", "pyproject")
		}, "get [(--pyproject and --script together) --env]"},
	}
	for _, tt := range tests {
		root, leaf := indexFixture(tt.leaf)
		tt.setup(leaf)

		lines := strings.Split(commandIndex(root, "1.2.3"), "\n")
		if got, want := lines[3], "things (Manage things): "+tt.want; got != want {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	}
}

func TestIndexJSONShape(t *testing.T) {
	root, leaf := indexFixture("get")
	indexJSONShape(leaf.Parent(), "env")

	lines := strings.Split(commandIndex(root, "1.2.3"), "\n")
	if got, want := lines[3], "things (Manage things; --json env): get"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// Stated once in the header, so each must hold wherever both flags exist.
var headerConflicts = [][2]string{
	{"json", "watch"},
	{"watch", "yaml"},
	{"fields", "raw"},
	{"all-fields", "raw"},
	{"all-fields", "fields"},
	{"decode", "fields"},
	{"all-fields", "decode"},
}

// Covered by the header's `*` legend.
var headerOutputConflicts = [][2]string{{"json", "yaml"}, {"columns", "json"}, {"columns", "yaml"}}

// Every stated conflict holds, and every dropped conflict is stated.
func TestIndexHeaderConflictsHold(t *testing.T) {
	sorted := func(p [2]string) [2]string {
		if p[0] > p[1] {
			p[0], p[1] = p[1], p[0]
		}
		return p
	}
	stated := map[[2]string]bool{}
	for _, pair := range append(headerConflicts, headerOutputConflicts...) {
		stated[sorted(pair)] = true
	}
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		exclusive := map[[2]string]bool{}
		c.Flags().VisitAll(func(f *pflag.Flag) {
			for _, group := range f.Annotations[mutuallyExclusiveAnnotation] {
				raw := strings.Fields(group)
				for i, a := range raw {
					for _, b := range raw[i+1:] {
						exclusive[sorted([2]string{a, b})] = true
					}
				}
				names := conflictNames(c.Flags(), group)
				if len(names) < 2 || !allHeaderFlags(names) {
					continue
				}
				for i, a := range names {
					for _, b := range names[i+1:] {
						if !stated[[2]string{a, b}] {
							t.Errorf(
								"%s: the index drops --%s/--%s but the header doesn't state it",
								c.CommandPath(), a, b,
							)
						}
					}
				}
			}
		})
		for _, pair := range headerConflicts {
			if c.Flags().Lookup(pair[0]) != nil && c.Flags().Lookup(pair[1]) != nil &&
				!exclusive[sorted(pair)] {
				t.Errorf(
					"%s: header says --%s and --%s conflict, but they don't",
					c.CommandPath(),
					pair[0],
					pair[1],
				)
			}
		}
		for _, child := range c.Commands() {
			walk(child)
		}
	}
	walk(rootCmd)
}

// A note the help doesn't say must be dropped, not printed.
func TestIndexNotesRejectUnquoted(t *testing.T) {
	tests := []struct {
		name     string
		annotate func(c *cobra.Command)
	}{
		{"unknown flag", func(c *cobra.Command) { indexFlag(c, "nope", "max 100") }},
		{"flag note not in help", func(c *cobra.Command) { indexFlag(c, "limit", "max 100") }},
		{"command note not in help", func(c *cobra.Command) { indexCommand(c, "no --x") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func(errs []error) { flagSetupErrs = errs }(flagSetupErrs)
			flagSetupErrs = nil

			root, leaf := indexFixture("get")
			leaf.Flags().Int("limit", 0, "Items per page")
			tt.annotate(leaf)

			if len(flagSetupErrs) != 1 {
				t.Fatalf("recorded %d errors, want 1", len(flagSetupErrs))
			}
			lines := strings.Split(commandIndex(root, "1.2.3"), "\n")
			if got, want := lines[3], "things (Manage things): get [--limit]"; got != want {
				t.Errorf("rejected note reached the index\ngot  %q\nwant %q", got, want)
			}
		})
	}
}

func TestFlagSetupRecordsNoErrors(t *testing.T) {
	if err := errors.Join(flagSetupErrs...); err != nil {
		t.Fatal(err)
	}
}

func indexFixture(use string) (root, leaf *cobra.Command) {
	root = &cobra.Command{Use: "iai"}
	group := &cobra.Command{Use: "things", Short: "Manage things (tables)"}
	leaf = &cobra.Command{Use: use, Run: func(*cobra.Command, []string) {}}
	root.AddCommand(group)
	group.AddCommand(leaf)
	return root, leaf
}

// Groups whose --json output is bare.
var bareJSONGroups = map[string]bool{
	"alerts":        true,
	"api-keys":      true,
	"billing":       true,
	"channels":      true,
	"collections":   true,
	"databases":     true,
	"images":        true,
	"jobs":          true,
	"organizations": true,
	"projects":      true,
	"replicas":      true,
	"reports":       true,
	"secrets":       true,
	"services":      true,
	"stacks":        true,
	"usage":         true,
}

// Shapes can't be quoted from help, so every --json group must pick one.
func TestIndexJSONShapeCoversEveryGroup(t *testing.T) {
	jsonGroups := map[string]bool{}
	for _, group := range indexableChildren(rootCmd) {
		jsonGroups[group.Name()] = hasJSONLeaf(group)
	}
	for name := range bareJSONGroups {
		if !jsonGroups[name] {
			t.Errorf("bareJSONGroups lists %s, which has no --json command", name)
		}
	}
	for _, group := range indexableChildren(rootCmd) {
		shaped := group.Annotations[jsonShapeAnnotation] != ""
		if hasJSONLeaf(group) && shaped == bareJSONGroups[group.Name()] {
			t.Errorf(
				"%s: call indexJSONShape or list it in bareJSONGroups, not both or neither",
				group.Name(),
			)
		}
	}
}

func hasJSONLeaf(c *cobra.Command) bool {
	if c.Runnable() && c.LocalFlags().Lookup("json") != nil {
		return true
	}
	for _, child := range c.Commands() {
		if hasJSONLeaf(child) {
			return true
		}
	}
	return false
}

// The header says --env and --data take NAME=VALUE; every such flag's help must agree.
func TestIndexHeaderKeyValueFlagsHold(t *testing.T) {
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		for _, name := range []string{"env", "data"} {
			if f := c.LocalFlags().Lookup(name); f != nil && !strings.Contains(f.Usage, "=VALUE") {
				t.Errorf("%s --%s: help doesn't say =VALUE: %q", c.CommandPath(), name, f.Usage)
			}
		}
		for _, child := range c.Commands() {
			walk(child)
		}
	}
	walk(rootCmd)
}

func TestCommandKinds(t *testing.T) {
	empty := map[string]string{}
	tests := []struct {
		name, group, use string
		aliases          []string
		want             commandTable
		wantErr          bool
	}{
		{
			"alias",
			"",
			"list",
			[]string{"ls"},
			commandTable{
				map[string]string{"things list": "read"},
				map[string]string{"things ls": "things list"},
			},
			false,
		},
		{
			"local", "", "port-forward", nil,
			commandTable{map[string]string{"things port-forward": "local"}, empty},
			false,
		},
		{"unknown word", "", "frobnicate", nil, commandTable{empty, empty}, true},
		{
			"help-only group", "things", "list", nil,
			commandTable{map[string]string{"things list": "read"}, empty},
			false,
		},
		{
			"group with arguments",
			"list <name>",
			"list",
			nil,
			commandTable{map[string]string{"list": "read", "list list": "read"}, empty},
			false,
		},
		{
			"group with arguments, unknown word",
			"things <name>",
			"list",
			nil,
			commandTable{map[string]string{"things list": "read"}, empty},
			true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root, leaf := indexFixture(tc.use)
			leaf.Aliases = tc.aliases
			if tc.group != "" {
				leaf.Parent().Use = tc.group
				leaf.Parent().Run = func(*cobra.Command, []string) {}
			}
			got, err := commandKinds(root)
			if !reflect.DeepEqual(got, tc.want) || (err != nil) != tc.wantErr {
				t.Fatalf("got %v, %v; want %v, error %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestCommandKindsCoverEveryCommand(t *testing.T) {
	if _, err := commandKinds(rootCmd); err != nil {
		t.Fatal(err)
	}
}
