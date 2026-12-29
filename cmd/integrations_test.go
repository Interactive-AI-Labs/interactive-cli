package cmd

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/google/go-cmp/cmp"
	"github.com/spf13/pflag"
)

func TestIntegrationPatch(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want platform.IntegrationUpdateRequest
	}{
		{"nothing", nil, platform.IntegrationUpdateRequest{}},
		{
			"values",
			[]string{
				"--agent", "ops", "--routine", "r", "--run-metadata", "env=dev",
				"--runs-per-hour", "5", "--pass-files=false",
			},
			platform.IntegrationUpdateRequest{
				"agent": "ops", "routine_id": "r", "run_metadata": map[string]any{"env": "dev"},
				"runs_per_hour": 5, "pass_files": false,
			},
		},
		{
			"cleared",
			[]string{"--clear-run-metadata", "--clear-runs-per-hour"},
			platform.IntegrationUpdateRequest{
				"run_metadata": map[string]any{}, "runs_per_hour": nil,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(func() {
				integrationUpdateCmd.Flags().VisitAll(func(f *pflag.Flag) { f.Changed = false })
				integrationRunMetadata = nil
			})
			if err := integrationUpdateCmd.ParseFlags(tt.args); err != nil {
				t.Fatal(err)
			}
			got, err := integrationPatch(integrationUpdateCmd)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("patch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestWaitForIntegration(t *testing.T) {
	const (
		waiting  = platform.IntegrationWaitingForSignIn
		tryAgain = "; try again with 'iai integrations connect bot'"
	)
	tests := []struct {
		name     string
		statuses []string // the last one repeats
		wantErr  string
	}{
		{"connected after a while", []string{waiting, waiting, platform.IntegrationConnected}, ""},
		{"already on", []string{platform.IntegrationActive}, ""},
		{
			"given up",
			[]string{waiting, platform.IntegrationDraft},
			"the sign-in was not completed" + tryAgain,
		},
		{"never finished", []string{waiting}, "timed out waiting for the sign-in" + tryAgain},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				calls := 0
				get := func() (platform.Integration, error) {
					status := tt.statuses[min(calls, len(tt.statuses)-1)]
					calls++
					return platform.Integration{Name: "bot", Status: status}, nil
				}
				_, err := waitForIntegration(
					context.Background(), get, time.Minute, time.Second,
				)
				if errText(err) != tt.wantErr {
					t.Errorf("error = %v, want %q", err, tt.wantErr)
				}
			})
		})
	}
}
