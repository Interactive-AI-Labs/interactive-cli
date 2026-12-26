package platform

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/go-querystring/query"
)

func TestIntegrationPath(t *testing.T) {
	const base = "/api/platform/v1/organizations/org/projects/proj"
	tests := []struct {
		name, resource string
		segments       []string
		want           string
	}{
		{"collection", "integration-catalog", nil, base + "/integration-catalog"},
		{
			"action", "integrations",
			[]string{"orders", "events", "e1", "retry"},
			base + "/integrations/orders/events/e1/retry",
		},
		{"escapes a name", "integrations", []string{"a/b"}, base + "/integrations/a%2Fb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := integrationPath("org", "proj", tt.resource, tt.segments...); got != tt.want {
				t.Errorf("path = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestIntegrationCreateRequestJSON(t *testing.T) {
	runs := 60
	tests := []struct {
		name string
		req  IntegrationCreateRequest
		want string
	}{
		{
			"leaves out what is unset",
			IntegrationCreateRequest{Name: "bot", CatalogID: "telegram", Agent: "support"},
			`{"name":"bot","catalog_id":"telegram","agent":"support"}`,
		},
		{
			"automation",
			IntegrationCreateRequest{
				Name: "orders", CatalogID: "webhook", Agent: "ops", Kind: "automation",
				RoutineID: "new-order", Settings: map[string]any{"path": "x"},
				RunMetadata: map[string]any{"env": "dev"}, RunsPerHour: &runs,
			},
			`{"name":"orders","catalog_id":"webhook","agent":"ops","kind":"automation",` +
				`"routine_id":"new-order","settings":{"path":"x"},` +
				`"run_metadata":{"env":"dev"},"runs_per_hour":60}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.req)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("body = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestIntegrationListQueries(t *testing.T) {
	tests := []struct {
		name string
		opts any
		want string
	}{
		{"nothing set", IntegrationEventListOptions{}, ""},
		{
			"events",
			IntegrationEventListOptions{State: "failed", Limit: 5, Before: "e9"},
			"before=e9&limit=5&state=failed",
		},
		{
			"conversations",
			IntegrationConversationListOptions{Waiting: true, Integration: "bot", Limit: 50},
			"integration=bot&limit=50&waiting=true",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := query.Values(tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			if got.Encode() != tt.want {
				t.Errorf("query = %s, want %s", got.Encode(), tt.want)
			}
		})
	}
}

func TestFindIntegrationCatalogEntry(t *testing.T) {
	entries := []IntegrationCatalogEntry{{ID: "telegram"}, {ID: "slack"}}
	for _, tt := range []struct{ id, wantErr string }{
		{"slack", ""},
		{"fax", `no catalog entry "fax" — see 'iai integrations catalog'`},
	} {
		entry, err := FindIntegrationCatalogEntry(entries, tt.id)
		if tt.wantErr != "" {
			if err == nil || err.Error() != tt.wantErr {
				t.Errorf("%s: error = %v, want %q", tt.id, err, tt.wantErr)
			}
			continue
		}
		if err != nil || entry.ID != tt.id {
			t.Errorf("%s: got %v, %v", tt.id, entry, err)
		}
	}
}

func TestIntegrationNeedsConnect(t *testing.T) {
	for status, want := range map[string]bool{
		IntegrationDraft: true, IntegrationWaitingForSignIn: true,
		IntegrationConnected: false, IntegrationActive: false,
	} {
		if got := (Integration{Status: status}).NeedsConnect(); got != want {
			t.Errorf("%s: got %t, want %t", status, got, want)
		}
	}
}

func TestIntegrationListRefusal(t *testing.T) {
	const notHere = `{"detail":"Integrations are not available in this environment"}`
	tests := []struct {
		name            string
		status          int
		body, want      string
		wantUnavailable bool
	}{
		{
			"not configured",
			503,
			notHere,
			"Integrations are not available in this environment",
			true,
		},
		{"older platform", 404, `{"detail":"Not Found"}`, "Not Found", true},
		{
			"service down", 503, `{"detail":"The integrations service did not answer"}`,
			"The integrations service did not answer", false,
		},
		{
			"connection lost",
			503,
			"upstream connect error or disconnect/reset before headers. reset reason: connection termination",
			"failed to list integrations: the connection to the platform dropped",
			false,
		},
		{"refused", 403, `{"detail":"Missing permission"}`, "Missing permission", false},
		{
			"broken", 500, "",
			"failed to list integrations: server returned 500 Internal Server Error", false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := integrationListRefusal("list integrations")(tt.status, []byte(tt.body))
			var unavailable *IntegrationsUnavailableError
			if got := errors.As(err, &unavailable); got != tt.wantUnavailable {
				t.Errorf("unavailable = %t, want %t", got, tt.wantUnavailable)
			}
			if err.Error() != tt.want {
				t.Errorf("error = %q, want %q", err, tt.want)
			}
		})
	}
}
