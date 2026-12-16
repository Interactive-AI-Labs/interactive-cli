package cmd

import (
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/google/go-cmp/cmp"
	"github.com/spf13/pflag"
)

func TestServiceLogsOptions(t *testing.T) {
	tests := []struct {
		args []string
		want deployment.LogsOptions
	}{
		{[]string{"--message", "fail|timeout"}, deployment.LogsOptions{Message: "fail|timeout"}},
		{
			[]string{"--level", "warn", "--since", "3h"},
			deployment.LogsOptions{Level: "warn", Since: "3h"},
		},
		{
			[]string{"-f", "--limit", "10", "--message", "x"},
			deployment.LogsOptions{Follow: true, Limit: 10, Message: "x"},
		},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			t.Cleanup(func() {
				servLogsOptions = deployment.LogsOptions{}
				servLogsCmd.Flags().VisitAll(func(f *pflag.Flag) { f.Changed = false })
			})
			if err := servLogsCmd.ParseFlags(tt.args); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, servLogsOptions); diff != "" {
				t.Error(diff)
			}
		})
	}
}
