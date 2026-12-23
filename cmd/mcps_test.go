package cmd

import (
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/utils"
	"github.com/google/go-cmp/cmp"
	"github.com/spf13/cobra"
)

func TestMcpCatalogRemoteEntry(t *testing.T) {
	tests := []struct {
		name    string
		catalog platform.McpCatalogListData
		id      string
		want    *platform.McpCatalogEntry
		wantErr string
	}{
		{
			name: "remote provider with available images",
			catalog: platform.McpCatalogListData{
				ImagesAvailable: true,
				Entries:         []platform.McpCatalogEntry{{ID: "github", Type: "remote"}},
			},
			id:   "github",
			want: &platform.McpCatalogEntry{ID: "github", Type: "remote"},
		},
		{
			name: "remote provider remains usable during image outage",
			catalog: platform.McpCatalogListData{
				ImagesAvailable: false,
				Entries:         []platform.McpCatalogEntry{{ID: "github", Type: "remote"}},
			},
			id:   "github",
			want: &platform.McpCatalogEntry{ID: "github", Type: "remote"},
		},
		{
			name:    "missing id with healthy image catalog",
			catalog: platform.McpCatalogListData{ImagesAvailable: true},
			id:      "missing",
			wantErr: "no catalog entry \"missing\" — see 'iai mcps catalog'",
		},
		{
			name:    "missing id during image outage is not reported as nonexistent",
			catalog: platform.McpCatalogListData{ImagesAvailable: false},
			id:      "filestore",
			wantErr: "cannot resolve catalog id \"filestore\": self-hosted MCP images are unavailable",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := mcpCatalogRemoteEntry(&tt.catalog, tt.id)
			gotErr := ""
			if err != nil {
				gotErr = err.Error()
			}
			if gotErr != tt.wantErr {
				t.Fatalf("error = %q, want %q", gotErr, tt.wantErr)
			}
			if diff := cmp.Diff(tt.want, entry); diff != "" {
				t.Fatalf("entry mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidateMcpBackendFlags(t *testing.T) {
	tests := []struct {
		name    string
		backend platform.McpBackend
		flag    string
		wantErr string
	}{
		{name: "internal image", backend: platform.McpBackendInternal, flag: "image-name"},
		{name: "internal endpoint", backend: platform.McpBackendInternal, flag: "endpoint=false"},
		{
			name:    "external endpoint",
			backend: platform.McpBackendExternal,
			flag:    "endpoint=false",
			wantErr: "--endpoint only applies to a self-hosted mcp",
		},
		{
			name:    "external stack clearing",
			backend: platform.McpBackendExternal,
			flag:    "clear-stack-id=true",
			wantErr: "--clear-stack-id only applies to a self-hosted mcp",
		},
		{
			name:    "external image",
			backend: platform.McpBackendExternal,
			flag:    "image-name",
			wantErr: "--image-name only applies to a self-hosted mcp",
		},
		{
			name:    "external image type",
			backend: platform.McpBackendExternal,
			flag:    "image-type",
			wantErr: "--image-type only applies to a self-hosted mcp",
		},
		{name: "external auth header", backend: platform.McpBackendExternal, flag: "auth-header"},
		{name: "internal env", backend: platform.McpBackendInternal, flag: "env"},
		{
			name:    "external env",
			backend: platform.McpBackendExternal,
			flag:    "env",
			wantErr: "--env only applies to a self-hosted mcp",
		},
		{name: "internal secret", backend: platform.McpBackendInternal, flag: "secret"},
		{
			name:    "external secret",
			backend: platform.McpBackendExternal,
			flag:    "secret",
			wantErr: "--secret only applies to a self-hosted mcp",
		},
		{
			name:    "external clear-env",
			backend: platform.McpBackendExternal,
			flag:    "clear-env=true",
			wantErr: "--clear-env only applies to a self-hosted mcp",
		},
		{
			name:    "external clear-secret",
			backend: platform.McpBackendExternal,
			flag:    "clear-secret=true",
			wantErr: "--clear-secret only applies to a self-hosted mcp",
		},
		{
			name:    "internal auth header",
			backend: platform.McpBackendInternal,
			flag:    "auth-header",
		},
		{name: "internal schedule", backend: platform.McpBackendInternal, flag: "schedule-uptime"},
		{
			name:    "external schedule uptime",
			backend: platform.McpBackendExternal,
			flag:    "schedule-uptime",
			wantErr: "--schedule-uptime only applies to a self-hosted mcp",
		},
		{
			name:    "external schedule downtime",
			backend: platform.McpBackendExternal,
			flag:    "schedule-downtime",
			wantErr: "--schedule-downtime only applies to a self-hosted mcp",
		},
		{
			name:    "external schedule timezone",
			backend: platform.McpBackendExternal,
			flag:    "schedule-timezone",
			wantErr: "--schedule-timezone only applies to a self-hosted mcp",
		},
		{
			name:    "external clear-schedule",
			backend: platform.McpBackendExternal,
			flag:    "clear-schedule=true",
			wantErr: "--clear-schedule only applies to a self-hosted mcp",
		},
		{name: "internal replicas", backend: platform.McpBackendInternal, flag: "replicas"},
		{
			name:    "external replicas",
			backend: platform.McpBackendExternal,
			flag:    "replicas",
			wantErr: "--replicas only applies to a self-hosted mcp",
		},
		{
			name:    "external healthcheck path",
			backend: platform.McpBackendExternal,
			flag:    "healthcheck-path",
			wantErr: "--healthcheck-path only applies to a self-hosted mcp",
		},
		{name: "external client id", backend: platform.McpBackendExternal, flag: "client-id"},
		{
			name:    "internal client id",
			backend: platform.McpBackendInternal,
			flag:    "client-id",
			wantErr: "--client-id only applies to a remote mcp",
		},
		{
			name:    "internal client secret stdin",
			backend: platform.McpBackendInternal,
			flag:    "client-secret-stdin=true",
			wantErr: "--client-secret-stdin only applies to a remote mcp",
		},
		{name: "external personal", backend: platform.McpBackendExternal, flag: "personal=true"},
		{
			name:    "internal personal",
			backend: platform.McpBackendInternal,
			flag:    "personal=true",
			wantErr: "--personal only applies to a remote mcp",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{Use: "mcp"}
			var value string
			for _, name := range []string{
				"image-name", "image-tag", "image-type", "port", "path", "memory", "cpu",
				"stack-id", "auth-header", "auth-header-prefix", "client-id", "client-secret",
				"schedule-uptime", "schedule-downtime", "schedule-timezone",
				"replicas", "healthcheck-path",
			} {
				cmd.Flags().StringVar(&value, name, "", "")
			}
			cmd.Flags().StringArray("env", nil, "")
			cmd.Flags().StringArray("secret", nil, "")
			cmd.Flags().Bool("clear-env", false, "")
			cmd.Flags().Bool("clear-secret", false, "")
			cmd.Flags().Bool("endpoint", false, "")
			cmd.Flags().Bool("clear-stack-id", false, "")
			cmd.Flags().Bool("clear-schedule", false, "")
			cmd.Flags().Bool("client-secret-stdin", false, "")
			cmd.Flags().Bool("personal", false, "")
			name, value, found := strings.Cut(tt.flag, "=")
			if !found {
				value = "x"
			}
			if err := cmd.Flags().Set(name, value); err != nil {
				t.Fatalf("set %s: %v", name, err)
			}
			err := validateMcpBackendFlags(cmd, tt.backend)
			if tt.wantErr == "" && err != nil {
				t.Fatalf("validateMcpBackendFlags() error = %v", err)
			}
			if tt.wantErr != "" && (err == nil || err.Error() != tt.wantErr) {
				t.Fatalf("validateMcpBackendFlags() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestValidateMcpCreateAuth(t *testing.T) {
	tests := []struct {
		name     string
		auth     string
		header   string
		prefix   string
		clientID string
		wantErr  string
	}{
		{name: "custom header", auth: "custom", header: "X-Token"},
		{
			name: "custom requires header", auth: "custom",
			wantErr: "--auth-type custom requires --auth-header",
		},
		{
			name: "custom rejects prefix without header", auth: "custom", prefix: "Token ",
			wantErr: "--auth-type custom requires --auth-header",
		},
		{
			name: "bearer rejects header", auth: "bearer", header: "X-Token",
			wantErr: "--auth-header and --auth-header-prefix require --auth-type custom",
		},
		{
			name: "bearer rejects prefix", auth: "bearer", prefix: "Token ",
			wantErr: "--auth-header and --auth-header-prefix require --auth-type custom",
		},
		{name: "client credentials with client id", auth: "client_credentials", clientID: "id"},
		{
			name: "client credentials requires client id", auth: "client_credentials",
			wantErr: "--auth-type client_credentials requires --client-id and --client-secret",
		},
		{
			name:     "bearer rejects client id",
			auth:     "bearer",
			clientID: "id",
			wantErr:  "--client-id and --client-secret require --auth-type oauth or client_credentials",
		},
		{
			name:     "custom rejects client id",
			auth:     "custom",
			header:   "X-Token",
			clientID: "id",
			wantErr:  "--client-id and --client-secret require --auth-type oauth or client_credentials",
		},
		{name: "oauth accepts a customer client id", auth: "oauth", clientID: "id"},
		{name: "oauth still works without one", auth: "oauth"},
		{
			name:     "none rejects client id",
			auth:     "none",
			clientID: "id",
			wantErr:  "--client-id and --client-secret require --auth-type oauth or client_credentials",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{Use: "create"}
			cmd.Flags().String("auth-header", "", "")
			cmd.Flags().String("auth-header-prefix", "", "")
			cmd.Flags().String("client-id", "", "")
			for name, value := range map[string]string{
				"auth-header": tt.header, "auth-header-prefix": tt.prefix, "client-id": tt.clientID,
			} {
				if value != "" {
					if err := cmd.Flags().Set(name, value); err != nil {
						t.Fatalf("set --%s: %v", name, err)
					}
				}
			}
			err := validateMcpCreateAuth(cmd, platform.McpAuthType(tt.auth))
			if tt.wantErr == "" && err != nil {
				t.Fatalf("validateMcpCreateAuth() error = %v", err)
			}
			if tt.wantErr != "" && (err == nil || err.Error() != tt.wantErr) {
				t.Fatalf("validateMcpCreateAuth() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestValidateMcpUpdateAuth(t *testing.T) {
	tests := []struct {
		name    string
		backend platform.McpBackend
		flags   []string
		wantErr string
	}{
		{
			name:    "internal credential only",
			backend: platform.McpBackendInternal,
			flags:   []string{"credential=x"},
		},
		{
			name:    "internal custom type only",
			backend: platform.McpBackendInternal,
			flags:   []string{"auth-type=custom"},
		},
		{
			name: "external credential requires auth type", backend: platform.McpBackendExternal,
			flags: []string{"credential=x"}, wantErr: "--credential requires --auth-type",
		},
		{
			name:    "external custom requires header",
			backend: platform.McpBackendExternal,
			flags: []string{
				"auth-type=custom",
			},
			wantErr: "--auth-type custom requires --auth-header",
		},
		{
			name:    "external custom rejects empty header",
			backend: platform.McpBackendExternal,
			flags: []string{
				"auth-type=custom",
				"auth-header=",
			},
			wantErr: "--auth-type custom requires --auth-header",
		},
		{
			name: "external bearer rejects header", backend: platform.McpBackendExternal,
			flags:   []string{"auth-type=bearer", "auth-header=X-Token"},
			wantErr: "--auth-header and --auth-header-prefix require --auth-type custom",
		},
		{
			name: "external custom header", backend: platform.McpBackendExternal,
			flags: []string{"auth-type=custom", "auth-header=X-Token"},
		},
		{
			name: "external machine auth cannot be updated", backend: platform.McpBackendExternal,
			flags: []string{"auth-type=client_credentials"},
			wantErr: "client_credentials auth cannot be changed in place; delete the mcp " +
				"and recreate it with --client-id and --client-secret-stdin",
		},
		{
			name: "external oauth rotates its client", backend: platform.McpBackendExternal,
			flags: []string{"auth-type=oauth", "client-id=new-id", "client-secret=new-secret"},
		},
		{
			name: "external oauth rotation needs a secret", backend: platform.McpBackendExternal,
			flags: []string{"auth-type=oauth", "client-id=new-id"},
			wantErr: "rotating an oauth client needs --client-id and --client-secret " +
				"(or --client-secret-stdin) together",
		},
		{
			name: "external oauth rotation needs a client id", backend: platform.McpBackendExternal,
			flags: []string{"auth-type=oauth", "client-secret=new-secret"},
			wantErr: "rotating an oauth client needs --client-id and --client-secret " +
				"(or --client-secret-stdin) together",
		},
		{
			name:    "external oauth rotation takes the secret on stdin",
			backend: platform.McpBackendExternal,
			flags:   []string{"auth-type=oauth", "client-id=new-id", "client-secret-stdin=true"},
		},
		{
			name:    "external client id still needs an auth type",
			backend: platform.McpBackendExternal,
			flags:   []string{"client-id=new-id"},
			wantErr: "--client-id requires --auth-type",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{Use: "update"}
			for _, name := range []string{
				"auth-type", "credential", "auth-header", "auth-header-prefix",
				"client-id", "client-secret",
			} {
				cmd.Flags().String(name, "", "")
			}
			cmd.Flags().Bool("credential-stdin", false, "")
			cmd.Flags().Bool("client-secret-stdin", false, "")
			for _, flag := range tt.flags {
				name, value, _ := strings.Cut(flag, "=")
				if err := cmd.Flags().Set(name, value); err != nil {
					t.Fatalf("set --%s: %v", name, err)
				}
			}
			err := validateMcpUpdateAuth(cmd, tt.backend)
			if tt.wantErr == "" && err != nil {
				t.Fatalf("validateMcpUpdateAuth() error = %v", err)
			}
			if tt.wantErr != "" && (err == nil || err.Error() != tt.wantErr) {
				t.Fatalf("validateMcpUpdateAuth() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestMcpAuthTypeOr(t *testing.T) {
	tests := []struct {
		name       string
		backend    platform.McpBackend
		explicit   string
		credential string
		header     string
		prefix     string
		want       string
	}{
		{
			name:     "explicit wins",
			backend:  platform.McpBackendExternal,
			explicit: "api_key",
			want:     "api_key",
		},
		{
			name:    "custom header",
			backend: platform.McpBackendExternal,
			header:  "X-Token",
			want:    "custom",
		},
		{
			name:    "internal custom header",
			backend: platform.McpBackendInternal,
			header:  "X-Token",
			want:    "custom",
		},
		{
			name:    "prefix also means custom",
			backend: platform.McpBackendExternal,
			prefix:  "Token ",
			want:    "custom",
		},
		{
			name: "external credential defaults to bearer", backend: platform.McpBackendExternal,
			credential: "secret", want: "bearer",
		},
		{
			name:       "internal credential defaults to bearer too",
			backend:    platform.McpBackendInternal,
			credential: "secret",
			want:       "bearer",
		},
		{
			name:    "no auth fields defaults to none",
			backend: platform.McpBackendExternal,
			want:    "none",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mcpAuthTypeOr(tt.backend, tt.explicit, tt.credential, tt.header, tt.prefix, "")
			if string(got) != tt.want {
				t.Errorf("mcpAuthTypeOr() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCatalogAuthType(t *testing.T) {
	tests := []struct {
		name     string
		methods  []string
		explicit string
		want     string
		wantErr  bool
	}{
		{
			name:     "explicit wins over the entry",
			methods:  []string{"bearer"},
			explicit: "oauth",
			want:     "oauth",
		},
		{
			name:    "a single declared method is inferred",
			methods: []string{"bearer"},
			want:    "bearer",
		},
		{
			name:    "several methods leave the choice to the caller",
			methods: []string{"bearer", "api_key"},
			want:    "",
		},
		{
			name:    "undeclared methods are refused, not asked about",
			methods: nil,
			wantErr: true,
		},
		{
			name:     "an explicit type does not rescue an undeclared entry",
			methods:  nil,
			explicit: "oauth",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := &platform.McpCatalogEntry{ID: "example", AuthMethods: tt.methods}
			got, err := catalogAuthType(entry, tt.explicit)
			if (err != nil) != tt.wantErr {
				t.Fatalf("catalogAuthType() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("catalogAuthType() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCatalogCreateAuthResolution(t *testing.T) {
	tests := []struct {
		name       string
		methods    []string
		explicit   string
		cred       string
		header     string
		clientID   string
		wantAuth   string
		wantSignIn bool
		wantErr    bool
	}{
		{
			name:     "api_key entry with a credential resolves to api_key",
			methods:  []string{"api_key"},
			cred:     "a-key",
			wantAuth: "api_key",
		},
		{
			name:     "none entry needs no credential and no sign-in",
			methods:  []string{"none"},
			wantAuth: "none",
		},
		{
			name:       "oauth entry is the only one told to sign in",
			methods:    []string{"oauth"},
			wantAuth:   "oauth",
			wantSignIn: true,
		},
		{
			name:     "several methods with a credential fall back to bearer",
			methods:  []string{"bearer", "api_key"},
			cred:     "a-token",
			wantAuth: "bearer",
		},
		{
			name:     "several methods with no credential fall back to none",
			methods:  []string{"bearer", "none"},
			wantAuth: "none",
		},
		{
			name:     "an explicit type still wins",
			methods:  []string{"api_key"},
			explicit: "none",
			wantAuth: "none",
		},
		{
			name:    "an undeclared entry is refused",
			methods: nil,
			cred:    "a-token",
			wantErr: true,
		},
		{
			name:     "a client_credentials entry needs no explicit auth type",
			methods:  []string{"client_credentials"},
			clientID: "an-app-client-id",
			wantAuth: "client_credentials",
		},
		{
			name:     "a client id infers client_credentials and no sign-in",
			methods:  []string{"client_credentials", "oauth"},
			clientID: "an-app-client-id",
			wantAuth: "client_credentials",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := &platform.McpCatalogEntry{ID: "example", AuthMethods: tt.methods}
			fromCatalog, err := catalogAuthType(entry, tt.explicit)
			if (err != nil) != tt.wantErr {
				t.Fatalf("catalogAuthType() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			got := mcpAuthTypeOr(
				platform.McpBackendExternal, fromCatalog, tt.cred, tt.header, "", tt.clientID,
			)
			if string(got) != tt.wantAuth {
				t.Errorf("resolved auth type = %q, want %q", got, tt.wantAuth)
			}
			if signIn := got == platform.McpAuthOAuth; signIn != tt.wantSignIn {
				t.Errorf("sign-in message = %v, want %v", signIn, tt.wantSignIn)
			}
		})
	}
}

func TestPersonalAuthType(t *testing.T) {
	tests := []struct {
		name      string
		catalogID string
		explicit  string
		want      string
		wantErr   string
	}{
		{name: "catalog entry implies oauth", catalogID: "gmail", want: "oauth"},
		{name: "explicit oauth", catalogID: "gmail", explicit: "oauth", want: "oauth"},
		{
			name: "another auth type", catalogID: "gmail", explicit: "bearer",
			wantErr: "--personal requires --auth-type oauth, not bearer",
		},
		{name: "no catalog entry", wantErr: "--personal requires --catalog-id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := personalAuthType(tt.catalogID, tt.explicit)
			gotErr := ""
			if err != nil {
				gotErr = err.Error()
			}
			if gotErr != tt.wantErr {
				t.Fatalf("error = %q, want %q", gotErr, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("auth type = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMcpConnectedMessage(t *testing.T) {
	personal := platform.McpSchema{
		Name:            "gmail",
		Backend:         platform.McpBackendExternal,
		CredentialScope: utils.ToPtr(platform.McpCredentialPerUser),
	}
	tests := []struct {
		name      string
		mcp       platform.McpSchema
		toolCount *int
		want      string
	}{
		{
			name:      "counted",
			mcp:       platform.McpSchema{Name: "notion"},
			toolCount: utils.ToPtr(3),
			want:      "Connected notion — 3 tool(s) available.",
		},
		{
			name:      "counted zero",
			mcp:       platform.McpSchema{Name: "notion"},
			toolCount: utils.ToPtr(0),
			want:      "Connected notion — 0 tool(s) available.",
		},
		{
			name: "not counted",
			mcp:  platform.McpSchema{Name: "notion"},
			want: "Connected notion, but its tools could not be listed. Run 'iai mcps tools notion' to see why.",
		},
		{
			name:      "personal, counted",
			mcp:       personal,
			toolCount: utils.ToPtr(5),
			want:      "Connected your account to gmail — 5 tool(s) available.",
		},
		{
			name: "personal, not counted",
			mcp:  personal,
			want: "Connected your account to gmail, but its tools could not be listed. Run 'iai mcps tools gmail' to see why.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mcp.ToolCount = tt.toolCount
			if got := mcpConnectedMessage(tt.mcp); got != tt.want {
				t.Errorf("mcpConnectedMessage() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMcpCreateFlagGroups(t *testing.T) {
	tests := []struct {
		name    string
		flags   []string
		wantErr bool
	}{
		{
			name:    "client id with a remote url",
			flags:   []string{"--remote-url", "https://mcp.acme.com/mcp", "--client-id", "abc"},
			wantErr: true,
		},
		{
			name:    "client id with an external url",
			flags:   []string{"--external-url", "https://mcp.acme.com/mcp", "--client-id", "abc"},
			wantErr: true,
		},
		{
			name:  "client id with a catalog entry",
			flags: []string{"--catalog-id", "mongodbatlas", "--client-id", "abc"},
		},
		{
			name:  "an external url on its own",
			flags: []string{"--external-url", "https://mcp.acme.com/mcp", "--credential", "t"},
		},
		{
			name:  "a remote url on its own",
			flags: []string{"--remote-url", "https://mcp.acme.com/mcp", "--credential", "t"},
		},
		{
			name: "both url names",
			flags: []string{
				"--remote-url",
				"https://mcp.acme.com/mcp",
				"--external-url",
				"https://mcp.other.com/mcp",
			},
			wantErr: true,
		},
		{
			name:    "remote url with a catalog entry",
			flags:   []string{"--remote-url", "https://mcp.acme.com/mcp", "--catalog-id", "github"},
			wantErr: true,
		},
		{
			name: "external url with a catalog entry",
			flags: []string{
				"--external-url",
				"https://mcp.acme.com/mcp",
				"--catalog-id",
				"github",
			},
			wantErr: true,
		},
		{
			name:    "remote url with an image",
			flags:   []string{"--remote-url", "https://mcp.acme.com/mcp", "--image-name", "tools"},
			wantErr: true,
		},
		{
			name: "external url with an image",
			flags: []string{
				"--external-url",
				"https://mcp.acme.com/mcp",
				"--image-name",
				"tools",
			},
			wantErr: true,
		},
		{
			name:  "personal with a catalog entry",
			flags: []string{"--catalog-id", "gmail", "--personal"},
		},
		{
			name:    "personal with a client id",
			flags:   []string{"--catalog-id", "gmail", "--personal", "--client-id", "abc"},
			wantErr: true,
		},
		{
			name:    "personal with a client secret on stdin",
			flags:   []string{"--catalog-id", "gmail", "--personal", "--client-secret-stdin"},
			wantErr: true,
		},
		{
			name:    "personal with a credential",
			flags:   []string{"--catalog-id", "gmail", "--personal", "--credential", "t"},
			wantErr: true,
		},
		{
			name:    "personal with a remote url",
			flags:   []string{"--remote-url", "https://mcp.acme.com/mcp", "--personal"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, name := range []string{
				"remote-url", "external-url", "catalog-id", "client-id", "client-secret-stdin",
				"credential", "image-name", "personal",
			} {
				flag := mcpCreateCmd.Flags().Lookup(name)
				previousValue, previousChanged := flag.Value.String(), flag.Changed
				t.Cleanup(func() {
					if err := flag.Value.Set(previousValue); err != nil {
						t.Errorf("restore %s: %v", name, err)
					}
					flag.Changed = previousChanged
				})
				if err := flag.Value.Set(flag.DefValue); err != nil {
					t.Fatalf("reset %s: %v", name, err)
				}
				flag.Changed = false
			}
			if err := mcpCreateCmd.ParseFlags(tt.flags); err != nil {
				t.Fatalf("ParseFlags: %v", err)
			}

			err := mcpCreateCmd.ValidateFlagGroups()
			if tt.wantErr && err == nil {
				t.Fatalf("expected the flag combination to be refused")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected refusal: %v", err)
			}
			if !tt.wantErr &&
				(mcpCreateCmd.Flags().Changed("remote-url") || mcpCreateCmd.Flags().Changed("external-url")) &&
				mcpEndpointURL != "https://mcp.acme.com/mcp" {
				t.Fatalf("remote URL = %q, want https://mcp.acme.com/mcp", mcpEndpointURL)
			}
		})
	}
}
