package output

import (
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/google/go-cmp/cmp"
)

func TestAlertRuleRows(t *testing.T) {
	rules := []platform.AlertRule{
		{ID: "r1", Name: "Disk", Metric: "databaseDisk", Enabled: true, Breakdown: "organisation"},
		{ID: "r2", Name: "bad\x1bname", Metric: "spend", Breakdown: "project"},
	}
	want := [][]string{
		{"r1", "Disk", "databaseDisk", "true", "organisation"},
		{"r2", Printable("bad\x1bname"), "spend", "false", "project"},
	}
	if diff := cmp.Diff(want, alertRuleRows(rules)); diff != "" {
		t.Errorf("alertRuleRows mismatch (-want +got):\n%s", diff)
	}
}

func TestAlertChannelRows(t *testing.T) {
	lastError := "HTTP 500"
	withError := platform.AlertChannel{ID: "c2"}
	withError.Name, withError.Kind = "pager", "webhook"
	withError.Status = &struct {
		LastAttemptAt *string `json:"lastAttemptAt"`
		LastError     *string `json:"lastError"`
	}{LastError: &lastError}
	channels := []platform.AlertChannel{
		{ID: "c1", AlertChannelBody: platform.AlertChannelBody{Kind: "slack", Name: "ops"}},
		withError,
	}
	want := [][]string{{"c1", "ops", "slack", ""}, {"c2", "pager", "webhook", "HTTP 500"}}
	if diff := cmp.Diff(want, alertChannelRows(channels)); diff != "" {
		t.Errorf("alertChannelRows mismatch (-want +got):\n%s", diff)
	}
}
