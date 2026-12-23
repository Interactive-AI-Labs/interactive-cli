package output

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"gopkg.in/yaml.v3"
)

// agentStatuses maps the operator's statuses to the platform's labels (AgentStatus.tsx).
var agentStatuses = map[string]string{
	"draft":              "Draft",
	"pending":            "Provisioning",
	"deploying":          "Provisioning",
	"updating":           "Provisioning",
	"progressing":        "Provisioning",
	"ready":              "Running",
	"deployed":           "Running",
	"healthy":            "Running",
	"active":             "Running",
	"deactivated":        "Stopped",
	"suspended":          "Stopped",
	"stopped":            "Stopped",
	"inactive":           "Stopped",
	"rolloutfailed":      "Failed",
	"degraded":           "Failed",
	"missing":            "Failed",
	"failed":             "Failed",
	"error":              "Failed",
	"rollbackfailed":     "Rollback Failed",
	"rollbackinprogress": "Rolling back",
	"rolledback":         "Rolled back",
	"paused":             "Paused",
	"terminating":        "Stopping",
	"unhealthy":          "Unhealthy",
	"disabled":           "Disabled",
	"unknown":            "Unknown",
}

// AgentStatus is raw's platform label; unknown statuses are capitalized.
func AgentStatus(raw string) string {
	if label, ok := agentStatuses[strings.ToLower(raw)]; ok {
		return label
	}
	if raw == "" {
		return raw
	}
	return strings.ToUpper(raw[:1]) + raw[1:]
}

func PrintAgentList(out io.Writer, agents []deployment.AgentOutput, selectedAgent string) error {
	if len(agents) == 0 {
		fmt.Fprintln(out, "No agents found.")
		return nil
	}

	headers := []string{"NAME", "REVISION", "STATUS", "UPDATED"}
	rows := make([][]string, len(agents))
	for i, a := range agents {
		revision := "-"
		if a.Revision != nil {
			revision = strconv.Itoa(*a.Revision)
		}
		displayName := a.Name
		if selectedAgent != "" && strings.EqualFold(a.Name, selectedAgent) {
			displayName = displayName + " *"
		}
		rows[i] = []string{
			displayName,
			revision,
			AgentStatus(a.Status),
			LocalTime(a.Updated),
		}
	}

	return PrintTable(out, headers, rows)
}

func PrintAgentDescribe(out io.Writer, agent *deployment.DescribeAgentResponse) error {
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "Name:\t%s\n", agent.Name)
	if agent.StackId != "" {
		fmt.Fprintf(w, "Stack Id:\t%s\n", agent.StackId)
	}
	printAgentIdentity(w, agent.Description, agent.Appearance)
	fmt.Fprintf(w, "Id:\t%s\n", agent.Id)
	fmt.Fprintf(w, "Version:\t%s\n", agent.Version)
	if agent.Revision != nil {
		fmt.Fprintf(w, "Revision:\t%d\n", *agent.Revision)
	}
	status := AgentStatus(agent.Status)
	if !strings.EqualFold(status, agent.Status) {
		status += " (" + agent.Status + ")"
	}
	fmt.Fprintf(w, "Status:\t%s\n", status)
	if agent.Message != "" {
		fmt.Fprintf(w, "Message:\t%s\n", agent.Message)
	}

	if agent.Updated != "" {
		fmt.Fprintf(w, "Updated:\t%s\n", LocalTime(agent.Updated))
	}
	printEndpoint(w, agent.Endpoint)
	printAllowedDomains(w, agent.AllowedDomains)
	if len(agent.Env) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Environment:")
		for _, e := range agent.Env {
			fmt.Fprintf(w, "  %s=%s\n", e.Name, formatEnvValue(e))
		}
	}

	if len(agent.SecretRefs) > 0 {
		names := make([]string, len(agent.SecretRefs))
		for i, ref := range agent.SecretRefs {
			names[i] = ref.SecretName
		}
		fmt.Fprintln(w)
		fmt.Fprintf(w, "Secrets:\t%s\n", strings.Join(names, ", "))
	}

	if agent.Schedule != nil {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Schedule:")
		if agent.Schedule.Uptime != "" {
			fmt.Fprintf(w, "  Uptime:\t%s\n", agent.Schedule.Uptime)
		}
		if agent.Schedule.Downtime != "" {
			fmt.Fprintf(w, "  Downtime:\t%s\n", agent.Schedule.Downtime)
		}
		if agent.Schedule.Timezone != "" {
			fmt.Fprintf(w, "  Timezone:\t%s\n", agent.Schedule.Timezone)
		}
	}

	if agent.AgentConfig != nil {
		cfgBytes, err := yaml.Marshal(agent.AgentConfig)
		if err == nil && len(cfgBytes) > 0 {
			fmt.Fprintln(w)
			fmt.Fprintln(w, "Agent Config:")
			for _, line := range strings.Split(strings.TrimRight(string(cfgBytes), "\n"), "\n") {
				fmt.Fprintf(w, "  %s\n", line)
			}
		}
	}

	return w.Flush()
}

// printAllowedDomains prints the agent's own allowed domains; nothing when it uses the environment default.
func printAllowedDomains(w io.Writer, hosts *[]string) {
	if hosts == nil {
		return
	}
	list := "platform only"
	if len(*hosts) > 0 {
		list = strings.Join(*hosts, ", ")
	}
	fmt.Fprintf(w, "Allowed domains:\t%s\n", list)
}

func printAgentIdentity(w io.Writer, description string, appearance *deployment.AgentAppearance) {
	if description != "" {
		fmt.Fprintf(w, "Description:\t%s\n", description)
	}
	if appearance != nil {
		fmt.Fprintf(w, "Avatar:\t%s, %s\n", appearance.Icon, appearance.Color)
	}
}

func PrintAgentRevision(out io.Writer, rev *deployment.AgentRevisionResponse) error {
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "Revision:\t%d\n", rev.Revision)
	if rev.StackId != "" {
		fmt.Fprintf(w, "Stack Id:\t%s\n", rev.StackId)
	}
	fmt.Fprintf(w, "Status:\t%s\n", rev.Status)
	if rev.Updated != "" {
		fmt.Fprintf(w, "Updated:\t%s\n", LocalTime(rev.Updated))
	}
	printRevisionAttribution(w, rev.RevisionMeta)

	printAgentIdentity(w, rev.Description, rev.Appearance)
	fmt.Fprintf(w, "Id:\t%s\n", rev.Id)
	fmt.Fprintf(w, "Version:\t%s\n", rev.Version)

	printEndpoint(w, rev.Endpoint)
	printAllowedDomains(w, rev.AllowedDomains)
	if len(rev.Env) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Environment:")
		for _, e := range rev.Env {
			fmt.Fprintf(w, "  %s=%s\n", e.Name, formatEnvValue(e))
		}
	}

	if len(rev.SecretRefs) > 0 {
		names := make([]string, len(rev.SecretRefs))
		for i, ref := range rev.SecretRefs {
			names[i] = ref.SecretName
		}
		fmt.Fprintln(w)
		fmt.Fprintf(w, "Secrets:\t%s\n", strings.Join(names, ", "))
	}

	if rev.Schedule != nil {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Schedule:")
		if rev.Schedule.Uptime != "" {
			fmt.Fprintf(w, "  Uptime:\t%s\n", rev.Schedule.Uptime)
		}
		if rev.Schedule.Downtime != "" {
			fmt.Fprintf(w, "  Downtime:\t%s\n", rev.Schedule.Downtime)
		}
		if rev.Schedule.Timezone != "" {
			fmt.Fprintf(w, "  Timezone:\t%s\n", rev.Schedule.Timezone)
		}
	}

	if rev.AgentConfig != nil {
		cfgBytes, err := yaml.Marshal(rev.AgentConfig)
		if err == nil && len(cfgBytes) > 0 {
			fmt.Fprintln(w)
			fmt.Fprintln(w, "Agent Config:")
			for _, line := range strings.Split(strings.TrimRight(string(cfgBytes), "\n"), "\n") {
				fmt.Fprintf(w, "  %s\n", line)
			}
		}
	}

	return w.Flush()
}

func PrintAgentCatalog(out io.Writer, agents []deployment.CatalogAgent) error {
	if len(agents) == 0 {
		fmt.Fprintln(out, "No agents available.")
		return nil
	}

	headers := []string{"AGENT TYPE"}
	rows := make([][]string, len(agents))
	for i, a := range agents {
		rows[i] = []string{a.Id}
	}

	return PrintTable(out, headers, rows)
}

func PrintAgentVersions(out io.Writer, agentId string, versions []string) error {
	if len(versions) == 0 {
		fmt.Fprintf(out, "No versions found for agent type %q.\n", agentId)
		return nil
	}

	headers := []string{"VERSION"}
	rows := make([][]string, len(versions))
	for i, v := range versions {
		rows[i] = []string{v}
	}

	return PrintTable(out, headers, rows)
}

func PrintCompatibilityMatrix(
	out io.Writer,
	matrix []platform.CompatibilityEntry,
	asJSON bool,
) error {
	if asJSON {
		return PrintStructuredJSON(out, matrix)
	}

	if len(matrix) == 0 {
		fmt.Fprintln(out, "No compatibility data available.")
		return nil
	}

	headers := []string{"AGENT VERSION", "SCHEMA VERSION"}
	rows := make([][]string, len(matrix))
	for i, e := range matrix {
		rows[i] = []string{e.AgentVersion, e.SchemaVersion}
	}

	return PrintTable(out, headers, rows)
}
