package platform

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestAlertsPath(t *testing.T) {
	tests := []struct {
		orgID    string
		segments []string
		want     string
	}{
		{"org-1", nil, "/api/platform/v1/organizations/org-1/alerts"},
		{"org-1", []string{"rules"}, "/api/platform/v1/organizations/org-1/alerts/rules"},
		{
			"org/1",
			[]string{"channels", "ch 1", "test"},
			"/api/platform/v1/organizations/org%2F1/alerts/channels/ch%201/test",
		},
	}
	for _, tt := range tests {
		if got := alertsPath(tt.orgID, tt.segments...); got != tt.want {
			t.Errorf("alertsPath(%q, %q) = %q, want %q", tt.orgID, tt.segments, got, tt.want)
		}
	}
}

func TestAlertByID(t *testing.T) {
	list := json.RawMessage(`{"channels":[
		{"id":"a","kind":"slack","name":"ops","url":"[REDACTED]"},
		{"id":"b","kind":"webhook","name":"pager","url":"[REDACTED]","secret":"[REDACTED]",
		 "status":{"lastAttemptAt":"2026-12-01T10:00:00Z","lastError":"HTTP 500"}}]}`)
	secret, lastError := "[REDACTED]", "HTTP 500"

	tests := []struct {
		id       string
		want     AlertChannel
		notFound bool
	}{
		{id: "a", want: AlertChannel{ID: "a", AlertChannelBody: AlertChannelBody{
			Kind: "slack", Name: "ops", URL: "[REDACTED]",
		}}},
		{id: "b", want: func() AlertChannel {
			c := AlertChannel{ID: "b", AlertChannelBody: AlertChannelBody{
				Kind: "webhook", Name: "pager", URL: "[REDACTED]", Secret: &secret,
			}}
			at := "2026-12-01T10:00:00Z"
			c.Status = &struct {
				LastAttemptAt *string `json:"lastAttemptAt"`
				LastError     *string `json:"lastError"`
			}{&at, &lastError}
			return c
		}()},
		{id: "missing", notFound: true},
	}
	for _, tt := range tests {
		got, _, err := alertByID[AlertChannel](list, "channels", "alert channel", tt.id)
		var nf *NotFoundError
		if errors.As(err, &nf) != tt.notFound {
			t.Fatalf("alertByID(%q) error = %v, want not found %v", tt.id, err, tt.notFound)
		}
		if diff := cmp.Diff(tt.want, got); diff != "" {
			t.Errorf("alertByID(%q) mismatch (-want +got):\n%s", tt.id, diff)
		}
	}
}

func TestAlertChannelBodyJSON(t *testing.T) {
	secret := "s3cret"
	tests := []struct {
		body AlertChannelBody
		want string
	}{
		{
			AlertChannelBody{Kind: "slack", Name: "ops", URL: "https://hooks"},
			`{"kind":"slack","name":"ops","url":"https://hooks"}`,
		},
		{
			AlertChannelBody{Kind: "webhook", Name: "pager", URL: "[REDACTED]", Secret: &secret},
			`{"kind":"webhook","name":"pager","url":"[REDACTED]","secret":"s3cret"}`,
		},
	}
	for _, tt := range tests {
		got, err := json.Marshal(tt.body)
		if err != nil || string(got) != tt.want {
			t.Errorf("json.Marshal(%+v) = %s, %v; want %s", tt.body, got, err, tt.want)
		}
	}
}
