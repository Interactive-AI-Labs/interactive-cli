package cmd

import (
	"fmt"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	mcpConnectionsJSON  bool
	mcpConnectionsYAML  bool
	mcpConnectionsForce bool
)

var mcpConnectionsCmd = &cobra.Command{
	Use:     "connections",
	Aliases: []string{"connection"},
	Short:   "See and revoke members' connections to a personal mcp",
	Long: `On a personal mcp each member connects their own account. Admins can see who
is connected and revoke a member's connection; nobody can use another member's
account.`,
}

var mcpConnectionsListCmd = &cobra.Command{
	Use:     "list <mcp_name>",
	Aliases: []string{"ls"},
	Short:   "List the members connected to a personal mcp",
	Example: `  iai mcps connections list gmail
  iai mcps connections list gmail --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}
		res, raw, err := apiClient.ListMcpConnections(
			cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName,
		)
		if err != nil {
			return err
		}
		if mcpConnectionsJSON {
			return output.PrintRawJSON(out, raw)
		}
		if mcpConnectionsYAML {
			return output.PrintRawYAML(out, raw)
		}
		return output.PrintMcpConnections(out, res)
	},
}

var mcpConnectionsDeleteCmd = &cobra.Command{
	Use:     "delete <mcp_name> <member>",
	Aliases: []string{"rm"},
	Short:   "Revoke a member's connection to a personal mcp",
	Long: `Revoke a member's connection to a personal mcp. Their calls to it fail until
they connect again with 'iai mcps connect'.`,
	Example: `  iai mcps connections delete gmail ana@example.com
  iai mcps connections delete gmail 312345678901234567 -f`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])
		member := strings.TrimSpace(args[1])

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}
		res, _, err := apiClient.ListMcpConnections(
			cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName,
		)
		if err != nil {
			return err
		}
		conn, err := platform.FindMcpConnection(res.Connections, mcpName, member)
		if err != nil {
			return err
		}
		if !mcpConnectionsForce {
			confirmed, err := confirmDeletion(
				cmd.InOrStdin(), out, fmt.Sprintf("%s's connection to mcp %q", member, mcpName),
			)
			if err != nil {
				return err
			}
			if !confirmed {
				fmt.Fprintln(out, "Aborted.")
				return nil
			}
		}

		if err := apiClient.RevokeMcpConnection(
			cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName, conn.UserID,
		); err != nil {
			return err
		}
		fmt.Fprintf(
			out,
			"Revoked %s's connection to %s; they can connect again with 'iai mcps connect %s'.\n",
			member, mcpName, mcpName,
		)
		return nil
	},
}

func init() {
	mcpConnectionsListCmd.Flags().
		BoolVar(&mcpConnectionsJSON, "json", false, "Output raw API response as JSON")
	mcpConnectionsListCmd.Flags().
		BoolVar(&mcpConnectionsYAML, "yaml", false, "Output raw API response as YAML")
	mcpConnectionsListCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	mcpConnectionsDeleteCmd.Flags().
		BoolVarP(&mcpConnectionsForce, "force", "f", false, "Skip confirmation prompt")

	mcpConnectionsCmd.AddCommand(mcpConnectionsListCmd, mcpConnectionsDeleteCmd)
	mcpsCmd.AddCommand(mcpConnectionsCmd)
}
