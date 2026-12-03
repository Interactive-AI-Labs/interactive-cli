package inputs

import (
	"strings"
	"testing"
)

func TestReadAlertRule(t *testing.T) {
	tests := []struct {
		path, stdin, want, wantErr string
	}{
		{path: "-", stdin: `{"name":"Disk"}`, want: `{"name":"Disk"}`},
		{path: "-", stdin: `{"name":`, wantErr: "the alert rule is not valid JSON"},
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
