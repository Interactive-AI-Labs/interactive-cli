package sync

import (
	"encoding/json"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/files"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/utils"
	"github.com/google/go-cmp/cmp"
)

func TestPlanIntegration(t *testing.T) {
	const recreate = "; omit it from the config, sync with --allow-delete integrations, then add it back"
	live := func(status string) platform.Integration {
		return platform.Integration{
			Name: "bot", CatalogID: "telegram", Kind: "chat", Agent: "support", Status: status,
			RoutineID: utils.ToPtr("r"), RunMetadata: map[string]any{"n": float64(1)},
			RunsPerHour: utils.ToPtr(5),
			Settings:    map[string]any{"chats": []any{float64(7)}, "greeting": nil, "mode": "on"},
		}
	}
	same := func(change func(*files.IntegrationConfig)) files.IntegrationConfig {
		cfg := files.IntegrationConfig{
			Agent: "support", CatalogID: "telegram", RoutineID: "r",
			RunMetadata: map[string]any{"n": 1}, RunsPerHour: utils.ToPtr(5),
			Settings: map[string]any{"chats": []any{7}, "greeting": nil},
		}
		if change != nil {
			change(&cfg)
		}
		return cfg
	}
	on := func(cfg *files.IntegrationConfig) { cfg.Active = utils.ToPtr(true) }
	off := func(cfg *files.IntegrationConfig) { cfg.Active = utils.ToPtr(false) }

	tests := []struct {
		name       string
		status     string
		cfg        files.IntegrationConfig
		wantPatch  string
		wantChange bool
		wantActive bool
		wantErr    string
	}{
		{
			name: "same values read from yaml", status: platform.IntegrationActive,
			cfg: same(nil), wantPatch: `{}`, wantActive: true,
		},
		{
			name: "only the changed settings are sent", status: platform.IntegrationConnected,
			cfg: same(func(c *files.IntegrationConfig) {
				c.Settings = map[string]any{"chats": []any{7}, "greeting": "Hi"}
			}),
			wantPatch: `{"settings":{"greeting":"Hi"}}`, wantChange: true,
		},
		{
			name:      "what the file leaves out keeps its value",
			status:    platform.IntegrationConnected,
			cfg:       files.IntegrationConfig{Agent: "support", CatalogID: "telegram"},
			wantPatch: `{}`,
		},
		{
			name: "automation values", status: platform.IntegrationConnected,
			cfg: same(func(c *files.IntegrationConfig) {
				c.RoutineID, c.RunsPerHour = "r2", utils.ToPtr(9)
				c.RunMetadata = map[string]any{}
			}),
			wantPatch:  `{"routine_id":"r2","run_metadata":{},"runs_per_hour":9}`,
			wantChange: true,
		},
		{
			name: "pass files", status: platform.IntegrationConnected,
			cfg:       same(func(c *files.IntegrationConfig) { c.PassFiles = utils.ToPtr(true) }),
			wantPatch: `{"pass_files":true}`, wantChange: true,
		},
		{
			name: "turn on once connected", status: platform.IntegrationConnected, cfg: same(on),
			wantPatch: `{}`, wantChange: true, wantActive: true,
		},
		{
			name: "already on", status: platform.IntegrationActive, cfg: same(on),
			wantPatch: `{}`, wantActive: true,
		},
		{
			name: "turn off", status: platform.IntegrationActive, cfg: same(off),
			wantPatch: `{}`, wantChange: true,
		},
		{
			name: "a draft is not turned on", status: platform.IntegrationDraft, cfg: same(on),
			wantPatch: `{}`,
		},
		{
			name:   "a waiting sign-in is not turned on",
			status: platform.IntegrationWaitingForSignIn, cfg: same(on), wantPatch: `{}`,
		},
		{
			name: "a draft can change agent", status: platform.IntegrationDraft,
			cfg:       same(func(c *files.IntegrationConfig) { c.Agent = "sales" }),
			wantPatch: `{"agent":"sales"}`, wantChange: true,
		},
		{
			name: "a connected one cannot change agent", status: platform.IntegrationConnected,
			cfg:     same(func(c *files.IntegrationConfig) { c.Agent = "sales" }),
			wantErr: "its agent cannot change" + recreate,
		},
		{
			name: "catalog entry cannot change", status: platform.IntegrationDraft,
			cfg:     same(func(c *files.IntegrationConfig) { c.CatalogID = "slack" }),
			wantErr: "its catalogId cannot change" + recreate,
		},
		{
			name: "kind cannot change", status: platform.IntegrationDraft,
			cfg:     same(func(c *files.IntegrationConfig) { c.Kind = "automation" }),
			wantErr: "its kind cannot change" + recreate,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			patch, patchErr := integrationPatch(live(tt.status), tt.cfg)
			planned, changed, err := planIntegration(live(tt.status), tt.cfg)
			if tt.wantErr != "" {
				if patchErr == nil || err == nil || err.Error() != tt.wantErr {
					t.Fatalf("errors = %v, %v, want %q", patchErr, err, tt.wantErr)
				}
				return
			}
			if patchErr != nil || err != nil {
				t.Fatal(patchErr, err)
			}
			got, _ := json.Marshal(patch)
			if string(got) != tt.wantPatch {
				t.Errorf("patch = %s, want %s", got, tt.wantPatch)
			}
			if changed != tt.wantChange || *planned.Active != tt.wantActive {
				t.Errorf(
					"changed = %t, active = %t, want %t, %t",
					changed, *planned.Active, tt.wantChange, tt.wantActive,
				)
			}
			if planned.Settings["mode"] != "on" {
				t.Errorf("planned settings lost a live value: %v", planned.Settings)
			}
		})
	}
}

func TestCheckIntegrations(t *testing.T) {
	catalog := []platform.IntegrationCatalogEntry{{
		ID: "telegram", Status: platform.IntegrationAvailable,
		Fields: []platform.IntegrationField{
			{Name: "greeting", Type: "string"}, {Name: "bot_token", Secret: true},
		},
	}, {ID: "teams", Status: "coming_soon"}}
	teams := map[string]files.IntegrationConfig{"bot": {Agent: "support", CatalogID: "teams"}}
	telegram := func(settings map[string]any) map[string]files.IntegrationConfig {
		return map[string]files.IntegrationConfig{
			"bot": {Agent: "support", CatalogID: "telegram", Settings: settings},
		}
	}
	tests := []struct {
		name    string
		live    []platform.Integration
		desired map[string]files.IntegrationConfig
		wantErr string
	}{
		{name: "new", desired: telegram(map[string]any{"greeting": "Hi"})},
		{
			name: "in the stack", live: []platform.Integration{{Name: "bot", Agent: "support"}},
			desired: telegram(nil),
		},
		{
			name: "not claimed", live: []platform.Integration{{Name: "other", Agent: "sales"}},
			desired: telegram(nil),
		},
		{
			name: "name taken outside the stack",
			live: []platform.Integration{{Name: "bot", Agent: "sales"}}, desired: telegram(nil),
			wantErr: "integrations bot exist in the project for agents outside this stack; " +
				"delete them with 'iai integrations delete', or rename them in the config",
		},
		{
			name:    "credential among the settings",
			desired: telegram(map[string]any{"bot_token": "x"}),
			wantErr: `integration "bot": "bot_token" is a credential, not a setting; give it to 'iai integrations connect'`,
		},
		{
			name:    "not available yet",
			desired: teams,
			wantErr: `integration "bot": teams cannot be used here yet — see 'iai integrations catalog'`,
		},
		{
			name: "no longer offered but already created", desired: teams,
			live: []platform.Integration{{Name: "bot", Agent: "support"}},
		},
		{
			name: "unknown catalog entry",
			desired: map[string]files.IntegrationConfig{
				"bot": {Agent: "support", CatalogID: "fax"},
			},
			wantErr: `integration "bot": no catalog entry "fax" — see 'iai integrations catalog'`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkIntegrations(tt.live, catalog, map[string]bool{"support": true}, tt.desired)
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tt.wantErr {
				t.Errorf("error = %q, want %q", got, tt.wantErr)
			}
		})
	}
}

func TestIntegrationsToConnect(t *testing.T) {
	desired := map[string]files.IntegrationConfig{
		"new": {}, "draft": {}, "signing": {}, "connected": {}, "on": {},
	}
	live := map[string]platform.Integration{
		"draft":     {Status: platform.IntegrationDraft},
		"signing":   {Status: platform.IntegrationWaitingForSignIn},
		"connected": {Status: platform.IntegrationConnected},
		"on":        {Status: platform.IntegrationActive},
		"dropped":   {Status: platform.IntegrationDraft},
	}
	want := []string{"draft", "new", "signing"}
	if diff := cmp.Diff(want, integrationsToConnect(live, desired)); diff != "" {
		t.Errorf("names (-want +got):\n%s", diff)
	}
}
