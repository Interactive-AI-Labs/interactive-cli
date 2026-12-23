package cmd

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/files"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/session"
	"github.com/spf13/cobra"
)

var (
	agentProject      string
	agentOrganization string

	agentId      string
	agentVersion string
	agentFile    string

	agentEndpoint       bool
	agentEnvVars        []string
	agentSecretRefs     []string
	agentMcpNames       []string
	agentMcpId          string
	agentMcpEndpoint    string
	agentDetachMcpNames []string

	agentScheduleUptime   string
	agentScheduleDowntime string
	agentScheduleTimezone string

	agentClearSchedule       bool
	agentClearEnv            bool
	agentClearSecret         bool
	agentClearStackId        bool
	agentClearAllowedDomains bool

	agentAllowedDomains []string

	agentExpectRevision int
	agentShowDiff       bool
	agentForce          bool

	agentStackId string

	agentDescription string
	agentIcon        string
	agentColor       string

	agentListJSON      bool
	agentListYAML      bool
	agentListWatch     bool
	agentDescribeJSON  bool
	agentDescribeYAML  bool
	agentDescribeWatch bool
)

var (
	agentSchemaVersion string
	agentSchemaJSON    bool
	agentSchemaYAML    bool
)

const (
	groupAgentProject    = "agent-project"
	groupAgentConfig     = "agent-config"
	groupAgentManage     = "agent-manage"
	groupAgentActions    = "agent-actions"
	groupAgentGovernance = "agent-governance"
)

// agentHelpOrder follows agentPages' sidebar-style sections.
var agentHelpOrder = []string{
	"describe", "update", "revisions", "diff", "schema", "catalog", "compatibility-matrix",
	"activate", "deactivate", "restart", "delete", "port-forward",
	"chat", "replay", "routines", "conversations", "events",
	"overview", "activity", "analytics", "sessions", "traces", "observations", "logs", "log-fields",
}

var agentsCmd = &cobra.Command{
	Use:         "agents",
	Aliases:     []string{"agent"},
	Short:       "Deploy AI agents with policies, routines, and connectors",
	GroupID:     groupAgents,
	Long:        `Manage deployment of agents to InteractiveAI projects.`,
	Annotations: map[string]string{},
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 || args[0] == "help" {
			return nil
		}
		for _, p := range agentPages {
			if slices.Contains(p.top, args[0]) {
				return fmt.Errorf(
					"%q is not an agents command: run 'iai %s list --agent <agent_name>'",
					args[0],
					args[0],
				)
			}
		}
		msg := fmt.Sprintf("unknown command %q for \"iai agents\"", args[0])
		cmd.SuggestionsMinimumDistance = 2 // cobra's default, set only on its own lookup path
		if hints := cmd.SuggestionsFor(args[0]); len(hints) > 0 {
			msg += "\n\nDid you mean this?\n\t" + strings.Join(hints, "\n\t")
		}
		return fmt.Errorf("%s\n\nSee 'iai agents --help'", msg)
	},
	RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
}

var agentCreateCmd = &cobra.Command{
	Use:     "create <agent_name>",
	Short:   "Create an agent in a project",
	GroupID: groupAgentProject,
	Long: `Create an agent in a specific project.

The --file flag takes a YAML file matching the agent_config schema. Pass the
agent name as the positional argument and id/version/env/secrets/endpoint/schedule
via flags; do not include them inside the file.

The config schema depends on the agent version. Run
'iai agents compatibility-matrix' to find which schema version applies, then
'iai agents schema --schema-version <schema>' to see the expected fields.

Routines and policies referenced in the config must already exist in the project
and should be validated against the matching schema version (see --schema-version
on their create/update commands).

Env names starting with IAI_MCP_ are reserved.`,
	Example: `  iai agents create chat-agent --id interactive-agent --version 0.0.1 --file agent-config.yaml
  iai agents create chat-agent --id interactive-agent --version 0.0.1 --file agent-config.yaml --endpoint
  iai agents create chat-agent --id interactive-agent --version 0.0.1 --file agent-config.yaml --secret api-keys --env LOG_LEVEL=info
  iai agents create chat-agent --id interactive-agent --version 0.0.1 --file agent-config.yaml --mcp tools-dev --mcp-id tools
  iai agents create chat-agent --id interactive-agent --version 0.0.1 --file agent-config.yaml --mcp tools-dev --mcp-endpoint public`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		agentName := strings.TrimSpace(args[0])

		mcpRefs, err := inputs.McpRefsFor(
			agentMcpNames,
			agentMcpId,
			cmd.Flags().Changed("mcp-id"),
			agentMcpEndpoint,
			cmd.Flags().Changed("mcp-endpoint"),
		)
		if err != nil {
			return err
		}

		pCtx, _, deployClient, err := resolveProject(cmd.Context(), agentOrganization, agentProject)
		if err != nil {
			return err
		}

		reqBody, err := inputs.BuildAgentRequestBody(inputs.AgentInput{
			Id:               agentId,
			Version:          agentVersion,
			FilePath:         agentFile,
			Endpoint:         agentEndpoint,
			EnvVars:          agentEnvVars,
			SecretRefs:       agentSecretRefs,
			ScheduleUptime:   agentScheduleUptime,
			ScheduleDowntime: agentScheduleDowntime,
			ScheduleTimezone: agentScheduleTimezone,
			StackId:          agentStackId,
			McpRefs:          mcpRefs,
			AllowedDomains:   agentAllowedDomains,
		})
		if err != nil {
			return err
		}

		fmt.Fprintln(out)
		fmt.Fprintf(out, "Submitting create request for agent %q...\n", agentName)

		serverMessage, warning, err := deployClient.CreateAgent(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			agentName,
			reqBody,
		)
		if err != nil {
			return err
		}

		if serverMessage != "" {
			fmt.Fprintln(out, serverMessage)
		}
		if warning != "" {
			fmt.Fprintf(cmd.ErrOrStderr(), "Warning: %s\n", warning)
		}

		return nil
	},
}

var agentUpdateCmd = &cobra.Command{
	Use:     "update <agent_name>",
	Short:   "Update an agent in a project",
	GroupID: groupAgentConfig,
	Long: `Update an agent in a specific project.

Only the flags you pass are applied; everything else is left at its current
value.

--file takes a YAML file matching the agent_config schema and replaces the
entire agent config in full when provided (no per-field merge). The config
schema depends on the agent version — run 'iai agents compatibility-matrix'
to find which schema version applies, then 'iai agents schema --schema-version <schema>'
to see the expected fields.

When upgrading to a new agent version with a different schema, update your
routines and policies first using --schema-version on their create/update
commands, then update the agent with the new config and version.

Lists (--env, --secret) replace their user-managed values when provided — pass
every value you want to keep. Env names starting with IAI_MCP_ are reserved.

For schedules, passing --schedule-uptime auto-clears any existing downtime,
and --schedule-downtime auto-clears any existing uptime. Pass --schedule-timezone
alongside either to change the timezone.

Use --clear-env, --clear-secret, --clear-schedule, --clear-stack-id, or
--clear-allowed-domains to remove those configurations entirely.

--description, --icon and --color set the agent's identity, as Edit Agent →
Identity does in the platform.

Before applying, the CLI prints deploy-awareness output to stderr: the live
revision this update replaces; the names of any env vars or secret refs that
--env/--secret would drop from the live agent (the flags replace the entire
list); and — when the update replaces the agent config — a summary of
content pin changes (a stale local manifest silently reverts colleagues'
work). The update is refused when it would downgrade or remove a live
content pin, or drop live env vars or secret refs via --env/--secret; pass
--force to apply anyway. --clear-env and --clear-secret never trigger the
gate: clearing is explicit intent. Changes in unrecognized pin-shaped config
sections warn without blocking. An agent that is not deployed is refused;
otherwise the checks fail open when live state cannot be fetched. Use
--expect-revision to fail instead when the live revision differs from what
you expect, and --show-diff for a full live-vs-incoming config diff.`,
	Example: `  iai agents update chat-agent --version 0.0.3
  iai agents update chat-agent --file agent-config.yaml
  iai agents update chat-agent --file agent-config.yaml --expect-revision 13
  iai agents update chat-agent --file agent-config.yaml --show-diff
  iai agents update chat-agent --endpoint=false
  iai agents update chat-agent --schedule-uptime "Mon-Fri 07:30-20:30" --schedule-timezone Europe/Berlin
  iai agents update chat-agent --clear-schedule
  iai agents update chat-agent --stack-id my-stack
  iai agents update chat-agent --clear-stack-id
  iai agents update chat-agent --description "Answers order and returns questions"
  iai agents update chat-agent --icon boxy --color lagoon
  iai agents update chat-agent --mcp github
  iai agents update chat-agent --mcp tools-dev --mcp-id tools
  iai agents update chat-agent --mcp tools-dev --mcp-endpoint public
  iai agents update chat-agent --detach-mcp stripe`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		errW := cmd.ErrOrStderr()
		agentName := strings.TrimSpace(args[0])

		mcpRefs, err := inputs.McpRefsFor(
			agentMcpNames,
			agentMcpId,
			cmd.Flags().Changed("mcp-id"),
			agentMcpEndpoint,
			cmd.Flags().Changed("mcp-endpoint"),
		)
		if err != nil {
			return err
		}

		pCtx, apiClient, deployClient, err := resolveProject(
			cmd.Context(),
			agentOrganization,
			agentProject,
		)
		if err != nil {
			return err
		}

		patch, err := inputs.BuildAgentUpdatePatch(inputs.AgentInput{
			Id:               agentId,
			Version:          agentVersion,
			FilePath:         agentFile,
			Endpoint:         agentEndpoint,
			EnvVars:          agentEnvVars,
			SecretRefs:       agentSecretRefs,
			ScheduleUptime:   agentScheduleUptime,
			ScheduleDowntime: agentScheduleDowntime,
			ScheduleTimezone: agentScheduleTimezone,
			StackId:          agentStackId,
			Description:      agentDescription,
			Icon:             agentIcon,
			Color:            agentColor,
			McpRefs:          mcpRefs,
			DetachMcpNames:   agentDetachMcpNames,
			AllowedDomains:   agentAllowedDomains,
		}, agentClearEnv, agentClearSecret, agentClearSchedule, agentClearStackId, agentClearAllowedDomains, cmd.Flags().Changed)
		if err != nil {
			return err
		}

		mcpOverlay := (cmd.Flags().Changed("mcp") ||
			cmd.Flags().Changed("detach-mcp")) &&
			!cmd.Flags().Changed("file")
		if len(patch) == 0 && !mcpOverlay {
			return fmt.Errorf("no fields to update; pass at least one flag")
		}
		if agentShowDiff {
			if _, replacesConfig := patch["agentConfig"]; !replacesConfig && !mcpOverlay {
				return fmt.Errorf("--show-diff requires --file, --mcp, or --detach-mcp")
			}
		}

		live, liveErr := deployClient.DescribeAgent(
			cmd.Context(), pCtx.orgId, pCtx.projectId, agentName,
		)
		if err := notDeployedError(agentName, pCtx, liveErr, func() error {
			_, err := apiClient.GetAgentDraft(cmd.Context(), pCtx.projectId, agentName)
			return err
		}); err != nil {
			return err
		}

		if mcpOverlay {
			if liveErr != nil {
				return liveErr
			}
			// Overlay mutates in place; copy so pin/diff still see live state.
			liveCopy, copyErr := cloneJSON(live.AgentConfig)
			if copyErr != nil {
				return fmt.Errorf("failed to copy agent config: %w", copyErr)
			}
			detached, detachErr := inputs.DetachMcpRefs(liveCopy, agentDetachMcpNames)
			if detachErr != nil {
				return detachErr
			}
			augmented, injectErr := inputs.InjectMcpRefs(detached, mcpRefs)
			if injectErr != nil {
				return injectErr
			}
			raw, marshalErr := json.Marshal(augmented)
			if marshalErr != nil {
				return fmt.Errorf("failed to encode agent config: %w", marshalErr)
			}
			patch["agentConfig"] = json.RawMessage(raw)
		}

		var liveRevision int
		var liveUpdated string
		if liveErr == nil {
			liveUpdated = live.Updated
			if live.Revision != nil {
				liveRevision = *live.Revision
			}
		}
		if err := runUpdatePreflight(
			errW, liveRevision, liveUpdated, liveErr,
			cmd.Flags().Changed("expect-revision"), agentExpectRevision,
		); err != nil {
			return err
		}
		var droppedEntries, pinRollback bool
		if liveErr == nil {
			droppedEntries = printDroppedEnvSecretWarnings(
				errW,
				cmd.Flags().Changed("env"), cmd.Flags().Changed("secret"),
				live.Env, live.SecretRefs,
				agentEnvVars, agentSecretRefs,
			)
		}
		if rawCfg, ok := patch["agentConfig"]; ok && liveErr == nil {
			pinRollback = printConfigPreflight(errW, live.AgentConfig, rawCfg, agentShowDiff)
		}
		if err := checkUpdateGates(agentForce, pinRollback, droppedEntries); err != nil {
			return err
		}

		fmt.Fprintln(out)
		fmt.Fprintf(out, "Submitting update request for agent %q...\n", agentName)

		serverMessage, warning, err := deployClient.PatchAgent(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			agentName,
			patch,
		)
		if err != nil {
			return err
		}

		if serverMessage != "" {
			fmt.Fprintln(out, serverMessage)
		}
		if warning != "" {
			fmt.Fprintf(cmd.ErrOrStderr(), "Warning: %s\n", warning)
		}

		return nil
	},
}

var agentListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List agents in a project",
	GroupID: groupAgentProject,
	Long: `List agents in a specific project, including drafts saved in the platform's
Build wizard (status draft). A draft named like a deployed agent is not listed.
The selected agent is marked with *.`,
	Example: `  iai agents list
  iai agents list -p my-project
  iai agents list --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		pCtx, apiClient, deployClient, err := resolveProject(
			cmd.Context(), agentOrganization, agentProject,
		)
		if err != nil {
			return err
		}
		selected, err := selectedAgent(agentOrganization, agentProject)
		if err != nil {
			return err
		}

		render := func(ctx context.Context, w io.Writer) error {
			agents, err := deployClient.ListAgents(ctx, pCtx.orgId, pCtx.projectId, "")
			if err != nil {
				return err
			}
			if drafts, err := apiClient.ListAgentDrafts(ctx, pCtx.projectId); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "warning: drafts not listed: %v\n", err)
			} else {
				agents = withDrafts(agents, drafts)
			}
			if agentListJSON {
				return output.PrintStructuredJSON(w, agents)
			}
			if agentListYAML {
				return output.PrintStructuredYAML(w, agents)
			}
			return output.PrintAgentList(w, agents, selected)
		}

		if agentListWatch {
			return runWatch(cmd, render)
		}
		return render(cmd.Context(), out)
	},
}

var agentSelectClear bool

var agentSelectCmd = &cobra.Command{
	Use:     "select [agent_name]",
	Aliases: []string{"set"},
	Short:   "Select an agent for subsequent commands",
	GroupID: groupAgentProject,
	Long: `Select an agent by name and store it in the local CLI configuration so other
commands can use it without specifying the agent each time. Commands that operate
on a single agent default to it, except create, update, activate, restart,
deactivate and delete, as do list commands that take --agent. Selecting another
organization or project clears the selected agent.`,
	Example: `  iai agents select my-agent
  iai agents select --clear`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		if agentSelectClear {
			if len(args) > 0 {
				return errors.New("pass an agent name or --clear, not both")
			}
			if err := files.SelectAgent(cfgDirName, ""); err != nil {
				return fmt.Errorf("failed to clear selected agent: %w", err)
			}
			fmt.Fprintln(out, "Cleared the selected agent")
			return nil
		}
		var agentName string
		if len(args) > 0 {
			agentName = strings.TrimSpace(args[0])
		}
		if agentName == "" {
			return errors.New("agent name is required: pass the agent name, or --clear")
		}

		pCtx, apiClient, deployClient, err := resolveProject(
			cmd.Context(), agentOrganization, agentProject,
		)
		if err != nil {
			return err
		}
		selected, err := session.NewSession(cfgDirName).
			IsSelectedProject(pCtx.orgName, pCtx.projectName)
		if err != nil {
			return err
		}
		if !selected {
			return fmt.Errorf(
				"project %q of organization %q is not the selected project: select it first with 'iai organizations select' and 'iai projects select'",
				pCtx.projectName,
				pCtx.orgName,
			)
		}

		if _, err := describeAgentOrDraft(
			cmd.Context(), apiClient, deployClient, pCtx, agentName,
		); err != nil {
			return fmt.Errorf("failed to resolve agent %q: %w", agentName, err)
		}

		if err := files.SelectAgent(cfgDirName, agentName); err != nil {
			return fmt.Errorf("failed to store selected agent: %w", err)
		}

		fmt.Fprintf(out, "Selected agent %s\n", agentName)
		return nil
	},
}

var agentDescribeRevision int

var agentDescribeCmd = &cobra.Command{
	Use:     "describe [agent_name]",
	Aliases: []string{"desc"},
	Short:   "Describe an agent in detail",
	GroupID: groupAgentConfig,
	Long: `Show detailed information about a specific agent including its configuration.

Endpoint shows Private (name:port), reachable only within the project, and
Public, the externally accessible hostname, shown when the agent was created or
updated with --endpoint.

In Agent Config, each attached mcp shows the endpoint the agent dials it on: an
entry with endpoint: public uses the mcp's public endpoint, one without endpoint its
private one.

Secret-backed environment variables show <secret: name/key>, not the secret value.

An agent that is only a draft from the platform's Build wizard shows status
draft and its saved configuration.

Use --revision to view a specific past revision instead of the current state.
Past revision output includes server-recorded actor and source attribution when available.` + "\n\n" + selectedAgentHelp,
	Example: `  iai agents describe my-agent
  iai agents describe my-agent --revision 3
  iai agents describe my-agent --yaml`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		agentName, _, err := agentArg(args, 1, agentOrganization, agentProject)
		if err != nil {
			return err
		}

		pCtx, apiClient, deployClient, err := resolveProject(
			cmd.Context(), agentOrganization, agentProject,
		)
		if err != nil {
			return err
		}

		if agentDescribeRevision > 0 {
			rev, err := deployClient.DescribeAgentRevision(
				cmd.Context(),
				pCtx.orgId,
				pCtx.projectId,
				agentName,
				agentDescribeRevision,
			)
			if err != nil {
				return err
			}
			if agentDescribeJSON {
				return output.PrintStructuredJSON(out, rev)
			}
			if agentDescribeYAML {
				return output.PrintStructuredYAML(out, rev)
			}
			return output.PrintAgentRevision(out, rev)
		}

		render := func(ctx context.Context, w io.Writer) error {
			agent, err := describeAgentOrDraft(ctx, apiClient, deployClient, pCtx, agentName)
			if err != nil {
				return err
			}
			if agentDescribeJSON {
				return output.PrintStructuredJSON(w, agent)
			}
			if agentDescribeYAML {
				return output.PrintStructuredYAML(w, agent)
			}
			return output.PrintAgentDescribe(w, agent)
		}

		if agentDescribeWatch {
			return runWatch(cmd, render)
		}
		return render(cmd.Context(), out)
	},
}

var agentDeleteCmd = &cobra.Command{
	Use:     "delete <agent_name>",
	Short:   "Delete an agent from a project",
	GroupID: groupAgentManage,
	Long:    `Delete an agent from a specific project.`,
	Example: `  iai agents delete my-agent`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		agentName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(cmd.Context(), agentOrganization, agentProject)
		if err != nil {
			return err
		}

		fmt.Fprintln(out)
		fmt.Fprintf(out, "Submitting delete request for agent %q...\n", agentName)

		serverMessage, err := deployClient.DeleteAgent(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			agentName,
		)
		if err != nil {
			return err
		}

		if serverMessage != "" {
			fmt.Fprintln(out, serverMessage)
		}

		return nil
	},
}

var agentRestartCmd = &cobra.Command{
	Use:     "restart <agent_name>",
	Short:   "Restart an agent in a project",
	GroupID: groupAgentManage,
	Long:    `Restart an agent in a specific project.`,
	Example: `  iai agents restart my-agent`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		agentName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(cmd.Context(), agentOrganization, agentProject)
		if err != nil {
			return err
		}

		fmt.Fprintln(out)
		fmt.Fprintf(out, "Submitting restart request for agent %q...\n", agentName)

		serverMessage, err := deployClient.RestartAgent(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			agentName,
		)
		if err != nil {
			return err
		}

		if serverMessage != "" {
			fmt.Fprintln(out, serverMessage)
		}

		return nil
	},
}

var agentDeactivateCmd = &cobra.Command{
	Use:     "deactivate <agent_name>",
	Short:   "Deactivate an agent in a project",
	GroupID: groupAgentManage,
	Long: `Deactivate an agent, stopping all running instances. The current configuration
is preserved and will be restored when the agent is activated again.`,
	Example: `  iai agents deactivate my-agent`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		agentName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(),
			agentOrganization,
			agentProject,
		)
		if err != nil {
			return err
		}

		fmt.Fprintln(out)
		fmt.Fprintf(out, "Submitting deactivate request for agent %q...\n", agentName)

		serverMessage, err := deployClient.DeactivateAgent(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			agentName,
		)
		if err != nil {
			return err
		}

		if serverMessage != "" {
			fmt.Fprintln(out, serverMessage)
		}

		return nil
	},
}

var agentActivateCmd = &cobra.Command{
	Use:     "activate <agent_name>",
	Short:   "Activate a deactivated agent in a project",
	GroupID: groupAgentManage,
	Long:    `Activate a deactivated agent, restoring it to its previous configuration.`,
	Example: `  iai agents activate my-agent`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		agentName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(),
			agentOrganization,
			agentProject,
		)
		if err != nil {
			return err
		}

		fmt.Fprintln(out)
		fmt.Fprintf(out, "Submitting activate request for agent %q...\n", agentName)

		serverMessage, err := deployClient.ActivateAgent(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			agentName,
		)
		if err != nil {
			return err
		}

		if serverMessage != "" {
			fmt.Fprintln(out, serverMessage)
		}

		return nil
	},
}

var (
	agentLogsFollow     bool
	agentLogsSince      string
	agentLogsStartTime  string
	agentLogsEndTime    string
	agentLogsRaw        bool
	agentLogsDecode     bool
	agentLogsFields     []string
	agentLogsAllFields  bool
	agentLogsTimestamps bool
	agentLogsLimit      int
	agentLogsMessage    string
	agentLogsLevel      string
	agentLogsSummary    bool
)

var agentLogsCmd = &cobra.Command{
	Use:     "logs [agent_name]",
	Short:   "Show logs for an agent",
	GroupID: groupAgentGovernance,
	Long: `Show logs for an agent in a project.

Returns up to 1000 log entries in chronological order by default; use
--limit to request up to 5000.

Structured (JSON) logs are automatically formatted: the level and message
fields are extracted and displayed as "LEVEL message". Use --fields or
--all-fields to include additional top-level fields after the message. Use
--raw for exact server JSON, or --decode to decode embedded JSON strings into
nested JSON values.` + "\n\n" + selectedAgentHelp,
	Example: `  iai agents logs my-agent
  iai agents logs my-agent --follow
  iai agents logs my-agent --since 30m
  iai agents logs my-agent --timestamps
  iai agents logs my-agent --since 30m --level error --message 'timeout|failed'
  iai agents logs my-agent --since 24h --summary
  iai agents logs my-agent --start-time 2026-01-01T00:00:00Z --end-time 2026-01-01T01:00:00Z`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		agentName, _, err := agentArg(args, 1, agentOrganization, agentProject)
		if err != nil {
			return err
		}

		ctx := cmd.Context()
		if agentLogsFollow {
			var stop func()
			ctx, stop = signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()
		}

		timeout := 1 * time.Minute
		if agentLogsFollow {
			timeout = 0
		}

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(), agentOrganization, agentProject,
			resolveOpts{deployTimeout: timeout},
		)
		if err != nil {
			return err
		}

		opts := deployment.LogsOptions{
			Follow:    agentLogsFollow,
			Since:     agentLogsSince,
			StartTime: agentLogsStartTime,
			EndTime:   agentLogsEndTime,
			Limit:     agentLogsLimit,
			Message:   agentLogsMessage,
			Level:     agentLogsLevel,
		}

		if agentLogsSummary {
			if opts.Since+opts.StartTime+opts.EndTime == "" {
				opts.Since = "24h" // the platform's Logs page counts the last 24h
			}
			summary, err := deployClient.GetAgentLogSummary(
				ctx, pCtx.orgId, pCtx.projectId, agentName, opts,
			)
			if err != nil {
				return err
			}
			return output.PrintRawJSON(out, summary)
		}

		logsResp, err := deployClient.GetAgentLogs(ctx, pCtx.orgId, pCtx.projectId, agentName, opts)
		if err != nil {
			return err
		}
		defer logsResp.Body.Close()

		meta := output.LogsMeta{
			Start:     logsResp.Start,
			End:       logsResp.End,
			Truncated: logsResp.Truncated,
			Empty:     logsResp.Empty,
			Limit:     logsResp.Limit,
		}
		fmtOpts := output.LogFormatOptions{
			Raw:        agentLogsRaw || agentLogsDecode,
			Decode:     agentLogsDecode,
			Fields:     agentLogsFields,
			AllFields:  agentLogsAllFields,
			Timestamps: agentLogsTimestamps,
		}
		err = output.PrintLogStream(out, logsResp.Body, true, meta, fmtOpts)
		if agentLogsFollow && ctx.Err() != nil {
			return nil
		}
		return err
	},
}

var agentCatalogCmd = &cobra.Command{
	Use:     "catalog [agent_type]",
	Short:   "List available agent types and versions",
	GroupID: groupAgentConfig,
	Long: `List agent types available in the catalog.

Without arguments, lists all available agent types.
With an agent type, lists its versions.`,
	Example: `  iai agents catalog
  iai agents catalog interactive-agent`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		cookies, err := files.LoadSessionCookies(cfgDirName, sessionFileName)
		if err != nil {
			return fmt.Errorf("failed to load session: %w", err)
		}

		deployClient, err := deployment.NewDeploymentClient(
			deploymentHostname,
			defaultHTTPTimeout,
			token,
			apiKey,
			cookies,
		)
		if err != nil {
			return err
		}

		if len(args) == 0 {
			agents, err := deployClient.ListCatalogAgents(cmd.Context())
			if err != nil {
				return err
			}
			return output.PrintAgentCatalog(out, agents)
		}

		id := strings.TrimSpace(args[0])
		versions, err := deployClient.ListCatalogAgentVersions(cmd.Context(), id)
		if err != nil {
			return err
		}
		return output.PrintAgentVersions(out, id, versions)
	},
}

var agentSchemaCmd = &cobra.Command{
	Use:     "schema",
	Short:   "Display the JSON Schema for agent configuration",
	GroupID: groupAgentConfig,
	Long: `Fetch and display the JSON Schema for the agent_config block.

Defaults to the latest schema version. Use --schema-version to fetch a specific
version (run 'iai agents compatibility-matrix' to see available versions).

Use --json or --yaml for structured schema output.`,
	Example: `  iai agents schema
  iai agents schema --schema-version 2.1.0
  iai agents schema --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		cookies, err := files.LoadSessionCookies(cfgDirName, sessionFileName)
		if err != nil {
			return fmt.Errorf("failed to load session: %w", err)
		}

		apiClient, err := platform.NewAPIClient(
			hostname,
			defaultHTTPTimeout,
			token,
			apiKey,
			cookies,
		)
		if err != nil {
			return err
		}

		result, err := apiClient.GetAgentSchema(cmd.Context(), agentSchemaVersion)
		if err != nil {
			return err
		}

		if agentSchemaJSON {
			return output.PrintStructuredJSON(out, result)
		}
		if agentSchemaYAML {
			return output.PrintStructuredYAML(out, result)
		}

		return output.PrintSchemaPretty(out, result.Schema, result.SchemaVersion)
	},
}

var (
	agentCompatibilityMatrixJSON bool
	agentCompatibilityMatrixYAML bool
)

var agentCompatibilityMatrixCmd = &cobra.Command{
	Use:     "compatibility-matrix",
	Short:   "Show agent version to schema version compatibility",
	GroupID: groupAgentConfig,
	Long: `Display the compatibility matrix between agent versions and schema versions.

Each agent version requires a specific config schema. Use this command to find
the schema version for your target agent version, then run
'iai agents schema --schema-version <schema>' to see the expected config fields.

Prompt types (routines, policies, etc.) also support versioned schemas — use
--schema-version on their create/update commands to validate against the
matching version.

By default, output is a formatted table. Use --json for machine-readable output.`,
	Example: `  iai agents compatibility-matrix
  iai agents compatibility-matrix --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		matrix, err := platform.GetAgentCompatibilityMatrix(
			cmd.Context(),
			hostname,
			defaultHTTPTimeout,
		)
		if err != nil {
			return err
		}

		if agentCompatibilityMatrixYAML {
			return output.PrintStructuredYAML(out, matrix)
		}

		return output.PrintCompatibilityMatrix(out, matrix, agentCompatibilityMatrixJSON)
	},
}

var agentRevisionsCmd = &cobra.Command{
	Use:     "revisions [agent_name]",
	Aliases: []string{"revs"},
	Short:   "List revisions of an agent",
	GroupID: groupAgentConfig,
	Long: `Show past revisions of an agent, sorted newest-first.
Up to 50 revisions are retained per agent. Server-recorded actor and source
metadata is shown when available.` + "\n\n" + selectedAgentHelp,
	Example: `  iai agents revisions my-agent`,
	Args:    cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		agentName, _, err := agentArg(args, 1, agentOrganization, agentProject)
		if err != nil {
			return err
		}

		pCtx, _, deployClient, err := resolveProject(cmd.Context(), agentOrganization, agentProject)
		if err != nil {
			return err
		}

		revisions, err := deployClient.ListAgentRevisions(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			agentName,
		)
		if err != nil {
			return err
		}

		return output.PrintRevisions(out, revisions)
	},
}

var agentDiffCmd = &cobra.Command{
	Use:     "diff [agent_name] <revision_a> <revision_b>",
	Short:   "Compare two revisions of an agent",
	GroupID: groupAgentConfig,
	Long:    `Show the differences between two revisions of an agent.` + "\n\n" + selectedAgentHelp,
	Example: `  iai agents diff my-agent 1 3`,
	Args:    cobra.RangeArgs(2, 3),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		agentName, rest, err := agentArg(args, 3, agentOrganization, agentProject)
		if err != nil {
			return err
		}
		labelA, labelB := rest[0], rest[1]

		revA, err := inputs.ParseRevisionArg(labelA)
		if err != nil {
			return err
		}
		revB, err := inputs.ParseRevisionArg(labelB)
		if err != nil {
			return err
		}

		pCtx, _, deployClient, err := resolveProject(cmd.Context(), agentOrganization, agentProject)
		if err != nil {
			return err
		}

		a, err := deployClient.DescribeAgentRevision(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			agentName,
			revA,
		)
		if err != nil {
			return err
		}

		b, err := deployClient.DescribeAgentRevision(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			agentName,
			revB,
		)
		if err != nil {
			return err
		}

		return output.PrintRevisionDiff(out, labelA, a, labelB, b)
	},
}

var (
	agentPFPort      int
	agentPFLocalPort int
)

var agentPortForwardCmd = &cobra.Command{
	Use:     "port-forward [agent_name]",
	Short:   "Forward a local port to an agent",
	GroupID: groupAgentManage,
	Long: `Open a local TCP listener and tunnel traffic to an agent running in
the platform.

The remote port defaults to the agent's configured port. Use --port to
override. Use --local-port to choose the local listening port (defaults to
--port when set, or an available OS-assigned port otherwise).` + "\n\n" + selectedAgentHelp,
	Example: `  iai agents port-forward my-agent
  iai agents port-forward my-agent --port 8080
  iai agents port-forward my-agent --port 8080 --local-port 9090`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		agentName, _, err := agentArg(args, 1, agentOrganization, agentProject)
		if err != nil {
			return err
		}
		localPort := agentPFLocalPort
		if localPort == 0 {
			localPort = agentPFPort
		}
		return runPortForward(cmd.Context(), portForwardOpts{
			resourceType: "agents",
			resourceName: agentName,
			remotePort:   agentPFPort,
			localPort:    localPort,
			org:          agentOrganization,
			project:      agentProject,
		})
	},
}

var agentLogFieldsSince string

var agentLogFieldsCmd = &cobra.Command{
	Use:     "log-fields [agent_name]",
	Short:   "List available fields in structured logs",
	GroupID: groupAgentGovernance,
	Long: `Scan recent logs and list the extra top-level fields present in structured (JSON) log entries.

Use the reported field names with 'iai agents logs --fields' to include them in output.` + "\n\n" + selectedAgentHelp,
	Example: `  iai agents log-fields my-agent
  iai agents log-fields my-agent --since 1h`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		agentName, _, err := agentArg(args, 1, agentOrganization, agentProject)
		if err != nil {
			return err
		}

		since := agentLogFieldsSince

		pCtx, _, deployClient, err := resolveProject(cmd.Context(), agentOrganization, agentProject)
		if err != nil {
			return err
		}

		opts := deployment.LogsOptions{Since: since}
		logsResp, err := deployClient.GetAgentLogs(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			agentName,
			opts,
		)
		if err != nil {
			return err
		}
		defer logsResp.Body.Close()

		if logsResp.Empty {
			output.PrintNoLogsFound(cmd.ErrOrStderr(), logsResp.Start, logsResp.End)
			return nil
		}

		fields, err := output.DiscoverLogFields(logsResp.Body)
		if err != nil {
			return err
		}
		if err := output.PrintLogFields(out, fields); err != nil {
			return err
		}
		if logsResp.Truncated {
			output.PrintLogFieldDiscoveryTruncationWarning(cmd.ErrOrStderr(), logsResp.Limit)
		}
		return nil
	},
}

func cloneJSON(v any) (any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func init() {
	// Flags for "agents create"
	agentCreateCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentCreateCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")
	agentCreateCmd.Flags().
		StringVar(&agentId, "id", "", "Agent type from the marketplace (e.g. interactive-agent)")
	agentCreateCmd.Flags().
		StringVar(&agentVersion, "version", "", "Agent image version to deploy (e.g. 0.0.1)")
	agentCreateCmd.Flags().
		StringVar(&agentFile, "file", "", "Path to YAML file matching the agent_config schema (run 'iai agents schema' to see it)")
	agentCreateCmd.Flags().
		BoolVar(&agentEndpoint, "endpoint", false, "Expose the agent publicly at <agent-name>-<project-hash>.interactive.ai")
	agentCreateCmd.Flags().
		StringArrayVar(&agentEnvVars, "env", nil, "Environment variable (NAME=VALUE); can be repeated")
	agentCreateCmd.Flags().
		StringArrayVar(&agentSecretRefs, "secret", nil, "Secret to inject as environment variables; can be repeated")
	agentCreateCmd.Flags().
		StringVar(&agentScheduleUptime, "schedule-uptime", "", "When the agent should be running (mutually exclusive with --schedule-downtime). Format: comma-separated entries of DAY_FROM-DAY_TO HH:MM-HH:MM. Example: 'Mon-Fri 07:30-20:30'")
	agentCreateCmd.Flags().
		StringVar(&agentScheduleDowntime, "schedule-downtime", "", "When the agent should be scaled down (mutually exclusive with --schedule-uptime). Format: comma-separated entries of DAY_FROM-DAY_TO HH:MM-HH:MM. Example: 'Sat-Sun 00:00-24:00'")
	agentCreateCmd.Flags().
		StringVar(&agentScheduleTimezone, "schedule-timezone", "", "IANA timezone for the schedule (e.g. Europe/Berlin, US/Eastern, UTC); required with --schedule-uptime or --schedule-downtime")
	agentCreateCmd.Flags().
		StringVar(&agentStackId, "stack-id", "", "Stack ID to assign the agent to")
	// StringArrayVar, not StringVar, so a second --mcp is seen and rejected rather than silently winning.
	agentCreateCmd.Flags().
		StringArrayVar(&agentMcpNames, "mcp", nil, "Attach one MCP by name (see 'iai mcps list'); attach further MCPs in their own commands")
	agentCreateCmd.Flags().
		StringVar(&agentMcpId, "mcp-id", "", "Prefix this agent calls the MCP's tools by, as in 'tools:send_email' (defaults to its name), so MCPs such as tools-dev and tools-prod can share a prefix and routines; needs exactly one --mcp")
	addChoiceFlag(
		agentCreateCmd,
		&agentMcpEndpoint,
		"mcp-endpoint",
		"",
		agentMcpEndpointUsage,
		inputs.McpEndpoints,
	)
	agentCreateCmd.Flags().
		StringArrayVar(&agentAllowedDomains, "allowed-domain", nil, "Domain the agent can connect to (HTTPS only), e.g. github.com; repeat for each one. Subdomains are not included. Only a signed-in user can set it, not an API key")
	_ = agentCreateCmd.MarkFlagRequired("id")
	_ = agentCreateCmd.MarkFlagRequired("version")
	_ = agentCreateCmd.MarkFlagRequired("file")

	// Flags for "agents update"
	agentUpdateCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentUpdateCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")
	agentUpdateCmd.Flags().
		StringVar(&agentId, "id", "", "Agent type from the marketplace (e.g. interactive-agent)")
	agentUpdateCmd.Flags().
		StringVar(&agentVersion, "version", "", "Agent image version to deploy (e.g. 0.0.1)")
	agentUpdateCmd.Flags().
		StringVar(&agentFile, "file", "", "Path to YAML file matching the agent_config schema (run 'iai agents schema' to see it)")
	agentUpdateCmd.Flags().
		BoolVar(&agentEndpoint, "endpoint", false, "Expose the agent publicly at <agent-name>-<project-hash>.interactive.ai")
	agentUpdateCmd.Flags().
		StringArrayVar(&agentEnvVars, "env", nil, "Replaces the environment variables (NAME=VALUE); repeat for every entry to keep; dropping entries requires --force")
	agentUpdateCmd.Flags().
		StringArrayVar(&agentSecretRefs, "secret", nil, "Replaces the secret references; repeat for every entry to keep; dropping entries requires --force")
	agentUpdateCmd.Flags().
		StringVar(&agentScheduleUptime, "schedule-uptime", "", "When the agent should be running (mutually exclusive with --schedule-downtime). Format: comma-separated entries of DAY_FROM-DAY_TO HH:MM-HH:MM. Example: 'Mon-Fri 07:30-20:30'")
	agentUpdateCmd.Flags().
		StringVar(&agentScheduleDowntime, "schedule-downtime", "", "When the agent should be scaled down (mutually exclusive with --schedule-uptime). Format: comma-separated entries of DAY_FROM-DAY_TO HH:MM-HH:MM. Example: 'Sat-Sun 00:00-24:00'")
	agentUpdateCmd.Flags().
		StringVar(&agentScheduleTimezone, "schedule-timezone", "", "IANA timezone for the schedule (e.g. Europe/Berlin, US/Eastern, UTC); required with --schedule-uptime or --schedule-downtime")
	agentUpdateCmd.Flags().
		BoolVar(&agentClearEnv, "clear-env", false, "Remove all environment variables from the agent")
	agentUpdateCmd.Flags().
		BoolVar(&agentClearSecret, "clear-secret", false, "Remove all secret references from the agent")
	agentUpdateCmd.Flags().
		BoolVar(&agentClearSchedule, "clear-schedule", false, "Remove the schedule configuration from the agent")
	agentUpdateCmd.Flags().
		StringVar(&agentStackId, "stack-id", "", "Stack ID to assign the agent to")
	agentUpdateCmd.Flags().
		BoolVar(&agentClearStackId, "clear-stack-id", false, "Remove the agent from its stack")
	agentUpdateCmd.Flags().
		StringArrayVar(&agentAllowedDomains, "allowed-domain", nil, "Replaces the domains the agent can connect to (HTTPS only), e.g. github.com; repeat for every domain to keep. Subdomains are not included. Only a signed-in user can change them, not an API key")
	agentUpdateCmd.Flags().
		BoolVar(&agentClearAllowedDomains, "clear-allowed-domains", false, "Go back to the default domains for this environment")
	agentUpdateCmd.Flags().
		StringVar(&agentDescription, "description", "", "Description shown for the agent in the platform; pass an empty value to clear it")
	addChoiceFlag(agentUpdateCmd, &agentIcon, "icon", "",
		"Avatar icon; keeps the current color; an agent without an avatar needs --color too",
		inputs.AgentIcons)
	addChoiceFlag(agentUpdateCmd, &agentColor, "color", "",
		"Avatar color; keeps the current icon; an agent without an avatar needs --icon too",
		inputs.AgentColors)
	// StringArrayVar, not StringVar, so a second --mcp is seen and rejected rather than silently winning.
	agentUpdateCmd.Flags().
		StringArrayVar(&agentMcpNames, "mcp", nil, "Attach one MCP by name (see 'iai mcps list'); attach further MCPs in their own commands. Without --file, appends to the agent's current mcps; an MCP already attached keeps its prefix and endpoint unless --mcp-id or --mcp-endpoint set them")
	agentUpdateCmd.Flags().
		StringVar(&agentMcpId, "mcp-id", "", "Prefix this agent calls the MCP's tools by, as in 'tools:send_email' (defaults to its name; pass its name to go back to that), so MCPs such as tools-dev and tools-prod can share a prefix and routines; needs exactly one --mcp")
	addChoiceFlag(
		agentUpdateCmd,
		&agentMcpEndpoint,
		"mcp-endpoint",
		"",
		agentMcpEndpointUsage,
		inputs.McpEndpoints,
	)
	agentUpdateCmd.Flags().
		StringArrayVar(&agentDetachMcpNames, "detach-mcp", nil, "Detach an MCP by name, whatever prefix it has; can be repeated. Without --file, removes from the agent's current mcps, before --mcp, so both together swap one for another. Detach an MCP before deleting it: 'iai mcps delete' blocks while an agent still references it")
	agentUpdateCmd.Flags().
		IntVar(&agentExpectRevision, "expect-revision", 0, "Fail without applying unless the live revision equals this value; a newly created agent is at revision 1 and a draft has none (opt-in staleness guard)")
	agentUpdateCmd.Flags().
		BoolVar(&agentShowDiff, "show-diff", false, "Print a live-vs-incoming agent config diff to stderr before applying; requires --file, --mcp, or --detach-mcp")
	agentUpdateCmd.Flags().
		BoolVar(&agentForce, "force", false, "Apply even when the update would downgrade/remove live content pins or drop live env vars or secret refs")
	indexFlag(agentUpdateCmd, "env", "replaces")
	indexFlag(agentUpdateCmd, "secret", "replaces")
	indexFlag(agentUpdateCmd, "allowed-domain", "replaces")

	// Flags for "agents list"
	agentListCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentListCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")
	agentListCmd.Flags().BoolVar(&agentListJSON, "json", false, "Output raw API response as JSON")
	agentListCmd.Flags().BoolVar(&agentListYAML, "yaml", false, "Output raw API response as YAML")
	agentListCmd.Flags().
		BoolVarP(&agentListWatch, "watch", "w", false, "Poll and refresh the list every 2s until interrupted")
	agentListCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	agentListCmd.MarkFlagsMutuallyExclusive("watch", "json")
	agentListCmd.MarkFlagsMutuallyExclusive("watch", "yaml")

	// Flags for "agents select"
	agentSelectCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentSelectCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")
	agentSelectCmd.Flags().
		BoolVar(&agentSelectClear, "clear", false, "Clear the selected agent")

	// Flags for "agents describe"
	agentDescribeCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentDescribeCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")
	agentDescribeCmd.Flags().
		IntVar(&agentDescribeRevision, "revision", 0, "Show a specific past revision instead of the current state")
	agentDescribeCmd.Flags().
		BoolVar(&agentDescribeJSON, "json", false, "Output raw API response as JSON")
	agentDescribeCmd.Flags().
		BoolVar(&agentDescribeYAML, "yaml", false, "Output raw API response as YAML")
	agentDescribeCmd.Flags().
		BoolVarP(&agentDescribeWatch, "watch", "w", false, "Poll and refresh every 2s until interrupted")
	agentDescribeCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	agentDescribeCmd.MarkFlagsMutuallyExclusive("watch", "json")
	agentDescribeCmd.MarkFlagsMutuallyExclusive("watch", "yaml")
	agentDescribeCmd.MarkFlagsMutuallyExclusive("watch", "revision")

	// Flags for "agents delete"
	agentDeleteCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentDeleteCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")

	// Flags for "agents restart"
	agentRestartCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentRestartCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")

	// Flags for "agents deactivate"
	agentDeactivateCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentDeactivateCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")

	// Flags for "agents activate"
	agentActivateCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentActivateCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")

	// Flags for "agents logs"
	agentLogsCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentLogsCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")
	agentLogsCmd.Flags().
		BoolVarP(&agentLogsFollow, "follow", "f", false, "Stream new log entries as they arrive; mutually exclusive with --end-time")
	agentLogsCmd.Flags().
		StringVar(&agentLogsSince, "since", "", logsSinceUsage)
	agentLogsCmd.Flags().
		StringVar(&agentLogsStartTime, "start-time", "", logsStartTimeUsage)
	agentLogsCmd.Flags().
		StringVar(&agentLogsEndTime, "end-time", "", "Absolute RFC3339 end timestamp (e.g. 2026-02-24T12:00:00Z); requires --start-time; mutually exclusive with --since and --follow")
	agentLogsCmd.Flags().
		BoolVar(&agentLogsRaw, "raw", false, "Output exact server JSON lines without formatting")
	agentLogsCmd.Flags().
		BoolVar(&agentLogsDecode, "decode", false, "Decode embedded JSON strings into nested JSON values; outputs raw JSON")
	agentLogsCmd.Flags().
		StringSliceVar(&agentLogsFields, "fields", nil, "Additional fields to show after the message for structured (JSON) logs (e.g. --fields logger,pid); ignored for plain-text logs; use --raw for exact server JSON")
	agentLogsCmd.Flags().
		BoolVar(&agentLogsAllFields, "all-fields", false, "Show all extra top-level fields from structured (JSON) logs after the message")
	agentLogsCmd.Flags().
		BoolVar(&agentLogsTimestamps, "timestamps", false, "Include platform log timestamps")
	agentLogsCmd.Flags().
		IntVar(&agentLogsLimit, "limit", 0, logsLimitUsage)
	indexLogsLimits(agentLogsCmd)
	agentLogsCmd.Flags().
		StringVar(&agentLogsMessage, "message", "", "Case-insensitive RE2 regular expression matched against the log line")
	addChoiceFlag(
		agentLogsCmd, &agentLogsLevel, "level", "", "JSON log severity", mcpLogLevels,
	)
	agentLogsCmd.Flags().
		BoolVar(&agentLogsSummary, "summary", false, "Print the number of log entries per level instead of "+
			"the entries, over the last 24h unless --since, --start-time or --end-time is set; "+
			"total also counts lines without a level")
	indexFlag(agentLogsCmd, "message", "regular expression")
	agentLogsCmd.MarkFlagsMutuallyExclusive("raw", "fields")
	agentLogsCmd.MarkFlagsMutuallyExclusive("raw", "all-fields")
	agentLogsCmd.MarkFlagsMutuallyExclusive("decode", "fields")
	agentLogsCmd.MarkFlagsMutuallyExclusive("decode", "all-fields")
	agentLogsCmd.MarkFlagsMutuallyExclusive("fields", "all-fields")
	for _, f := range []string{"follow", "raw", "decode", "fields", "all-fields", "timestamps", "level"} {
		agentLogsCmd.MarkFlagsMutuallyExclusive("summary", f)
	}

	// Flags for "agents log-fields"
	agentLogFieldsCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentLogFieldsCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")
	agentLogFieldsCmd.Flags().
		StringVar(&agentLogFieldsSince, "since", "1h", "Relative duration to scan (e.g. 5m, 1h)")

	// Flags for "agents revisions"
	agentRevisionsCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentRevisionsCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")

	// Flags for "agents diff"
	agentDiffCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentDiffCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")

	// Flags for "agents port-forward"
	agentPortForwardCmd.Flags().
		StringVarP(&agentProject, "project", "p", "", "Project name")
	agentPortForwardCmd.Flags().
		StringVarP(&agentOrganization, "organization", "o", "", "Organization name")
	agentPortForwardCmd.Flags().
		IntVar(&agentPFPort, "port", 0, "Remote port on the agent (defaults to the agent's configured port)")
	agentPortForwardCmd.Flags().
		IntVar(&agentPFLocalPort, "local-port", 0, "Local port to listen on (defaults to the remote port)")

	// Flags for "agents schema"
	agentSchemaCmd.Flags().
		StringVar(&agentSchemaVersion, "schema-version", "", "Schema version to fetch (defaults to latest stable)")
	agentSchemaCmd.Flags().
		BoolVar(&agentSchemaJSON, "json", false, "Output schema response as JSON")
	agentSchemaCmd.Flags().
		BoolVar(&agentSchemaYAML, "yaml", false, "Output schema response as YAML")
	agentSchemaCmd.MarkFlagsMutuallyExclusive("json", "yaml")

	// Flags for "agents compatibility-matrix"
	agentCompatibilityMatrixCmd.Flags().
		BoolVar(&agentCompatibilityMatrixJSON, "json", false, "Output raw JSON instead of a formatted table")
	agentCompatibilityMatrixCmd.Flags().
		BoolVar(&agentCompatibilityMatrixYAML, "yaml", false, "Output structured YAML")
	agentCompatibilityMatrixCmd.MarkFlagsMutuallyExclusive("json", "yaml")

	// Register commands
	rootCmd.AddCommand(agentsCmd)
	agentsCmd.AddGroup(
		&cobra.Group{ID: groupAgentProject, Title: "Available Commands:"},
		&cobra.Group{ID: groupAgentConfig, Title: "Config:"},
		&cobra.Group{ID: groupAgentManage, Title: "Manage:"},
		&cobra.Group{ID: groupAgentActions, Title: "Actions:"},
		&cobra.Group{ID: groupAgentGovernance, Title: "Governance:"},
	)
	indexJSONShape(
		agentsCmd,
		"bare; activity, observations, traces and sessions are env; traces --summary is bare",
	)
	agentsCmd.AddCommand(agentCreateCmd)
	agentsCmd.AddCommand(agentUpdateCmd)
	agentsCmd.AddCommand(agentListCmd)
	agentsCmd.AddCommand(agentSelectCmd)
	agentsCmd.AddCommand(agentDescribeCmd)
	agentsCmd.AddCommand(agentDeleteCmd)
	agentsCmd.AddCommand(agentRestartCmd)
	agentsCmd.AddCommand(agentDeactivateCmd)
	agentsCmd.AddCommand(agentActivateCmd)
	agentsCmd.AddCommand(agentLogsCmd)
	agentsCmd.AddCommand(agentSchemaCmd)
	agentsCmd.AddCommand(agentCatalogCmd)
	agentsCmd.AddCommand(agentRevisionsCmd)
	agentsCmd.AddCommand(agentDiffCmd)
	agentsCmd.AddCommand(agentPortForwardCmd)
	agentsCmd.AddCommand(agentCompatibilityMatrixCmd)
	agentsCmd.AddCommand(agentLogFieldsCmd)
}

const agentMcpEndpointUsage = "Endpoint this agent dials the MCP on; needs exactly one --mcp; private, the default for a new attachment, is reachable only within the project, public is the MCP's public endpoint and needs a self-hosted MCP with it enabled"

// describeAgentOrDraft falls back to the platform's draft only when the operator has no such agent.
func describeAgentOrDraft(
	ctx context.Context,
	apiClient *platform.APIClient,
	deployClient *deployment.DeploymentClient,
	pCtx *projectContext,
	name string,
) (*deployment.DescribeAgentResponse, error) {
	agent, err := deployClient.DescribeAgent(ctx, pCtx.orgId, pCtx.projectId, name)
	if !errors.As(err, new(deployment.NotFoundError)) {
		return agent, err
	}
	draft, draftErr := apiClient.GetAgentDraft(ctx, pCtx.projectId, name)
	if draftErr != nil {
		return nil, err
	}
	return &deployment.DescribeAgentResponse{
		Name: draft.Name, ProjectId: draft.ProjectId, Status: draft.Status,
		Updated: cmp.Or(draft.UpdatedAt, draft.CreatedAt), Id: draft.Id,
		Version: draft.AgentVersion, Description: draft.Description,
		AgentConfig: draft.AgentConfig,
	}, nil
}

// notDeployedError passes other failures: the update checks fail open on them.
func notDeployedError(
	name string, pCtx *projectContext, liveErr error, getDraft func() error,
) error {
	if !errors.As(liveErr, new(deployment.NotFoundError)) {
		return nil
	}
	if getDraft() != nil {
		return liveErr
	}
	return fmt.Errorf(
		"agent %q is an undeployed draft; deploy it with 'iai agents create %s -o %q -p %q --id <agent_type> --version <version> --file <file>'",
		name,
		name,
		pCtx.orgName,
		pCtx.projectName,
	)
}

func withDrafts(
	agents []deployment.AgentOutput, drafts []platform.AgentDraft,
) []deployment.AgentOutput {
	for _, d := range drafts {
		if !slices.ContainsFunc(agents, func(a deployment.AgentOutput) bool {
			return a.Name == d.Name
		}) {
			agents = append(agents, deployment.AgentOutput{
				Name: d.Name, ProjectId: d.ProjectId, Status: d.Status,
				Updated: cmp.Or(d.UpdatedAt, d.CreatedAt),
			})
		}
	}
	return agents
}
