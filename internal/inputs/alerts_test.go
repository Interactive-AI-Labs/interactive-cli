package inputs

import (
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/google/go-cmp/cmp"
)

func TestReadAlertRule(t *testing.T) {
	tests := []struct {
		path, stdin, want, wantErr string
	}{
		{
			path:  "-",
			stdin: `{"name":"Disk","thresholds":[80]}`,
			want:  `{"name":"Disk","thresholds":[80]}`,
		},
		{
			path:  "-",
			stdin: "name: Disk\nchannelIds: null\n",
			want:  `{"channelIds":null,"name":"Disk"}`,
		},
		{path: "-", stdin: `{"name":`, wantErr: "failed to parse the alert rule as YAML/JSON"},
		{path: "-", stdin: `[]`, wantErr: "the alert rule must be a JSON object"},
		{path: "-", stdin: `null`, wantErr: "the alert rule must be a JSON object"},
		{path: "-", stdin: `"x"`, wantErr: "the alert rule must be a JSON object"},
		{path: "-", stdin: "", wantErr: "the alert rule must be a JSON object"},
		{path: "/nonexistent/rule.json", wantErr: "failed to read alert rule"},
	}
	for _, tt := range tests {
		got, err := ReadAlertRule(tt.path, strings.NewReader(tt.stdin))
		if tt.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("ReadAlertRule(%q) error = %v, want %q", tt.path, err, tt.wantErr)
			}
			continue
		}
		if err != nil || string(got) != tt.want {
			t.Errorf("ReadAlertRule(%q) = %s, %v; want %s", tt.path, got, err, tt.want)
		}
	}
}

func TestAlertChannelBody(t *testing.T) {
	str := func(v string) *string { return &v }
	saved := &platform.AlertChannelBody{
		Kind: "webhook", Name: "pager", URL: "https://example.com/…hook", Secret: str("********"),
	}
	tests := []struct {
		name    string
		saved   *platform.AlertChannelBody
		changes AlertChannelChanges
		want    platform.AlertChannelBody
	}{
		{
			name: "create",
			changes: AlertChannelChanges{
				Kind: str("slack"),
				Name: str("ops"),
				URL:  str("https://hooks"),
			},
			want: platform.AlertChannelBody{Kind: "slack", Name: "ops", URL: "https://hooks"},
		},
		{
			name:    "rename keeps the saved url and secret",
			saved:   saved,
			changes: AlertChannelChanges{Name: str("pager-2")},
			want: platform.AlertChannelBody{
				Kind: "webhook", Name: "pager-2", URL: "[REDACTED]", Secret: str("[REDACTED]"),
			},
		},
		{
			name:    "new url and secret",
			saved:   saved,
			changes: AlertChannelChanges{URL: str("https://new"), Secret: str("s3cret")},
			want: platform.AlertChannelBody{
				Kind: "webhook", Name: "pager", URL: "https://new", Secret: str("s3cret"),
			},
		},
	}
	for _, tt := range tests {
		if diff := cmp.Diff(tt.want, AlertChannelBody(tt.saved, tt.changes)); diff != "" {
			t.Errorf("%s: AlertChannelBody mismatch (-want +got):\n%s", tt.name, diff)
		}
	}
}
