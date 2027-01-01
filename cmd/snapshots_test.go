package cmd

import (
	"io"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/auth"
	"github.com/google/go-cmp/cmp"
)

func TestSnapshotsLogin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("INTERACTIVE_NO_UPDATE_NOTIFIER", "1")
	savedKey, savedToken, savedCfg := apiKey, token, cfgFilePath
	t.Cleanup(func() {
		apiKey, token, cfgFilePath = savedKey, savedToken, savedCfg
		rootCmd.SetErr(nil)
	})
	rootCmd.SetErr(io.Discard)
	// A missing config file stops the reads before they reach the platform.
	global := []string{"snapshots", "--api-key", "pk:sk", "--cfg-file", home + "/missing.yaml"}
	refusal := auth.LoginRequiredError(reportWrites).Error()
	tests := []struct {
		args       []string
		needsLogin bool
	}{
		{[]string{"list"}, false},
		{[]string{"get", "Cost"}, false},
		{[]string{"files"}, false},
		{[]string{"download", "Cost"}, false},
		{[]string{"create", "--file", "snapshot.yaml"}, true},
		{[]string{"update", "Cost", "--file", "snapshot.yaml"}, true},
		{[]string{"delete", "Cost"}, true},
		{[]string{"generate", "Cost"}, true},
	}
	want, got := map[string]bool{}, map[string]bool{}
	for _, tt := range tests {
		rootCmd.SetArgs(append(global, tt.args...))
		_, err := rootCmd.ExecuteC()
		want[tt.args[0]], got[tt.args[0]] = tt.needsLogin, err != nil && err.Error() == refusal
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("commands refused with a project API key (-want +got):\n%s", diff)
	}
}
