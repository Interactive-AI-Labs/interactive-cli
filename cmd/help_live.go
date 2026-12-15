package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/files"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/session"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const (
	helpAgentsAnnotation     = "help_agents"
	helpAgentPagesAnnotation = "help_agent_pages"
	helpAgentLimit           = 10
)

// agentPages are sidebar-style sections of an agent's commands: an `iai agents` group, or top-level commands.
var agentPages = []struct {
	title, group string
	top          []string
}{
	{"Config", groupAgentConfig, nil},
	{"Manage", groupAgentManage, nil},
	{
		"Context",
		"",
		[]string{"policies", "routines", "macros", "prompts", "glossaries", "collections"},
	},
	{"Connectors", "", []string{"mcps"}},
	{"Actions", groupAgentActions, nil},
	{"Governance", groupAgentGovernance, []string{"metrics", "reports"}},
	{"Improvement", "", []string{"queues", "queue-items", "dataset-runs", "scores"}},
}

// helpVerbs picks the subcommand an `iai agents` group's help row shows.
var helpVerbs = map[string]string{"routines": "run", "conversations": "list", "events": "list"}

// ponytail: pipes, scripts and the copilot get static help instead of an API call.
var isTerminal = func() bool { return term.IsTerminal(int(os.Stdout.Fd())) }

// projectAgents names the selected project and lists its agents; root help shows them.
var projectAgents = func(ctx context.Context) (string, []deployment.AgentOutput, error) {
	// Help skips PersistentPreRun.
	normalizeHostnames()
	pCtx, apiClient, deployClient, err := resolveProject(
		ctx, "", "", resolveOpts{deployTimeout: 3 * time.Second, apiTimeout: 3 * time.Second},
	)
	if err != nil {
		return "", nil, err
	}
	agents, err := deployClient.ListAgents(ctx, pCtx.orgId, pCtx.projectId, "")
	if err != nil {
		return "", nil, err
	}
	if drafts, err := apiClient.ListAgentDrafts(ctx, pCtx.projectId); err == nil {
		agents = withDrafts(agents, drafts)
	}
	return pCtx.orgName + " / " + pCtx.projectName, agents, nil
}

// selectedProject reads the org and project from local state only, so it also works offline.
var selectedProject = func() (org, project string) {
	cfg, err := files.LoadStackConfig(cfgFilePath)
	if err != nil {
		return "", ""
	}
	sess := session.NewSession(cfgDirName)
	org, _ = sess.ResolveOrganization(cfg.Organization, "")
	project, _ = sess.ResolveProject(cfg.Project, "")
	return org, project
}

var currentAgent = func() string {
	agent, _ := selectedAgent("", "")
	return agent
}

// liveHelp lists the project's agents in root help and the agent's pages in agents help.
func liveHelp(help func(*cobra.Command, []string)) func(*cobra.Command, []string) {
	return func(c *cobra.Command, args []string) {
		switch c {
		case rootCmd:
			c.Annotations[helpAgentsAnnotation] = rootAgentsHelp()
		case agentsCmd:
			c.Annotations[helpAgentPagesAnnotation] = agentPagesHelp(currentAgent())
		}
		help(c, args)
	}
}

// rootAgentsHelp returns rows for the top of root help's Agents group.
func rootAgentsHelp() string {
	switch org, project := selectedProject(); {
	case !isTerminal():
		return ""
	case org == "":
		return "\n  Select an organization and project to list the agents: iai organizations select <organization_name>"
	case project == "":
		return "\n  Select a project to list the agents: iai projects select <project_name>"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	where, agents, err := projectAgents(ctx)
	if err != nil {
		return "\n  Couldn't list the agents: iai agents list"
	}
	if len(agents) == 0 {
		return "\n  No agents yet in " + where + "."
	}
	selected, width := currentAgent(), 0
	for _, a := range agents[:min(len(agents), helpAgentLimit)] {
		width = max(width, len(a.Name))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n  Agents in %s:", where)
	for i, a := range agents {
		if i == helpAgentLimit {
			fmt.Fprintf(&b, "\n    … %d more: iai agents list", len(agents)-i)
			break
		}
		status := output.AgentStatus(a.Status)
		if strings.EqualFold(a.Name, selected) {
			status += " (selected)"
		}
		fmt.Fprintf(&b, "\n    %-*s  %s", width, a.Name, status)
	}
	return b.String()
}

// agentPagesHelp lists the agent's commands, starting with create, list and select.
func agentPagesHelp(agent string) string {
	type line struct{ name, short string }
	// select never defaults to the selected agent.
	agentOpt, agentArg := "", strings.NewReplacer(
		"select [agent_name]",
		"select <agent_name>",
		" [agent_name]",
		"",
	)
	lines := func(group string, top []string) []line {
		var out []line
		for _, c := range agentsCmd.Commands() {
			if group == "" || c.GroupID != group || !c.IsAvailableCommand() {
				continue
			}
			name := "agents "
			if sub, _, _ := c.Find([]string{helpVerbs[c.Name()]}); sub != c {
				name += c.Name() + " "
				c = sub
			}
			out = append(out, line{name + agentArg.Replace(c.Use), c.Short})
		}
		// A bare name is that command's list, filtered by --agent.
		for _, name := range top {
			c, _, _ := rootCmd.Find(strings.Fields(name))
			if c.Name() == name {
				out = append(out, line{name + " list" + agentOpt, c.Short})
			} else {
				out = append(out, line{c.Parent().Name() + " " + c.Use, c.Short})
			}
		}
		return out
	}
	head := "Agent: " + agent
	if agent == "" {
		head = "No agent selected."
		agentOpt, agentArg = " --agent <agent_name>", strings.NewReplacer(
			"[agent_name]",
			"<agent_name>",
		)
	}
	sections := [][]line{lines(groupAgentProject, nil)}
	width := 0
	for _, p := range agentPages {
		sections = append(sections, lines(p.group, p.top))
	}
	for _, s := range sections {
		for _, l := range s {
			width = max(width, len(l.name))
		}
	}
	var b strings.Builder
	b.WriteString(head + "\n\nAgents:")
	for i, s := range sections {
		if i > 0 {
			fmt.Fprintf(&b, "\n\n%s:", agentPages[i-1].title)
		}
		for _, l := range s {
			fmt.Fprintf(&b, "\n  %-*s %s", width, l.name, l.short)
		}
	}
	return b.String()
}
