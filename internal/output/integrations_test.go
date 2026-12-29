package output

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/utils"
	"github.com/google/go-cmp/cmp"
)

func TestPrintIntegrationConnected(t *testing.T) {
	connected := platform.Integration{Name: "bot", Status: platform.IntegrationConnected}
	withAccount := connected
	withAccount.Account = utils.ToPtr("@shop_bot")
	hook := connected
	hook.WebhookURL = utils.ToPtr("https://hooks.example/x")
	site := connected
	site.EmbedSnippet = utils.ToPtr("<script>\n</script>")
	const turnOn = "\nTurn it on:\n  iai integrations activate bot\n"

	tests := []struct {
		name string
		res  platform.IntegrationConnectResult
		want string
	}{
		{
			"account",
			platform.IntegrationConnectResult{Integration: withAccount},
			"Connected bot — @shop_bot\n" + turnOn,
		},
		{
			"secrets are shown once",
			platform.IntegrationConnectResult{
				Integration: hook, Secrets: map[string]string{"signing_secret": "abc"},
			},
			"Connected bot\n\nWebhook URL:\n  https://hooks.example/x\n" +
				"\nSave these now; they are not shown again:\n  signing_secret: abc\n" + turnOn,
		},
		{
			"snippet",
			platform.IntegrationConnectResult{Integration: site},
			"Connected bot\n\nAdd this to your website:\n  <script>\n  </script>\n" + turnOn,
		},
		{
			"sign-in",
			platform.IntegrationConnectResult{
				Integration: platform.Integration{
					Name: "bot", Status: platform.IntegrationWaitingForSignIn,
				},
				AuthorizeURL: utils.ToPtr("https://provider.example/auth"),
			},
			"Open this address to sign in to bot:\n  https://provider.example/auth\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			PrintIntegrationConnected(&out, tt.res)
			if diff := cmp.Diff(tt.want, out.String()); diff != "" {
				t.Errorf("output (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPrintIntegrationSetup(t *testing.T) {
	var out bytes.Buffer
	printIntegrationSetup(&out, platform.IntegrationSetup{
		Steps:     []string{"Create it", "Copy the token"},
		CreateURL: "https://provider.example/new",
		Manifest:  "bot:\n  scopes:\n    - chat:write\n",
	})
	want := "\nBefore connecting:\n  1. Create it\n  2. Copy the token\n" +
		"\nLink:\n  https://provider.example/new\n" +
		"\nManifest, to paste by hand instead:\n  bot:\n    scopes:\n      - chat:write\n"
	if diff := cmp.Diff(want, out.String()); diff != "" {
		t.Errorf("output (-want +got):\n%s", diff)
	}
}

func TestPrintIntegrationConversations(t *testing.T) {
	one := []platform.IntegrationConversation{{
		ID: "c1", Integration: "bot", CustomerName: utils.ToPtr("Ana"),
		Owner: platform.IntegrationOwnerPerson, LastCustomerMessage: utils.ToPtr("Hi\nthere\x1b"),
	}}
	const table = "ID   INTEGRATION   CUSTOMER   WITH     WAITING SINCE   LAST CUSTOMER MESSAGE\n" +
		"c1   bot           Ana        people   -               Hi there\ufffd\n"
	tests := []struct {
		name  string
		items []platform.IntegrationConversation
		limit int
		want  string
	}{
		{"none", nil, 50, "No conversations found.\n"},
		{"last page", one, 50, table},
		{"full page", one, 1, table + "\nThere may be more — next page: --cursor c1\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := PrintIntegrationConversations(&out, tt.items, tt.limit); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, out.String()); diff != "" {
				t.Errorf("output (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPrintIntegrationVerify(t *testing.T) {
	var ok, failing platform.IntegrationVerifyResult
	ok.Health, ok.Provider.Health, ok.Agent.OK = "ok", "ok", true
	ok.Agent.Version = utils.ToPtr("1.2")
	failing.Health, failing.Provider.Health = "failing", "failing"
	failing.Provider.Detail = utils.ToPtr("token refused")
	failing.Agent.Error = utils.ToPtr("no answer")
	tests := []struct {
		name string
		res  platform.IntegrationVerifyResult
		want string
	}{
		{"ok", ok, "Health:     ok\nProvider:   ok\nAgent:      ok (version 1.2)\n"},
		{
			"failing", failing,
			"Health:     failing\nProvider:   failing — token refused\n" +
				"Agent:      not reachable — no answer\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := PrintIntegrationVerify(&out, tt.res); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, out.String()); diff != "" {
				t.Errorf("output (-want +got):\n%s", diff)
			}
		})
	}
}

func TestIntegrationOutputNeutralisesControlCharacters(t *testing.T) {
	const bad = "x\x1b[2J"
	badPtr := utils.ToPtr(bad)
	integration := platform.Integration{
		Name: bad, CatalogID: bad, Kind: bad, Agent: bad, RoutineID: badPtr, Status: bad,
		Health: bad, HealthDetail: badPtr, Account: badPtr, Settings: map[string]any{bad: bad},
		WebhookURL: badPtr, EmbedSnippet: badPtr,
	}
	entry := platform.IntegrationCatalogEntry{
		ID: bad, Name: bad, Description: bad, Status: bad, Kinds: []string{bad}, Connect: bad,
		Fields: []platform.IntegrationField{
			{Name: bad, Label: bad, Choices: []any{bad}, Default: bad}, {Name: bad, Secret: true},
		},
		Setup: &platform.IntegrationSetup{Steps: []string{bad}, CreateURL: bad, Manifest: bad},
	}
	conversation := platform.IntegrationConversation{
		ID: bad, Integration: bad, CatalogID: bad, CustomerName: badPtr, Owner: bad,
		Reason: badPtr, LastCustomerMessage: badPtr, ProviderURL: badPtr,
		Messages: []platform.IntegrationMessage{
			{From: bad, Author: badPtr, Text: bad, Delivery: badPtr},
		},
		Handoffs: []platform.IntegrationHandoff{{Reason: badPtr, Note: badPtr}},
	}
	verify := platform.IntegrationVerifyResult{Health: bad}
	verify.Provider.Health, verify.Provider.Detail, verify.Agent.Error = bad, badPtr, badPtr
	tests := map[string]func(io.Writer) error{
		"catalog": func(w io.Writer) error {
			return PrintIntegrationCatalog(w, []platform.IntegrationCatalogEntry{entry})
		},
		"entry":  func(w io.Writer) error { return PrintIntegrationCatalogEntry(w, entry) },
		"list":   func(w io.Writer) error { return PrintIntegrationList(w, []platform.Integration{integration}) },
		"detail": func(w io.Writer) error { return PrintIntegrationDetail(w, integration) },
		"connected": func(w io.Writer) error {
			PrintIntegrationConnected(w, platform.IntegrationConnectResult{
				Integration: integration, Secrets: map[string]string{bad: bad},
			})
			return nil
		},
		"verify": func(w io.Writer) error { return PrintIntegrationVerify(w, verify) },
		"conversations": func(w io.Writer) error {
			return PrintIntegrationConversations(
				w, []platform.IntegrationConversation{conversation}, 1,
			)
		},
		"conversation": func(w io.Writer) error { return PrintIntegrationConversation(w, conversation) },
		"events": func(w io.Writer) error {
			return PrintIntegrationEvents(w, []platform.IntegrationEvent{
				{ID: bad, State: bad, RunID: badPtr, LastError: badPtr},
			}, 1)
		},
	}
	for name, print := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := print(&out); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out.String(), "\x1b") {
				t.Errorf("printed a control character:\n%q", out.String())
			}
		})
	}
}
