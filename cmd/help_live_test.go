package cmd

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
)

func TestRootAgentsHelp(t *testing.T) {
	agents := func(n int) []deployment.AgentOutput {
		var out []deployment.AgentOutput
		for i := range n {
			out = append(
				out,
				deployment.AgentOutput{Name: fmt.Sprintf("bot-%d", i), Status: "running"},
			)
		}
		return out
	}
	oldAgents, oldCurrent, oldProject, oldTerm := projectAgents, currentAgent, selectedProject, isTerminal
	t.Cleanup(func() {
		projectAgents, currentAgent, selectedProject, isTerminal = oldAgents, oldCurrent, oldProject, oldTerm
	})
	for _, tc := range []struct {
		name, org, selected string
		agents              []deployment.AgentOutput
		err                 error
		want                string
	}{
		{"no org", "", "bot-0", agents(1), nil, "Select an organization and project to list the agents: iai organizations select <organization_name>"},
		{"no project", "acme", "bot-0", agents(1), nil, "Select a project to list the agents: iai projects select <project_name>"},
		{"offline", "acme/prod", "bot-0", nil, errors.New("offline"), "Couldn't list the agents: iai agents list"},
		{"piped", "acme/prod", "bot-0", nil, errors.New("offline"), ""},
		{"no agents", "acme/prod", "bot-0", nil, nil, "No agents yet in acme / prod."},
		{"selected", "acme/prod", "bot-0", agents(2), nil, "bot-0 Running (selected)|bot-1 Running"},
		{"labels", "acme/prod", "", []deployment.AgentOutput{{Name: "bot-0", Status: "RolloutFailed"}, {Name: "bot-1", Status: "draft"}, {Name: "bot-2", Status: "weird"}}, nil, "bot-0 Failed|bot-1 Draft|bot-2 Weird"},
		{"capped", "acme/prod", "bot-0", agents(12), nil, "bot-0 Running (selected)|bot-1 Running|bot-2 Running|bot-3 Running|bot-4 Running|bot-5 Running|bot-6 Running|bot-7 Running|bot-8 Running|bot-9 Running|… 2 more: iai agents list"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			projectAgents = func(context.Context) (string, []deployment.AgentOutput, error) {
				return "acme / prod", tc.agents, tc.err
			}
			currentAgent = func() string { return tc.selected }
			isTerminal = func() bool { return tc.name != "piped" }
			selectedProject = func() (string, string) {
				org, project, _ := strings.Cut(tc.org, "/")
				return org, project
			}
			var got []string
			for _, l := range strings.Split(rootAgentsHelp(), "\n") {
				if l != "" && (!strings.HasPrefix(l, "  ") || l[2] == ' ') {
					t.Errorf("line %q not at the command indent", l)
				}
				if l = strings.Join(strings.Fields(l), " "); l != "" {
					got = append(got, l)
				}
			}
			if s := strings.Join(got, "|"); s != tc.want {
				t.Errorf("got %q, want %q", s, tc.want)
			}
		})
	}
}

func TestAgentPagesHelp(t *testing.T) {
	titles := "Config: Manage: Context: Connectors: Actions: Governance: Improvement:"
	for agent, want := range map[string][]string{
		"": {
			"Agents: " + titles,
			"agents select <agent_name> Select an agent for subsequent commands",
			"agents create <agent_name> Create an agent in a project",
			"agents conversations list <agent_name> List an agent's conversations",
			"agents replay <agent_name> Replay test scenarios",
			"agents diff <agent_name> <revision_a> <revision_b> Compare two revisions of an agent",
			"agents delete <agent_name> Delete an agent from a project",
			"agents routines run <agent_name> <routine_id> Run a routine",
			"policies list --agent <agent_name> Single-step behavioral rules for agents",
			"mcps list --agent <agent_name> Deploy and manage MCP servers",
			"queue-items list --agent <agent_name> Manage items in annotation queues",
			"agents catalog [agent_type] List available agent types and versions",
		},
		"bot": {
			"Agents: " + titles,
			"agents create <agent_name> Create an agent in a project",
			"agents list List agents in a project",
			"agents select <agent_name> Select an agent for subsequent commands",
			"agents diff <revision_a> <revision_b> Compare two revisions of an agent",
			"agents delete <agent_name> Delete an agent from a project",
			"agents routines run <routine_id> Run a routine",
			"policies list Single-step behavioral rules for agents",
			"agents catalog [agent_type] List available agent types and versions",
		},
	} {
		var heads []string
		rows := map[string]bool{}
		for _, l := range strings.Split(agentPagesHelp(agent), "\n") {
			if strings.HasSuffix(l, ":") && !strings.HasPrefix(l, " ") {
				heads = append(heads, l)
			}
			rows[strings.Join(strings.Fields(l), " ")] = true
		}
		if got := strings.Join(heads, " "); got != want[0] {
			t.Errorf("agent %q: sections %q, want %q", agent, got, want[0])
		}
		for _, row := range want[1:] {
			if !rows[row] {
				t.Errorf("agent %q: missing row %q", agent, row)
			}
		}
	}
	for _, p := range agentPages {
		for _, name := range p.top {
			path := strings.Fields(name)
			if len(path) == 1 {
				path = append(path, "list")
			}
			if c, _, err := rootCmd.Find(path); err != nil || c.Name() != path[len(path)-1] ||
				len(path) == 2 && path[1] == "list" && c.Flags().Lookup("agent") == nil {
				t.Errorf("%s: 'iai %s' does not exist", p.title, strings.Join(path, " "))
			}
		}
	}
}

func TestAgentsUnknownCommand(t *testing.T) {
	for arg, want := range map[string]string{
		"policies": `"policies" is not an agents command: run 'iai policies list --agent <agent_name>'`,
		"iai":      "unknown command \"iai\" for \"iai agents\"\n\nSee 'iai agents --help'",
		"lst":      "unknown command \"lst\" for \"iai agents\"\n\nDid you mean this?\n\tlist\n\nSee 'iai agents --help'",
		"help":     "",
	} {
		if err := agentsCmd.Args(
			agentsCmd,
			[]string{arg},
		); fmt.Sprint(
			err,
		) != cmp.Or(
			want,
			"<nil>",
		) {
			t.Errorf("%s: got %v, want %s", arg, err, want)
		}
	}
}

func TestHelpVerbs(t *testing.T) {
	for group, verb := range helpVerbs {
		if c, _, err := agentsCmd.Find([]string{group, verb}); err != nil || c.Name() != verb {
			t.Errorf("iai agents %s %s does not exist", group, verb)
		}
	}
}

// Writes must never fall back to a stale selected agent.
func TestAgentWritesNeedName(t *testing.T) {
	for _, name := range []string{"create", "update", "activate", "restart", "deactivate", "delete"} {
		c, _, _ := agentsCmd.Find([]string{name})
		if !strings.Contains(c.Use, "<agent_name>") || c.Args(c, nil) == nil {
			t.Errorf("agents %s must require <agent_name>: Use %q", name, c.Use)
		}
	}
}
