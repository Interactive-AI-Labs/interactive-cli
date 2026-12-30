package deployment

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/buildinfo"
	"github.com/google/go-cmp/cmp"
)

func TestNewDeploymentClient(t *testing.T) {
	t.Run("creates client with API key", func(t *testing.T) {
		client, err := NewDeploymentClient(
			"https://deploy.example.com",
			30*time.Second,
			"",
			"test-key",
			nil,
		)
		if err != nil {
			t.Fatalf("NewDeploymentClient() error = %v", err)
		}
		if client == nil {
			t.Fatal("expected non-nil client")
		}
		if client.apiKey != "test-key" {
			t.Errorf("apiKey = %q, want %q", client.apiKey, "test-key")
		}
	})

	t.Run("creates client with token", func(t *testing.T) {
		client, err := NewDeploymentClient(
			"https://deploy.example.com",
			30*time.Second,
			"fake-token",
			"",
			nil,
		)
		if err != nil {
			t.Fatalf("NewDeploymentClient() error = %v", err)
		}
		if client == nil {
			t.Fatal("expected non-nil client")
		}
		if client.token != "fake-token" {
			t.Errorf("token = %q, want %q", client.token, "fake-token")
		}
	})

	t.Run("creates client with cookies", func(t *testing.T) {
		cookies := []*http.Cookie{{Name: "session", Value: "abc123"}}
		client, err := NewDeploymentClient(
			"https://deploy.example.com",
			30*time.Second,
			"",
			"",
			cookies,
		)
		if err != nil {
			t.Fatalf("NewDeploymentClient() error = %v", err)
		}
		if client == nil {
			t.Fatal("expected non-nil client")
		}
		if len(client.cookies) != 1 {
			t.Errorf("expected 1 cookie, got %d", len(client.cookies))
		}
	})

	t.Run("returns error with no auth", func(t *testing.T) {
		_, err := NewDeploymentClient("https://deploy.example.com", 30*time.Second, "", "", nil)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("stores hostname correctly", func(t *testing.T) {
		hostname := "https://deploy.example.com"
		client, err := NewDeploymentClient(hostname, 30*time.Second, "", "test-key", nil)
		if err != nil {
			t.Fatalf("NewDeploymentClient() error = %v", err)
		}
		if client.hostname != hostname {
			t.Errorf("hostname = %q, want %q", client.hostname, hostname)
		}
	})
}

func TestListRevisionsWithAttribution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != buildinfo.UserAgent {
			t.Errorf("User-Agent = %q, want %q", got, buildinfo.UserAgent)
		}
		fmt.Fprint(w, `{"revisions":[{"revision":48,"updated":"2026-07-28T14:56:00Z",`+
			`"status":"deployed","actor":{"type":"api_key","id":"key_123",`+
			`"displayName":"silverspin-release"},"source":{"type":"cli",`+
			`"version":"0.39.0"},"requestId":"req_abc123"}]}`)
	}))
	t.Cleanup(server.Close)

	client, err := NewDeploymentClient(server.URL, 5*time.Second, "test-token", "", nil)
	if err != nil {
		t.Fatalf("NewDeploymentClient() error = %v", err)
	}
	want := RevisionMeta{
		Revision: 48,
		Updated:  "2026-07-28T14:56:00Z",
		Status:   "deployed",
		Actor: &RevisionActor{
			Type:        "api_key",
			ID:          "key_123",
			DisplayName: "silverspin-release",
		},
		Source:    &RevisionSource{Type: "cli", Version: "0.39.0"},
		RequestID: "req_abc123",
	}

	tests := []struct {
		name string
		list func(context.Context, string, string, string) ([]RevisionMeta, error)
	}{
		{name: "agents", list: client.ListAgentRevisions},
		{name: "services", list: client.ListServiceRevisions},
		{name: "mcps", list: client.ListMcpRevisions},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			revisions, err := tt.list(t.Context(), "org-1", "project-1", "resource-1")
			if err != nil {
				t.Fatalf("list revisions: %v", err)
			}
			if len(revisions) != 1 {
				t.Fatalf("len(revisions) = %d, want 1", len(revisions))
			}

			if diff := cmp.Diff(want, revisions[0]); diff != "" {
				t.Errorf("revision mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRevisionResponsesWithoutAttribution(t *testing.T) {
	tests := []struct {
		name    string
		payload string
	}{
		{
			name:    "fields omitted",
			payload: `{"revision":47,"updated":"2026-07-24T10:20:00Z","status":"deployed"}`,
		},
		{
			name: "null historical fields",
			payload: `{"revision":47,"updated":"2026-07-24T10:20:00Z",` +
				`"status":"deployed","actor":null,"source":null}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var revision AgentRevisionResponse
			if err := json.Unmarshal([]byte(tt.payload), &revision); err != nil {
				t.Fatalf("decode old backend response: %v", err)
			}
			if revision.Revision != 47 {
				t.Errorf("Revision = %d, want 47", revision.Revision)
			}
			if revision.Actor != nil || revision.Source != nil || revision.RequestID != "" {
				t.Errorf(
					"attribution = (%#v, %#v, %q), want empty",
					revision.Actor,
					revision.Source,
					revision.RequestID,
				)
			}
		})
	}
}

func TestFormatAgentValidationError(t *testing.T) {
	tests := []struct {
		name string
		body []byte
		want string
	}{
		{
			name: "reference error not_found",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":{"detail":"Agent manifest references could not be resolved","errors":[{"path":"agent_config.context.description","id":"does-not-exist","version":1,"expected_type":null,"reason":"not_found"}]}}`,
			),
			want: "Agent manifest references could not be resolved\n  - agent_config.context.description: \"does-not-exist\" version 1 not found",
		},
		{
			name: "reference error version_not_found",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":{"detail":"Agent manifest references could not be resolved","errors":[{"path":"agent_config.context.routines[0]","id":"bonus","version":99,"expected_type":"routine","reason":"version_not_found","available_versions":[1,2]}]}}`,
			),
			want: "Agent manifest references could not be resolved\n  - agent_config.context.routines[0]: \"bonus\" version 99 not found (available: 1, 2)",
		},
		{
			name: "reference error wrong_type",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":{"detail":"Agent manifest references could not be resolved","errors":[{"path":"agent_config.context.routines[0]","id":"my-policy","version":1,"expected_type":"routine","reason":"wrong_type","actual_type":"policy"}]}}`,
			),
			want: "Agent manifest references could not be resolved\n  - agent_config.context.routines[0]: \"my-policy\" is type \"policy\", expected \"routine\"",
		},
		{
			name: "reference error priority_unresolved",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":{"detail":"Agent manifest references could not be resolved","errors":[{"path":"agent_config.context.relationships.priorities[0]","id":"unknown-routine","version":1,"expected_type":"routine_or_policy","reason":"priority_unresolved"}]}}`,
			),
			want: "Agent manifest references could not be resolved\n  - agent_config.context.relationships.priorities[0]: \"unknown-routine\" version 1: priority reference not in manifest",
		},
		{
			name: "multiple reference errors",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":{"detail":"Agent manifest references could not be resolved","errors":[{"path":"agent_config.context.routines[0]","id":"bonus","version":99,"expected_type":"routine","reason":"version_not_found","available_versions":[1]},{"path":"agent_config.context.routines[1]","id":"missing","version":1,"expected_type":"routine","reason":"not_found"}]}}`,
			),
			want: "Agent manifest references could not be resolved\n  - agent_config.context.routines[0]: \"bonus\" version 99 not found (available: 1)\n  - agent_config.context.routines[1]: \"missing\" version 1 not found",
		},
		{
			name: "structural error single field",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":[{"type":"missing","loc":["agent_config","context","description"],"msg":"Field required","input":{"language":"en"}}]}`,
			),
			want: "Agent configuration validation failed:\n  - agent_config.context.description: Field required",
		},
		{
			name: "structural error multiple fields",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":[{"type":"missing","loc":["agent_config","context","description"],"msg":"Field required"},{"type":"string_type","loc":["agent_config","context","language"],"msg":"Input should be a valid string"}]}`,
			),
			want: "Agent configuration validation failed:\n  - agent_config.context.description: Field required\n  - agent_config.context.language: Input should be a valid string",
		},
		{
			name: "schema validation error single",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":{"detail":"Agent config does not match schema","errors":[{"path":"context.preamble","message":"'examples' is a required property"}]}}`,
			),
			want: "Agent config does not match schema\n  - context.preamble: 'examples' is a required property",
		},
		{
			name: "schema validation error multiple",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":{"detail":"Agent config does not match schema","errors":[{"path":"llms","message":"'llms' is a required property"},{"path":"context","message":"Additional properties are not allowed ('description' was unexpected)"},{"path":"context.system_prompt","message":"'system_prompt' is a required property"}]}}`,
			),
			want: "Agent config does not match schema\n  - llms: 'llms' is a required property\n  - context: Additional properties are not allowed ('description' was unexpected)\n  - context.system_prompt: 'system_prompt' is a required property",
		},
		{
			name: "no detail field falls back to message",
			body: []byte(`{"code":422,"message":"Agent configuration validation failed"}`),
			want: "Agent configuration validation failed",
		},
		{
			name: "string detail appends the reason",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":"Agent version '9.9.9' not found in compatibility matrix"}`,
			),
			want: "Agent configuration validation failed: Agent version '9.9.9' not found in compatibility matrix",
		},
		{
			name: "padded string detail is trimmed",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":" x \n"}`,
			),
			want: "Agent configuration validation failed: x",
		},
		{
			name: "blank message with string detail shows the reason",
			body: []byte(`{"code":422,"message":"  ","detail":"Schema version '9.9' not found"}`),
			want: "Schema version '9.9' not found",
		},
		{
			name: "blank string detail falls back to message",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":"  "}`,
			),
			want: "Agent configuration validation failed",
		},
		{
			name: "unrecognized detail falls back to message",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":42}`,
			),
			want: "Agent configuration validation failed",
		},
		{
			name: "reference error with unknown reason",
			body: []byte(
				`{"code":422,"message":"Agent configuration validation failed","detail":{"detail":"Agent manifest references could not be resolved","errors":[{"path":"agent_config.context.routines[0]","id":"something","version":1,"expected_type":"routine","reason":"new_unknown_reason"}]}}`,
			),
			want: "Agent manifest references could not be resolved\n  - agent_config.context.routines[0]: \"something\": new_unknown_reason",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fmtAgentValErr(tt.body)
			if got != tt.want {
				t.Errorf("fmtAgentValErr() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNamedHost(t *testing.T) {
	c := &DeploymentClient{hostname: "https://deployment.interactive.ai"}
	tests := []struct {
		name   string
		status int
		msg    string
		want   string
	}{
		{
			name:   "unauthorized names the host that answered",
			status: http.StatusUnauthorized,
			msg:    "Unauthorized",
			want:   "Unauthorized (from https://deployment.interactive.ai)",
		},
		{
			name:   "forbidden names it too",
			status: http.StatusForbidden,
			msg:    "Forbidden",
			want:   "Forbidden (from https://deployment.interactive.ai)",
		},
		{
			name:   "a not-found is about the resource, not the host",
			status: http.StatusNotFound,
			msg:    "Revision not found",
			want:   "Revision not found",
		},
		{
			name:   "a server error is left alone",
			status: http.StatusInternalServerError,
			msg:    "boom",
			want:   "boom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.namedHost(tt.status, tt.msg); got != tt.want {
				t.Errorf("namedHost() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDecodeSecretData(t *testing.T) {
	tests := []struct {
		name string
		give map[string]string
		want map[string]string
	}{
		{
			name: "encoded plaintext is decoded",
			give: map[string]string{"WEBHOOK_SECRET": "cGxhaW50ZXh0LWFiYzEyMw=="},
			want: map[string]string{"WEBHOOK_SECRET": "plaintext-abc123"},
		},
		{
			// The API encodes what it stores, so a stored "dGVzdA==" arrives double-encoded.
			name: "a stored value that is itself base64 survives one decode",
			give: map[string]string{"LOOKS_ENCODED": "ZEdWemRBPT0="},
			want: map[string]string{"LOOKS_ENCODED": "dGVzdA=="},
		},
		{
			name: "malformed base64 is left as sent",
			give: map[string]string{"BROKEN": "not-base64!!!"},
			want: map[string]string{"BROKEN": "not-base64!!!"},
		},
		{
			name: "base64 of non-UTF-8 bytes is left as sent",
			give: map[string]string{"BINARY": "//4A"},
			want: map[string]string{"BINARY": "//4A"},
		},
		{
			name: "empty value decodes to empty",
			give: map[string]string{"EMPTY": ""},
			want: map[string]string{"EMPTY": ""},
		},
		{
			name: "every key is decoded independently",
			give: map[string]string{"A": "b25l", "B": "dHdv", "C": "!!!"},
			want: map[string]string{"A": "one", "B": "two", "C": "!!!"},
		},
		{
			name: "no data is a noop",
			give: map[string]string{},
			want: map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decodeSecretData(tt.give)
			if diff := cmp.Diff(tt.want, tt.give); diff != "" {
				t.Errorf("decoded data mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDecodeSecretValue(t *testing.T) {
	tests := []struct {
		name   string
		give   string
		want   string
		wantOK bool
	}{
		{name: "encoded text", give: "cGxhaW50ZXh0", want: "plaintext", wantOK: true},
		{name: "empty", give: "", want: "", wantOK: true},
		{name: "malformed base64", give: "not-base64!!!", wantOK: false},
		{name: "non-UTF-8 bytes", give: "//4A", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := decodeSecretValue(tt.give)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf(
					"decodeSecretValue(%q) = (%q, %v), want (%q, %v)",
					tt.give,
					got,
					ok,
					tt.want,
					tt.wantOK,
				)
			}
		})
	}
}

func TestCheckSecretKeys(t *testing.T) {
	secrets := []SecretInfo{
		{Name: "other", Keys: []string{"C"}},
		{Name: "mine", Keys: []string{"A", "B"}},
	}

	tests := []struct {
		name   string
		secret string
		keys   []string
		want   string
	}{
		{name: "all keys stored", secret: "mine", keys: []string{"A", "B"}},
		{
			name:   "one key missing",
			secret: "mine",
			keys:   []string{"A", "TYPO"},
			want:   `key "TYPO" not found in secret "mine"; nothing was updated`,
		},
		{
			name:   "key only in another secret",
			secret: "mine",
			keys:   []string{"C"},
			want:   `key "C" not found in secret "mine"; nothing was updated`,
		},
		{name: "unlisted secret is left to the server", secret: "gone", keys: []string{"A"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			if err := CheckSecretKeys(secrets, tt.secret, tt.keys); err != nil {
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("CheckSecretKeys() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUpdateSecretKeyBody(t *testing.T) {
	ptr := func(s string) *string { return &s }

	tests := []struct {
		name      string
		value     *string
		expiresAt *string
		want      string
	}{
		{name: "value only", value: ptr("v"), want: `{"value":"v"}`},
		{
			name:      "expiry only",
			expiresAt: ptr("2027-01-31T00:00:00Z"),
			want:      `{"expiresAt":"2027-01-31T00:00:00Z"}`,
		},
		{name: "expiry removed", expiresAt: ptr(""), want: `{"expiresAt":""}`},
		{
			name:      "both",
			value:     ptr("v"),
			expiresAt: ptr("2027-01-31T00:00:00Z"),
			want:      `{"value":"v","expiresAt":"2027-01-31T00:00:00Z"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := updateSecretKeyBody(tt.value, tt.expiresAt)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, string(got)); diff != "" {
				t.Errorf("updateSecretKeyBody() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDescribeServiceResponseEndpoint(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    *Endpoint
		wantErr bool
	}{
		{
			name: "internal and public",
			body: `{"endpoint":{"private":"svc:8080","public":"svc-abc.interactive.ai"}}`,
			want: &Endpoint{Private: "svc:8080", Public: "svc-abc.interactive.ai"},
		},
		{
			name: "private only",
			body: `{"endpoint":{"private":"svc:8080"}}`,
			want: &Endpoint{Private: "svc:8080"},
		},
		{
			name: "no endpoint",
			body: `{}`,
			want: nil,
		},
		{
			name:    "older public hostname string is rejected",
			body:    `{"endpoint":"svc-abc.interactive.ai"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got DescribeServiceResponse
			err := json.Unmarshal([]byte(tt.body), &got)
			if tt.wantErr {
				if err == nil {
					t.Fatal("unmarshal expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unmarshal error = %v", err)
			}
			if diff := cmp.Diff(tt.want, got.Endpoint); diff != "" {
				t.Errorf("endpoint mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMcpTypeNames(t *testing.T) {
	tests := []struct {
		in        string
		wantName  string
		wantValue string
	}{
		{in: "self-hosted", wantName: "self-hosted", wantValue: "internal"},
		{in: "remote", wantName: "remote", wantValue: "external"},
		{in: "internal", wantName: "self-hosted", wantValue: "internal"},
		{in: "external", wantName: "remote", wantValue: "external"},
		{in: " remote ", wantName: "remote", wantValue: "external"},
		{in: "", wantName: "", wantValue: ""},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := McpTypeName(tt.in); got != tt.wantName {
				t.Errorf("McpTypeName(%q) = %q, want %q", tt.in, got, tt.wantName)
			}
			if got := McpTypeValue(tt.in); got != tt.wantValue {
				t.Errorf("McpTypeValue(%q) = %q, want %q", tt.in, got, tt.wantValue)
			}
		})
	}
}

func TestDescribeMcpResponseEndpoint(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    *Endpoint
		wantErr bool
	}{
		{
			name: "private and public",
			body: `{"endpoint":{"private":"tools:8080","public":"tools-abc.interactive.ai"}}`,
			want: &Endpoint{Private: "tools:8080", Public: "tools-abc.interactive.ai"},
		},
		{name: "remote mcp without endpoint", body: `{}`, want: nil},
		{
			name:    "older public hostname string is rejected",
			body:    `{"endpoint":"tools-abc.interactive.ai"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got DescribeMcpResponse
			err := json.Unmarshal([]byte(tt.body), &got)
			if tt.wantErr {
				if err == nil {
					t.Fatal("unmarshal expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unmarshal error = %v", err)
			}
			if diff := cmp.Diff(tt.want, got.Endpoint); diff != "" {
				t.Errorf("endpoint mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
