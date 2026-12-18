package cmd

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Both roots carry the same subcommands; only the alerts alias is deprecated.
func TestChannelsCommandTree(t *testing.T) {
	describe := func(path string) []string {
		parent, _, err := rootCmd.Find(strings.Fields(path))
		if err != nil {
			t.Fatalf("Find(%q): %v", path, err)
		}
		var got []string
		for _, c := range parent.Commands() {
			if c.Name() == "help" || c.Name() == "completion" {
				continue
			}
			var required []string
			c.Flags().VisitAll(func(f *pflag.Flag) {
				if f.Annotations[cobra.BashCompOneRequiredFlag] != nil {
					required = append(required, f.Name)
				}
			})
			got = append(got, strings.Join(strings.Fields(
				c.Name()+" "+strings.Join(required, ",")+" "+c.Deprecated,
			), " "))
		}
		slices.Sort(got)
		return got
	}
	tests := []struct {
		path string
		want []string
	}{
		{"channels", []string{
			"create kind,name,url", "delete", "get", "list", "send message,title", "test", "update",
		}},
		{"alerts channels", []string{
			"create kind,name,url use 'iai channels create' instead",
			"delete use 'iai channels delete' instead",
			"get use 'iai channels get' instead",
			"list use 'iai channels list' instead",
			"send message,title use 'iai channels send' instead",
			"test use 'iai channels test' instead",
			"update use 'iai channels update' instead",
		}},
	}
	for _, tt := range tests {
		if diff := cmp.Diff(tt.want, describe(tt.path)); diff != "" {
			t.Errorf("%s (-want +got):\n%s", tt.path, diff)
		}
	}
}
