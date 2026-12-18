package cmd

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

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
				c.Name()+" "+strings.Join(required, ","),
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
	}
	for _, tt := range tests {
		if diff := cmp.Diff(tt.want, describe(tt.path)); diff != "" {
			t.Errorf("%s (-want +got):\n%s", tt.path, diff)
		}
	}
}
