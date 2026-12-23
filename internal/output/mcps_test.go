package output

import (
	"bytes"
	"encoding/json"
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
			want: "ID        TYPE     NAME      CATEGORY       SIGN-IN   PERMISSIONS\n" +
				"dropbox   remote   Dropbox   Productivity   oauth     files.metadata.read, files.content.read (all required)\n",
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
			want: "ID       TYPE     NAME     CATEGORY      SIGN-IN                             PERMISSIONS\n" +
				"github   remote   GitHub   Development   oauth, bearer · needs admin setup   repo, read:org\n",
		},
		{
			name: "provider that publishes a grant but not whether it registers us",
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
			want: "ID        TYPE     NAME      CATEGORY           SIGN-IN   PERMISSIONS\n" +
				"gorgias   remote   Gorgias   Customer Support   oauth     —\n",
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

func TestPrintMcpList(t *testing.T) {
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
				ToolCount: utils.ToPtr(3), StackId: utils.ToPtr("stack-123"),
			},
			want: "NAME    TYPE          STATUS    VERIFY   TOOLS   ACCOUNT   CREDENTIAL   STACK\n" +
				"tools   self-hosted   healthy   ok       3       -         none         stack-123\n",
		},
		{
			name: "self-hosted mcp ignores a credential scope",
			mcp: platform.McpSchema{
				Name: "tools", Backend: "internal", CredentialScope: utils.ToPtr("per_user"),
				ToolCount: utils.ToPtr(0),
			},
			want: "NAME    TYPE          STATUS   VERIFY   TOOLS   ACCOUNT   CREDENTIAL   STACK\n" +
				"tools   self-hosted   -        -        0       -         none         -\n",
		},
		{
			name: "external mcp never has a stack",
			mcp: platform.McpSchema{
				Name: "notion", Backend: "external", AuthType: utils.ToPtr("oauth"),
				CredentialScope: utils.ToPtr("shared"),
			},
			want: "NAME     TYPE     STATUS   VERIFY          TOOLS   ACCOUNT   CREDENTIAL   STACK\n" +
				"notion   remote   -        needs sign-in   -       shared    none         -\n",
		},
		{
			name: "personal mcp the caller connected",
			mcp: platform.McpSchema{
				Name: "gmail", Backend: "external", AuthType: utils.ToPtr("oauth"),
				CredentialScope: utils.ToPtr("per_user"), HasCredential: true,
				ToolCount: utils.ToPtr(5),
			},
			want: "NAME    TYPE     STATUS   VERIFY   TOOLS   ACCOUNT    CREDENTIAL   STACK\n" +
				"gmail   remote   -        -        5       personal   yours        -\n",
		},
		{
			name: "personal mcp the caller has not connected",
			mcp: platform.McpSchema{
				Name: "gmail", Backend: "external", AuthType: utils.ToPtr("oauth"),
				CredentialScope: utils.ToPtr("per_user"),
			},
			want: "NAME    TYPE     STATUS   VERIFY          TOOLS   ACCOUNT    CREDENTIAL   STACK\n" +
				"gmail   remote   -        needs sign-in   -       personal   none         -\n",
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
			"oauth",
		},
		{
			"oauth alongside another method",
			platform.McpCatalogEntry{
				AuthMethods:   []string{"bearer", "oauth"},
				GrantsAllowed: []string{"pkce"},
			},
			"oauth, bearer",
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
			name: "a status message renders under the status",
			mcp: platform.McpSchema{
				Name:          "asleep",
				Backend:       platform.McpBackendInternal,
				Status:        utils.ToPtr("Healthy"),
				StatusMessage: utils.ToPtr("Scaled down to zero replicas"),
				ToolCount:     utils.ToPtr(0),
			},
			want: "Name:             asleep\n" +
				"Type:             self-hosted\n" +
				"Status:           Healthy\n" +
				"Message:          Scaled down to zero replicas\n" +
				"Credential Set:   false\n" +
				"Tools:            0 (see 'iai mcps tools asleep')\n",
		},
		{
			name: "unconnected oauth mcp is told to connect",
			mcp: platform.McpSchema{
				Name:     "asana",
				Backend:  "external",
				AuthType: utils.ToPtr("oauth"),
			},
			want: "Name:             asana\n" +
				"Type:             remote\n" +
				"Auth Type:        oauth\n" +
				"Credential Set:   false\n" +
				"Tools:            - (needs a sign-in first — run 'iai mcps connect asana')\n",
		},
		{
			name: "connected oauth mcp is told where the tools are",
			mcp: platform.McpSchema{
				Name:          "asana",
				Backend:       "external",
				AuthType:      utils.ToPtr("oauth"),
				HasCredential: true,
				ToolCount:     utils.ToPtr(46),
			},
			want: "Name:             asana\n" +
				"Type:             remote\n" +
				"Auth Type:        oauth\n" +
				"Credential Set:   true\n" +
				"Tools:            46 (see 'iai mcps tools asana')\n",
		},
		{
			name: "shared oauth mcp names its account",
			mcp: platform.McpSchema{
				Name:            "asana",
				Backend:         "external",
				AuthType:        utils.ToPtr("oauth"),
				CredentialScope: utils.ToPtr("shared"),
				HasCredential:   true,
			},
			want: "Name:             asana\n" +
				"Type:             remote\n" +
				"Auth Type:        oauth\n" +
				"Account:          shared\n" +
				"Credential Set:   true\n" +
				"Tools:            - (see 'iai mcps tools asana')\n",
		},
		{
			name: "personal mcp the caller connected",
			mcp: platform.McpSchema{
				Name:            "gmail",
				Backend:         "external",
				AuthType:        utils.ToPtr("oauth"),
				CredentialScope: utils.ToPtr("per_user"),
				HasCredential:   true,
				ToolCount:       utils.ToPtr(5),
			},
			want: "Name:              gmail\n" +
				"Type:              remote\n" +
				"Auth Type:         oauth\n" +
				"Account:           personal (each member connects their own account)\n" +
				"Your Connection:   connected\n" +
				"Tools:             5 (see 'iai mcps tools gmail')\n",
		},
		{
			name: "personal mcp the caller has not connected is told to connect",
			mcp: platform.McpSchema{
				Name:            "gmail",
				Backend:         "external",
				AuthType:        utils.ToPtr("oauth"),
				CredentialScope: utils.ToPtr("per_user"),
			},
			want: "Name:              gmail\n" +
				"Type:              remote\n" +
				"Auth Type:         oauth\n" +
				"Account:           personal (each member connects their own account)\n" +
				"Your Connection:   not connected\n" +
				"Tools:             - (needs a sign-in first — run 'iai mcps connect gmail')\n",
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
				"Tools:            - (see 'iai mcps tools acme')\n",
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
				"Tools:                - (see 'iai mcps tools acme')\n",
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
				ToolCount: utils.ToPtr(0),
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
				Name:      "tools-mcp",
				Backend:   platform.McpBackendInternal,
				Image:     &platform.McpImage{Type: "internal", Name: "tools-mcp", Tag: "1.2.0"},
				ToolCount: utils.ToPtr(0),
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

func TestPrintMcpDetailRendersWorkloadBlocks(t *testing.T) {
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
				ToolCount:  utils.ToPtr(0),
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
			name: "a schedule renders after the secrets",
			mcp: platform.McpSchema{
				Name:       "scheduled",
				Backend:    platform.McpBackendInternal,
				SecretRefs: []string{"one"},
				Schedule: &platform.McpSchedule{
					Uptime: "Mon-Fri 07:30-20:30", Timezone: "Europe/Berlin",
				},
				ToolCount: utils.ToPtr(0),
			},
			want: "Name:             scheduled\n" +
				"Type:             self-hosted\n" +
				"Credential Set:   false\n" +
				"Tools:            0 (see 'iai mcps tools scheduled')\n" +
				"\n" +
				"Secrets:   one\n" +
				"\n" +
				"Schedule:\n" +
				"  Uptime:     Mon-Fri 07:30-20:30\n" +
				"  Timezone:   Europe/Berlin\n",
		},
		{
			name: "fixed replicas and a healthcheck",
			mcp: platform.McpSchema{
				Name:     "scaled",
				Backend:  platform.McpBackendInternal,
				Replicas: utils.ToPtr(3),
				Healthcheck: &platform.McpHealthcheck{
					Path:                utils.ToPtr("/health"),
					InitialDelaySeconds: utils.ToPtr(5),
				},
				ToolCount: utils.ToPtr(0),
			},
			want: "Name:             scaled\n" +
				"Type:             self-hosted\n" +
				"Replicas:         3\n" +
				"Credential Set:   false\n" +
				"Tools:            0 (see 'iai mcps tools scaled')\n" +
				"\n" +
				"Healthcheck:\n" +
				"  Path:            /health\n" +
				"  Initial Delay:   5s\n",
		},
		{
			name: "autoscaling",
			mcp: platform.McpSchema{
				Name:    "scaled",
				Backend: platform.McpBackendInternal,
				Autoscaling: &platform.McpAutoscaling{
					MinReplicas: utils.ToPtr(
						1,
					),
					MaxReplicas:   utils.ToPtr(3),
					CPUPercentage: utils.ToPtr(70),
				},
				ToolCount: utils.ToPtr(0),
			},
			want: "Name:             scaled\n" +
				"Type:             self-hosted\n" +
				"Credential Set:   false\n" +
				"Tools:            0 (see 'iai mcps tools scaled')\n" +
				"\n" +
				"Autoscaling:\n" +
				"  Min Replicas:   1\n" +
				"  Max Replicas:   3\n" +
				"  CPU%:           70\n",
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
				"Tools:            - (see 'iai mcps tools plain')\n",
		},
		{
			name: "env without secret refs renders only the environment block",
			mcp: platform.McpSchema{
				Name:      "envonly",
				Backend:   platform.McpBackendInternal,
				Env:       []platform.McpEnvVar{{Name: "A", Value: "b"}},
				ToolCount: utils.ToPtr(0),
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
				ToolCount:  utils.ToPtr(0),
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

func TestMcpConnectionRow(t *testing.T) {
	t.Setenv("TZ", "Europe/Madrid")
	connected, expires := "2026-12-18T09:00:00Z", "2026-12-18T10:00:00Z"
	tests := []struct {
		name string
		conn platform.McpMemberConnection
		want []string
	}{
		{
			name: "a member with a live sign-in",
			conn: platform.McpMemberConnection{
				UserID: "111", Email: utils.ToPtr("ana@example.com"), Name: utils.ToPtr("Ana"),
				ConnectedAt: &connected, ExpiresAt: &expires, Expired: utils.ToPtr(false),
			},
			want: []string{
				"ana@example.com", "Ana", LocalTime(connected), LocalTime(expires), "111",
			},
		},
		{
			name: "an expired sign-in renews on next use",
			conn: platform.McpMemberConnection{
				UserID: "111", Email: utils.ToPtr("ana@example.com"),
				ExpiresAt: &expires, Expired: utils.ToPtr(true),
			},
			want: []string{
				"ana@example.com", "-", "-",
				LocalTime(expires) + " (expired, renews on next use)", "111",
			},
		},
		{
			name: "control characters from a profile are neutralised",
			conn: platform.McpMemberConnection{
				UserID: "1\x1b2", Email: utils.ToPtr("ana@example.com\x07"),
				Name: utils.ToPtr("\x1b[31mAna"),
			},
			want: []string{"ana@example.com\ufffd", "\ufffd[31mAna", "-", "-", "1\ufffd2"},
		},
		{
			name: "a member who can't be named keeps the user id",
			conn: platform.McpMemberConnection{UserID: "333"},
			want: []string{"-", "-", "-", "-", "333"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if diff := cmp.Diff(tt.want, mcpConnectionRow(tt.conn)); diff != "" {
				t.Errorf("row mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPrintMcpConnections(t *testing.T) {
	tests := []struct {
		name        string
		connections []platform.McpMemberConnection
		want        string
	}{
		{name: "no one connected", want: "No one has connected their account to gmail.\n"},
		{
			name: "a member",
			connections: []platform.McpMemberConnection{
				{UserID: "111", Email: utils.ToPtr("ana@example.com")},
			},
			want: "EMAIL             NAME   CONNECTED   EXPIRES   USER ID\n" +
				"ana@example.com   -      -           -         111\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			data := &platform.McpConnectionsData{Name: "gmail", Connections: tt.connections}
			if err := PrintMcpConnections(&buf, data); err != nil {
				t.Fatalf("PrintMcpConnections() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, buf.String()); diff != "" {
				t.Errorf("output mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
