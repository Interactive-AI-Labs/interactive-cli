package files

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/utils"
	"github.com/google/go-cmp/cmp"
)

func TestLoadStackConfigIntegrations(t *testing.T) {
	const agents = "stack-id: s\nagents:\n  support: {id: a, version: v}\n"
	tests := []struct {
		name    string
		yaml    string
		want    map[string]IntegrationConfig
		wantErr string
	}{
		{name: "no key leaves them unmanaged", yaml: agents},
		{
			name: "an empty key manages them", yaml: agents + "integrations: {}\n",
			want: map[string]IntegrationConfig{},
		},
		{
			name: "every field",
			yaml: agents + `integrations:
  orders:
    agent: support
    catalogId: webhook
    kind: automation
    settings: {allowed: [1, 2]}
    routineId: new-order
    runMetadata: {env: dev}
    runsPerHour: 60
    passFiles: true
    active: false
`,
			want: map[string]IntegrationConfig{"orders": {
				Agent: "support", CatalogID: "webhook", Kind: "automation",
				Settings:  map[string]any{"allowed": []any{1, 2}},
				RoutineID: "new-order", RunMetadata: map[string]any{"env": "dev"},
				RunsPerHour: utils.ToPtr(60), PassFiles: utils.ToPtr(true),
				Active: utils.ToPtr(false),
			}},
		},
		{
			name:    "credentials are refused",
			yaml:    agents + "integrations:\n  bot: {agent: support, catalogId: telegram, credentials: {bot_token: s3cret}}\n",
			wantErr: `integration "bot": credentials do not go in a stack file; give them to 'iai integrations connect bot'`,
		},
		{
			name:    "catalog id is required",
			yaml:    agents + "integrations:\n  bot: {agent: support}\n",
			wantErr: `integration "bot": catalogId is required`,
		},
		{
			name:    "agent is required",
			yaml:    agents + "integrations:\n  bot: {catalogId: telegram}\n",
			wantErr: `integration "bot": agent is required`,
		},
		{
			name:    "agent must be in the file",
			yaml:    agents + "integrations:\n  bot: {agent: other, catalogId: telegram}\n",
			wantErr: `integration "bot": agent "other" is not one of this file's agents`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "stack.yaml")
			if err := os.WriteFile(path, []byte(tt.yaml), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadStackConfig(path)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(IntegrationConfigs(tt.want), cfg.Integrations); diff != "" {
				t.Errorf("integrations (-want +got):\n%s", diff)
			}
		})
	}
}

func TestIntegrationConfigFromPlatform(t *testing.T) {
	tests := []struct {
		name string
		live platform.Integration
		want IntegrationConfig
		yaml string
	}{
		{
			name: "active chat keeps big ids whole and drops nulls",
			live: platform.Integration{
				Name: "bot", CatalogID: "telegram", Kind: "chat", Agent: "support",
				Status: platform.IntegrationActive, Account: utils.ToPtr("@bot"),
				Settings: map[string]any{
					"chats": []any{float64(-1001234567890)}, "greeting": nil, "ratio": 0.5,
				},
			},
			want: IntegrationConfig{
				Agent: "support", CatalogID: "telegram", Kind: "chat",
				Settings:    map[string]any{"chats": []any{int64(-1001234567890)}, "ratio": 0.5},
				RunMetadata: map[string]any{},
				PassFiles:   utils.ToPtr(false), Active: utils.ToPtr(true),
			},
			yaml: "- -1001234567890\n",
		},
		{
			name: "draft automation is not active",
			live: platform.Integration{
				Name: "orders", CatalogID: "webhook", Kind: "automation", Agent: "ops",
				Status: platform.IntegrationDraft, RoutineID: utils.ToPtr("r"),
				RunMetadata: map[string]any{"env": "dev"}, RunsPerHour: utils.ToPtr(5),
				PassFiles: true,
			},
			want: IntegrationConfig{
				Agent: "ops", CatalogID: "webhook", Kind: "automation", RoutineID: "r",
				Settings: map[string]any{}, RunMetadata: map[string]any{"env": "dev"},
				RunsPerHour: utils.ToPtr(5), PassFiles: utils.ToPtr(true),
				Active: utils.ToPtr(false),
			},
			yaml: "active: false\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IntegrationConfigFromPlatform(tt.live)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("config (-want +got):\n%s", diff)
			}
			data, err := MarshalStackConfig(&StackConfig{
				Integrations: map[string]IntegrationConfig{tt.live.Name: got},
			})
			if err != nil {
				t.Fatal(err)
			}
			if out := string(data); !strings.Contains(out, tt.yaml) ||
				strings.Contains(out, "credentials") {
				t.Errorf("yaml lacks %q or names credentials:\n%s", tt.yaml, out)
			}
		})
	}
}

func TestStackIntegrations(t *testing.T) {
	all := []platform.Integration{
		{Name: "ours", Agent: "support"}, {Name: "theirs", Agent: "sales"},
	}
	tests := []struct {
		name   string
		agents map[string]bool
		want   map[string]platform.Integration
	}{
		{"no agents", nil, map[string]platform.Integration{}},
		{
			"only the stack's agents",
			map[string]bool{"support": true},
			map[string]platform.Integration{"ours": all[0]},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if diff := cmp.Diff(tt.want, StackIntegrations(all, tt.agents)); diff != "" {
				t.Errorf("integrations (-want +got):\n%s", diff)
			}
		})
	}
}

func TestStackConfigWritesIntegrationsKey(t *testing.T) {
	tests := []struct {
		name         string
		integrations IntegrationConfigs
		want         bool
	}{
		{"unmanaged", nil, false},
		{"managed, with none", IntegrationConfigs{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &StackConfig{Integrations: tt.integrations}
			yamlData, err := MarshalStackConfig(cfg)
			if err != nil {
				t.Fatal(err)
			}
			jsonData, err := json.Marshal(cfg)
			if err != nil {
				t.Fatal(err)
			}
			for _, out := range []string{string(yamlData), string(jsonData)} {
				if got := strings.Contains(out, "integrations"); got != tt.want {
					t.Errorf("key written = %t, want %t:\n%s", got, tt.want, out)
				}
			}
		})
	}
}
