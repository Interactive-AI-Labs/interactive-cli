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
		{"id":"a","kind":"slack","name":"ops","url":"https://hooks.slack.com/…abcd"},
		{"id":"b","kind":"webhook","name":"pager","url":"https://example.com/…hook","secret":"********",
		 "status":{"lastAttemptAt":"2026-12-01T10:00:00Z","lastError":"HTTP 500"}}]}`)
	secret, lastAttempt, lastError := "********", "2026-12-01T10:00:00Z", "HTTP 500"

	tests := []struct {
		id       string
		want     AlertChannel
		notFound bool
	}{
		{id: "a", want: AlertChannel{ID: "a", AlertChannelBody: AlertChannelBody{
			Kind: "slack", Name: "ops", URL: "https://hooks.slack.com/…abcd",
		}}},
		{id: "b", want: func() AlertChannel {
			c := AlertChannel{ID: "b", AlertChannelBody: AlertChannelBody{
				Kind: "webhook", Name: "pager", URL: "https://example.com/…hook", Secret: &secret,
			}}
			c.Status = &AlertChannelStatus{LastAttemptAt: &lastAttempt, LastError: &lastError}
			return c
		}()},
		{id: "missing", notFound: true},
	}
	for _, tt := range tests {
		got, _, err := alertByID[AlertChannel](list, "channels", "channel", tt.id)
		var nf *NotFoundError
		if errors.As(err, &nf) != tt.notFound {
			t.Fatalf("alertByID(%q) error = %v, want not found %v", tt.id, err, tt.notFound)
		}
		if diff := cmp.Diff(tt.want, got); diff != "" {
			t.Errorf("alertByID(%q) mismatch (-want +got):\n%s", tt.id, diff)
		}
	}
}

func TestChannelsPath(t *testing.T) {
	tests := []struct {
		segments []string
		want     string
	}{
		{nil, "/api/platform/v1/organizations/org%2F1/channels"},
		{[]string{"ch 1"}, "/api/platform/v1/organizations/org%2F1/channels/ch%201"},
		{[]string{"ch-1", "test"}, "/api/platform/v1/organizations/org%2F1/channels/ch-1/test"},
		{[]string{"ch-1", "send"}, "/api/platform/v1/organizations/org%2F1/channels/ch-1/send"},
	}
	for _, tt := range tests {
		if got := channelsPath("org/1", tt.segments...); got != tt.want {
			t.Errorf("channelsPath(%q) = %q, want %q", tt.segments, got, tt.want)
		}
	}
}

func TestChannelMessageBody(t *testing.T) {
	tests := []struct {
		msg  ChannelMessage
		want string
	}{
		{
			ChannelMessage{Title: "Deploy", Message: "v1 is live"},
			`{"title":"Deploy","message":"v1 is live"}`,
		},
		{ChannelMessage{}, `{"title":"","message":""}`},
		{
			ChannelMessage{Title: "T", Message: "M", To: []string{"Owners", "ana@x.io"}},
			`{"title":"T","message":"M","to":["Owners","ana@x.io"]}`,
		},
	}
	for _, tt := range tests {
		got, _ := json.Marshal(tt.msg)
		if string(got) != tt.want {
			t.Errorf("json.Marshal(%+v) = %s, want %s", tt.msg, got, tt.want)
		}
	}
}
