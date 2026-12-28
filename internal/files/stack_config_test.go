package files

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/utils"
	"github.com/google/go-cmp/cmp"
	"gopkg.in/yaml.v3"
)

func TestLoadStackConfig(t *testing.T) {
	tests := []struct {
		name           string
		content        string
		want           *StackConfig
		wantErr        bool
		errContains    string
		useNonexistent bool
	}{
		{
			name: "valid config with replicas",
			content: `organization: test-org
project: test-project
stack-id: stack-123
services:
  web:
    version: v1
    servicePort: 8080
    image:
      type: internal
      name: myapp
      tag: latest
    resources:
      memory: "256M"
      cpu: "1"
    replicas: 2
    endpoint: true
`,
			want: &StackConfig{
				Organization: "test-org",
				Project:      "test-project",
				StackId:      "stack-123",
				Services: map[string]ServiceConfig{
					"web": {
						Version:     "v1",
						ServicePort: 8080,
						Image: deployment.ImageSpec{
							Type: "internal",
							Name: "myapp",
							Tag:  "latest",
						},
						Resources: deployment.Resources{
							Memory: "256M",
							CPU:    "1",
						},
						Replicas: 2,
						Endpoint: true,
					},
				},
				Agents:    map[string]AgentConfig{},
				Databases: map[string]DatabaseConfig{},
				Mcps:      map[string]McpConfig{},
				Jobs:      map[string]JobConfig{},
			},
		},
		{
			name: "valid config with autoscaling",
			content: `organization: my-org
project: my-project
stack-id: stack-456
services:
  api:
    servicePort: 3000
    image:
      type: external
      repository: nginx
      name: nginx
      tag: alpine
    resources:
      memory: "128M"
      cpu: "1"
    autoscaling:
      minReplicas: 2
      maxReplicas: 10
      cpuPercentage: 80
      memoryPercentage: 85
`,
			want: &StackConfig{
				Organization: "my-org",
				Project:      "my-project",
				StackId:      "stack-456",
				Services: map[string]ServiceConfig{
					"api": {
						ServicePort: 3000,
						Image: deployment.ImageSpec{
							Type:       "external",
							Repository: "nginx",
							Name:       "nginx",
							Tag:        "alpine",
						},
						Resources: deployment.Resources{
							Memory: "128M",
							CPU:    "1",
						},
						Autoscaling: &deployment.Autoscaling{
							MinReplicas:      2,
							MaxReplicas:      10,
							CPUPercentage:    utils.ToPtr(80),
							MemoryPercentage: utils.ToPtr(85),
						},
					},
				},
				Agents:    map[string]AgentConfig{},
				Databases: map[string]DatabaseConfig{},
				Mcps:      map[string]McpConfig{},
				Jobs:      map[string]JobConfig{},
			},
		},
		{
			name: "valid config with databases",
			content: `organization: test-org
project: test-project
stack-id: stack-123
databases:
  my-db:
    instances: 2
    postgresVersion: "16"
    resources:
      cpu: "1"
      memory: "2G"
    maxConnections: 300
    storage:
      size: "20G"
    extensions:
      - vector
      - pg_trgm
    backup:
      schedule: "0 0 2 * * *"
      retentionpolicy: "30d"
`,
			want: &StackConfig{
				Organization: "test-org",
				Project:      "test-project",
				StackId:      "stack-123",
				Services:     map[string]ServiceConfig{},
				Agents:       map[string]AgentConfig{},
				Databases: map[string]DatabaseConfig{
					"my-db": {
						Instances:       2,
						PostgresVersion: "16",
						Resources:       deployment.Resources{CPU: "1", Memory: "2G"},
						MaxConnections:  utils.ToPtr(300),
						Storage:         deployment.DatabaseStorageConfig{Size: "20G"},
						Extensions:      []string{"vector", "pg_trgm"},
						Backup: &deployment.DatabaseBackupConfig{
							Schedule:        "0 0 2 * * *",
							RetentionPolicy: "30d",
						},
					},
				},
				Mcps: map[string]McpConfig{},
				Jobs: map[string]JobConfig{},
			},
		},
		{
			name: "older mcp type name loads as the new name",
			content: `organization: test-org
project: test-project
stack-id: stack-123
mcps:
  tools:
    type: internal
    port: 8080
    path: /mcp
    image:
      type: internal
      name: my-mcp
      tag: v1
    resources:
      cpu: "250m"
      memory: "512M"
    endpoint: true
    auth:
      type: none
`,
			want: &StackConfig{
				Organization: "test-org",
				Project:      "test-project",
				StackId:      "stack-123",
				Services:     map[string]ServiceConfig{},
				Agents:       map[string]AgentConfig{},
				Databases:    map[string]DatabaseConfig{},
				Mcps: map[string]McpConfig{
					"tools": {
						Type: "self-hosted",
						Port: 8080,
						Path: "/mcp",
						Image: deployment.ImageSpec{
							Type: "internal",
							Name: "my-mcp",
							Tag:  "v1",
						},
						Resources: deployment.Resources{CPU: "250m", Memory: "512M"},
						Endpoint:  true,
						Auth:      deployment.McpAuthBody{Type: "none"},
					},
				},
				Jobs: map[string]JobConfig{},
			},
		},
		{
			name: "self-hosted mcp with autoscaling and a healthcheck",
			content: `organization: test-org
project: test-project
stack-id: stack-123
mcps:
  tools:
    type: self-hosted
    port: 8080
    autoscaling:
      minReplicas: 1
      maxReplicas: 3
      cpuPercentage: 70
      memoryPercentage: 80
    healthcheck:
      path: /health
      initialDelaySeconds: 5
    auth:
      type: none
`,
			want: &StackConfig{
				Organization: "test-org",
				Project:      "test-project",
				StackId:      "stack-123",
				Services:     map[string]ServiceConfig{},
				Agents:       map[string]AgentConfig{},
				Databases:    map[string]DatabaseConfig{},
				Mcps: map[string]McpConfig{
					"tools": {
						Type: "self-hosted",
						Port: 8080,
						Autoscaling: &deployment.Autoscaling{
							MinReplicas:      1,
							MaxReplicas:      3,
							CPUPercentage:    utils.ToPtr(70),
							MemoryPercentage: utils.ToPtr(80),
						},
						Healthcheck: &deployment.Healthcheck{
							Path:                "/health",
							InitialDelaySeconds: utils.ToPtr(5),
						},
						Auth: deployment.McpAuthBody{Type: "none"},
					},
				},
				Jobs: map[string]JobConfig{},
			},
		},
		{
			name:           "file does not exist",
			useNonexistent: true,
			wantErr:        true,
			errContains:    "failed to read config file",
		},
		{
			name: "invalid YAML",
			content: `organization: test-org
services: [invalid, yaml: syntax}`,
			wantErr:     true,
			errContains: "failed to parse YAML",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var configFile string

			if tt.useNonexistent {
				configFile = "/nonexistent/file.yaml"
			} else {
				tmpDir := t.TempDir()
				configFile = filepath.Join(tmpDir, "stack.yaml")
				if err := os.WriteFile(configFile, []byte(tt.content), 0o600); err != nil {
					t.Fatalf("failed to write test file: %v", err)
				}
			}

			got, err := LoadStackConfig(configFile)

			if tt.wantErr {
				if err == nil {
					t.Fatal("LoadStackConfig() expected error, got nil")
				}
				if !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("error should contain %q, got: %v", tt.errContains, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("LoadStackConfig() unexpected error = %v", err)
			}

			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("LoadStackConfig() mismatch (-want +got):\n%s", diff)
			}
		})
	}

	validationTests := []struct {
		name        string
		config      string
		errContains string
	}{
		{
			name: "missing stack-id with services",
			config: `organization: test-org
project: test-project
services:
  web:
    servicePort: 8080
    image:
      type: internal
      name: myapp
      tag: latest
    resources:
      memory: "256M"
      cpu: "1"
    replicas: 1
`,
			errContains: "stack-id is required",
		},
		{
			name: "remote mcp with headers",
			config: `organization: test-org
project: test-project
stack-id: stack-123
mcps:
  docs:
    type: remote
    endpointUrl: https://example.com/mcp
    auth:
      type: none
    headers:
      X-Team: docs
`,
			errContains: "headers are not supported for remote mcps",
		},
		{
			name: "remote mcp with both catalogId and endpointUrl",
			config: `organization: test-org
project: test-project
stack-id: stack-123
mcps:
  docs:
    type: remote
    catalogId: awsknowledge
    endpointUrl: https://example.com/mcp
    auth:
      type: none
`,
			errContains: "exactly one of catalogId or endpointUrl",
		},
		{
			name: "remote mcp with neither catalogId nor endpointUrl",
			config: `organization: test-org
project: test-project
stack-id: stack-123
mcps:
  docs:
    type: remote
    auth:
      type: none
`,
			errContains: "exactly one of catalogId or endpointUrl",
		},
		{
			name: "catalog mcp with its own auth header",
			config: `organization: test-org
project: test-project
stack-id: stack-123
mcps:
  docs:
    type: remote
    catalogId: github
    auth:
      type: custom
      header: X-Token
      credential: tok
`,
			errContains: "auth.header and auth.headerPrefix come from the catalog entry",
		},
		{
			name: "custom remote mcp without a header",
			config: `organization: test-org
project: test-project
stack-id: stack-123
mcps:
  acme:
    type: remote
    endpointUrl: https://mcp.acme.com/mcp
    auth:
      type: custom
      credential: tok
`,
			errContains: "auth.header is required for auth.type custom",
		},
		{
			name: "remote mcp with a header on a non-custom auth type",
			config: `organization: test-org
project: test-project
stack-id: stack-123
mcps:
  acme:
    type: remote
    endpointUrl: https://mcp.acme.com/mcp
    auth:
      type: bearer
      credential: tok
      header: X-Token
`,
			errContains: "auth.header and auth.headerPrefix require auth.type custom",
		},
		{
			name: "remote mcp with self-hosted fields",
			config: `organization: test-org
project: test-project
stack-id: stack-123
mcps:
  docs:
    type: remote
    catalogId: awsknowledge
    port: 8080
    image:
      type: internal
      name: docs
      tag: v1
    endpoint: true
    schedule:
      uptime: Mon-Fri 07:30-20:30
      timezone: UTC
    replicas: 2
    autoscaling:
      minReplicas: 1
    healthcheck:
      path: /health
    auth:
      type: none
`,
			errContains: `mcp "docs": port, image, endpoint, schedule, replicas, autoscaling, healthcheck not allowed for remote mcps`,
		},
		{
			name: "remote mcp without auth type",
			config: `organization: test-org
project: test-project
stack-id: stack-123
mcps:
  docs:
    type: remote
    catalogId: awsknowledge
`,
			errContains: "auth.type is required for remote mcps",
		},
		{
			name: "remote mcp with oauth",
			config: `organization: test-org
project: test-project
stack-id: stack-123
mcps:
  docs:
    type: external
    catalogId: github
    auth:
      type: oauth
`,
			errContains: `auth.type "oauth" is not supported in stack files`,
		},
	}

	for _, tt := range validationTests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			configFile := filepath.Join(tmpDir, "stack.yaml")

			if err := os.WriteFile(configFile, []byte(tt.config), 0o600); err != nil {
				t.Fatalf("failed to write test file: %v", err)
			}

			_, err := LoadStackConfig(configFile)
			if err == nil {
				t.Fatal("LoadStackConfig() expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.errContains) {
				t.Errorf("expected error containing %q, got: %v", tt.errContains, err)
			}
		})
	}
}

func TestServiceConfigToCreateRequest(t *testing.T) {
	tests := []struct {
		name    string
		input   ServiceConfig
		stackId string
		want    deployment.CreateServiceBody
	}{
		{
			name: "with fixed replicas",
			input: ServiceConfig{
				ServicePort: 8080,
				Image: deployment.ImageSpec{
					Type: "internal",
					Name: "myapp",
					Tag:  "latest",
				},
				Resources: deployment.Resources{
					Memory: "256M",
					CPU:    "1",
				},
				Env: []deployment.EnvVar{
					{Name: "KEY1", Value: "value1"},
				},
				SecretRefs: []deployment.SecretRef{
					{SecretName: "my-secret"},
				},
				Endpoint: true,
				Replicas: 3,
			},
			stackId: "stack-123",
			want: deployment.CreateServiceBody{
				ServicePort: 8080,
				Image: deployment.ImageSpec{
					Type: "internal",
					Name: "myapp",
					Tag:  "latest",
				},
				Resources: deployment.Resources{
					Memory: "256M",
					CPU:    "1",
				},
				Env: []deployment.EnvVar{
					{Name: "KEY1", Value: "value1"},
				},
				SecretRefs: []deployment.SecretRef{
					{SecretName: "my-secret"},
				},
				Endpoint:    true,
				Replicas:    3,
				Autoscaling: nil,
				StackId:     "stack-123",
			},
		},
		{
			name: "with autoscaling",
			input: ServiceConfig{
				ServicePort: 8080,
				Image: deployment.ImageSpec{
					Type:       "external",
					Repository: "nginx",
					Name:       "nginx",
					Tag:        "latest",
				},
				Resources: deployment.Resources{
					Memory: "128M",
					CPU:    "1",
				},
				Autoscaling: &deployment.Autoscaling{
					MinReplicas:      2,
					MaxReplicas:      10,
					CPUPercentage:    utils.ToPtr(80),
					MemoryPercentage: utils.ToPtr(85),
				},
			},
			stackId: "stack-456",
			want: deployment.CreateServiceBody{
				ServicePort: 8080,
				Image: deployment.ImageSpec{
					Type:       "external",
					Repository: "nginx",
					Name:       "nginx",
					Tag:        "latest",
				},
				Resources: deployment.Resources{
					Memory: "128M",
					CPU:    "1",
				},
				Replicas: 0,
				Autoscaling: &deployment.Autoscaling{
					MinReplicas:      2,
					MaxReplicas:      10,
					CPUPercentage:    utils.ToPtr(80),
					MemoryPercentage: utils.ToPtr(85),
				},
				StackId: "stack-456",
			},
		},
		{
			name: "nil autoscaling with replicas",
			input: ServiceConfig{
				ServicePort: 3000,
				Image: deployment.ImageSpec{
					Type: "internal",
					Name: "app",
					Tag:  "v1",
				},
				Resources: deployment.Resources{
					Memory: "512M",
					CPU:    "2",
				},
				Replicas: 5,
			},
			stackId: "stack-789",
			want: deployment.CreateServiceBody{
				ServicePort: 3000,
				Image: deployment.ImageSpec{
					Type: "internal",
					Name: "app",
					Tag:  "v1",
				},
				Resources: deployment.Resources{
					Memory: "512M",
					CPU:    "2",
				},
				Replicas:    5,
				Autoscaling: nil,
				StackId:     "stack-789",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.input.ToCreateRequest(tt.stackId)

			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ToCreateRequest() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDatabaseConfigToCreateRequest(t *testing.T) {
	tests := []struct {
		name    string
		input   DatabaseConfig
		stackId string
		want    deployment.CreateDatabaseBody
	}{
		{
			name: "with backup",
			input: DatabaseConfig{
				Instances:       2,
				PostgresVersion: "16",
				Resources:       deployment.Resources{CPU: "1", Memory: "2G"},
				MaxConnections:  utils.ToPtr(300),
				Storage:         deployment.DatabaseStorageConfig{Size: "20G"},
				Extensions:      []string{"vector", "pg_trgm"},
				Backup: &deployment.DatabaseBackupConfig{
					Schedule:        "0 0 2 * * *",
					RetentionPolicy: "30d",
				},
			},
			stackId: "stack-123",
			want: deployment.CreateDatabaseBody{
				Instances:       2,
				PostgresVersion: "16",
				Resources:       deployment.Resources{CPU: "1", Memory: "2G"},
				MaxConnections:  utils.ToPtr(300),
				Storage:         deployment.DatabaseStorageConfig{Size: "20G"},
				Extensions:      []string{"vector", "pg_trgm"},
				Backup: &deployment.DatabaseBackupConfig{
					Schedule:        "0 0 2 * * *",
					RetentionPolicy: "30d",
				},
				StackId: "stack-123",
			},
		},
		{
			name: "without backup",
			input: DatabaseConfig{
				Instances: 1,
				Resources: deployment.Resources{CPU: "0.5", Memory: "1G"},
				Storage:   deployment.DatabaseStorageConfig{Size: "10G"},
			},
			stackId: "stack-456",
			want: deployment.CreateDatabaseBody{
				Instances: 1,
				Resources: deployment.Resources{CPU: "0.5", Memory: "1G"},
				Storage:   deployment.DatabaseStorageConfig{Size: "10G"},
				StackId:   "stack-456",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.input.ToCreateRequest(tt.stackId)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ToCreateRequest() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMcpRequests(t *testing.T) {
	stackId, endpoint, credential := "target-stack", "https://example.com/mcp", "remote-credential"
	tests := []struct {
		name       string
		mcps       map[string]McpConfig
		wantHosted map[string]deployment.CreateMcpBody
		wantRemote map[string]platform.McpCreateRequest
	}{
		{
			name:       "empty configuration",
			wantHosted: map[string]deployment.CreateMcpBody{},
			wantRemote: map[string]platform.McpCreateRequest{},
		},
		{
			name: "routes both types and preserves credentials and target stack",
			mcps: map[string]McpConfig{
				"tools": {
					Type: "self-hosted",
					Port: 8080,
					Auth: deployment.McpAuthBody{Type: "bearer", Credential: "hosted-credential"},
				},
				"docs": {
					Type:        "remote",
					EndpointURL: endpoint,
					Auth:        deployment.McpAuthBody{Type: "bearer", Credential: credential},
				},
			},
			wantHosted: map[string]deployment.CreateMcpBody{
				"tools": {
					Type:    "internal",
					Port:    8080,
					StackId: stackId,
					Auth: deployment.McpAuthBody{
						Type:       "bearer",
						Credential: "hosted-credential",
					},
				},
			},
			wantRemote: map[string]platform.McpCreateRequest{
				"docs": {
					Name:        "docs",
					Backend:     platform.McpBackendExternal,
					EndpointURL: &endpoint,
					Transport:   "streamable_http",
					StackID:     &stackId,
					Auth: platform.McpAuth{
						Type:       platform.McpAuthBearer,
						Credential: &credential,
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hosted, remote := McpRequests(tt.mcps, stackId)
			if diff := cmp.Diff(tt.wantHosted, hosted); diff != "" {
				t.Fatalf("hosted mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.wantRemote, remote); diff != "" {
				t.Fatalf("remote mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMcpConfigToCreateRequest(t *testing.T) {
	tests := []struct {
		name  string
		input McpConfig
		want  deployment.CreateMcpBody
	}{
		{
			name: "self-hosted is sent as the older value",
			input: McpConfig{
				Type:        "self-hosted",
				Port:        8080,
				Path:        "/mcp",
				Image:       deployment.ImageSpec{Type: "internal", Name: "my-mcp", Tag: "v1"},
				Resources:   deployment.Resources{CPU: "250m", Memory: "512M"},
				Endpoint:    true,
				Replicas:    utils.ToPtr(2),
				Healthcheck: &deployment.Healthcheck{Path: "/health"},
				Schedule:    &deployment.Schedule{Uptime: "Mon-Fri 07:30-20:30", Timezone: "UTC"},
				Auth:        deployment.McpAuthBody{Type: "none"},
			},
			want: deployment.CreateMcpBody{
				Type:        "internal",
				Port:        8080,
				Path:        "/mcp",
				Image:       deployment.ImageSpec{Type: "internal", Name: "my-mcp", Tag: "v1"},
				Resources:   deployment.Resources{CPU: "250m", Memory: "512M"},
				Endpoint:    true,
				Replicas:    utils.ToPtr(2),
				Healthcheck: &deployment.Healthcheck{Path: "/health"},
				Schedule:    &deployment.Schedule{Uptime: "Mon-Fri 07:30-20:30", Timezone: "UTC"},
				Auth:        deployment.McpAuthBody{Type: "none"},
				StackId:     "stack-123",
			},
		},
		{
			name: "remote with bearer auth is sent as the older value",
			input: McpConfig{
				Type:        "remote",
				EndpointURL: "https://example.com/mcp",
				Auth:        deployment.McpAuthBody{Type: "bearer", Credential: "token"},
			},
			want: deployment.CreateMcpBody{
				Type:        "external",
				EndpointURL: "https://example.com/mcp",
				Auth:        deployment.McpAuthBody{Type: "bearer", Credential: "token"},
				StackId:     "stack-123",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.input.ToCreateRequest("stack-123")
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ToCreateRequest() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMcpConfigToPlatformCreateRequest(t *testing.T) {
	tests := []struct {
		name    string
		mcpName string
		input   McpConfig
		want    platform.McpCreateRequest
	}{
		{
			name:    "catalog entry without credential",
			mcpName: "docs",
			input: McpConfig{
				Type:      "remote",
				CatalogID: "awsknowledge",
				Auth:      deployment.McpAuthBody{Type: "none"},
			},
			want: platform.McpCreateRequest{
				Name:      "docs",
				Backend:   platform.McpBackendExternal,
				CatalogID: utils.NilIfZero("awsknowledge"),
				Transport: "streamable_http",
				Auth:      platform.McpAuth{Type: platform.McpAuthNone},
				StackID:   utils.NilIfZero("stack-123"),
			},
		},
		{
			name:    "endpoint with custom header auth",
			mcpName: "acme",
			input: McpConfig{
				Type:        "remote",
				EndpointURL: "https://mcp.acme.com/mcp",
				Auth: deployment.McpAuthBody{
					Type:         "custom",
					Credential:   "token",
					Header:       "X-Token",
					HeaderPrefix: "Token ",
				},
			},
			want: platform.McpCreateRequest{
				Name:        "acme",
				Backend:     platform.McpBackendExternal,
				EndpointURL: utils.NilIfZero("https://mcp.acme.com/mcp"),
				Transport:   "streamable_http",
				Auth: platform.McpAuth{
					Type:         platform.McpAuthCustom,
					Credential:   utils.NilIfZero("token"),
					HeaderName:   utils.NilIfZero("X-Token"),
					HeaderPrefix: utils.NilIfZero("Token "),
				},
				StackID: utils.NilIfZero("stack-123"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.input.ToPlatformCreateRequest(tt.mcpName, "stack-123")
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ToPlatformCreateRequest() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestServiceConfigFromDescribe(t *testing.T) {
	tests := []struct {
		name string
		desc *deployment.DescribeServiceResponse
		want ServiceConfig
	}{
		{
			name: "with endpoint",
			desc: &deployment.DescribeServiceResponse{
				ServicePort: 8080,
				Image: deployment.ImageSpec{
					Type:       "external",
					Repository: "docker.io",
					Name:       "nginx",
					Tag:        "latest",
				},
				Resources:  deployment.Resources{Memory: "512M", CPU: "1"},
				Env:        []deployment.EnvVar{{Name: "K", Value: "V"}},
				SecretRefs: []deployment.SecretRef{{SecretName: "s"}},
				Endpoint:   &deployment.Endpoint{Private: "svc:8080", Public: "example.com"},
				Replicas:   3,
			},
			want: ServiceConfig{
				ServicePort: 8080,
				Image: deployment.ImageSpec{
					Type:       "external",
					Repository: "docker.io",
					Name:       "nginx",
					Tag:        "latest",
				},
				Resources:  deployment.Resources{Memory: "512M", CPU: "1"},
				Env:        []deployment.EnvVar{{Name: "K", Value: "V"}},
				SecretRefs: []deployment.SecretRef{{SecretName: "s"}},
				Endpoint:   true,
				Replicas:   3,
			},
		},
		{
			name: "private endpoint only",
			desc: &deployment.DescribeServiceResponse{
				ServicePort: 8080,
				Endpoint:    &deployment.Endpoint{Private: "svc:8080"},
			},
			want: ServiceConfig{ServicePort: 8080},
		},
		{
			name: "without endpoint",
			desc: &deployment.DescribeServiceResponse{ServicePort: 8080},
			want: ServiceConfig{ServicePort: 8080},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ServiceConfigFromDescribe(tt.desc)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ServiceConfigFromDescribe() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAgentConfigFromDescribe(t *testing.T) {
	tests := []struct {
		name string
		desc *deployment.DescribeAgentResponse
		want AgentConfig
	}{
		{
			name: "with public endpoint",
			desc: &deployment.DescribeAgentResponse{
				Id:      "interactive-agent",
				Version: "1.0.0",
				Endpoint: &deployment.Endpoint{
					Private: "my-agent:8080",
					Public:  "my-agent-abc.interactive.ai",
				},
			},
			want: AgentConfig{Id: "interactive-agent", Version: "1.0.0", Endpoint: true},
		},
		{
			name: "private endpoint only",
			desc: &deployment.DescribeAgentResponse{
				Id:       "interactive-agent",
				Version:  "1.0.0",
				Endpoint: &deployment.Endpoint{Private: "my-agent:8080"},
			},
			want: AgentConfig{Id: "interactive-agent", Version: "1.0.0"},
		},
		{
			name: "without endpoint",
			desc: &deployment.DescribeAgentResponse{Id: "interactive-agent", Version: "1.0.0"},
			want: AgentConfig{Id: "interactive-agent", Version: "1.0.0"},
		},
		{
			name: "own allowed domains",
			desc: &deployment.DescribeAgentResponse{
				Id:             "interactive-agent",
				Version:        "1.0.0",
				AllowedDomains: &[]string{"pypi.org"},
			},
			want: AgentConfig{
				Id:             "interactive-agent",
				Version:        "1.0.0",
				AllowedDomains: &[]string{"pypi.org"},
			},
		},
		{
			name: "empty own allowed domains list",
			desc: &deployment.DescribeAgentResponse{
				Id:             "interactive-agent",
				Version:        "1.0.0",
				AllowedDomains: &[]string{},
			},
			want: AgentConfig{
				Id:             "interactive-agent",
				Version:        "1.0.0",
				AllowedDomains: &[]string{},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AgentConfigFromDescribe(tt.desc)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("AgentConfigFromDescribe() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDatabaseConfigFromDescribe(t *testing.T) {
	tests := []struct {
		name string
		desc *deployment.DescribeDatabaseResponse
		want DatabaseConfig
	}{
		{
			name: "backup enabled",
			desc: &deployment.DescribeDatabaseResponse{
				Replicas:        2,
				PostgresVersion: "16",
				Resources:       deployment.Resources{CPU: "1", Memory: "2G"},
				MaxConnections:  utils.ToPtr(300),
				Storage:         deployment.DatabaseStorageConfig{Size: "20G"},
				Extensions:      []string{"vector"},
				Backup: deployment.DatabaseBackupStatus{
					Enabled: true,
					DatabaseBackupConfig: deployment.DatabaseBackupConfig{
						Schedule:        "0 0 2 * * *",
						RetentionPolicy: "30d",
					},
				},
			},
			want: DatabaseConfig{
				Instances:       2,
				PostgresVersion: "16",
				Resources:       deployment.Resources{CPU: "1", Memory: "2G"},
				MaxConnections:  utils.ToPtr(300),
				Storage:         deployment.DatabaseStorageConfig{Size: "20G"},
				Extensions:      []string{"vector"},
				Backup: &deployment.DatabaseBackupConfig{
					Schedule:        "0 0 2 * * *",
					RetentionPolicy: "30d",
				},
			},
		},
		{
			name: "backup disabled",
			desc: &deployment.DescribeDatabaseResponse{
				Replicas: 1,
				Backup:   deployment.DatabaseBackupStatus{Enabled: false},
			},
			want: DatabaseConfig{Instances: 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DatabaseConfigFromDescribe(tt.desc)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("DatabaseConfigFromDescribe() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMcpConfigFromDescribe(t *testing.T) {
	tests := []struct {
		name string
		desc *deployment.DescribeMcpResponse
		want McpConfig
	}{
		{
			name: "internal hides generated endpoint",
			desc: &deployment.DescribeMcpResponse{
				McpOutput: deployment.McpOutput{
					Type:        "internal",
					EndpointURL: "http://tools:8080/mcp",
					Auth:        deployment.McpAuthInfo{Type: "none"},
				},
				Port:      8080,
				Path:      "/mcp",
				Image:     deployment.ImageSpec{Type: "internal", Name: "my-mcp", Tag: "v1"},
				Resources: deployment.Resources{CPU: "250m", Memory: "512M"},
				Env:       []deployment.EnvVar{{Name: "K", Value: "V"}},
				Autoscaling: &deployment.Autoscaling{
					MinReplicas:   1,
					MaxReplicas:   3,
					CPUPercentage: utils.ToPtr(70),
				},
				Healthcheck: &deployment.Healthcheck{Path: "/health"},
				Schedule:    &deployment.Schedule{Downtime: "Sat-Sun 00:00-24:00", Timezone: "UTC"},
			},
			want: McpConfig{
				Type:      "self-hosted",
				Port:      8080,
				Path:      "/mcp",
				Image:     deployment.ImageSpec{Type: "internal", Name: "my-mcp", Tag: "v1"},
				Resources: deployment.Resources{CPU: "250m", Memory: "512M"},
				Env:       []deployment.EnvVar{{Name: "K", Value: "V"}},
				Autoscaling: &deployment.Autoscaling{
					MinReplicas:   1,
					MaxReplicas:   3,
					CPUPercentage: utils.ToPtr(70),
				},
				Healthcheck: &deployment.Healthcheck{Path: "/health"},
				Schedule:    &deployment.Schedule{Downtime: "Sat-Sun 00:00-24:00", Timezone: "UTC"},
				Auth:        deployment.McpAuthBody{Type: "none"},
			},
		},
		{
			name: "internal with public endpoint",
			desc: &deployment.DescribeMcpResponse{
				McpOutput: deployment.McpOutput{
					Type: "internal",
					Auth: deployment.McpAuthInfo{Type: "none"},
				},
				Endpoint: &deployment.Endpoint{
					Private: "tools:8080",
					Public:  "tools-p1.apps.interactive.ai",
				},
				Port: 8080,
			},
			want: McpConfig{
				Type:     "self-hosted",
				Port:     8080,
				Endpoint: true,
				Auth:     deployment.McpAuthBody{Type: "none"},
			},
		},
		{
			name: "internal with only a private endpoint",
			desc: &deployment.DescribeMcpResponse{
				McpOutput: deployment.McpOutput{
					Type: "internal",
					Auth: deployment.McpAuthInfo{Type: "none"},
				},
				Endpoint: &deployment.Endpoint{Private: "tools:8080"},
				Port:     8080,
			},
			want: McpConfig{
				Type: "self-hosted",
				Port: 8080,
				Auth: deployment.McpAuthBody{Type: "none"},
			},
		},
		{
			name: "external catalog entry keeps only its id and auth type",
			desc: &deployment.DescribeMcpResponse{
				McpOutput: deployment.McpOutput{
					Type:        "external",
					EndpointURL: "https://api.github.com/mcp",
					CatalogID:   "github",
					Auth: deployment.McpAuthInfo{
						Type:         "api_key",
						Header:       "X-Token",
						HeaderPrefix: "Token ",
					},
				},
				Path: "/mcp",
			},
			want: McpConfig{
				Type:      "remote",
				CatalogID: "github",
				Auth:      deployment.McpAuthBody{Type: "api_key"},
			},
		},
		{
			name: "external endpoint keeps its url and auth routing only",
			desc: &deployment.DescribeMcpResponse{
				McpOutput: deployment.McpOutput{
					Type:        "external",
					EndpointURL: "https://example.com/mcp",
					Auth: deployment.McpAuthInfo{
						Type:         "custom",
						Header:       "X-Token",
						HeaderPrefix: "Token ",
					},
				},
				Path:    "/mcp",
				Headers: map[string]string{"X-Team": "dev"},
			},
			want: McpConfig{
				Type:        "remote",
				EndpointURL: "https://example.com/mcp",
				Auth: deployment.McpAuthBody{
					Type:         "custom",
					Header:       "X-Token",
					HeaderPrefix: "Token ",
				},
			},
		},
		{
			name: "remote type is exported as is",
			desc: &deployment.DescribeMcpResponse{
				McpOutput: deployment.McpOutput{
					Type:        "remote",
					EndpointURL: "https://example.com/mcp",
					Auth:        deployment.McpAuthInfo{Type: "none"},
				},
			},
			want: McpConfig{
				Type:        "remote",
				EndpointURL: "https://example.com/mcp",
				Auth:        deployment.McpAuthBody{Type: "none"},
			},
		},
		{
			name: "remote without an auth type reads as none",
			desc: &deployment.DescribeMcpResponse{
				McpOutput: deployment.McpOutput{
					Type:        "external",
					EndpointURL: "https://example.com/mcp",
				},
			},
			want: McpConfig{
				Type:        "remote",
				EndpointURL: "https://example.com/mcp",
				Auth:        deployment.McpAuthBody{Type: "none"},
			},
		},
		{
			name: "external drops a header on a non-custom auth type",
			desc: &deployment.DescribeMcpResponse{
				McpOutput: deployment.McpOutput{
					Type:        "external",
					EndpointURL: "https://example.com/mcp",
					Auth:        deployment.McpAuthInfo{Type: "bearer", Header: "Authorization"},
				},
			},
			want: McpConfig{
				Type:        "remote",
				EndpointURL: "https://example.com/mcp",
				Auth:        deployment.McpAuthBody{Type: "bearer"},
			},
		},
		{
			name: "self-hosted bearer does not export implied headers as custom overrides",
			desc: &deployment.DescribeMcpResponse{
				McpOutput: deployment.McpOutput{
					Type: "self-hosted",
					Auth: deployment.McpAuthInfo{
						Type:         "bearer",
						Header:       "Authorization",
						HeaderPrefix: "Bearer ",
					},
				},
			},
			want: McpConfig{Type: "self-hosted", Auth: deployment.McpAuthBody{Type: "bearer"}},
		},
		{
			name: "self-hosted custom auth keeps its routing",
			desc: &deployment.DescribeMcpResponse{
				McpOutput: deployment.McpOutput{
					Type: "self-hosted",
					Auth: deployment.McpAuthInfo{
						Type:         "custom",
						Header:       "X-Token",
						HeaderPrefix: "Token ",
					},
				},
			},
			want: McpConfig{
				Type: "self-hosted",
				Auth: deployment.McpAuthBody{
					Type:         "custom",
					Header:       "X-Token",
					HeaderPrefix: "Token ",
				},
			},
		},
		{
			name: "self-hosted type is exported as is",
			desc: &deployment.DescribeMcpResponse{
				McpOutput: deployment.McpOutput{
					Type:        "self-hosted",
					EndpointURL: "http://tools:8080/mcp",
					Auth:        deployment.McpAuthInfo{Type: "none"},
				},
			},
			want: McpConfig{Type: "self-hosted", Auth: deployment.McpAuthBody{Type: "none"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := McpConfigFromDescribe(tt.desc)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("McpConfigFromDescribe() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMcpConfigFromPlatform(t *testing.T) {
	tests := []struct {
		name  string
		input platform.McpSchema
		want  McpConfig
	}{
		{
			name: "catalog entry keeps only its id and auth type",
			input: platform.McpSchema{
				Name:           "docs",
				Backend:        platform.McpBackendExternal,
				CatalogID:      utils.NilIfZero("awsknowledge"),
				EndpointURL:    utils.NilIfZero("https://knowledge-mcp.global.api.aws"),
				AuthType:       utils.NilIfZero("none"),
				AuthHeaderName: utils.NilIfZero("X-API-Key"),
			},
			want: McpConfig{
				Type:      "remote",
				CatalogID: "awsknowledge",
				Auth:      deployment.McpAuthBody{Type: "none"},
			},
		},
		{
			name: "endpoint keeps its url and header routing",
			input: platform.McpSchema{
				Name:             "acme",
				Backend:          platform.McpBackendExternal,
				EndpointURL:      utils.NilIfZero("https://mcp.acme.com/mcp"),
				AuthType:         utils.NilIfZero("custom"),
				AuthHeaderName:   utils.NilIfZero("X-Token"),
				AuthHeaderPrefix: utils.NilIfZero("Token "),
			},
			want: McpConfig{
				Type:        "remote",
				EndpointURL: "https://mcp.acme.com/mcp",
				Auth: deployment.McpAuthBody{
					Type:         "custom",
					Header:       "X-Token",
					HeaderPrefix: "Token ",
				},
			},
		},
		{
			name: "endpoint drops a header on a non-custom auth type",
			input: platform.McpSchema{
				Name:           "acme",
				Backend:        platform.McpBackendExternal,
				EndpointURL:    utils.NilIfZero("https://mcp.acme.com/mcp"),
				AuthType:       utils.NilIfZero("bearer"),
				AuthHeaderName: utils.NilIfZero("Authorization"),
			},
			want: McpConfig{
				Type:        "remote",
				EndpointURL: "https://mcp.acme.com/mcp",
				Auth:        deployment.McpAuthBody{Type: "bearer"},
			},
		},
		{
			name:  "missing auth type reads as none",
			input: platform.McpSchema{Name: "bare", Backend: platform.McpBackendExternal},
			want:  McpConfig{Type: "remote", Auth: deployment.McpAuthBody{Type: "none"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := McpConfigFromPlatform(tt.input)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("McpConfigFromPlatform() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestStackManagedRemote(t *testing.T) {
	tests := []struct {
		name     string
		authType *string
		want     bool
	}{
		{name: "none", authType: utils.NilIfZero("none"), want: true},
		{name: "bearer", authType: utils.NilIfZero("bearer"), want: true},
		{name: "api_key", authType: utils.NilIfZero("api_key"), want: true},
		{name: "custom", authType: utils.NilIfZero("custom"), want: true},
		{name: "oauth needs iai mcps", authType: utils.NilIfZero("oauth")},
		{
			name:     "client_credentials needs iai mcps",
			authType: utils.NilIfZero("client_credentials"),
		},
		{name: "missing auth type reads as none", want: true},
		{name: "unknown auth type needs iai mcps", authType: utils.NilIfZero("mtls")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mcp := platform.McpSchema{
				Name:     "docs",
				Backend:  platform.McpBackendExternal,
				AuthType: tt.authType,
			}
			if got := StackManagedRemote(mcp); got != tt.want {
				t.Errorf("StackManagedRemote() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMcpAuthYAMLOmitsEmptyFields(t *testing.T) {
	config := StackConfig{
		Organization: "test-org",
		Project:      "test-project",
		StackId:      "stack-123",
		Mcps: map[string]McpConfig{
			"tools": {Auth: deployment.McpAuthBody{Type: "none"}},
		},
	}

	got, err := yaml.Marshal(config)
	if err != nil {
		t.Fatalf("yaml.Marshal() unexpected error = %v", err)
	}

	want := `organization: test-org
project: test-project
stack-id: stack-123
services: {}
agents: {}
databases: {}
mcps:
    tools:
        auth:
            type: none
jobs: {}
`
	if diff := cmp.Diff(want, string(got)); diff != "" {
		t.Errorf("yaml.Marshal() mismatch (-want +got):\n%s", diff)
	}
}

func TestAgentConfigToCreateRequestAllowedDomains(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "omitted keeps the stored list on redeploy",
			yaml: "id: a",
			want: `{"id":"a","version":"","agentConfig":null}`,
		},
		{
			name: "empty list means no extra hosts",
			yaml: "id: a\nallowedDomains: []",
			want: `{"id":"a","version":"","agentConfig":null,"allowedDomains":[]}`,
		},
		{
			name: "list passed through",
			yaml: "id: a\nallowedDomains: [pypi.org]",
			want: `{"id":"a","version":"","agentConfig":null,"allowedDomains":["pypi.org"]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var agent AgentConfig
			if err := yaml.Unmarshal([]byte(tt.yaml), &agent); err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(agent.ToCreateRequest(""))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, string(got)); diff != "" {
				t.Fatalf("(-want +got):\n%s", diff)
			}
		})
	}
}
