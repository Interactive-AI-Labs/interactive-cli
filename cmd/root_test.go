package cmd

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spf13/cobra"
)

func TestHelpGroups(t *testing.T) {
	want := map[string]string{
		"api-keys":                    groupAuth,
		"login":                       groupAuth,
		"logout":                      groupAuth,
		"organizations":               groupAuth,
		"projects":                    groupAuth,
		"agents":                      groupAgents,
		"skills":                      groupAgents,
		"collections":                 groupContext,
		"glossaries":                  groupContext,
		"macros":                      groupContext,
		"policies":                    groupContext,
		"prompts":                     groupContext,
		"routines":                    groupContext,
		"variables":                   groupContext,
		"mcps":                        groupConnectors,
		"router":                      groupConnectors,
		"secrets":                     groupConnectors,
		"databases":                   groupInfra,
		"files":                       groupInfra,
		"images":                      groupInfra,
		"jobs":                        groupInfra,
		"replicas":                    groupInfra,
		"services":                    groupInfra,
		"stacks":                      groupInfra,
		"comments":                    groupGovernance,
		"metrics":                     groupGovernance,
		"observations":                groupGovernance,
		"alerts":                      groupGovernance,
		"billing":                     groupGovernance,
		"channels":                    groupGovernance,
		"reports":                     groupGovernance,
		"usage":                       groupGovernance,
		"score-configs":               groupImprovement,
		"scores":                      groupImprovement,
		"sessions":                    groupGovernance,
		"traces":                      groupGovernance,
		"dataset-items":               groupImprovement,
		"dataset-runs":                groupImprovement,
		"datasets":                    groupImprovement,
		"queue-items":                 groupImprovement,
		"queues":                      groupImprovement,
		"run-items":                   groupImprovement,
		"gen-docs":                    "",
		"gen-index":                   "",
		"update":                      "",
		"agents create":               groupAgentProject,
		"agents list":                 groupAgentProject,
		"agents select":               groupAgentProject,
		"agents catalog":              groupAgentConfig,
		"agents compatibility-matrix": groupAgentConfig,
		"agents describe":             groupAgentConfig,
		"agents diff":                 groupAgentConfig,
		"agents revisions":            groupAgentConfig,
		"agents schema":               groupAgentConfig,
		"agents update":               groupAgentConfig,
		"agents activate":             groupAgentManage,
		"agents deactivate":           groupAgentManage,
		"agents delete":               groupAgentManage,
		"agents port-forward":         groupAgentManage,
		"agents restart":              groupAgentManage,
		"agents chat":                 groupAgentActions,
		"agents conversations":        groupAgentActions,
		"agents events":               groupAgentActions,
		"agents replay":               groupAgentActions,
		"agents routines":             groupAgentActions,
		"agents activity":             groupAgentGovernance,
		"agents analytics":            groupAgentGovernance,
		"agents log-fields":           groupAgentGovernance,
		"agents logs":                 groupAgentGovernance,
		"agents observations":         groupAgentGovernance,
		"agents overview":             groupAgentGovernance,
		"agents sessions":             groupAgentGovernance,
		"agents traces":               groupAgentGovernance,
		"sections":                    "Auth: Agents: Context: Connectors: Infrastructure: Governance: Improvement:",
		"agents sections":             "Available Commands: Config: Manage: Actions: Governance:",
	}
	got := map[string]string{
		"sections":        titles(rootCmd.Groups()),
		"agents sections": titles(agentsCmd.Groups()),
	}
	for _, c := range rootCmd.Commands() {
		// Cobra adds these at Execute; they stay under "Additional Commands".
		if c.Name() != "help" && c.Name() != "completion" {
			got[c.Name()] = c.GroupID
		}
	}
	for _, c := range agentsCmd.Commands() {
		got["agents "+c.Name()] = c.GroupID
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("help groups (-want +got):\n%s", diff)
	}
}

func titles(groups []*cobra.Group) string {
	var out []string
	for _, g := range groups {
		out = append(out, g.Title)
	}
	return strings.Join(out, " ")
}

func TestRefuseBlankArgs(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"delete", "a"}, ""},
		{[]string{"delete", " "}, "arguments cannot be blank"},
		{[]string{"delete", ""}, "arguments cannot be blank"},
		{[]string{"delete", "a", "b"}, "accepts 1 arg(s), received 2"},
		{[]string{"nil-args", " "}, "arguments cannot be blank"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, ","), func(t *testing.T) {
			root := &cobra.Command{Use: "root"}
			run := func(*cobra.Command, []string) error { return nil }
			root.AddCommand(
				&cobra.Command{Use: "delete", Args: cobra.ExactArgs(1), RunE: run},
				&cobra.Command{Use: "nil-args", RunE: run},
			)
			refuseBlankArgs(root)
			root.SetArgs(tt.args)
			root.SilenceErrors, root.SilenceUsage = true, true
			got := ""
			if err := root.Execute(); err != nil {
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOrderCommands(t *testing.T) {
	tests := []struct {
		first []string
		want  string
	}{
		{nil, "a b c d / x y"},
		{[]string{"d", "b"}, "d b a c / x y"},
		{[]string{"c", "missing"}, "c a b d / x y"},
	}
	for _, tt := range tests {
		root, d := &cobra.Command{Use: "root"}, &cobra.Command{Use: "d"}
		d.AddCommand(&cobra.Command{Use: "y"}, &cobra.Command{Use: "x"})
		root.AddCommand(
			&cobra.Command{Use: "b"},
			&cobra.Command{Use: "a"},
			d,
			&cobra.Command{Use: "c"},
		)
		orderCommands(root, tt.first)
		if got := names(root) + " / " + names(d); got != tt.want {
			t.Errorf("order of %v: got %q, want %q", tt.first, got, tt.want)
		}
	}
}

func names(c *cobra.Command) string {
	var out []string
	for _, sub := range c.Commands() {
		out = append(out, sub.Name())
	}
	return strings.Join(out, " ")
}

func TestAgentSessionsRefusesConversationVerbs(t *testing.T) {
	t.Setenv("INTERACTIVE_NO_UPDATE_NOTIFIER", "1")
	for _, args := range [][]string{
		{"agents", "sessions", "list"},
		{"agents", "sessions", "ls"},
		{"agents", "sessions", "list", "bot", "--limit", "5"},
		{"agents", "session", "create", "bot", "--title", "x"},
	} {
		rootCmd.SetArgs(args)
		_, err := rootCmd.ExecuteC()
		want := "conversation sessions moved: run 'iai agents conversations " + args[2] + "'"
		if err == nil || err.Error() != want {
			t.Errorf("%v: got %v, want %q", args, err, want)
		}
	}
}

func TestNormalizeHostnames(t *testing.T) {
	oldHost, oldDeploy := hostname, deploymentHostname
	t.Cleanup(func() { hostname, deploymentHostname = oldHost, oldDeploy })
	for in, want := range map[[2]string][2]string{
		{"dev.interactive.ai", "deploy.dev.interactive.ai"}:            {"https://dev.interactive.ai", "https://deploy.dev.interactive.ai"},
		{"http://localhost:8000", "https://deploy.dev.interactive.ai"}: {"http://localhost:8000", "https://deploy.dev.interactive.ai"},
		{"https://dev.interactive.ai", "localhost:8080"}:               {"https://dev.interactive.ai", "https://localhost:8080"},
	} {
		hostname, deploymentHostname = in[0], in[1]
		normalizeHostnames()
		if got := [2]string{hostname, deploymentHostname}; got != want {
			t.Errorf("normalizeHostnames(%q) = %q, want %q", in, got, want)
		}
	}
}
