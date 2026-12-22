package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

func TestPrintAgentDescribe(t *testing.T) {
	tests := []struct {
		name  string
		agent *deployment.DescribeAgentResponse
		want  string
	}{
		{
			name: "minimal agent",
			agent: &deployment.DescribeAgentResponse{
				Name:     "minimal-agent",
				Id:       "interactive-agent",
				Version:  "0.1.0",
				Revision: new(1),
				Status:   "deployed",
			},
			want: "Name:       minimal-agent\n" +
				"Id:         interactive-agent\n" +
				"Version:    0.1.0\n" +
				"Revision:   1\n" +
				"Status:     Running (deployed)\n",
		},
		{
			name: "draft has no revision",
			agent: &deployment.DescribeAgentResponse{
				Name:    "wip",
				Id:      "interactive-agent",
				Version: "0.1.0",
				Status:  "draft",
			},
			want: "Name:      wip\n" +
				"Id:        interactive-agent\n" +
				"Version:   0.1.0\n" +
				"Status:    Draft\n",
		},
		{
			name: "agent with identity",
			agent: &deployment.DescribeAgentResponse{
				Name:        "chat-agent",
				Description: "Answers order questions",
				Appearance:  &deployment.AgentAppearance{Icon: "boxy", Color: "lagoon"},
				Id:          "interactive-agent",
				Version:     "0.1.0",
				Revision:    new(1),
				Status:      "deployed",
			},
			want: "Name:          chat-agent\n" +
				"Description:   Answers order questions\n" +
				"Avatar:        boxy, lagoon\n" +
				"Id:            interactive-agent\n" +
				"Version:       0.1.0\n" +
				"Revision:      1\n" +
				"Status:        Running (deployed)\n",
		},
		{
			name: "private endpoint only",
			agent: &deployment.DescribeAgentResponse{
				Name:     "minimal-agent",
				Id:       "interactive-agent",
				Version:  "0.1.0",
				Revision: new(1),
				Status:   "deployed",
				Endpoint: &deployment.Endpoint{Private: "minimal-agent:8080"},
			},
			want: "Name:       minimal-agent\n" +
				"Id:         interactive-agent\n" +
				"Version:    0.1.0\n" +
				"Revision:   1\n" +
				"Status:     Running (deployed)\n" +
				"Endpoint:\n" +
				"  Private:   minimal-agent:8080\n",
		},
		{
			name: "agent with message",
			agent: &deployment.DescribeAgentResponse{
				Name:     "msg-agent",
				Id:       "interactive-agent",
				Version:  "0.1.0",
				Revision: new(2),
				Status:   "deployed",
				Message:  "rollout in progress",
				Env: []deployment.EnvVar{
					{Name: "LOG_LEVEL", Value: "debug"},
					{Name: "EMPTY", Value: ""},
					{
						Name: "MCP_KEY_TOOLS_DEV",
						ValueFrom: &deployment.EnvVarValueFrom{
							SecretKeyRef: deployment.SecretKeyRef{
								Name: "tools-dev",
								Key:  "MCP_API_KEY",
							},
						},
					},
				},
			},
			want: "Name:       msg-agent\n" +
				"Id:         interactive-agent\n" +
				"Version:    0.1.0\n" +
				"Revision:   2\n" +
				"Status:     Running (deployed)\n" +
				"Message:    rollout in progress\n" +
				"\nEnvironment:\n" +
				"  LOG_LEVEL=debug\n" +
				"  EMPTY=\n" +
				"  MCP_KEY_TOOLS_DEV=<secret: tools-dev/MCP_API_KEY>\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := PrintAgentDescribe(&buf, tt.agent)
			if err != nil {
				t.Fatalf("PrintAgentDescribe() error = %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestPrintAgentList(t *testing.T) {
	tests := []struct {
		name     string
		agents   []deployment.AgentOutput
		selected string
		want     string
	}{
		{
			name:   "empty list prints message",
			agents: []deployment.AgentOutput{},
			want:   "No agents found.\n",
		},
		{
			name:   "nil list prints message",
			agents: nil,
			want:   "No agents found.\n",
		},
		{
			name: "single agent",
			agents: []deployment.AgentOutput{
				{Name: "my-agent", Revision: new(3), Status: "deployed", Updated: "2024-06-01"},
			},
			want: "NAME       REVISION   STATUS    UPDATED\n" +
				"my-agent   3          Running   2024-06-01\n",
		},
		{
			name: "multiple agents",
			agents: []deployment.AgentOutput{
				{Name: "agent-a", Revision: new(1), Status: "deployed"},
				{Name: "agent-b", Revision: new(5), Status: "deploying"},
			},
			want: "NAME      REVISION   STATUS         UPDATED\n" +
				"agent-a   1          Running        \n" +
				"agent-b   5          Provisioning   \n",
		},
		{
			name: "draft has no revision",
			agents: []deployment.AgentOutput{
				{Name: "live", Revision: new(0), Status: "deployed"},
				{Name: "wip", Status: "draft"},
			},
			want: "NAME   REVISION   STATUS    UPDATED\n" +
				"live   0          Running   \n" +
				"wip    -          Draft     \n",
		},
		{
			name: "selected agent is marked",
			agents: []deployment.AgentOutput{
				{Name: "agent-a", Revision: new(1), Status: "deployed"},
				{Name: "agent-b", Revision: new(5), Status: "deploying"},
			},
			selected: "agent-b",
			want: "NAME        REVISION   STATUS         UPDATED\n" +
				"agent-a     1          Running        \n" +
				"agent-b *   5          Provisioning   \n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := PrintAgentList(&buf, tt.agents, tt.selected)
			if err != nil {
				t.Fatalf("PrintAgentList() error = %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("output mismatch\ngot:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestPrintAgentRevision(t *testing.T) {
	tests := []struct {
		name string
		rev  *deployment.AgentRevisionResponse
		want string
	}{
		{
			name: "minimal revision",
			rev: &deployment.AgentRevisionResponse{
				RevisionMeta: deployment.RevisionMeta{Revision: 3, Status: "deployed"},
				Id:           "interactive-agent",
				Version:      "1.0.0",
			},
			want: "Revision:   3\n" +
				"Status:     deployed\n" +
				"By:         —\n" +
				"Source:     —\n" +
				"Id:         interactive-agent\n" +
				"Version:    1.0.0\n",
		},
		{
			name: "revision with identity",
			rev: &deployment.AgentRevisionResponse{
				RevisionMeta: deployment.RevisionMeta{Revision: 4, Status: "deployed"},
				Id:           "interactive-agent",
				Version:      "1.0.0",
				Description:  "Answers order questions",
				Appearance:   &deployment.AgentAppearance{Icon: "boxy", Color: "sunset"},
			},
			want: "Revision:      4\n" +
				"Status:        deployed\n" +
				"By:            —\n" +
				"Source:        —\n" +
				"Description:   Answers order questions\n" +
				"Avatar:        boxy, sunset\n" +
				"Id:            interactive-agent\n" +
				"Version:       1.0.0\n",
		},
		{
			name: "revision with endpoint and env",
			rev: &deployment.AgentRevisionResponse{
				RevisionMeta: deployment.RevisionMeta{
					Revision: 5,
					Status:   "deployed",
					Updated:  "2024-06-01",
					Actor: &deployment.RevisionActor{
						Type:        "api_key",
						DisplayName: "silverspin-release",
					},
					Source: &deployment.RevisionSource{Type: "cli", Version: "0.39.0"},
				},
				Id:      "interactive-agent",
				Version: "2.0.0",
				Endpoint: &deployment.Endpoint{
					Private: "my-agent:8080",
					Public:  "my-agent.interactive.ai",
				},
				Env: []deployment.EnvVar{
					{Name: "LOG_LEVEL", Value: "debug"},
					{
						Name: "MCP_KEY_TOOLS_DEV",
						ValueFrom: &deployment.EnvVarValueFrom{
							SecretKeyRef: deployment.SecretKeyRef{
								Name: "tools-dev",
								Key:  "MCP_API_KEY",
							},
						},
					},
				},
			},
			want: "Revision:   5\n" +
				"Status:     deployed\n" +
				"Updated:    2024-06-01\n" +
				"By:         silverspin-release (API key)\n" +
				"Source:     iai 0.39.0\n" +
				"Id:         interactive-agent\n" +
				"Version:    2.0.0\n" +
				"Endpoint:\n" +
				"  Private:   my-agent:8080\n" +
				"  Public:    my-agent.interactive.ai\n" +
				"\n" +
				"Environment:\n" +
				"  LOG_LEVEL=debug\n" +
				"  MCP_KEY_TOOLS_DEV=<secret: tools-dev/MCP_API_KEY>\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := PrintAgentRevision(&buf, tt.rev)
			if err != nil {
				t.Fatalf("PrintAgentRevision() error = %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestPrintAgentCatalog(t *testing.T) {
	tests := []struct {
		name   string
		agents []deployment.CatalogAgent
		want   string
	}{
		{
			name:   "empty list prints message",
			agents: []deployment.CatalogAgent{},
			want:   "No agents available.\n",
		},
		{
			name:   "nil list prints message",
			agents: nil,
			want:   "No agents available.\n",
		},
		{
			name: "single agent",
			agents: []deployment.CatalogAgent{
				{Id: "interactive-agent"},
			},
			want: "AGENT TYPE\n" +
				"interactive-agent\n",
		},
		{
			name: "multiple agents",
			agents: []deployment.CatalogAgent{
				{Id: "interactive-agent"},
				{Id: "other-agent"},
			},
			want: "AGENT TYPE\n" +
				"interactive-agent\n" +
				"other-agent\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := PrintAgentCatalog(&buf, tt.agents)
			if err != nil {
				t.Fatalf("PrintAgentCatalog() error = %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("output mismatch\ngot:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestPrintCompatibilityMatrix(t *testing.T) {
	tests := []struct {
		name   string
		matrix []platform.CompatibilityEntry
		asJSON bool
		want   string
	}{
		{
			name:   "empty matrix prints message",
			matrix: []platform.CompatibilityEntry{},
			want:   "No compatibility data available.\n",
		},
		{
			name: "table output",
			matrix: []platform.CompatibilityEntry{
				{AgentVersion: "0.1.0", SchemaVersion: "1.0.0"},
				{AgentVersion: "0.2.0", SchemaVersion: "2.0.0"},
			},
			want: "AGENT VERSION   SCHEMA VERSION\n" +
				"0.1.0           1.0.0\n" +
				"0.2.0           2.0.0\n",
		},
		{
			name: "json output",
			matrix: []platform.CompatibilityEntry{
				{AgentVersion: "0.1.0", SchemaVersion: "1.0.0"},
			},
			asJSON: true,
			want: "[\n  {\n    \"agentVersion\": \"0.1.0\",\n" +
				"    \"schemaVersion\": \"1.0.0\"\n  }\n]\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := PrintCompatibilityMatrix(&buf, tt.matrix, tt.asJSON)
			if err != nil {
				t.Fatalf("PrintCompatibilityMatrix() error = %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("output mismatch\ngot:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestPrintAgentVersions(t *testing.T) {
	tests := []struct {
		name     string
		agentId  string
		versions []string
		want     string
	}{
		{
			name:     "empty versions prints message",
			agentId:  "interactive-agent",
			versions: []string{},
			want:     "No versions found for agent type \"interactive-agent\".\n",
		},
		{
			name:     "nil versions prints message",
			agentId:  "interactive-agent",
			versions: nil,
			want:     "No versions found for agent type \"interactive-agent\".\n",
		},
		{
			name:     "single version",
			agentId:  "interactive-agent",
			versions: []string{"0.0.1"},
			want: "VERSION\n" +
				"0.0.1\n",
		},
		{
			name:     "multiple versions",
			agentId:  "interactive-agent",
			versions: []string{"0.0.1", "0.0.2", "0.1.0"},
			want: "VERSION\n" +
				"0.0.1\n" +
				"0.0.2\n" +
				"0.1.0\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := PrintAgentVersions(&buf, tt.agentId, tt.versions)
			if err != nil {
				t.Fatalf("PrintAgentVersions() error = %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("output mismatch\ngot:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestPrintAgentAllowedDomains(t *testing.T) {
	tests := []struct {
		name     string
		hosts    *[]string
		want     string
		wantNone bool
	}{
		{name: "environment default prints nothing", hosts: nil, wantNone: true},
		{
			name:  "own list",
			hosts: &[]string{"pypi.org", "github.com"},
			want:  "pypi.org, github.com",
		},
		{name: "empty own list", hosts: &[]string{}, want: "platform only"},
	}
	for _, tt := range tests {
		for view, print := range map[string]func(*bytes.Buffer) error{
			"describe": func(buf *bytes.Buffer) error {
				return PrintAgentDescribe(buf, &deployment.DescribeAgentResponse{Name: "a", Id: "interactive-agent", Version: "0.1.0", AllowedDomains: tt.hosts})
			},
			"revision": func(buf *bytes.Buffer) error {
				return PrintAgentRevision(buf, &deployment.AgentRevisionResponse{Id: "interactive-agent", Version: "0.1.0", AllowedDomains: tt.hosts})
			},
		} {
			t.Run(tt.name+"/"+view, func(t *testing.T) {
				var buf bytes.Buffer
				if err := print(&buf); err != nil {
					t.Fatal(err)
				}
				out := buf.String()
				if tt.wantNone && strings.Contains(out, "Allowed domains") {
					t.Fatalf("unexpected Allowed domains line:\n%s", out)
				}
				if !tt.wantNone &&
					(!strings.Contains(out, "Allowed domains:") || !strings.Contains(out, tt.want)) {
					t.Fatalf("want %q in:\n%s", tt.want, out)
				}
			})
		}
	}
}
