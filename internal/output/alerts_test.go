package output

import (
	"bytes"
	"io"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

func TestPrintAlerts(t *testing.T) {
	t.Setenv("TZ", "Europe/Madrid")
	str := func(v string) *string { return &v }
	channel := func(id, name, kind string, status *platform.AlertChannelStatus) platform.AlertChannel {
		return platform.AlertChannel{
			ID:               id,
			AlertChannelBody: platform.AlertChannelBody{Kind: kind, Name: name},
			Status:           status,
		}
	}
	webhook := channel("c2", "pager", "webhook", &platform.AlertChannelStatus{
		LastAttemptAt: str("2026-12-02T10:00:00Z"), LastError: str("HTTP 500"),
	})
	webhook.URL, webhook.Secret = "https://example.com/…hook", str("********")
	rules := func(r ...platform.AlertRule) func(io.Writer) error {
		return func(w io.Writer) error { return PrintAlertRuleList(w, r) }
	}
	channels := func(c ...platform.AlertChannel) func(io.Writer) error {
		return func(w io.Writer) error { return PrintAlertChannelList(w, c) }
	}

	tests := []struct {
		name  string
		print func(io.Writer) error
		want  string
	}{
		{"no rules", rules(), "No alert rules found.\n"},
		{
			"one rule",
			rules(platform.AlertRule{
				ID: "r1", Name: "Disk", Metric: "databaseDisk", Enabled: true, Breakdown: "project",
			}),
			"ID   NAME   METRIC         ENABLED   BREAKDOWN\n" +
				"r1   Disk   databaseDisk   true      project\n",
		},
		{
			"rule name escaped",
			rules(platform.AlertRule{ID: "r2", Name: "bad\x1bname", Metric: "spend"}),
			"ID   NAME       METRIC   ENABLED   BREAKDOWN\n" +
				"r2   bad�name   spend    false     \n",
		},
		{"no channels", channels(), "No alert channels found.\n"},
		{
			"one channel",
			channels(channel("c1", "ops", "slack", nil)),
			"ID   NAME   KIND    LAST ERROR\n" +
				"c1   ops    slack   \n",
		},
		{
			"channel name escaped, with last error",
			channels(channel("c3", "o\x1bps", "teams", nil), webhook),
			"ID   NAME    KIND      LAST ERROR\n" +
				"c3   o�ps    teams     \n" +
				"c2   pager   webhook   HTTP 500\n",
		},
		{
			"rule detail",
			func(w io.Writer) error {
				return PrintAlertRuleDetail(w, platform.AlertRule{
					ID: "r1", Name: "Disk", Metric: "databaseDisk", Enabled: true,
					Breakdown: "database", Targets: []string{"db1", "db2"},
					Thresholds: []float64{80, 92.5}, Remind: true,
					InApp:      platform.AlertNotification{On: true, Roles: []string{"Owners"}},
					Email:      platform.AlertNotification{},
					ChannelIDs: []string{},
				})
			},
			"ID:           r1\n" +
				"Name:         Disk\n" +
				"Metric:       databaseDisk\n" +
				"Enabled:      true\n" +
				"Breakdown:    database\n" +
				"Targets:      db1, db2\n" +
				"Thresholds:   80, 92.5\n" +
				"Window:       \n" +
				"Remind:       true\n" +
				"Recover:      false\n" +
				"In-App:       on; roles: Owners; people: none\n" +
				"Email:        off\n" +
				"Channels:     none\n",
		},
		{
			"rule detail with every target and channel",
			func(w io.Writer) error {
				return PrintAlertRuleDetail(w, platform.AlertRule{
					ID: "r2", Window: "1h",
					Email: platform.AlertNotification{On: true, Addresses: []string{"a@b.c"}},
				})
			},
			"ID:           r2\n" +
				"Name:         \n" +
				"Metric:       \n" +
				"Enabled:      false\n" +
				"Breakdown:    \n" +
				"Targets:      all\n" +
				"Thresholds:   \n" +
				"Window:       1h\n" +
				"Remind:       false\n" +
				"Recover:      false\n" +
				"In-App:       off\n" +
				"Email:        on; roles: none; addresses: a@b.c\n" +
				"Channels:     all\n",
		},
		{
			"webhook detail",
			func(w io.Writer) error { return PrintAlertChannelDetail(w, webhook) },
			"ID:             c2\n" +
				"Name:           pager\n" +
				"Kind:           webhook\n" +
				"URL:            https://example.com/…hook\n" +
				"Secret:         set\n" +
				"Last Attempt:   2026-12-02 11:00:00 CET\n" +
				"Last Error:     HTTP 500\n",
		},
		{
			"channel detail without status",
			func(w io.Writer) error {
				return PrintAlertChannelDetail(w, channel("c1", "ops", "slack", nil))
			},
			"ID:             c1\n" +
				"Name:           ops\n" +
				"Kind:           slack\n" +
				"URL:            \n" +
				"Secret:         not set\n" +
				"Last Attempt:   \n" +
				"Last Error:     \n",
		},
	}
	for _, tt := range tests {
		var buf bytes.Buffer
		if err := tt.print(&buf); err != nil || buf.String() != tt.want {
			t.Errorf("%s: got %q, %v\nwant %q", tt.name, buf.String(), err, tt.want)
		}
	}
}
