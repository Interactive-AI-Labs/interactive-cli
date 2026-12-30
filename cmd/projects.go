package cmd

import (
	"fmt"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/files"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/session"
	"github.com/spf13/cobra"
)

var (
	projectsOrganization string
	projectsListJSON     bool
	projectsListYAML     bool

	projectsCreateJSON bool
	projectsCreateYAML bool

	projectsMembersProject string
	projectsMembersJSON    bool
	projectsMembersYAML    bool
)

var projectsCmd = &cobra.Command{
	Use:     "projects",
	Aliases: []string{"project", "proj", "p"},
	Short:   "Create, switch or list projects",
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

The new project is not selected: run 'iai projects select <project_name>' to use it in other commands.`,
	Example: `  iai projects create my-project
  iai projects create my-project --organization my-org`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireLoginAuth("creating a project"); err != nil {
			return err
		}

		out := cmd.OutOrStdout()
		orgId, apiClient, err := resolveOrganization(cmd.Context(), projectsOrganization)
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

	projectsCmd.AddCommand(projectsListCmd)
	projectsCmd.AddCommand(projectsCreateCmd)
	projectsMembersCmd.Flags().
		StringVarP(&projectsOrganization, "organization", "o", "", "Organization name that owns the project")
	projectsMembersCmd.Flags().
		StringVarP(&projectsMembersProject, "project", "p", "", "Project name to list members of")
	projectsMembersCmd.Flags().
		BoolVar(&projectsMembersJSON, "json", false, "Output as JSON")
	projectsMembersCmd.Flags().
		BoolVar(&projectsMembersYAML, "yaml", false, "Output as YAML")
	projectsMembersCmd.MarkFlagsMutuallyExclusive("json", "yaml")

	projectsCmd.AddCommand(projectsSelectCmd)
	projectsCmd.AddCommand(projectsMembersCmd)
}
