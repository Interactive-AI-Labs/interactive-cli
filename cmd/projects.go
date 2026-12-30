package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/files"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/session"
	"github.com/spf13/cobra"
)

// Creating or renaming a project also updates other services, which can outlast the default timeout.
const projectsWriteTimeout = 90 * time.Second

var (
	projectsOrganization string
	projectsListJSON     bool
	projectsListYAML     bool

	projectsCreateJSON bool
	projectsCreateYAML bool

	projectsDeleteForce bool

	projectsUpdateName string

	projectsMembersProject string
	projectsMembersJSON    bool
	projectsMembersYAML    bool
)

var projectsCmd = &cobra.Command{
	Use:     "projects",
	Aliases: []string{"project", "proj", "p"},
	Short:   "Create, rename, delete, switch or list projects",
	GroupID: groupAuth,
	Long:    `Manage projects associated with an organization.`,
}

var projectsListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List projects in an organization",
	Long:    `List all projects within a specific organization. The organization name will be resolved to its Id before making API calls.`,
	Example: `  iai projects list
  iai projects list --organization my-org
  iai projects list --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		if apiKey != "" && token == "" {
			fmt.Fprintln(
				cmd.ErrOrStderr(),
				"Warning: API key authentication is ignored for projects commands; using session cookies instead.",
			)
		}

		sess := session.NewSession(cfgDirName)
		orgName, err := sess.ResolveOrganization("", projectsOrganization)
		if err != nil {
			return err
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

		orgId, err := apiClient.GetOrgIdByName(cmd.Context(), orgName)
		if err != nil {
			return fmt.Errorf("failed to resolve organization %q: %w", orgName, err)
		}

		projects, err := apiClient.ListProjects(cmd.Context(), orgId)
		if err != nil {
			return err
		}

		selectedProject, err := files.GetSelectedProject(cfgDirName)
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if projectsListJSON {
			return output.PrintStructuredJSON(out, projects)
		}
		if projectsListYAML {
			return output.PrintStructuredYAML(out, projects)
		}

		return output.PrintProjectList(out, projects, selectedProject)
	},
}

var projectsCreateCmd = &cobra.Command{
	Use:   "create <project_name>",
	Short: "Create a project in an organization",
	Long: `Create a project in an organization. You become its owner. Requires iai login or JWT authentication. API key authentication is not supported.

The new project is not selected: run 'iai projects select <project_name>' to use it in other commands. If it is in another organization, run 'iai organizations select <organization_name>' first.`,
	Example: `  iai projects create my-project
  iai projects create my-project --organization my-org`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireLoginAuth("creating a project"); err != nil {
			return err
		}

		out := cmd.OutOrStdout()
		orgId, apiClient, err := resolveOrganization(
			cmd.Context(), projectsOrganization, resolveOpts{apiTimeout: projectsWriteTimeout},
		)
		if err != nil {
			return err
		}

		project, err := apiClient.CreateProject(cmd.Context(), orgId, strings.TrimSpace(args[0]))
		if err != nil {
			return err
		}

		if projectsCreateJSON {
			return output.PrintStructuredJSON(out, project)
		}
		if projectsCreateYAML {
			return output.PrintStructuredYAML(out, project)
		}
		fmt.Fprintf(out, "Created project %s (%s)\n", project.Name, project.Id)
		return nil
	},
}

var projectsDeleteCmd = &cobra.Command{
	Use:     "delete <project_name>",
	Aliases: []string{"rm"},
	Short:   "Delete a project and everything in it",
	Long: `Delete a project with its context, files, traces, secrets, API keys and router keys. This cannot be undone. Requires iai login or JWT authentication. API key authentication is not supported.

Delete the project's agents, services, databases, jobs and self-hosted MCP servers first: a project that still has any is not deleted. Remote MCP servers are deleted with the project, along with their stored credentials and members' keys. Asks for confirmation unless -f is given.`,
	Example: `  iai projects delete my-project
  iai projects delete my-project --organization my-org -f`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireLoginAuth("deleting a project"); err != nil {
			return err
		}

		out := cmd.OutOrStdout()
		pCtx, apiClient, _, err := resolveProject(
			cmd.Context(),
			projectsOrganization,
			args[0],
			// A deletion takes about 30 seconds when several run at once.
			resolveOpts{deployTimeout: defaultHTTPTimeout, apiTimeout: 3 * time.Minute},
		)
		if err != nil {
			return err
		}

		if !projectsDeleteForce {
			confirmed, err := confirmDeletion(
				cmd.InOrStdin(),
				out,
				fmt.Sprintf(
					"project %q (%s) and everything in it",
					pCtx.projectName,
					pCtx.projectId,
				),
			)
			if err != nil {
				return err
			}
			if !confirmed {
				fmt.Fprintln(out, "Aborted.")
				return nil
			}
		}

		// Only now: the lookup above must be live, and the deletion clears the names other commands cached.
		useNameCache(apiClient)
		if err := apiClient.DeleteProject(cmd.Context(), pCtx.projectId); err != nil {
			return err
		}
		fmt.Fprintf(out, "Deleted project %s (%s)\n", pCtx.projectName, pCtx.projectId)

		selected, err := session.NewSession(cfgDirName).
			IsSelectedProject(pCtx.orgName, pCtx.projectName)
		if err != nil {
			return err
		}
		if selected {
			return files.SelectProject(cfgDirName, "")
		}
		return nil
	},
}

var projectsUpdateCmd = &cobra.Command{
	Use:   "update <project_name>",
	Short: "Rename a project",
	Long: `Rename a project with --name. Requires iai login or JWT authentication. API key authentication is not supported.

If the project is selected, it stays selected under its new name. Update any config file or script that uses the old name.`,
	Example: `  iai projects update my-project --name new-name
  iai projects update my-project --name new-name --organization my-org`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireLoginAuth("updating a project"); err != nil {
			return err
		}

		pCtx, apiClient, _, err := resolveProject(
			cmd.Context(),
			projectsOrganization,
			args[0],
			resolveOpts{deployTimeout: defaultHTTPTimeout, apiTimeout: projectsWriteTimeout},
		)
		if err != nil {
			return err
		}

		// Only now, as in delete: the rename clears the names other commands cached.
		useNameCache(apiClient)
		name, err := apiClient.RenameProject(
			cmd.Context(), pCtx.projectId, strings.TrimSpace(projectsUpdateName),
		)
		if err != nil {
			return err
		}
		fmt.Fprintf(
			cmd.OutOrStdout(),
			"Renamed project %s to %s (%s)\n",
			pCtx.projectName,
			name,
			pCtx.projectId,
		)

		if err := session.NewSession(cfgDirName).
			RenameSelectedProject(pCtx.orgName, pCtx.projectName, name); err != nil {
			return fmt.Errorf(
				"the project was renamed but is no longer selected: run 'iai projects select %q': %w",
				name,
				err,
			)
		}
		return nil
	},
}

var projectsSelectCmd = &cobra.Command{
	Use:     "select <project_name>",
	Aliases: []string{"set"},
	Short:   "Select a project for subsequent commands",
	Long:    `Select a project by name and store it in the local CLI configuration so other commands can use it without specifying the project each time.`,
	Example: `  iai projects select my-project
  iai projects select my-project --organization my-org`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		projectName := args[0]

		if apiKey != "" && token == "" {
			fmt.Fprintln(
				out,
				"Warning: API key authentication is ignored for projects commands; using session cookies instead.",
			)
		}

		sess := session.NewSession(cfgDirName)
		orgName, err := sess.ResolveOrganization("", projectsOrganization)
		if err != nil {
			return err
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

		orgId, err := apiClient.GetOrgIdByName(cmd.Context(), orgName)
		if err != nil {
			return fmt.Errorf("failed to resolve organization %q: %w", orgName, err)
		}

		if _, err := apiClient.GetProjectByName(cmd.Context(), orgId, projectName); err != nil {
			return fmt.Errorf("failed to resolve project %q: %w", projectName, err)
		}

		if err := files.SelectProject(cfgDirName, projectName); err != nil {
			return fmt.Errorf("failed to store selected project: %w", err)
		}

		fmt.Fprintf(out, "Selected project %s\n", projectName)
		return nil
	},
}

var projectsMembersCmd = &cobra.Command{
	Use:   "members",
	Short: "List a project's members",
	Long: `List everyone in the project's organization with their user ids, names, emails and roles.

To name a score's annotator, match author_user_id from 'iai scores list --json' to a member's user_id.
A trace's user id can be the customer whose interaction was annotated, so it may not be a member.

PROJECT ROLE is empty for members whose access comes from their org role, and for people
whose only role is in another project (their ORG ROLE is NONE).`,
	Example: `  iai projects members
  iai projects members -o my-org -p my-project
  iai projects members --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		if apiKey != "" && token == "" {
			return fmt.Errorf(
				"projects members needs a session login: run 'iai login' and unset the API key",
			)
		}

		pCtx, apiClient, _, err := resolveProject(
			cmd.Context(),
			projectsOrganization,
			projectsMembersProject,
		)
		if err != nil {
			return err
		}

		members, err := apiClient.ListProjectMembers(cmd.Context(), pCtx.projectId)
		if err != nil {
			return err
		}

		if projectsMembersJSON {
			return output.PrintStructuredJSON(out, members)
		}
		if projectsMembersYAML {
			return output.PrintStructuredYAML(out, members)
		}
		return output.PrintProjectMembers(out, members)
	},
}

func init() {
	rootCmd.AddCommand(projectsCmd)

	projectsListCmd.Flags().
		StringVarP(&projectsOrganization, "organization", "o", "", "Organization name that owns the projects")
	projectsListCmd.Flags().
		BoolVar(&projectsListJSON, "json", false, "Output raw API response as JSON")
	projectsListCmd.Flags().
		BoolVar(&projectsListYAML, "yaml", false, "Output raw API response as YAML")
	projectsListCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	projectsSelectCmd.Flags().
		StringVarP(&projectsOrganization, "organization", "o", "", "Organization name that owns the project")

	projectsCreateCmd.Flags().
		StringVarP(&projectsOrganization, "organization", "o", "", "Organization name to create the project in")
	projectsCreateCmd.Flags().
		BoolVar(&projectsCreateJSON, "json", false, "Output as JSON")
	projectsCreateCmd.Flags().
		BoolVar(&projectsCreateYAML, "yaml", false, "Output as YAML")
	projectsCreateCmd.MarkFlagsMutuallyExclusive("json", "yaml")

	projectsDeleteCmd.Flags().
		StringVarP(&projectsOrganization, "organization", "o", "", "Organization name that owns the project")
	projectsDeleteCmd.Flags().
		BoolVarP(&projectsDeleteForce, "force", "f", false, "Skip the confirmation prompt")

	projectsCmd.AddCommand(projectsListCmd)
	projectsCmd.AddCommand(projectsCreateCmd)
	projectsCmd.AddCommand(projectsDeleteCmd)
	projectsMembersCmd.Flags().
		StringVarP(&projectsOrganization, "organization", "o", "", "Organization name that owns the project")
	projectsMembersCmd.Flags().
		StringVarP(&projectsMembersProject, "project", "p", "", "Project name to list members of")
	projectsMembersCmd.Flags().
		BoolVar(&projectsMembersJSON, "json", false, "Output as JSON")
	projectsMembersCmd.Flags().
		BoolVar(&projectsMembersYAML, "yaml", false, "Output as YAML")
	projectsMembersCmd.MarkFlagsMutuallyExclusive("json", "yaml")

	projectsUpdateCmd.Flags().
		StringVarP(&projectsOrganization, "organization", "o", "", "Organization name that owns the project")
	projectsUpdateCmd.Flags().
		StringVar(&projectsUpdateName, "name", "", "New project name")
	_ = projectsUpdateCmd.MarkFlagRequired("name")

	projectsCmd.AddCommand(projectsSelectCmd)
	projectsCmd.AddCommand(projectsUpdateCmd)
	projectsCmd.AddCommand(projectsMembersCmd)
}
