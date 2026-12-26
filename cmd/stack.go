package cmd

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/files"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/session"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/sync"
	"github.com/spf13/cobra"
)

var (
	stackSyncFile         string
	stackSyncProject      string
	stackSyncOrganization string
	stackSyncAllowDelete  []string
	stackSyncDryRun       bool
	stackSyncNoWait       bool
	stackSyncWaitTimeout  time.Duration

	stackGetStackID string
	stackGetFile    string
	stackGetOrg     string
	stackGetProject string
	stackGetJSON    bool
	stackGetYAML    bool

	stackDiffFile    string
	stackDiffStackID string
	stackDiffOrg     string
	stackDiffProject string
	stackDiffJSON    bool

	stackListJSON bool
	stackListOrg  string
	stackListProj string
)

var stackCmd = &cobra.Command{
	Use:     "stacks",
	Aliases: []string{"stack", "st"},
	Short:   "Declarative resource sync from config files",
	GroupID: groupInfra,
	Long:    `Manage stacks and their resources (services, agents, databases, mcps, jobs, integrations) from stack configuration files.`,
}

var stackSyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync services, agents, databases, mcps, jobs, and integrations from a stack config file",
	Long: `Sync services, agents, databases, mcps, jobs, and integrations in a project from a stack
configuration file.

Services, agents, databases, mcps, jobs, and integrations are created and updated to match
the config file. Resources the config file no longer mentions are NOT deleted by
default: a config that omits a resource looks identical to a stale one, so
the sync refuses each deletion, reports it on stderr, and continues with the
creates and updates. Pass --allow-delete with the resource types you intend
to decommission (services, agents, databases, mcps, jobs,
integrations, or all) to delete them;
within each resource type, deletes run after that type's creates and updates.

Resource types sync in order: services, databases, mcps, then agents once
the self-hosted mcps are ready, jobs, and finally integrations. Remote mcps are registered
on the platform.

The sync stops if it would break agents attached to a self-hosted mcp:
  - changing its path, headers or auth settings (other than the credential)
    while any agent is attached
  - changing its port while an agent reaches it on the private endpoint
  - turning off its public endpoint while an agent uses it
Detach the mcp from those agents with
'iai agents update <agent> --detach-mcp <mcp_name>', then sync again. The sync
attaches it again to agents whose config file entry lists it; for the others, run
'iai agents update <agent> --mcp <mcp_name>'.

Updates replace the whole live spec of each resource. For every service, agent,
mcp, or job that changes, the live revision being replaced is printed to stderr
so a sync from a stale config file is visible. Changing or deleting a job
requires all its runs to finish.

Script jobs reference their files with scriptFile and pyprojectFile, resolved
relative to the config file.

An integration belongs to the stack of its agent, which must be in the same file.
Its credentials never go in the file: the sync creates it, names the
'iai integrations connect' commands still to run, and turns on those already
connected that say active: true. Settings the file leaves out keep their live
values; 'iai integrations update' restores a default. A file without an integrations
key leaves live integrations alone; one with it treats those it omits like any other
resource.

Use --dry-run to preview changes without applying anything.

The organization and project are read from the config file, flags, or resolved via 'iai organizations select' / 'iai projects select'.`,
	Example: `  iai stacks sync --file stack.yaml
  iai stacks sync --file stack.yaml --project my-project --organization my-org
  iai stacks sync --file stack.yaml --dry-run
  iai stacks sync --file stack.yaml --wait-timeout 10m
  iai stacks sync --file stack.yaml --allow-delete services,agents`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		filePath := stackSyncFile
		if filePath == "" {
			filePath = cfgFilePath
		}
		if filePath == "" {
			return fmt.Errorf("config file is required; please provide --file or --cfg-file")
		}

		cfg, err := files.LoadStackConfig(filePath)
		if err != nil {
			return fmt.Errorf("failed to load stack config: %w", err)
		}

		if cfg.StackId == "" {
			return fmt.Errorf("stack-id is required for sync command")
		}

		if stackSyncWaitTimeout <= 0 {
			return fmt.Errorf("--wait-timeout must be positive; pass --no-wait to skip the wait")
		}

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

		sess := session.NewSession(cfgDirName)

		orgName, err := sess.ResolveOrganization(cfg.Organization, stackSyncOrganization)
		if err != nil {
			return err
		}

		projectName, err := sess.ResolveProject(cfg.Project, stackSyncProject)
		if err != nil {
			return err
		}

		orgId, projectId, err := apiClient.GetProjectId(cmd.Context(), orgName, projectName)
		if err != nil {
			return err
		}

		fmt.Fprintln(out)
		if stackSyncDryRun {
			fmt.Fprintf(
				out,
				"Dry run: planning stack %q — no changes will be applied.\n",
				cfg.StackId,
			)
			plan, err := sync.PlanStack(
				cmd.Context(), cmd.ErrOrStderr(), deployClient, apiClient, orgId, projectId,
				cfg.StackId, cfg, sync.AllowDeleteResource(stackSyncAllowDelete, "mcps"),
			)
			if err != nil {
				return err
			}
			sync.PrintStackPlan(out, plan, stackSyncAllowDelete)
			return nil
		}

		fmt.Fprintf(out, "Syncing stack %q...\n", cfg.StackId)
		ranSync := false

		runPhase := func(
			label string,
			run func(sync.Options) (*sync.Result, error),
		) error {
			ranSync = true
			fmt.Fprint(out, "Syncing "+label)
			stop := output.PrintLoadingDots(out)
			result, err := run(sync.Options{
				AllowDelete: sync.AllowDeleteResource(stackSyncAllowDelete, label),
			})
			stop()
			fmt.Fprintln(out)
			return sync.PrintResult(out, label, result, err)
		}

		// Read before the agents sync, which may delete an agent whose integrations go too.
		var integrationAgents map[string]bool
		if cfg.Integrations != nil {
			integrationAgents, err = files.StackAgentNames(
				cmd.Context(), deployClient, orgId, projectId, cfg.StackId, cfg.Agents,
			)
			if err != nil {
				return err
			}
			// They sync last, so a mistake in them must stop the sync before anything changes.
			if err := sync.CheckIntegrations(
				cmd.Context(), apiClient, orgId, projectId, integrationAgents, cfg.Integrations,
			); err != nil {
				return err
			}
		}

		svcBodies := make(map[string]deployment.CreateServiceBody)
		for name, svcCfg := range cfg.Services {
			svcBodies[name] = svcCfg.ToCreateRequest(cfg.StackId)
		}

		hasServices := false
		if len(svcBodies) == 0 {
			hasServices, err = sync.HasServices(
				cmd.Context(),
				deployClient,
				orgId,
				projectId,
				cfg.StackId,
			)
			if err != nil {
				return err
			}
		}

		if len(svcBodies) > 0 || hasServices {
			err := runPhase(
				"services",
				func(opts sync.Options) (*sync.Result, error) {
					return sync.Services(
						cmd.Context(),
						cmd.ErrOrStderr(),
						deployClient,
						orgId,
						projectId,
						cfg.StackId,
						svcBodies,
						opts,
					)
				},
			)
			if err != nil {
				return err
			}
		}

		dbBodies := make(map[string]deployment.CreateDatabaseBody)
		for name, dbCfg := range cfg.Databases {
			dbBodies[name] = dbCfg.ToCreateRequest(cfg.StackId)
		}

		hasDatabases := false
		if len(dbBodies) == 0 {
			hasDatabases, err = sync.HasDatabases(
				cmd.Context(),
				deployClient,
				orgId,
				projectId,
				cfg.StackId,
			)
			if err != nil {
				return err
			}
		}

		if len(dbBodies) > 0 || hasDatabases {
			err := runPhase(
				"databases",
				func(opts sync.Options) (*sync.Result, error) {
					return sync.Databases(
						cmd.Context(),
						cmd.ErrOrStderr(),
						deployClient,
						orgId,
						projectId,
						cfg.StackId,
						dbBodies,
						opts,
					)
				},
			)
			if err != nil {
				return err
			}
		}

		mcpBodies, remoteMcps := files.McpRequests(cfg.Mcps, cfg.StackId)

		hasMcps := false
		if len(mcpBodies) == 0 && len(remoteMcps) == 0 {
			hasMcps, err = sync.HasMcps(
				cmd.Context(),
				deployClient,
				apiClient,
				orgId,
				projectId,
				cfg.StackId,
			)
			if err != nil {
				return err
			}
		}

		if len(mcpBodies) > 0 || len(remoteMcps) > 0 || hasMcps {
			err := runPhase(
				"mcps",
				func(opts sync.Options) (*sync.Result, error) {
					return sync.Mcps(
						cmd.Context(),
						cmd.ErrOrStderr(),
						deployClient,
						apiClient,
						orgId,
						projectId,
						cfg.StackId,
						mcpBodies,
						remoteMcps,
						opts,
					)
				},
			)
			if err != nil {
				return err
			}
		}

		// Confirm every declared self-hosted MCP is ready, including stacks without agents.
		selfHostedMcps := slices.Sorted(maps.Keys(mcpBodies))
		if len(selfHostedMcps) > 0 && !stackSyncNoWait {
			fmt.Fprint(out, "Waiting for mcps to be ready")
			stop := output.PrintLoadingDots(out)
			err := sync.WaitForMcps(
				cmd.Context(),
				deployClient,
				orgId,
				projectId,
				selfHostedMcps,
				stackSyncWaitTimeout,
			)
			stop()
			fmt.Fprintln(out)
			if err != nil {
				return fmt.Errorf(
					"%w; agents were not synced — check with 'iai mcps describe <mcp_name>'",
					err,
				)
			}
		}

		agentBodies := make(map[string]deployment.CreateAgentBody)
		for name, agentCfg := range cfg.Agents {
			agentBodies[name] = agentCfg.ToCreateRequest(cfg.StackId)
		}

		hasAgents := false
		if len(agentBodies) == 0 {
			hasAgents, err = sync.HasAgents(
				cmd.Context(),
				deployClient,
				orgId,
				projectId,
				cfg.StackId,
			)
			if err != nil {
				return err
			}
		}

		if len(agentBodies) > 0 || hasAgents {
			err := runPhase(
				"agents",
				func(opts sync.Options) (*sync.Result, error) {
					return sync.Agents(
						cmd.Context(),
						cmd.ErrOrStderr(),
						deployClient,
						orgId,
						projectId,
						cfg.StackId,
						agentBodies,
						opts,
					)
				},
			)
			if err != nil {
				return err
			}
		}

		jobBodies := make(map[string]deployment.CreateJobBody)
		for name, jobCfg := range cfg.Jobs {
			jobBodies[name] = jobCfg.ToCreateRequest(cfg.StackId)
		}

		hasJobs := false
		if len(jobBodies) == 0 {
			hasJobs, err = sync.HasJobs(
				cmd.Context(),
				deployClient,
				orgId,
				projectId,
				cfg.StackId,
			)
			if err != nil {
				return err
			}
		}

		if len(jobBodies) > 0 || hasJobs {
			err := runPhase("jobs", func(opts sync.Options) (*sync.Result, error) {
				return sync.Jobs(
					cmd.Context(),
					cmd.ErrOrStderr(),
					deployClient,
					orgId,
					projectId,
					cfg.StackId,
					jobBodies,
					opts,
				)
			})
			if err != nil {
				return err
			}
		}

		if cfg.Integrations != nil {
			err := runPhase("integrations", func(opts sync.Options) (*sync.Result, error) {
				return sync.Integrations(
					cmd.Context(),
					cmd.ErrOrStderr(),
					apiClient.WithTimeout(integrationProviderTimeout),
					orgId,
					projectId,
					integrationAgents,
					cfg.Integrations,
					opts,
				)
			})
			if err != nil {
				return err
			}
		}

		if !ranSync {
			fmt.Fprintf(out, "No resources to sync for stack %q.\n", cfg.StackId)
		}

		return nil
	},
}

var stackGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Export live stack configuration",
	Long: `Fetch the live services, agents, databases, mcps, jobs, and integrations for a
stack and write them as a stack configuration file.

Use this to rebase your local stack config on the live state before making
changes. MCP credentials are never exported. Existing self-hosted MCPs keep
omitted credentials when their authentication settings are unchanged.
Supply required credentials when creating MCPs or changing authentication.
Remote custom-auth updates also require a credential. Integration credentials
are never exported either; give them to 'iai integrations connect'.

With --file, each script job's files are written to jobs/<name>/main.py and
jobs/<name>/pyproject.toml next to the config file, overwriting existing
files. Other outputs omit script job files; add scriptFile and pyprojectFile
before syncing.

The organization and project are read from flags or resolved via 'iai
organizations select' / 'iai projects select'.`,
	Example: `  iai stacks get --stack-id my-stack
  iai stacks get --stack-id my-stack -f live-stack.yaml
  iai stacks get --stack-id my-stack -o my-org -p my-project`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		if stackGetStackID == "" {
			return fmt.Errorf("--stack-id is required")
		}

		fmt.Fprintf(cmd.ErrOrStderr(), "Exporting stack %q...\n", stackGetStackID)

		pCtx, apiClient, deployClient, err := resolveProject(
			cmd.Context(),
			stackGetOrg,
			stackGetProject,
		)
		if err != nil {
			return err
		}

		liveCfg, err := files.FetchLiveStack(
			cmd.Context(),
			deployClient,
			apiClient,
			pCtx.orgId,
			pCtx.projectId,
			stackGetStackID,
		)
		if err != nil {
			return err
		}

		available, err := files.AddLiveIntegrations(
			cmd.Context(), apiClient, pCtx.orgId, pCtx.projectId, liveCfg,
		)
		if err != nil {
			return err
		}
		if !available {
			fmt.Fprintln(
				cmd.ErrOrStderr(),
				"Note: integrations are not available here, so they are not in this export.",
			)
		}

		liveCfg.Organization = pCtx.orgName
		liveCfg.Project = pCtx.projectName

		if stackGetFile == "" {
			if names := files.ScriptJobNames(liveCfg); len(names) > 0 {
				fmt.Fprintf(
					cmd.ErrOrStderr(),
					"Warning: files of script jobs %s are not exported; use --file to write them.\n",
					strings.Join(names, ", "),
				)
			}
			if stackGetJSON {
				return output.PrintStructuredJSON(out, liveCfg)
			}
			if stackGetYAML {
				return output.PrintStructuredYAML(out, liveCfg)
			}
			yamlData, err := files.MarshalStackConfig(liveCfg)
			if err != nil {
				return err
			}
			fmt.Fprint(out, string(yamlData))
			return nil
		}

		if err := files.WriteJobFiles(liveCfg, filepath.Dir(stackGetFile)); err != nil {
			return err
		}
		yamlData, err := files.MarshalStackConfig(liveCfg)
		if err != nil {
			return err
		}
		if err := os.WriteFile(stackGetFile, yamlData, 0o644); err != nil {
			return err
		}
		fmt.Fprintf(out, "Stack configuration written to %s\n", stackGetFile)
		return nil
	},
}

var stackDiffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Show differences between local config and live stack",
	Long: `Compare a local stack configuration file against the live state of a
stack and show creates, updates, deletes, and field-level changes.

Use --file or --cfg-file for the local configuration. --stack-id overrides
the stack ID in that file.

Existing resources are validated as replacements; rejected replacements
fail the diff. Agent plans depending on changing MCPs are deferred until
those changes are applied. Supplied remote MCP credentials count as updates
but are never displayed. Integrations are compared only when the file has an
integrations key.

Use --json for machine-readable output in CI pipelines.`,
	Example: `  iai stacks diff --file stack.yaml --stack-id my-stack
  iai stacks diff --file stack.yaml --stack-id my-stack --json
  iai stacks diff --file stack.yaml --stack-id my-stack -o my-org -p my-project`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		filePath := stackDiffFile
		if filePath == "" {
			filePath = cfgFilePath
		}
		if filePath == "" {
			return fmt.Errorf("config file is required; please provide --file or --cfg-file")
		}

		localCfg, err := files.LoadStackConfig(filePath)
		if err != nil {
			return fmt.Errorf("failed to load local config: %w", err)
		}

		if stackDiffOrg == "" {
			stackDiffOrg = localCfg.Organization
		}
		if stackDiffProject == "" {
			stackDiffProject = localCfg.Project
		}

		pCtx, apiClient, deployClient, err := resolveProject(
			cmd.Context(),
			stackDiffOrg,
			stackDiffProject,
		)
		if err != nil {
			return err
		}

		stackID := stackDiffStackID
		if stackID == "" {
			stackID = localCfg.StackId
		}
		if stackID == "" {
			return fmt.Errorf("--stack-id is required")
		}

		d, err := sync.PlanStack(
			cmd.Context(), cmd.ErrOrStderr(), deployClient, apiClient,
			pCtx.orgId, pCtx.projectId, stackID, localCfg, true,
		)
		if err != nil {
			return err
		}
		if stackDiffJSON {
			return output.PrintStructuredJSON(out, d)
		}

		return files.PrintStackDiffDetailed(out, d)
	},
}

var stackListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List stacks in a project",
	Long: `List stacks and their resource counts (services, agents, databases, mcps,
jobs, integrations) in a project. Stacks are discovered from the live resources that belong
to them.

The organization and project are read from flags or resolved via
'iai organizations select' / 'iai projects select'.`,
	Example: `  iai stacks list
  iai stacks list --json
  iai stacks list -o my-org -p my-project`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		pCtx, apiClient, deployClient, err := resolveProject(
			cmd.Context(),
			stackListOrg,
			stackListProj,
		)
		if err != nil {
			return err
		}

		stacks, err := files.ListStacks(
			cmd.Context(),
			deployClient,
			apiClient,
			pCtx.orgId,
			pCtx.projectId,
		)
		if err != nil {
			return err
		}

		if stackListJSON {
			return output.PrintStructuredJSON(out, stacks)
		}

		if len(stacks) == 0 {
			fmt.Fprintln(out, "No stacks found.")
			return nil
		}

		headers := []string{
			"STACK ID",
			"SERVICES",
			"AGENTS",
			"DATABASES",
			"MCPS",
			"JOBS",
			"INTEGRATIONS",
		}
		rows := make([][]string, len(stacks))
		for i, s := range stacks {
			rows[i] = []string{
				s.StackID,
				fmt.Sprintf("%d", s.ServiceCount),
				fmt.Sprintf("%d", s.AgentCount),
				fmt.Sprintf("%d", s.DatabaseCount),
				fmt.Sprintf("%d", s.McpCount),
				fmt.Sprintf("%d", s.JobCount),
				fmt.Sprintf("%d", s.IntegrationCount),
			}
		}
		return output.PrintTable(out, headers, rows)
	},
}

func init() {
	stackSyncCmd.Flags().
		StringVarP(&stackSyncFile, "file", "f", "", "Path to stack configuration file")
	stackSyncCmd.Flags().
		StringVarP(&stackSyncProject, "project", "p", "", "Project name to sync resources in")
	stackSyncCmd.Flags().
		StringVarP(&stackSyncOrganization, "organization", "o", "", "Organization name that owns the project")
	stackSyncCmd.Flags().
		StringSliceVar(&stackSyncAllowDelete, "allow-delete", nil, "Resource types the sync may delete when the config omits them (services, agents, databases, mcps, jobs, integrations, or all); deletions are refused otherwise")
	stackSyncCmd.Flags().
		BoolVar(&stackSyncDryRun, "dry-run", false, "Preview creates, updates, deletes, and refused deletions without applying; agent validation and update decisions are deferred when referenced mcps are changing")
	stackSyncCmd.Flags().
		BoolVar(&stackSyncNoWait, "no-wait", false, "Skip checking every self-hosted mcp is ready; this check also runs for unchanged mcps and stacks without agents")
	stackSyncCmd.Flags().
		DurationVar(&stackSyncWaitTimeout, "wait-timeout", 5*time.Minute, "How long to wait for every self-hosted mcp in the config to be ready (tools verified), even without agents; a timeout stops the remaining sync phases")
	stackSyncCmd.MarkFlagsMutuallyExclusive("no-wait", "wait-timeout")

	stackGetCmd.Flags().
		StringVar(&stackGetStackID, "stack-id", "", "Stack ID to export")
	stackGetCmd.Flags().
		StringVarP(&stackGetFile, "file", "f", "", "Write output to file instead of stdout; cannot combine with --json or --yaml")
	stackGetCmd.Flags().
		StringVarP(&stackGetOrg, "organization", "o", "", "Organization name")
	stackGetCmd.Flags().
		StringVarP(&stackGetProject, "project", "p", "", "Project name")
	stackGetCmd.Flags().
		BoolVar(&stackGetJSON, "json", false, "Output as JSON")
	stackGetCmd.Flags().
		BoolVar(&stackGetYAML, "yaml", false, "Output as YAML")
	stackGetCmd.MarkFlagsMutuallyExclusive("file", "json", "yaml")
	indexFlag(stackGetCmd, "file", "cannot combine with --json or --yaml")

	stackDiffCmd.Flags().
		StringVarP(&stackDiffFile, "file", "f", "", "Path to local stack configuration file")
	stackDiffCmd.Flags().
		StringVar(&stackDiffStackID, "stack-id", "", "Stack ID to compare against live")
	stackDiffCmd.Flags().
		StringVarP(&stackDiffOrg, "organization", "o", "", "Organization name")
	stackDiffCmd.Flags().
		StringVarP(&stackDiffProject, "project", "p", "", "Project name")
	stackDiffCmd.Flags().
		BoolVar(&stackDiffJSON, "json", false, "Output diff as JSON; agents.deferred maps unplanned agents to their changing mcp dependencies")

	stackListCmd.Flags().
		BoolVar(&stackListJSON, "json", false, "Output as JSON")
	stackListCmd.Flags().
		StringVarP(&stackListOrg, "organization", "o", "", "Organization name")
	stackListCmd.Flags().
		StringVarP(&stackListProj, "project", "p", "", "Project name")

	stackCmd.AddCommand(stackSyncCmd)
	stackCmd.AddCommand(stackListCmd)
	stackCmd.AddCommand(stackGetCmd)
	stackCmd.AddCommand(stackDiffCmd)
	rootCmd.AddCommand(stackCmd)
}
