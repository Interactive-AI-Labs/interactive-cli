package platform

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDecodeMcpBackendNames(t *testing.T) {
	tests := []struct {
		name string
		body string
		want McpBackend
	}{
		{name: "legacy self-hosted", body: `"internal"`, want: McpBackendInternal},
		{name: "self-hosted", body: `"self-hosted"`, want: McpBackendInternal},
		{name: "legacy remote", body: `"external"`, want: McpBackendExternal},
		{name: "remote", body: `"remote"`, want: McpBackendExternal},
		{name: "unknown is preserved", body: `"future"`, want: "future"},
		{name: "null keeps the string zero value", body: `null`, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := []byte(
				`{"success":true,"data":{"mcp":{"name":"tools","backend":` + tt.body + `}}}`,
			)
			data, err := decodeSuccess[McpDetailData](body, "get mcp")
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, data.Mcp.Backend); diff != "" {
				t.Fatalf("backend mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestEncodeMcpBackendNames(t *testing.T) {
	tests := []struct {
		name    string
		backend McpBackend
		want    string
	}{
		{
			name:    "self-hosted uses legacy request value",
			backend: McpBackendInternal,
			want:    "internal",
		},
		{name: "remote uses legacy request value", backend: McpBackendExternal, want: "external"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(McpCreateRequest{Name: "tools", Backend: tt.backend})
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]any
			if err := json.Unmarshal(encoded, &fields); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, fields["backend"]); diff != "" {
				t.Fatalf("request backend mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDecodeMcpBackendRejectsNonStrings(t *testing.T) {
	for _, body := range []string{`123`, `{}`, `[]`, `true`} {
		t.Run(body, func(t *testing.T) {
			var backend McpBackend
			if err := json.Unmarshal([]byte(body), &backend); err == nil {
				t.Fatal("expected a non-string backend to be rejected")
			}
		})
	}
}

func TestRemoteStackMcps(t *testing.T) {
	stack := func(s string) *string { return &s }
	mcps := []McpSchema{
		{Name: "docs", Backend: McpBackendExternal, StackId: stack("s1")},
		{Name: "tools", Backend: McpBackendInternal, StackId: stack("s1")},
		{Name: "other", Backend: McpBackendExternal, StackId: stack("s2")},
		{Name: "loose", Backend: McpBackendExternal},
	}
	tests := []struct {
		name    string
		stackID string
		want    []string
	}{
		{name: "one stack keeps its remote mcps only", stackID: "s1", want: []string{"docs"}},
		{name: "no stack keeps every remote mcp", want: []string{"docs", "other", "loose"}},
		{name: "unknown stack keeps none", stackID: "s3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, mcp := range RemoteStackMcps(mcps, tt.stackID) {
				got = append(got, mcp.Name)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("RemoteStackMcps() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDecodeMcpCatalog(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    McpCatalogListData
		wantErr bool
	}{
		{
			name: "images and remote providers preserve their order",
			body: `{"success":true,"data":{"images":[{"id":"gdrive"},{"id":"github"}],"images_available":true,"entries":[{"id":"github","name":"GitHub","category":"dev","type":"remote","auth_methods":["api_key"]}]}}`,
			want: McpCatalogListData{
				ImagesAvailable: true,
				Images:          []McpCatalogImage{{ID: "gdrive"}, {ID: "github"}},
				Entries: []McpCatalogEntry{{
					ID: "github", Name: "GitHub", Category: "dev", Type: "remote",
					AuthMethods: []string{"api_key"},
				}},
			},
		},
		{
			name: "empty catalog",
			body: `{"success":true,"data":{"images":[],"images_available":true,"entries":[]}}`,
			want: McpCatalogListData{
				ImagesAvailable: true,
				Images:          []McpCatalogImage{},
				Entries:         []McpCatalogEntry{},
			},
		},
		{
			name: "images only",
			body: `{"success":true,"data":{"images":[{"id":"filestore"}],"images_available":true,"entries":[]}}`,
			want: McpCatalogListData{
				ImagesAvailable: true,
				Images:          []McpCatalogImage{{ID: "filestore"}},
				Entries:         []McpCatalogEntry{},
			},
		},
		{
			name: "operator outage is not an empty catalog",
			body: `{"success":true,"data":{"images":[],"images_available":false,"entries":[{"id":"github","type":"remote"}]}}`,
			want: McpCatalogListData{
				Images:  []McpCatalogImage{},
				Entries: []McpCatalogEntry{{ID: "github", Type: "remote"}},
			},
		},
		{
			name: "older platform without images cannot claim availability",
			body: `{"success":true,"data":{"entries":[]}}`,
			want: McpCatalogListData{Entries: []McpCatalogEntry{}},
		},
		{
			name: "personal-only entry",
			body: `{"success":true,"data":{"images":[],"images_available":true,"entries":[{"id":"interactiveai","type":"remote","personal_only":true},{"id":"github","type":"remote","personal_only":false}]}}`,
			want: McpCatalogListData{
				ImagesAvailable: true,
				Images:          []McpCatalogImage{},
				Entries: []McpCatalogEntry{
					{ID: "interactiveai", Type: "remote", PersonalOnly: true},
					{ID: "github", Type: "remote"},
				},
			},
		},
		{
			name:    "invalid image id type",
			body:    `{"success":true,"data":{"images":[{"id":42}],"entries":[]}}`,
			wantErr: true,
		},
		{name: "unsuccessful envelope", body: `{"success":false}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := decodeSuccess[McpCatalogListData]([]byte(tt.body), "list mcp catalog")
			if (err != nil) != tt.wantErr {
				t.Fatalf("decodeSuccess() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if diff := cmp.Diff(tt.want, data); diff != "" {
				t.Fatalf("catalog mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDecodeMcpImageVersions(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    []string
		wantErr bool
	}{
		{
			name: "version order",
			body: `{"success":true,"data":{"versions":["latest","1.2.0","1.1.0"]}}`,
			want: []string{"latest", "1.2.0", "1.1.0"},
		},
		{
			name: "empty versions",
			body: `{"success":true,"data":{"versions":[]}}`,
			want: []string{},
		},
		{
			name:    "invalid version type",
			body:    `{"success":true,"data":{"versions":[1]}}`,
			wantErr: true,
		},
		{name: "unsuccessful envelope", body: `{"success":false}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := decodeSuccess[mcpImageVersionsData](
				[]byte(tt.body),
				"list mcp image versions",
			)
			if (err != nil) != tt.wantErr {
				t.Fatalf("decodeSuccess() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if diff := cmp.Diff(tt.want, data.Versions); diff != "" {
				t.Fatalf("versions mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDecodeMcpToolCallResult(t *testing.T) {
	errorClass := "unauthorized"
	tests := []struct {
		name           string
		body           string
		wantStatus     string
		wantErrorClass *string
		wantResult     bool
	}{
		{
			name:           "error status carries a class and no result",
			body:           `{"success":true,"data":{"name":"socket","tool":"depscore","status":"error","error_class":"unauthorized"}}`,
			wantStatus:     "error",
			wantErrorClass: &errorClass,
		},
		{
			name:       "ok status carries a result and no class",
			body:       `{"success":true,"data":{"name":"socket","tool":"depscore","status":"ok","result":{"ok":true}}}`,
			wantStatus: "ok",
			wantResult: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := decodeSuccess[McpToolCallData]([]byte(tt.body), "run mcp tool")
			if err != nil {
				t.Fatalf("decodeSuccess() error = %v", err)
			}
			if diff := cmp.Diff(tt.wantStatus, res.Status); diff != "" {
				t.Errorf("status mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.wantErrorClass, res.ErrorClass); diff != "" {
				t.Errorf("error class mismatch (-want +got):\n%s", diff)
			}
			if hasResult := len(res.Result) > 0; hasResult != tt.wantResult {
				t.Errorf("has result = %v, want %v", hasResult, tt.wantResult)
			}
		})
	}
}

func TestMcpPath(t *testing.T) {
	tests := []struct {
		name      string
		orgID     string
		projectID string
		mcpName   string
		want      string
	}{
		{
			name: "collection path", orgID: "org-1", projectID: "project-1", mcpName: "",
			want: "/api/platform/v1/organizations/org-1/projects/project-1/mcps",
		},
		{
			name: "one mcp by name", orgID: "org-1", projectID: "project-1", mcpName: "demo",
			want: "/api/platform/v1/organizations/org-1/projects/project-1/mcps/demo",
		},
		{
			name: "a name needing escaping is escaped", orgID: "org-1", projectID: "project-1",
			mcpName: "a b/c",
			want:    "/api/platform/v1/organizations/org-1/projects/project-1/mcps/a%20b%2Fc",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &APIClient{}
			if got := client.mcpPath(tt.orgID, tt.projectID, tt.mcpName); got != tt.want {
				t.Errorf("mcpPath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMcpCreateRequestJSON(t *testing.T) {
	credential, endpoint := "token", "https://example.com/mcp"
	header, prefix := "X-Token", "Token "
	catalog, perUser := "gmail", McpCredentialPerUser
	tests := []struct {
		name    string
		request McpCreateRequest
		want    string
	}{
		{
			name: "internal create keeps flat image",
			request: McpCreateRequest{
				Name: "demo", Backend: McpBackendInternal, Transport: "streamable_http",
				Auth: McpAuth{Type: "none"},
				Workload: &McpCreateWorkload{
					Image: "tools:2", Port: 3000, Path: "/mcp", Memory: "128M", CPU: "100m",
				},
			},
			want: `{"name":"demo","backend":"internal","transport":"streamable_http",` +
				`"auth":{"type":"none"},"workload":{"image":"tools:2","port":3000,` +
				`"endpoint":false,"path":"/mcp","memory":"128M","cpu":"100m"}}`,
		},
		{
			name: "external create carries endpoint and auth",
			request: McpCreateRequest{
				Name: "demo", Backend: McpBackendExternal,
				Transport: "streamable_http", EndpointURL: &endpoint,
				Auth: McpAuth{Type: "bearer", Credential: &credential},
			},
			want: `{"name":"demo","backend":"external",` +
				`"endpoint_url":"https://example.com/mcp","transport":"streamable_http",` +
				`"auth":{"type":"bearer","credential":"token"}}`,
		},
		{
			name: "custom auth is explicit and carries its header routing",
			request: McpCreateRequest{
				Name: "demo", Backend: McpBackendExternal,
				Transport: "streamable_http", EndpointURL: &endpoint,
				Auth: McpAuth{
					Type: "custom", Credential: &credential,
					HeaderName: &header, HeaderPrefix: &prefix,
				},
			},
			want: `{"name":"demo","backend":"external",` +
				`"endpoint_url":"https://example.com/mcp","transport":"streamable_http",` +
				`"auth":{"type":"custom","credential":"token",` +
				`"header_name":"X-Token","header_prefix":"Token "}}`,
		},
		{
			name: "personal mcp carries its credential scope",
			request: McpCreateRequest{
				Name: "demo", Backend: McpBackendExternal, Transport: "streamable_http",
				CatalogID: &catalog,
				Auth:      McpAuth{Type: "oauth", CredentialScope: &perUser},
			},
			want: `{"name":"demo","backend":"external","catalog_id":"gmail",` +
				`"transport":"streamable_http",` +
				`"auth":{"type":"oauth","credential_scope":"per_user"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.request)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("json =\n  %s\nwant\n  %s", got, tt.want)
			}
		})
	}
}

func TestFindMcpCatalogEntry(t *testing.T) {
	entries := []McpCatalogEntry{
		{ID: "linear", Name: "Linear"},
		{ID: "notion", Name: "Notion"},
	}
	tests := []struct {
		name      string
		entries   []McpCatalogEntry
		catalogID string
		wantName  string
		wantErr   string
	}{
		{name: "first entry", entries: entries, catalogID: "linear", wantName: "Linear"},
		{name: "later entry", entries: entries, catalogID: "notion", wantName: "Notion"},
		{
			name: "unknown id names the command that lists them", entries: entries,
			catalogID: "nope",
			wantErr:   `no catalog entry "nope" — see 'iai mcps catalog'`,
		},
		{
			name: "an empty catalog is not a panic", entries: nil, catalogID: "linear",
			wantErr: `no catalog entry "linear" — see 'iai mcps catalog'`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := FindMcpCatalogEntry(tt.entries, tt.catalogID)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("FindMcpCatalogEntry() error = %v", err)
			}
			if entry.Name != tt.wantName {
				t.Errorf("entry.Name = %q, want %q", entry.Name, tt.wantName)
			}
		})
	}
}

func TestDecodeMcpDetailEnvAndSecretRefs(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		wantEnv        []McpEnvVar
		wantSecretRefs []string
	}{
		{
			name: "env and secret_refs decode from snake_case",
			body: `{"success":true,"data":{"mcp":{"name":"smoke","backend":"internal",` +
				`"env":[{"name":"API_BASE","value":"https://api.example"},{"name":"DEBUG","value":"1"}],` +
				`"secret_refs":["smoke-token","smoke-basic"]}}}`,
			wantEnv: []McpEnvVar{
				{Name: "API_BASE", Value: "https://api.example"},
				{Name: "DEBUG", Value: "1"},
			},
			wantSecretRefs: []string{"smoke-token", "smoke-basic"},
		},
		{
			name: "a server that omits both leaves them nil",
			body: `{"success":true,"data":{"mcp":{"name":"smoke","backend":"internal"}}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := decodeSuccess[McpDetailData]([]byte(tt.body), "describe mcp")
			if err != nil {
				t.Fatalf("decodeSuccess() error = %v", err)
			}
			if diff := cmp.Diff(tt.wantEnv, data.Mcp.Env); diff != "" {
				t.Errorf("env mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.wantSecretRefs, data.Mcp.SecretRefs); diff != "" {
				t.Errorf("secret_refs mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMcpSchemaPersonal(t *testing.T) {
	scope := func(s string) *string { return &s }
	tests := []struct {
		name string
		mcp  McpSchema
		want bool
	}{
		{
			name: "remote per member",
			mcp:  McpSchema{Backend: McpBackendExternal, CredentialScope: scope("per_user")},
			want: true,
		},
		{
			name: "remote shared",
			mcp:  McpSchema{Backend: McpBackendExternal, CredentialScope: scope("shared")},
		},
		{name: "remote without a scope", mcp: McpSchema{Backend: McpBackendExternal}},
		{
			name: "self-hosted is never personal",
			mcp:  McpSchema{Backend: McpBackendInternal, CredentialScope: scope("per_user")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.mcp.Personal(); got != tt.want {
				t.Errorf("Personal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAgentMcps(t *testing.T) {
	const list = `{"success":true,"data":{"internal_available":true,"mcps":[
		{"name":"crm","attached_agents":["bot"],"extra":1},
		{"name":"mail","attached_agents":["other"]},
		{"name":"docs","attached_agents":["Bot","bot-2"]},
		{"name":"idle","attached_agents":[]}]}}`
	tests := []struct {
		agent string
		want  string
	}{
		{"bot", `[crm] {"data":{"internal_available":true,` +
			`"mcps":[{"name":"crm","attached_agents":["bot"],"extra":1}]},"success":true}`},
		{"Bot", `[docs] {"data":{"internal_available":true,` +
			`"mcps":[{"name":"docs","attached_agents":["Bot","bot-2"]}]},"success":true}`},
		{"nobody", `[] {"data":{"internal_available":true,"mcps":[]},"success":true}`},
	}
	for _, tt := range tests {
		t.Run(tt.agent, func(t *testing.T) {
			data, err := decodeSuccess[McpListData]([]byte(list), "list mcps")
			if err != nil {
				t.Fatal(err)
			}
			raw, err := AgentMcps(&data, []byte(list), tt.agent)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, m := range data.Mcps {
				names = append(names, m.Name)
			}
			if got := fmt.Sprintf("%v %s", names, raw); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestFindMcpConnection(t *testing.T) {
	ana, ben := "ana@example.com", "ben@example.com"
	connections := []McpMemberConnection{
		{UserID: "111", Email: &ana},
		{UserID: "222", Email: &ben},
		{UserID: "333"},
	}
	tests := []struct {
		name    string
		member  string
		wantID  string
		wantErr string
	}{
		{name: "by email", member: "ben@example.com", wantID: "222"},
		{name: "email ignores case", member: "Ana@Example.com", wantID: "111"},
		{name: "by user id", member: "222", wantID: "222"},
		{name: "a member whose email can't be read", member: "333", wantID: "333"},
		{
			name:    "not connected",
			member:  "cy@example.com",
			wantErr: "cy@example.com has no connection to gmail — see 'iai mcps connections list gmail'",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FindMcpConnection(connections, "gmail", tt.member)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("FindMcpConnection() error = %v", err)
			}
			if got.UserID != tt.wantID {
				t.Errorf("user id = %q, want %q", got.UserID, tt.wantID)
			}
		})
	}
}
