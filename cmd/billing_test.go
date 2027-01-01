package cmd

import (
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/spf13/pflag"
)

func TestBillingCommandsStopBeforeAnyCall(t *testing.T) {
	const loginRequired = "this command requires iai login or JWT authentication; " +
		"API key authentication is not supported for "
	const bothDates = "if any flags in the group [start-date end-date] are set " +
		"they must all be set; missing "
	const emptyDate = "if any flags in the group [start-date end-date] are set " +
		"they must all be set; empty "
	tests := []struct {
		args, apiKey, token string
		period              platform.CostSummaryOptions
		want                string
	}{
		{args: "billing get", apiKey: "pk:sk", want: loginRequired + "billing"},
		{args: "usage get", apiKey: "pk:sk", want: loginRequired + "usage"},
		{
			args:   "usage get --start-date 2026-11-01",
			token:  "jwt",
			period: platform.CostSummaryOptions{StartDate: "2026-11-01"},
			want:   bothDates + "[end-date]",
		},
		{
			args:   "usage get --end-date 2026-11-30",
			token:  "jwt",
			period: platform.CostSummaryOptions{EndDate: "2026-11-30"},
			want:   bothDates + "[start-date]",
		},
		{
			args:   "usage get --start-date= --end-date 2026-11-30",
			token:  "jwt",
			period: platform.CostSummaryOptions{EndDate: "2026-11-30"},
			want:   emptyDate + "[start-date]",
		},
		{
			args:   "usage get --start-date 2026-11-01 --end-date=",
			token:  "jwt",
			period: platform.CostSummaryOptions{StartDate: "2026-11-01"},
			want:   emptyDate + "[end-date]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("INTERACTIVE_NO_UPDATE_NOTIFIER", "1")
			savedHost, savedKey, savedToken, savedCache := hostname, apiKey, token, cacheNames
			t.Cleanup(func() {
				hostname, apiKey, token, cacheNames = savedHost, savedKey, savedToken, savedCache
				usagePeriod = platform.CostSummaryOptions{}
				usageGetCmd.Flags().VisitAll(func(f *pflag.Flag) { f.Changed = false })
			})
			// Nothing listens on this port, so a command that fails to stop still reaches no platform.
			hostname, apiKey, token = "http://127.0.0.1:1", tt.apiKey, tt.token
			rootCmd.SetArgs(strings.Fields(tt.args))
			err := rootCmd.Execute()
			if err == nil || err.Error() != tt.want || usagePeriod != tt.period {
				t.Errorf("got %v and %+v, want %q and %+v", err, usagePeriod, tt.want, tt.period)
			}
		})
	}
}
