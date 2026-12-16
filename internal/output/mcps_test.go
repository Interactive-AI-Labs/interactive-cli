package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/utils"
	"github.com/google/go-cmp/cmp"
)

func TestPrintMcpCatalog(t *testing.T) {
	tests := []struct {
		name    string
		images  []platform.McpCatalogImage
		entries []platform.McpCatalogEntry
		want    string
	}{
		{
			name: "static key entry has no sign-in details to show",
			entries: []platform.McpCatalogEntry{
				{
					ID:          "e1",
					Name:        "GitHub",
					Category:    "dev",
					Type:        "remote",
					AuthMethods: []string{"api_key"},
				},
			},
			want: "ID   TYPE     NAME     CATEGORY   SIGN-IN   PERMISSIONS\n" +
				"e1   remote   GitHub   dev        api_key   —\n",
		},
		{
			name: "self-registering provider whose permissions are all-or-nothing",
			entries: []platform.McpCatalogEntry{
				{
					ID:               "dropbox",
					Name:             "Dropbox",
					Category:         "Productivity",
					Type:             "remote",
					AuthMethods:      []string{"oauth"},
					GrantsAllowed:    []string{"pkce"},
					ScopesSupported:  []string{"files.metadata.read", "files.content.read"},
					ScopesSelectable: utils.ToPtr(false),
					SelfRegisters:    map[string]bool{"pkce": true},
				},
			},
			want: "ID        TYPE     NAME      CATEGORY       SIGN-IN                            PERMISSIONS\n" +
				"dropbox   remote   Dropbox   Productivity   oauth · registered automatically   files.metadata.read, files.content.read (all required)\n",
		},
		{
			name: "provider publishes a grant the entry does not accept",
			entries: []platform.McpCatalogEntry{
				{
					ID:            "hf",
					Name:          "Hugging Face",
					Category:      "dev",
					Type:          "remote",
					AuthMethods:   []string{"bearer", "api_key"},
					GrantsAllowed: []string{"pkce"},
				},
			},
			want: "ID   TYPE     NAME           CATEGORY   SIGN-IN           PERMISSIONS\n" +
				"hf   remote   Hugging Face   dev        bearer, api_key   —\n",
		},
		{
			name: "provider needing our app, that also takes a plain token",
			entries: []platform.McpCatalogEntry{
				{
					ID:              "github",
					Name:            "GitHub",
					Category:        "Development",
					Type:            "remote",
					AuthMethods:     []string{"oauth", "bearer"},
					GrantsAllowed:   []string{"pkce"},
					ScopesSupported: []string{"repo", "read:org"},
					SelfRegisters:   map[string]bool{"pkce": false},
				},
			},
			want: "ID       TYPE     NAME     CATEGORY      SIGN-IN                              PERMISSIONS\n" +
				"github   remote   GitHub   Development   oauth, bearer · needs your own app   repo, read:org\n",
		},
		{
			name: "provider the InteractiveAI app signs in to",
			entries: []platform.McpCatalogEntry{
				{
					ID:                   "googlecalendar",
					Name:                 "Google Calendar",
					Category:             "Productivity",
					Type:                 "remote",
					AuthMethods:          []string{"oauth"},
					GrantsAllowed:        []string{"pkce"},
					SelfRegisters:        map[string]bool{"pkce": false},
					PlatformAppAvailable: true,
				},
			},
			want: "ID               TYPE     NAME              CATEGORY       SIGN-IN                     PERMISSIONS\n" +
				"googlecalendar   remote   Google Calendar   Productivity   oauth · InteractiveAI app   —\n",
		},
		{
			name: "provider that does not say whether it registers us is assumed to",
			entries: []platform.McpCatalogEntry{
				{
					ID:            "gorgias",
					Name:          "Gorgias",
					Category:      "Customer Support",
					Type:          "remote",
					AuthMethods:   []string{"oauth"},
					GrantsAllowed: []string{"pkce"},
				},
			},
			want: "ID        TYPE     NAME      CATEGORY           SIGN-IN                            PERMISSIONS\n" +
				"gorgias   remote   Gorgias   Customer Support   oauth · registered automatically   —\n",
		},
		{
			name:   "self-hosted images list before remote entries",
			images: []platform.McpCatalogImage{{ID: "gdrive"}},
			entries: []platform.McpCatalogEntry{
				{
					ID:          "github",
					Name:        "GitHub",
					Category:    "dev",
					Type:        "remote",
					AuthMethods: []string{"api_key"},
				},
			},
			want: "ID       TYPE          NAME     CATEGORY   SIGN-IN   PERMISSIONS\n" +
				"gdrive   self-hosted   —        —          —         —\n" +
				"github   remote        GitHub   dev        api_key   —\n",
		},
		{
			name:   "images only",
			images: []platform.McpCatalogImage{{ID: "gdrive"}},
			want: "ID       TYPE          NAME   CATEGORY   SIGN-IN   PERMISSIONS\n" +
				"gdrive   self-hosted   —      —          —         —\n",
		},
		{name: "empty catalog prints message", want: "No catalog entries found.\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := PrintMcpCatalog(&buf, tt.images, tt.entries); err != nil {
				t.Fatalf("PrintMcpCatalog() error = %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("output mismatch\ngot:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestPrintMcpListIncludesStack(t *testing.T) {
	tests := []struct {
		name string
		mcp  platform.McpSchema
		want string
	}{
		{
			name: "internal mcp in a stack",
			mcp: platform.McpSchema{
				Name: "tools", Backend: "internal",
				Status: utils.ToPtr("healthy"), VerifyStatus: utils.ToPtr("ok"),
				ToolCount: 3, StackId: utils.ToPtr("stack-123"),
			},
			want: "NAME    TYPE          STATUS    VERIFY   TOOLS   CREDENTIAL   STACK\n" +
				"tools   self-hosted   healthy   ok       3       none         stack-123\n",
		},
		{
			name: "external mcp never has one",
			mcp: platform.McpSchema{
				Name: "notion", Backend: "external", AuthType: utils.ToPtr("oauth"),
			},
			want: "NAME     TYPE     STATUS   VERIFY          TOOLS   CREDENTIAL   STACK\n" +
				"notion   remote   -        needs sign-in   0       none         -\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := PrintMcpList(&buf, []platform.McpSchema{tt.mcp}); err != nil {
				t.Fatalf("PrintMcpList() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, buf.String()); diff != "" {
				t.Errorf("output mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPrintMcpTools(t *testing.T) {
	tests := []struct {
		name    string
		backend platform.McpBackend
		tools   []platform.McpToolSchema
		want    string
	}{
		{
			name:    "one tool with description",
			backend: platform.McpBackendExternal,
			tools: []platform.McpToolSchema{
				{Name: "search", Description: utils.ToPtr("Search the knowledge base")},
				{Name: "ping", Description: utils.ToPtr("No-arg health check")},
			},
			want: "Tools (2):\n  search - Search the knowledge base\n  ping - No-arg health check\n",
		},
		{
			name:    "an external mcp with no tools is sent to verify",
			backend: platform.McpBackendExternal,
			tools:   nil,
			want:    "No tools cached - run 'iai mcps verify' first.\n",
		},
		{
			name:    "an internal mcp waits for readiness or verify",
			backend: platform.McpBackendInternal,
			tools:   nil,
			want:    "No tools cached yet - wait for the mcp to be ready, or run 'iai mcps verify'.\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := PrintMcpTools(&buf, tt.backend, tt.tools); err != nil {
				t.Fatalf("PrintMcpTools() error = %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("output mismatch\ngot: %q\nwant: %q", got, tt.want)
			}
		})
	}
}

func TestPrintMcpsNeedsSignIn(t *testing.T) {
	tests := []struct {
		name string
		mcp  platform.McpSchema
		want string
	}{
		{
			name: "oauth mcp that was never connected",
			mcp: platform.McpSchema{
				Name:     "notion",
				Backend:  "external",
				AuthType: utils.ToPtr("oauth"),
			},
			want: "needs sign-in",
		},
		{
			name: "oauth mcp already connected",
			mcp: platform.McpSchema{
				Name:          "notion",
				Backend:       "external",
				AuthType:      utils.ToPtr("oauth"),
				HasCredential: true,
			},
			want: "set",
		},
		{
			name: "static mcp with credential",
			mcp: platform.McpSchema{
				Name:          "acme",
				Backend:       "external",
				AuthType:      utils.ToPtr("bearer"),
				HasCredential: true,
			},
			want: "set",
		},
		{
			name: "unconnected oauth mcp carrying a legacy auth type",
			mcp: platform.McpSchema{
				Name:     "linear",
				Backend:  "external",
				AuthType: utils.ToPtr("oauth2"),
			},
			want: "needs sign-in",
		},
		{
			name: "unconnected oauth_delegate mcp",
			mcp: platform.McpSchema{
				Name:     "bridge",
				Backend:  "external",
				AuthType: utils.ToPtr("oauth_delegate"),
			},
			want: "needs sign-in",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := PrintMcpList(&buf, []platform.McpSchema{tt.mcp}); err != nil {
				t.Fatalf("PrintMcpList() error = %v", err)
			}
			if !strings.Contains(buf.String(), tt.want) {
				t.Errorf("output %q does not contain %q", buf.String(), tt.want)
			}
		})
	}
}

func TestMcpSignInUndeclaredEntry(t *testing.T) {
	tests := []struct {
		name  string
		entry platform.McpCatalogEntry
		want  string
	}{
		{
			"no declared method, with oauth discovery data",
			platform.McpCatalogEntry{
				AuthMethods:     nil,
				GrantsAllowed:   []string{"pkce"},
				ScopesSupported: []string{"data.records:read"},
				SelfRegisters:   map[string]bool{"pkce": true},
			},
			"not available",
		},
		{
			"no declared method and nothing discovered",
			platform.McpCatalogEntry{AuthMethods: nil},
			"not available",
		},
		{
			"no declared method on an entry that cannot self-register",
			platform.McpCatalogEntry{
				AuthMethods:   []string{},
				GrantsAllowed: []string{"pkce"},
				SelfRegisters: map[string]bool{"pkce": false},
			},
			"not available",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := mcpSignIn(tc.entry); got != tc.want {
				t.Errorf("mcpSignIn() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMcpSignInDoesNotRepeatOauth(t *testing.T) {
	tests := []struct {
		name  string
		entry platform.McpCatalogEntry
		want  string
	}{
		{
			"oauth already in auth_methods",
			platform.McpCatalogEntry{
				AuthMethods:   []string{"oauth"},
				GrantsAllowed: []string{"pkce"},
			},
			"oauth · registered automatically",
		},
		{
			"oauth alongside another method",
			platform.McpCatalogEntry{
				AuthMethods:   []string{"bearer", "oauth"},
				GrantsAllowed: []string{"pkce"},
			},
			"oauth, bearer · registered automatically",
		},
		{
			"legacy pkce key answers for authorization_code",
			platform.McpCatalogEntry{
				AuthMethods:   []string{"oauth", "bearer"},
				GrantsAllowed: []string{"authorization_code"},
				SelfRegisters: map[string]bool{"pkce": false},
			},
			"oauth, bearer · needs your own app",
		},
		{
			"authorization_code wins over the legacy key",
			platform.McpCatalogEntry{
				AuthMethods:   []string{"oauth"},
				SelfRegisters: map[string]bool{"authorization_code": true, "pkce": false},
			},
			"oauth · registered automatically",
		},
		{
			"no grants recorded falls back to auth_methods as-is",
			platform.McpCatalogEntry{AuthMethods: []string{"bearer"}},
			"bearer",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := mcpSignIn(tc.entry); got != tc.want {
				t.Errorf("mcpSignIn() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPrintMcpDetail(t *testing.T) {
	tests := []struct {
		name string
		mcp  platform.McpSchema
		want string
	}{
		{
			name: "unconnected oauth mcp is told to connect",
			mcp: platform.McpSchema{
				Name:        "asana",
				Backend:     "external",
				AuthType:    utils.ToPtr("oauth"),
				OAuthClient: utils.ToPtr(platform.McpOAuthClientPlatformRegistered),
			},
			want: "Name:             asana\n" +
				"Type:             remote\n" +
				"Auth Type:        oauth\n" +
				"Sign-in app:      Registered automatically\n" +
				"Credential Set:   false\n" +
				"Tools:            0 (needs a sign-in first — run 'iai mcps connect asana')\n",
		},
		{
			name: "withdrawn oauth mcp is not told to connect",
			mcp: platform.McpSchema{
				Name:        "asana",
				Backend:     "external",
				AuthType:    utils.ToPtr("oauth"),
				OAuthClient: utils.ToPtr(platform.McpOAuthClientCatalogWithdrawn),
			},
			want: "Name:             asana\n" +
				"Type:             remote\n" +
				"Auth Type:        oauth\n" +
				"Sign-in app:      Unavailable: this provider was withdrawn from the catalog\n" +
				"Credential Set:   false\n" +
				"Tools:            0 (can't be signed in to again)\n",
		},
		{
			name: "withdrawn oauth mcp keeps its tool count",
			mcp: platform.McpSchema{
				Name:        "asana",
				Backend:     "external",
				AuthType:    utils.ToPtr("oauth"),
				OAuthClient: utils.ToPtr(platform.McpOAuthClientCatalogWithdrawn),
				ToolCount:   46,
			},
			want: "Name:             asana\n" +
				"Type:             remote\n" +
				"Auth Type:        oauth\n" +
				"Sign-in app:      Unavailable: this provider was withdrawn from the catalog\n" +
				"Credential Set:   false\n" +
				"Tools:            46 (can't be signed in to again)\n",
		},
		{
			name: "connected oauth mcp is told where the tools are",
			mcp: platform.McpSchema{
				Name:          "asana",
				Backend:       "external",
				AuthType:      utils.ToPtr("oauth"),
				OAuthClient:   utils.ToPtr(platform.McpOAuthClientCustomerSupplied),
				HasCredential: true,
				ToolCount:     46,
			},
			want: "Name:             asana\n" +
				"Type:             remote\n" +
				"Auth Type:        oauth\n" +
				"Sign-in app:      Your own app\n" +
				"Credential Set:   true\n" +
				"Tools:            46 (see 'iai mcps tools asana')\n",
		},
		{
			name: "static credential mcp is never told to connect",
			mcp: platform.McpSchema{
				Name:          "acme",
				Backend:       "external",
				AuthType:      utils.ToPtr("bearer"),
				HasCredential: true,
			},
			want: "Name:             acme\n" +
				"Type:             remote\n" +
				"Auth Type:        bearer\n" +
				"Credential Set:   true\n" +
				"Tools:            0 (see 'iai mcps tools acme')\n",
		},
		{
			name: "custom auth routing",
			mcp: platform.McpSchema{
				Name:             "acme",
				Backend:          "external",
				AuthType:         utils.ToPtr("custom"),
				AuthHeaderName:   utils.ToPtr("X-Token"),
				AuthHeaderPrefix: utils.ToPtr("Token "),
			},
			want: "Name:                 acme\n" +
				"Type:                 remote\n" +
				"Auth Type:            custom\n" +
				"Auth Header:          X-Token\n" +
				"Auth Header Prefix:   \"Token \"\n" +
				"Credential Set:       false\n" +
				"Tools:                0 (see 'iai mcps tools acme')\n",
		},
		{
			name: "self-hosted mcp shows the image it runs",
			mcp: platform.McpSchema{
				Name:    "tools-mcp",
				Backend: platform.McpBackendInternal,
				Status:  utils.ToPtr("Running"),
				Image: &platform.McpImage{
					Type:       "external",
					Repository: "ghcr.io/acme",
					Name:       "tools-mcp",
					Tag:        "0.1.56",
				},
			},
			want: "Name:     tools-mcp\n" +
				"Type:     self-hosted\n" +
				"Status:   Running\n" +
				"Image:\n" +
				"  Type:           external\n" +
				"  Name:           tools-mcp\n" +
				"  Tag:            0.1.56\n" +
				"  Repository:     ghcr.io/acme\n" +
				"Credential Set:   false\n" +
				"Tools:            0 (see 'iai mcps tools tools-mcp')\n",
		},
		{
			name: "image without a repository omits the repository line",
			mcp: platform.McpSchema{
				Name:    "tools-mcp",
				Backend: platform.McpBackendInternal,
				Image:   &platform.McpImage{Type: "internal", Name: "tools-mcp", Tag: "1.2.0"},
			},
			want: "Name:   tools-mcp\n" +
				"Type:   self-hosted\n" +
				"Image:\n" +
				"  Type:           internal\n" +
				"  Name:           tools-mcp\n" +
				"  Tag:            1.2.0\n" +
				"Credential Set:   false\n" +
				"Tools:            0 (see 'iai mcps tools tools-mcp')\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			mcp := tt.mcp
			if err := PrintMcpDetail(&buf, &mcp); err != nil {
				t.Fatalf("PrintMcpDetail() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, buf.String()); diff != "" {
				t.Errorf("PrintMcpDetail() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMcpSignInApp(t *testing.T) {
	remoteOAuth := func(client *string) platform.McpSchema {
		return platform.McpSchema{
			Name:        "gcal",
			Backend:     platform.McpBackendExternal,
			AuthType:    utils.ToPtr("oauth"),
			OAuthClient: client,
		}
	}
	tests := []struct {
		name string
		mcp  platform.McpSchema
		want string
	}{
		{
			"InteractiveAI app",
			remoteOAuth(utils.ToPtr(platform.McpOAuthClientPlatformApp)),
			"InteractiveAI app (no setup needed)",
		},
		{
			"customer's own app",
			remoteOAuth(utils.ToPtr(platform.McpOAuthClientCustomerSupplied)),
			"Your own app",
		},
		{
			"automatic registration",
			remoteOAuth(utils.ToPtr(platform.McpOAuthClientPlatformRegistered)),
			"Registered automatically",
		},
		{
			"a withdrawn provider cannot sign in again",
			remoteOAuth(utils.ToPtr(platform.McpOAuthClientCatalogWithdrawn)),
			"Unavailable: this provider was withdrawn from the catalog",
		},
		{
			"no app yet points at the command that adds one",
			remoteOAuth(nil),
			"Needs your own app (add it with 'iai mcps update gcal --oauth-app own " +
				"--client-id \"$CLIENT_ID\" --client-secret-stdin < secret.txt')",
		},
		{
			"a value this CLI does not know is shown as sent",
			remoteOAuth(utils.ToPtr("platform_shared")),
			"platform_shared",
		},
		{
			"legacy oauth name",
			platform.McpSchema{
				Backend:     platform.McpBackendExternal,
				AuthType:    utils.ToPtr("oauth2"),
				OAuthClient: utils.ToPtr(platform.McpOAuthClientPlatformApp),
			},
			"InteractiveAI app (no setup needed)",
		},
		{
			"static credential has no sign-in app",
			platform.McpSchema{
				Backend:  platform.McpBackendExternal,
				AuthType: utils.ToPtr("bearer"),
			},
			"",
		},
		{
			"self-hosted mcp has no sign-in app",
			platform.McpSchema{
				Backend:  platform.McpBackendInternal,
				AuthType: utils.ToPtr("oauth"),
			},
			"",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := McpSignInApp(tc.mcp); got != tc.want {
				t.Errorf("McpSignInApp() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMcpOAuthAppHint(t *testing.T) {
	appRequired := &platform.APIError{
		Code: platform.McpOAuthAppRequiredCode,
		Message: "MCP 'gcal': Google Calendar needs an app for sign-in, and InteractiveAI " +
			"doesn't provide one here. Ask your Google Calendar admin for the client ID " +
			"and client secret of an OAuth app, then add them to this MCP",
	}
	update := "iai mcps update gcal"
	tests := []struct {
		name, command string
		err           error
		want          string
	}{
		{
			"missing app gets the command that adds one",
			update,
			appRequired,
			appRequired.Message + ":\n  iai mcps update gcal --oauth-app own " +
				"--client-id \"$CLIENT_ID\" --client-secret-stdin < secret.txt",
		},
		{
			"a trailing full stop is not doubled",
			update,
			&platform.APIError{
				Code:    platform.McpOAuthAppRequiredCode,
				Message: "Add your own app.",
			},
			"Add your own app:\n  iai mcps update gcal --oauth-app own " +
				"--client-id \"$CLIENT_ID\" --client-secret-stdin < secret.txt",
		},
		{
			"no command to suggest keeps the message alone",
			"",
			appRequired,
			appRequired.Message,
		},
		{
			"other refusals pass through",
			update,
			&platform.APIError{Code: "INVALID_REQUEST", Message: "bad name"},
			"bad name",
		},
		{"errors without a code pass through", update, errors.New("timeout"), "timeout"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := McpOAuthAppHint(tc.err, tc.command)
			if got.Error() != tc.want {
				t.Errorf("McpOAuthAppHint() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMcpUpdated(t *testing.T) {
	platformApp := utils.ToPtr(platform.McpOAuthClientPlatformApp)
	ownApp := utils.ToPtr(platform.McpOAuthClientCustomerSupplied)
	registered := utils.ToPtr(platform.McpOAuthClientPlatformRegistered)
	signInAgain := "Sign in again before it can be used:\n  iai mcps connect gcal\n"
	tests := []struct {
		name, oauthApp string
		previous       *string
		want           string
	}{
		{"no app change", "", ownApp, "Updated gcal — remote\n"},
		{
			"own app back to the InteractiveAI app removes the client",
			"interactive", ownApp,
			"Updated gcal — remote; it now signs in with the InteractiveAI app, and your own " +
				"app's client is removed.\n" + signInAgain,
		},
		{
			"registered app to the InteractiveAI app",
			"interactive", registered,
			"Updated gcal — remote; it now signs in with the InteractiveAI app.\n" + signInAgain,
		},
		{
			"already on the InteractiveAI app changes nothing",
			"interactive", platformApp,
			"Updated gcal — remote; it already signs in with the InteractiveAI app.\n",
		},
		{
			"own app",
			"own", platformApp,
			"Updated gcal — remote; it now signs in with your own app.\n" + signInAgain,
		},
		{
			"own app on an mcp that had none",
			"own", nil,
			"Updated gcal — remote; it now signs in with your own app.\n" + signInAgain,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := McpUpdated("gcal", "remote", tc.oauthApp, tc.previous); got != tc.want {
				t.Errorf("McpUpdated() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPrintMcpDetailRendersEnvAndSecrets(t *testing.T) {
	tests := []struct {
		name string
		mcp  platform.McpSchema
		want string
	}{
		{
			name: "internal mcp renders its environment and secret names",
			mcp: platform.McpSchema{
				Name:    "smoke-mcp",
				Backend: platform.McpBackendInternal,
				Env: []platform.McpEnvVar{
					{Name: "API_BASE", Value: "https://api.example"},
					{Name: "DEBUG", Value: "1"},
				},
				SecretRefs: []string{"smoke-token", "smoke-basic"},
			},
			want: "Name:             smoke-mcp\n" +
				"Type:             self-hosted\n" +
				"Credential Set:   false\n" +
				"Tools:            0 (see 'iai mcps tools smoke-mcp')\n" +
				"\n" +
				"Environment:\n" +
				"  API_BASE=https://api.example\n" +
				"  DEBUG=1\n" +
				"\n" +
				"Secrets:   smoke-token, smoke-basic\n",
		},
		{
			name: "an mcp with neither renders neither block",
			mcp: platform.McpSchema{
				Name:    "plain",
				Backend: platform.McpBackendExternal,
			},
			want: "Name:             plain\n" +
				"Type:             remote\n" +
				"Credential Set:   false\n" +
				"Tools:            0 (see 'iai mcps tools plain')\n",
		},
		{
			name: "env without secret refs renders only the environment block",
			mcp: platform.McpSchema{
				Name:    "envonly",
				Backend: platform.McpBackendInternal,
				Env:     []platform.McpEnvVar{{Name: "A", Value: "b"}},
			},
			want: "Name:             envonly\n" +
				"Type:             self-hosted\n" +
				"Credential Set:   false\n" +
				"Tools:            0 (see 'iai mcps tools envonly')\n" +
				"\n" +
				"Environment:\n" +
				"  A=b\n",
		},
		{
			name: "secret refs without env renders only the secrets line",
			mcp: platform.McpSchema{
				Name:       "secretonly",
				Backend:    platform.McpBackendInternal,
				SecretRefs: []string{"one", "two"},
			},
			want: "Name:             secretonly\n" +
				"Type:             self-hosted\n" +
				"Credential Set:   false\n" +
				"Tools:            0 (see 'iai mcps tools secretonly')\n" +
				"\n" +
				"Secrets:   one, two\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			mcp := tt.mcp
			if err := PrintMcpDetail(&buf, &mcp); err != nil {
				t.Fatalf("PrintMcpDetail() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, buf.String()); diff != "" {
				t.Errorf("PrintMcpDetail() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPrintMcpCatalogVersions(t *testing.T) {
	tests := []struct {
		name     string
		versions []string
		want     string
	}{
		{
			name:     "empty versions prints message",
			versions: []string{},
			want:     "No versions found for MCP image \"gdrive\".\n",
		},
		{
			name:     "versions",
			versions: []string{"latest", "1.1.0", "1.0.0"},
			want:     "VERSION\n" + "latest\n" + "1.1.0\n" + "1.0.0\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := PrintMcpCatalogVersions(&buf, "gdrive", tt.versions); err != nil {
				t.Fatalf("PrintMcpCatalogVersions() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, buf.String()); diff != "" {
				t.Fatal(diff)
			}
		})
	}
}

func TestMcpToolFailure(t *testing.T) {
	unknown := "unknown"
	tests := []struct {
		name   string
		status string
		class  *string
		result string
		want   string
	}{
		{
			name:   "the tool's text follows the class, line by line",
			status: "error",
			class:  &unknown,
			result: `{"content":[{"type":"text","text":"Error fetching balance: Something went wrong.\nRequest ID: b8ca"}],"isError":true}`,
			want:   "mcp \"higgsfield\" tool \"balance\" returned an error: unknown: Error fetching balance: Something went wrong.\nRequest ID: b8ca",
		},
		{
			name:   "text blocks are joined, other blocks and blank lines skipped",
			status: "error",
			class:  &unknown,
			result: `{"content":[{"type":"text","text":" model is required \n\n"},{"type":"image","data":"AAAA"},{"type":"text","text":"count must be 1-4"},{"type":"text","text":"  "}]}`,
			want:   "mcp \"higgsfield\" tool \"balance\" returned an error: unknown: model is required\ncount must be 1-4",
		},
		{
			name:   "terminal control characters from the server are replaced",
			status: "error",
			class:  &unknown,
			result: `{"content":[{"type":"text","text":"wipe\u001b[2J\u001b[Hscreen\r\nforge\rspoofed\tcolumn\u0085next"}]}`,
			want:   "mcp \"higgsfield\" tool \"balance\" returned an error: unknown: wipe�[2J�[Hscreen\nforge�spoofed column�next",
		},
		{
			name:   "no result keeps the bare class",
			status: "error",
			class:  &unknown,
			want:   "mcp \"higgsfield\" tool \"balance\" returned an error: unknown",
		},
		{
			name:   "a result that is not a tool result keeps the bare class",
			status: "error",
			class:  &unknown,
			result: `"upstream said no"`,
			want:   "mcp \"higgsfield\" tool \"balance\" returned an error: unknown",
		},
		{
			name:   "no class falls back to the status",
			status: "timeout",
			result: `{"content":[]}`,
			want:   "mcp \"higgsfield\" tool \"balance\" returned an error: timeout",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := platform.McpToolCallData{
				Status:     tt.status,
				ErrorClass: tt.class,
				Result:     json.RawMessage(tt.result),
			}
			if diff := cmp.Diff(
				tt.want,
				McpToolFailure("higgsfield", "balance", res).Error(),
			); diff != "" {
				t.Errorf("failure mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
