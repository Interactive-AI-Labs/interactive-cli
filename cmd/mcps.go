package cmd

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/auth"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/utils"
	"github.com/spf13/cobra"
)

// mcpRunToolTimeout outlasts the platform's own wait, so its answer always arrives.
const mcpRunToolTimeout = 100 * time.Second

var (
	mcpProject      string
	mcpOrganization string
	mcpDescription  string
)

var (
	mcpType              string
	mcpPort              int
	mcpPath              string
	mcpImageType         string
	mcpImageName         string
	mcpImageTag          string
	mcpMemory            string
	mcpCPU               string
	mcpEndpointURL       string
	mcpEndpoint          bool
	mcpCatalogID         string
	mcpAuthType          string
	mcpCredential        string
	mcpCredentialStdin   bool
	mcpClientID          string
	mcpClientSecret      string
	mcpClientSecretStdin bool
	mcpPersonal          bool
	mcpAuthHeader        string
	mcpAuthHeaderPfx     string
	mcpStackId           string
	mcpEnvVars           []string
	mcpSecretRefs        []string
	mcpClearEnv          bool
	mcpClearSecret       bool
	mcpClearStackID      bool
	mcpScheduleUptime    string
	mcpScheduleDowntime  string
	mcpScheduleTimezone  string
	mcpClearSchedule     bool
	mcpScale             inputs.McpScaleInput
	mcpHealthcheckPath   string
	mcpHealthcheckDelay  int
	mcpClearHealthcheck  bool
)

var mcpForce bool

var (
	mcpArgsJSON string
	mcpArgsFile string
)

var (
	mcpListJSON         bool
	mcpListAgent        string
	mcpListYAML         bool
	mcpDescribeJSON     bool
	mcpDescribeYAML     bool
	mcpCatalogJSON      bool
	mcpCatalogYAML      bool
	mcpConnectNoBrowser bool
	mcpVerifyJSON       bool
	mcpVerifyYAML       bool
	mcpToolsJSON        bool
	mcpToolsYAML        bool
)

var mcpsCmd = &cobra.Command{
	Use:     "mcps",
	Aliases: []string{"mcp"},
	Short:   "Deploy and manage MCP servers",
	GroupID: groupConnectors,
	Long: `Manage MCP servers for a project — self-hosted servers deployed in the
platform, or remote servers hosted outside the platform: a custom URL or a
catalog-backed provider whose URL and auth come from the curated catalog.

An OAuth mcp is shared (one account for the whole project) or personal (each
member connects their own account).

Attach an mcp to an agent with '--mcp <name>' on 'iai agents create'/'update'.`,
}

var mcpCatalogCmd = &cobra.Command{
	Use:   "catalog [id]",
	Short: "Browse the MCP catalog",
	Long: `List the MCPs available to create: self-hosted images from the platform's
registry and remote providers.

Without arguments, lists both. With an id argument, lists the available
versions of a self-hosted image, or shows the remote entry.`,
	Example: `  iai mcps catalog
  iai mcps catalog gdrive
  iai mcps catalog --json`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}
		catalog, _, err := apiClient.ListMcpCatalog(cmd.Context(), pCtx.orgId, pCtx.projectId)
		if err != nil {
			return err
		}
		if !catalog.ImagesAvailable {
			fmt.Fprintln(
				cmd.ErrOrStderr(),
				"Warning: self-hosted MCP images are unavailable; showing remote providers only.",
			)
		}

		if len(args) == 1 {
			id := strings.TrimSpace(args[0])
			if slices.ContainsFunc(
				catalog.Images,
				func(i platform.McpCatalogImage) bool { return i.ID == id },
			) {
				versions, err := apiClient.ListMcpImageVersions(
					cmd.Context(),
					pCtx.orgId,
					pCtx.projectId,
					id,
				)
				if err != nil {
					return err
				}
				return output.PrintMcpCatalogVersions(out, id, versions)
			}
			entry, err := mcpCatalogRemoteEntry(catalog, id)
			if err != nil {
				return err
			}
			return output.PrintMcpCatalog(out, nil, []platform.McpCatalogEntry{*entry})
		}

		if mcpCatalogJSON {
			return output.PrintStructuredJSON(out, catalog)
		}
		if mcpCatalogYAML {
			return output.PrintStructuredYAML(out, catalog)
		}
		return output.PrintMcpCatalog(out, catalog.Images, catalog.Entries)
	},
}

var mcpCreateCmd = &cobra.Command{
	Use:   "create <mcp_name>",
	Short: "Create an mcp in a project",
	Long: `Create an MCP server:
  Self-hosted: hosted by the platform; requires --image-name and --image-tag.
  Remote: hosted elsewhere; requires --remote-url, including the endpoint path.
  Catalog: a predefined remote provider; --catalog-id supplies its endpoint and auth settings.

--external-url remains a deprecated alias for --remote-url.

Names starting with iai-mcp- are reserved.

On create, a credential defaults to bearer authentication unless --auth-type,
the custom header flags, or a catalog entry with a single auth method select
otherwise. For a catalog entry with several methods, pass --auth-type to use
one other than bearer.

Self-hosted servers receive the credential through the MCP_API_KEY environment
variable; don't set that name with --env. Your server must check the credential
on every request, because the platform doesn't. --endpoint exposes the server
publicly. Agents can only attach bearer or no-auth self-hosted MCPs.

Self-hosted MCPs verify automatically when ready. For remote MCPs, check the
connection after creation with 'iai mcps tools <mcp_name>'; for OAuth, run
'iai mcps connect <mcp_name>' first. Except for client_credentials, a
successful create or anonymous tool discovery doesn't prove the credential
works.

OAuth (--auth-type oauth) uses the signed-in user's identity, even with your
own app. For providers without automatic client registration (e.g. GitHub,
Slack, Google Workspace), register an app and supply --client-id and
--client-secret (or --client-secret-stdin). Create reports the redirect URI
to register and rejects missing registration details before sign-in.
Rotate with 'iai mcps update --auth-type oauth --client-id ...'; this clears
the stored token, so sign in again afterwards.

Machine authentication (--auth-type client_credentials):
  - Requires --catalog-id and a registered app's --client-id and
    --client-secret (or --client-secret-stdin); --remote-url is unsupported.
  - The reviewed catalog entry supplies the issuer, token endpoint, scopes,
    and secret delivery method (HTTP Basic or form data).
  - No sign-in: all agents share the app identity. Tokens renew automatically.
  - Creation checks the pair with the provider; rejection leaves no MCP.
    Acceptance does not guarantee tool access; check with 'iai mcps tools'.
    Some providers advertise this grant but require a signed-in user.
  - Signed JWT assertions and client certificates are unsupported.
  - Rotate by deleting and recreating the MCP; tokens minted for the old app
    stop working. 'iai mcps connect' and 'disconnect' apply only to user
    sign-in.`,
	Example: `  iai mcps create my-tool --image-name my-mcp-server --image-tag v1 --port 8080 --memory 512M --cpu 250m
  iai mcps create gdrive --image-type platform --image-name gdrive --image-tag 1.0.0 --port 8080 --memory 512M --cpu 250m
  iai mcps create my-tool --image-name my-mcp-server --image-tag v1 --port 8080 --memory 512M --cpu 250m --path /api/mcp --endpoint
  iai mcps create my-tool --image-name my-mcp-server --image-tag v1 --env ENV=dev --env SILENT_MODE=true --secret platform-dev
  iai mcps create my-tool --image-name my-mcp-server --image-tag v1 --schedule-uptime "Mon-Fri 07:30-20:30" --schedule-timezone Europe/Berlin
  iai mcps create my-tool --image-name my-mcp-server --image-tag v1 --replicas 2 --healthcheck-path /health
  iai mcps create acme --remote-url https://mcp.acme.com/mcp --credential "$ACME_TOKEN"
  iai mcps create acme --remote-url https://mcp.acme.com/mcp --credential "$ACME_TOKEN" --auth-header X-Token --auth-header-prefix "Token "
  iai mcps create github --catalog-id github --credential "$GITHUB_TOKEN"
  iai mcps create github --catalog-id github --credential-stdin < token.txt
  iai mcps create notion --catalog-id notion
  iai mcps create newrelic --catalog-id newrelic --auth-type oauth
  iai mcps create atlas --catalog-id mongodbatlas --client-id "$CLIENT_ID" --client-secret-stdin < secret.txt
  iai mcps create gh --catalog-id github --auth-type oauth --client-id "$CLIENT_ID" --client-secret-stdin < secret.txt`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])

		backend := platform.McpBackendInternal
		if mcpCatalogID != "" || mcpEndpointURL != "" || mcpPersonal {
			backend = platform.McpBackendExternal
		}
		if mcpType != "" {
			backend = platform.McpBackend(deployment.McpTypeValue(mcpType))
		}
		if err := validateMcpBackendFlags(cmd, backend); err != nil {
			return err
		}
		if (mcpClientID != "") != (cmd.Flags().Changed("client-secret") || mcpClientSecretStdin) {
			return fmt.Errorf(
				"--client-id and --client-secret (or --client-secret-stdin) must be passed together",
			)
		}

		cred, err := inputs.ResolveCredential(cmd.InOrStdin(), mcpCredential, mcpCredentialStdin)
		if err != nil {
			return err
		}
		if mcpPersonal {
			if mcpAuthType, err = personalAuthType(mcpCatalogID, mcpAuthType); err != nil {
				return err
			}
		}
		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}

		if mcpCatalogID != "" {
			entry, catErr := apiClient.McpCatalogEntry(
				cmd.Context(), pCtx.orgId, pCtx.projectId, mcpCatalogID,
			)
			if catErr != nil {
				return catErr
			}
			mcpAuthType, err = catalogAuthType(entry, mcpAuthType)
			if err != nil {
				return err
			}
		}

		endpointURL := mcpEndpointURL
		if mcpCatalogID != "" {
			endpointURL = ""
		}
		var workload *platform.McpCreateWorkload
		if backend == platform.McpBackendInternal {
			if mcpImageName == "" || mcpImageTag == "" {
				return fmt.Errorf(
					"a self-hosted mcp requires --image-name and --image-tag",
				)
			}
			port := mcpPort
			if !cmd.Flags().Changed("port") {
				port = 3000
			}
			path := mcpPath
			if !cmd.Flags().Changed("path") {
				path = "/mcp"
			}
			memory := mcpMemory
			if !cmd.Flags().Changed("memory") {
				memory = "128M"
			}
			cpu := mcpCPU
			if !cmd.Flags().Changed("cpu") {
				cpu = "100m"
			}
			env, envErr := inputs.ResolveMcpEnvVars(
				mcpEnvVars, cmd.Flags().Changed("env"), false,
			)
			if envErr != nil {
				return envErr
			}
			secretRefs, refErr := inputs.ResolveMcpSecretRefs(
				mcpSecretRefs, cmd.Flags().Changed("secret"), false,
			)
			if refErr != nil {
				return refErr
			}
			replicas, autoscaling, scaleErr := inputs.ResolveMcpScale(mcpScale, cmd.Flags().Changed)
			if scaleErr != nil {
				return scaleErr
			}
			workload = &platform.McpCreateWorkload{
				Image:      inputs.McpCreateImage(mcpImageType, mcpImageName, mcpImageTag),
				Port:       port,
				Endpoint:   mcpEndpoint,
				Path:       path,
				Memory:     memory,
				CPU:        cpu,
				StackId:    mcpStackId,
				Env:        env,
				SecretRefs: secretRefs,
				Schedule: inputs.McpCreateSchedule(
					mcpScheduleUptime, mcpScheduleDowntime, mcpScheduleTimezone,
				),
				Replicas:    replicas,
				Autoscaling: autoscaling,
				Healthcheck: inputs.ResolveMcpHealthcheck(
					mcpHealthcheckPath, mcpHealthcheckDelay, cmd.Flags().Changed,
				),
			}
		}

		authType := mcpAuthTypeOr(
			backend, mcpAuthType, cred, mcpAuthHeader, mcpAuthHeaderPfx, mcpClientID,
		)
		if err := validateMcpCreateAuth(cmd, authType); err != nil {
			return err
		}
		auth := platform.McpAuth{
			Type:         authType,
			HeaderName:   utils.NilIfZero(mcpAuthHeader),
			HeaderPrefix: utils.NilIfZero(mcpAuthHeaderPfx),
		}
		if cred != "" || cmd.Flags().Changed("credential") || mcpCredentialStdin {
			auth.Credential = &cred
		}
		clientSecret, err := inputs.ResolveCredential(
			cmd.InOrStdin(), mcpClientSecret, mcpClientSecretStdin,
		)
		if err != nil {
			return err
		}
		if mcpClientID != "" {
			auth.ClientID = &mcpClientID
		}
		if clientSecret != "" {
			auth.ClientSecret = &clientSecret
		}
		if mcpPersonal {
			auth.CredentialScope = utils.ToPtr(platform.McpCredentialPerUser)
		}
		res, _, err := apiClient.CreateMcp(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			platform.McpCreateRequest{
				Name:        mcpName,
				Backend:     backend,
				Description: utils.NilIfZero(mcpDescription),
				CatalogID:   utils.NilIfZero(mcpCatalogID),
				EndpointURL: utils.NilIfZero(endpointURL),
				Transport:   "streamable_http",
				Auth:        auth,
				Workload:    workload,
			},
		)
		if err != nil {
			return err
		}

		mcpTypeName := deployment.McpTypeName(string(res.Backend))
		if res.Personal() {
			fmt.Fprintf(
				out,
				"Created %s — %s, personal; each member connects their own account before using it.\n  iai mcps connect %s\n",
				mcpName,
				mcpTypeName,
				mcpName,
			)
		} else if authType == platform.McpAuthOAuth {
			fmt.Fprintf(
				out,
				"Created %s — %s; it needs a sign-in before it can be used.\n  iai mcps connect %s\n",
				mcpName,
				mcpTypeName,
				mcpName,
			)
		} else if authType == platform.McpAuthClientCredentials {
			fmt.Fprintf(
				out,
				"Created %s — %s; no sign-in needed. Verify the provider connection:\n  iai mcps tools %s\n",
				mcpName,
				mcpTypeName,
				mcpName,
			)
		} else {
			fmt.Fprintf(
				out,
				"Created %s — %s\n",
				mcpName,
				mcpTypeName,
			)
		}
		return nil
	},
}

func personalAuthType(catalogID, explicit string) (string, error) {
	if catalogID == "" {
		return "", errors.New("--personal requires --catalog-id")
	}
	if explicit != "" && explicit != string(platform.McpAuthOAuth) {
		return "", fmt.Errorf("--personal requires --auth-type oauth, not %s", explicit)
	}
	return string(platform.McpAuthOAuth), nil
}

func mcpAuthTypeOr(
	backend platform.McpBackend,
	explicit, credential, headerName, headerPrefix, clientID string,
) platform.McpAuthType {
	if explicit != "" {
		return platform.McpAuthType(explicit)
	}
	if backend == platform.McpBackendExternal && clientID != "" {
		return platform.McpAuthClientCredentials
	}
	if headerName != "" || headerPrefix != "" {
		return platform.McpAuthCustom
	}
	if credential != "" {
		return platform.McpAuthBearer
	}
	return platform.McpAuthNone
}

var mcpUpdateCmd = &cobra.Command{
	Use:   "update <mcp_name>",
	Short: "Update an mcp in a project",
	Long: `Update an mcp in a specific project.

Only the flags you pass are applied; everything else is left at its current
value.

Lists (--env, --secret) replace the entire current list when provided — pass
every value you want to keep. --env can't set MCP_API_KEY while the mcp has a
credential.

For schedules, passing --schedule-uptime auto-clears any existing downtime,
and --schedule-downtime auto-clears any existing uptime. Pass --schedule-timezone
alongside either to change the timezone.

Replicas and autoscaling are mutually exclusive: passing --replicas disables
autoscaling, and passing any --autoscaling-* flag switches back to autoscaling.
Any replica can get any request, so keep one replica if the server holds
sessions in memory.

Use --clear-env, --clear-secret, --clear-healthcheck, --clear-schedule, or
--clear-stack-id to remove those configurations entirely.

The type (self-hosted/remote) and, for remote mcps, the URL/catalog cannot
change — delete and recreate instead. Self-hosted workload flags can be updated
independently. Self-hosted auth fields can be updated independently; remote
credential changes require --auth-type, and so does adding a credential to a
self-hosted mcp created without one (e.g. --auth-type bearer). Changing the
credential restarts the mcp and every agent attached to it, so a self-hosted
mcp's server reads the new value from MCP_API_KEY.`,
	Example: `  iai mcps update my-tool --image-tag v2
  iai mcps update my-tool --image-type platform --image-name gdrive --image-tag 1.0.0
  iai mcps update my-tool --memory 1G --cpu 500m
  iai mcps update my-tool --endpoint
  iai mcps update my-tool --endpoint=false
  iai mcps update my-tool --env ENV=dev --env SILENT_MODE=true --secret platform-dev --secret services-dev
  iai mcps update my-tool --clear-env
  iai mcps update my-tool --clear-stack-id
  iai mcps update my-tool --schedule-uptime "Mon-Fri 07:30-20:30" --schedule-timezone Europe/Berlin
  iai mcps update my-tool --clear-schedule
  iai mcps update my-tool --replicas 3 --healthcheck-path /health
  iai mcps update my-tool --autoscaling-min-replicas 1 --autoscaling-max-replicas 3 --autoscaling-cpu-percentage 70
  iai mcps update my-tool --clear-healthcheck
  iai mcps update my-tool --credential-stdin < token.txt
  iai mcps update acme --auth-type bearer --credential "$NEW_TOKEN"
  iai mcps update acme --auth-type custom --credential "$NEW_TOKEN" --auth-header X-Token --auth-header-prefix "Token "
  iai mcps update gh --auth-type oauth --client-id "$NEW_CLIENT_ID" --client-secret-stdin < secret.txt
  iai mcps update acme --description "notes for the team"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])

		cred, err := inputs.ResolveCredential(cmd.InOrStdin(), mcpCredential, mcpCredentialStdin)
		if err != nil {
			return err
		}

		auth := platform.McpAuth{
			Type:         platform.McpAuthType(mcpAuthType),
			HeaderName:   &mcpAuthHeader,
			HeaderPrefix: &mcpAuthHeaderPfx,
		}
		if cmd.Flags().Changed("credential") || mcpCredentialStdin {
			auth.Credential = &cred
		}
		clientSecret, err := inputs.ResolveCredential(
			cmd.InOrStdin(), mcpClientSecret, mcpClientSecretStdin,
		)
		if err != nil {
			return err
		}
		if cmd.Flags().Changed("client-id") {
			auth.ClientID = &mcpClientID
		}
		if cmd.Flags().Changed("client-secret") || mcpClientSecretStdin {
			auth.ClientSecret = &clientSecret
		}

		patch, err := inputs.BuildMcpUpdatePatch(inputs.McpUpdateInput{
			ImageType: mcpImageType, ImageName: mcpImageName, ImageTag: mcpImageTag,
			Port: mcpPort, Path: mcpPath, Memory: mcpMemory, CPU: mcpCPU,
			Endpoint: mcpEndpoint, StackId: mcpStackId, SecretRefs: mcpSecretRefs,
			Auth: auth, Description: mcpDescription, EnvVars: mcpEnvVars,
			ClearEnv: mcpClearEnv, ClearSecret: mcpClearSecret, ClearStackID: mcpClearStackID,
			ScheduleUptime: mcpScheduleUptime, ScheduleDowntime: mcpScheduleDowntime,
			ScheduleTimezone: mcpScheduleTimezone, ClearSchedule: mcpClearSchedule,
			Scale: mcpScale, HealthcheckPath: mcpHealthcheckPath,
			HealthcheckInitialDelay: mcpHealthcheckDelay, ClearHealthcheck: mcpClearHealthcheck,
		}, cmd.Flags().Changed)
		if err != nil {
			return err
		}
		if len(patch) == 0 {
			return fmt.Errorf("no fields to update; pass at least one flag")
		}

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}

		current, _, err := apiClient.DescribeMcp(
			cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName,
		)
		if err != nil {
			return err
		}
		if err := validateMcpBackendFlags(cmd, current.Backend); err != nil {
			return err
		}
		if err := validateMcpUpdateAuth(cmd, current.Backend); err != nil {
			return err
		}

		res, _, err := apiClient.UpdateMcp(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			mcpName,
			patch,
		)
		if err != nil {
			return err
		}

		fmt.Fprintf(out, "Updated %s — %s\n", mcpName, deployment.McpTypeName(string(res.Backend)))
		return nil
	},
}

var mcpListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List mcps in a project",
	Example: `  iai mcps list
  iai mcps list --agent my-agent
  iai mcps list --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}

		res, raw, err := apiClient.ListMcps(cmd.Context(), pCtx.orgId, pCtx.projectId)
		if err != nil {
			return err
		}
		agent, err := agentFlag(cmd, mcpListAgent, mcpOrganization, mcpProject)
		if err != nil {
			return err
		}
		if agent != "" {
			if raw, err = platform.AgentMcps(res, raw, agent); err != nil {
				return err
			}
		}

		if mcpListJSON {
			return output.PrintRawJSON(out, raw)
		}
		if mcpListYAML {
			return output.PrintRawYAML(out, raw)
		}
		return output.PrintMcpList(out, res.Mcps)
	},
}

var mcpDescribeCmd = &cobra.Command{
	Use:     "describe <mcp_name>",
	Aliases: []string{"desc"},
	Short:   "Show mcp details, verify state, and cached tools",
	Long: `Show the mcp's record (type, connection URL, optional public endpoint and running
image for self-hosted mcps, catalog origin) and its latest verify result — a tool
count, not the tool list itself (see 'iai mcps tools').`,
	Example: `  iai mcps describe my-tool
  iai mcps describe my-tool --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}

		res, raw, err := apiClient.DescribeMcp(cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName)
		if err != nil {
			return err
		}

		if mcpDescribeJSON {
			return output.PrintRawJSON(out, raw)
		}
		if mcpDescribeYAML {
			return output.PrintRawYAML(out, raw)
		}
		return output.PrintMcpDetail(out, res)
	},
}

var mcpToolsCmd = &cobra.Command{
	Use:   "tools <mcp_name>",
	Short: "List an mcp's cached tools with descriptions",
	Long: `Show the full cached tool list — name, description, and arguments. 'iai mcps
describe' only shows a count; use this to see the tools themselves.`,
	Example: `  iai mcps tools my-tool
  iai mcps tools my-tool --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}

		res, raw, err := apiClient.ListMcpTools(cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName)
		if err != nil {
			return err
		}
		if mcpToolsJSON {
			return output.PrintRawJSON(out, raw)
		}
		if mcpToolsYAML {
			return output.PrintRawYAML(out, raw)
		}
		return output.PrintMcpTools(out, res.Backend, res.Tools)
	},
}

var mcpRevisionsCmd = &cobra.Command{
	Use:     "revisions <mcp_name>",
	Aliases: []string{"revs"},
	Short:   "List revisions of an mcp",
	Long: `Show past revisions of an mcp, sorted newest-first. Up to 50 revisions are
retained per mcp. Every spec change — update, credential rotation, agent
attach/detach — creates a revision. Server-recorded actor and source metadata is
shown when available.`,
	Example: `  iai mcps revisions my-tool`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}

		revisions, err := deployClient.ListMcpRevisions(
			cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName,
		)
		if err != nil {
			return err
		}
		return output.PrintRevisions(out, revisions)
	},
}

var mcpDiffCmd = &cobra.Command{
	Use:   "diff <mcp_name> <revision_a> <revision_b>",
	Short: "Compare two revisions of an mcp",
	Long: `Show the config differences between two revisions of an mcp — spec only.
Cached tools change at verify time, not per revision; 'iai mcps tools' shows
what changed since the previous verify.`,
	Example: `  iai mcps diff my-tool 1 3`,
	Args:    cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])

		revA, err := inputs.ParseRevisionArg(args[1])
		if err != nil {
			return err
		}
		revB, err := inputs.ParseRevisionArg(args[2])
		if err != nil {
			return err
		}

		pCtx, _, deployClient, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}

		a, err := deployClient.DescribeMcpRevision(
			cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName, revA,
		)
		if err != nil {
			return err
		}
		b, err := deployClient.DescribeMcpRevision(
			cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName, revB,
		)
		if err != nil {
			return err
		}
		return output.PrintRevisionDiff(out, args[1], a, args[2], b)
	},
}

var mcpConnectCmd = &cobra.Command{
	Use:   "connect <mcp_name>",
	Short: "Sign in to an mcp that authenticates with your account",
	Long: `Open a browser and approve access, so the mcp can be used.

Your access token is kept and renewed for you, so this is normally needed once.
Run it again if access is revoked at the provider, or to approve different
permissions.

On a shared mcp, everyone in the project uses the account you sign in with —
every agent using it acts as you, the provider's audit log shows your name, and
the connection stops working if your access does. On a personal mcp, each
member connects their own account, and only their own calls use it.`,
	Example: `  iai mcps connect notion-demo
  iai mcps connect notion-demo --no-browser`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}

		started, _, err := apiClient.BeginMcpSignIn(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			mcpName,
		)
		if err != nil {
			return err
		}
		if started.AuthorizeURL == "" {
			return fmt.Errorf("sign-in response did not include a URL")
		}
		if mcpConnectNoBrowser {
			fmt.Fprintf(out, "Open this to sign in:\n  %s\n\n", started.AuthorizeURL)
		} else {
			fmt.Fprintln(out, "Opening your browser to approve access...")
			if err := auth.OpenBrowser(started.AuthorizeURL); err != nil {
				fmt.Fprintf(out, "The browser did not open: %v\n", err)
			}
			fmt.Fprintf(out, "If it did not open, visit:\n  %s\n\n", started.AuthorizeURL)
		}

		connected, err := waitForSignIn(cmd.Context(), apiClient, pCtx, mcpName)
		if err != nil {
			return err
		}
		if !connected {
			return fmt.Errorf(
				"timed out waiting for approval — run 'iai mcps connect %s' to try again",
				mcpName,
			)
		}

		res, _, err := apiClient.DescribeMcp(cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName)
		if err != nil {
			return err
		}
		fmt.Fprintln(out, mcpConnectedMessage(*res))
		return nil
	},
}

func mcpConnectedMessage(m platform.McpSchema) string {
	done := "Connected " + m.Name
	if m.Personal() {
		done = "Connected your account to " + m.Name
	}
	if m.ToolCount == nil {
		return fmt.Sprintf(
			"%s, but its tools could not be listed. Run 'iai mcps tools %s' to see why.",
			done, m.Name,
		)
	}
	return fmt.Sprintf("%s — %d tool(s) available.", done, *m.ToolCount)
}

func mcpCatalogRemoteEntry(
	catalog *platform.McpCatalogListData,
	id string,
) (*platform.McpCatalogEntry, error) {
	entry, err := platform.FindMcpCatalogEntry(catalog.Entries, id)
	if err != nil && !catalog.ImagesAvailable {
		return nil, fmt.Errorf(
			"cannot resolve catalog id %q: self-hosted MCP images are unavailable",
			id,
		)
	}
	return entry, err
}

func catalogAuthType(entry *platform.McpCatalogEntry, explicit string) (string, error) {
	if len(entry.AuthMethods) == 0 {
		return "", fmt.Errorf(
			"%q is not available to connect yet — choose a different provider",
			entry.ID,
		)
	}
	if explicit != "" || len(entry.AuthMethods) > 1 {
		return explicit, nil
	}
	return entry.AuthMethods[0], nil
}

func validateMcpBackendFlags(cmd *cobra.Command, backend platform.McpBackend) error {
	flags := []string{"client-id", "client-secret", "client-secret-stdin", "personal"}
	appliesTo := "a remote"
	if backend == platform.McpBackendExternal {
		flags = []string{
			"image-type", "image-name", "image-tag", "port", "path", "memory", "cpu", "stack-id",
			"endpoint",
			"env", "secret", "clear-env", "clear-secret", "clear-stack-id",
			"schedule-uptime", "schedule-downtime", "schedule-timezone", "clear-schedule",
			"replicas", "autoscaling-min-replicas", "autoscaling-max-replicas",
			"autoscaling-cpu-percentage", "autoscaling-memory-percentage",
			"healthcheck-path", "healthcheck-initial-delay", "clear-healthcheck",
		}
		appliesTo = "a self-hosted"
	}
	for _, name := range flags {
		if cmd.Flags().Changed(name) {
			return fmt.Errorf("--%s only applies to %s mcp", name, appliesTo)
		}
	}
	return nil
}

func validateMcpCreateAuth(cmd *cobra.Command, authType platform.McpAuthType) error {
	hasHeader := cmd.Flags().Changed("auth-header")
	hasPrefix := cmd.Flags().Changed("auth-header-prefix")
	headerName, err := cmd.Flags().GetString("auth-header")
	if err != nil {
		return err
	}
	if authType == platform.McpAuthCustom && (!hasHeader || headerName == "") {
		return fmt.Errorf("--auth-type custom requires --auth-header")
	}
	if authType != platform.McpAuthCustom && (hasHeader || hasPrefix) {
		return fmt.Errorf("--auth-header and --auth-header-prefix require --auth-type custom")
	}
	if authType == platform.McpAuthClientCredentials && !cmd.Flags().Changed("client-id") {
		return fmt.Errorf("--auth-type client_credentials requires --client-id and --client-secret")
	}
	// client_credentials requires the pair; oauth merely allows it.
	if authType != platform.McpAuthClientCredentials && authType != platform.McpAuthOAuth &&
		cmd.Flags().Changed("client-id") {
		return fmt.Errorf(
			"--client-id and --client-secret require --auth-type oauth or client_credentials",
		)
	}
	return nil
}

func validateMcpUpdateAuth(cmd *cobra.Command, backend platform.McpBackend) error {
	if backend == platform.McpBackendInternal {
		return nil
	}
	for _, name := range []string{
		"credential", "credential-stdin", "auth-header", "auth-header-prefix",
		"client-id", "client-secret", "client-secret-stdin",
	} {
		if cmd.Flags().Changed(name) && !cmd.Flags().Changed("auth-type") {
			return fmt.Errorf("--%s requires --auth-type", name)
		}
	}
	raw, err := cmd.Flags().GetString("auth-type")
	if err != nil {
		return err
	}
	authType := platform.McpAuthType(raw)
	if authType == platform.McpAuthClientCredentials {
		return errors.New(
			"client_credentials auth cannot be changed in place; delete the mcp and " +
				"recreate it with --client-id and --client-secret-stdin",
		)
	}
	// Rotation drops the old app's token, so half a pair signs the mcp out for nothing.
	if authType == platform.McpAuthOAuth {
		hasID := cmd.Flags().Changed("client-id")
		hasSecret := cmd.Flags().Changed("client-secret") ||
			cmd.Flags().Changed("client-secret-stdin")
		if hasID != hasSecret {
			return errors.New(
				"rotating an oauth client needs --client-id and --client-secret " +
					"(or --client-secret-stdin) together",
			)
		}
	}
	return validateMcpCreateAuth(cmd, authType)
}

var mcpDisconnectCmd = &cobra.Command{
	Use:   "disconnect <mcp_name>",
	Short: "Forget an mcp's stored provider credential",
	Long: `Remove the provider credential this mcp holds, so it can no longer be used
until someone signs in again.

On a shared mcp, every agent using it loses access, for everyone in the
project. On a personal mcp, only your own connection is removed. The mcp itself
is kept — use 'iai mcps delete' to remove that.`,
	Example: `  iai mcps disconnect notion-demo`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}
		if err := apiClient.Disconnect(
			cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName,
		); err != nil {
			return err
		}
		fmt.Fprintf(
			out,
			"Disconnected %s — sign in again with 'iai mcps connect %s'.\n",
			mcpName, mcpName,
		)
		return nil
	},
}

func waitForSignIn(
	ctx context.Context, apiClient *platform.APIClient, pCtx *projectContext, mcpName string,
) (bool, error) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for i := 0; i < 100; i++ {
		connected, err := apiClient.ConnectionStatus(ctx, pCtx.orgId, pCtx.projectId, mcpName)
		if err != nil || connected {
			return connected, err
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-ticker.C:
		}
	}
	return false, nil
}

var mcpVerifyCmd = &cobra.Command{
	Use:   "verify <mcp_name>",
	Short: "Re-verify an mcp and refresh its cached tools",
	Long: `Re-dial the mcp (initialize + list tools) and refresh the cached tool list.
Works for self-hosted and remote mcps.`,
	Example: `  iai mcps verify my-tool
  iai mcps verify my-tool --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}

		res, raw, err := apiClient.VerifyMcp(cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName)
		if err != nil {
			return err
		}

		if mcpVerifyJSON {
			return output.PrintRawJSON(out, raw)
		}
		if mcpVerifyYAML {
			return output.PrintRawYAML(out, raw)
		}
		if res.Status != "ok" {
			reason := res.Status
			if res.ErrorClass != nil {
				reason = *res.ErrorClass
			}
			return fmt.Errorf("mcp %q did not verify: %s", mcpName, reason)
		}
		fmt.Fprintf(out, "Verified — %d tool(s) discovered\n", res.ToolCount)
		return nil
	},
}

var mcpRunToolCmd = &cobra.Command{
	Use:   "run-tool <mcp_name> <tool_name>",
	Short: "Run a tool on an mcp",
	Long: `Call one of an mcp's tools and print the result.

Pass arguments as a JSON object with --args or --args-file (mutually exclusive);
omit both to send an empty object. If the tool itself returns an error, its
message is printed after the error class and the command exits non-zero.

If no answer arrives in time, the tool may still be running: the command says so
and exits non-zero. Check whether it took effect before running it again.`,
	Example: `  iai mcps run-tool github search_repositories --args '{"query":"interactiveai"}'
  iai mcps run-tool github search_repositories --args-file ./args.json`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])
		tool := strings.TrimSpace(args[1])

		toolArgs, err := inputs.ResolveToolArgs(mcpArgsJSON, mcpArgsFile)
		if err != nil {
			return err
		}

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}

		res, _, err := apiClient.WithTimeout(mcpRunToolTimeout).RunMcpTool(
			cmd.Context(), pCtx.orgId, pCtx.projectId, mcpName, tool, toolArgs,
		)
		if err != nil {
			return err
		}
		if res.Status != "ok" {
			return output.McpToolFailure(mcpName, tool, *res)
		}
		return output.PrintRawJSON(out, res.Result)
	},
}

var mcpDeleteCmd = &cobra.Command{
	Use:     "delete <mcp_name>",
	Aliases: []string{"rm"},
	Short:   "Delete an mcp",
	Long: `Remove the mcp, its stored credential, and cached tools. The command is
rejected while agents are attached. -f only skips the confirmation prompt.

Detach it from any attached agent first with 'iai agents update <agent> --detach-mcp <mcp_name>'.

If you signed in to this mcp, the access you approved stays granted with the
provider. Revoke it in your account there if you want it withdrawn.`,
	Example: `  iai mcps delete my-tool
  iai mcps delete my-tool -f`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		mcpName := strings.TrimSpace(args[0])

		if !mcpForce {
			confirmed, err := confirmDeletion(cmd.InOrStdin(), out, fmt.Sprintf("mcp %q", mcpName))
			if err != nil {
				return err
			}
			if !confirmed {
				fmt.Fprintln(out, "Aborted.")
				return nil
			}
		}

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), mcpOrganization, mcpProject)
		if err != nil {
			return err
		}

		res, _, err := apiClient.DeleteMcp(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			mcpName,
		)
		if err != nil {
			return err
		}
		if !res.Deleted {
			return fmt.Errorf("mcp %q was not deleted", mcpName)
		}
		fmt.Fprintf(out, "Successfully deleted mcp %q.\n", mcpName)
		return nil
	},
}

func init() {
	indexJSONShape(mcpsCmd, "env; catalog and run-tool are bare")
	mcpsCmd.PersistentFlags().
		StringVarP(&mcpProject, "project", "p", "", "Project name that owns the mcps")
	mcpsCmd.PersistentFlags().
		StringVarP(&mcpOrganization, "organization", "o", "", "Organization name that owns the project")

	for _, c := range []*cobra.Command{mcpCreateCmd, mcpUpdateCmd} {
		c.Flags().
			StringVar(&mcpClientID, "client-id", "", "Client ID of an app you registered at the provider; requires --catalog-id (oauth or client_credentials)")
		c.Flags().
			StringVar(&mcpClientSecret, "client-secret", "", "Client secret of that app; write-only. Rotatable on oauth via update, delete-and-recreate on client_credentials. Prefer --client-secret-stdin")
		c.Flags().
			BoolVar(&mcpClientSecretStdin, "client-secret-stdin", false, "Read the client secret from stdin, keeping it out of shell history and the process list")
	}

	for _, c := range []*cobra.Command{mcpCreateCmd, mcpUpdateCmd} {
		c.Flags().
			IntVar(&mcpPort, "port", 0, "Port the mcp's own server listens on (self-hosted, default 3000)")
		c.Flags().
			BoolVar(&mcpEndpoint, "endpoint", false, "Expose the mcp publicly at <mcp-name>-<project-hash>.interactive.ai (self-hosted)")
		c.Flags().
			StringVar(&mcpPath, "path", "", `Endpoint path the mcp's own server exposes (self-hosted, default "/mcp")`)
		addChoiceFlag(
			c,
			&mcpImageType,
			"image-type",
			"",
			"Self-hosted image type, internal by default on create; internal is the project's registry, platform is an image from 'iai mcps catalog'",
			mcpImageTypes,
		)
		c.Flags().
			StringVar(&mcpImageName, "image-name", "", "Container image name; a catalog id for --image-type platform (self-hosted)")
		c.Flags().
			StringVar(&mcpImageTag, "image-tag", "", "Container image tag (self-hosted)")
		c.Flags().
			StringVar(&mcpMemory, "memory", "", "Memory in megabytes (M) or gigabytes (G) (e.g. 128M, 512M, 1G, 1.5G) (self-hosted, default 128M)")
		c.Flags().
			StringVar(&mcpCPU, "cpu", "", "CPU cores or millicores (e.g. 0.5, 1, 2, 500m, 1000m) (self-hosted, default 100m)")
		addChoiceFlag(
			c,
			&mcpAuthType,
			"auth-type",
			"",
			"Authentication type, inferred on create; bearer sends Authorization: Bearer, api_key sends X-API-Key",
			mcpAuthTypes,
		)
		c.Flags().
			StringVar(&mcpCredential, "credential", "", "Credential the mcp server requires; a self-hosted mcp's server reads it from MCP_API_KEY")
		c.Flags().
			BoolVar(&mcpCredentialStdin, "credential-stdin", false, "Read the credential from stdin instead of --credential")
		c.Flags().
			StringVar(&mcpAuthHeader, "auth-header", "", "Header used for custom authentication")
		c.Flags().
			StringVar(&mcpAuthHeaderPfx, "auth-header-prefix", "", `Optional credential prefix for custom authentication (e.g. "Token ")`)
		c.Flags().
			StringVar(&mcpStackId, "stack-id", "", "Stack ID to assign the mcp to (self-hosted)")
		c.Flags().
			StringVar(&mcpScheduleUptime, "schedule-uptime", "", "When the mcp should be running (mutually exclusive with --schedule-downtime). Format: comma-separated entries of DAY_FROM-DAY_TO HH:MM-HH:MM. Example: 'Mon-Fri 07:30-20:30' (self-hosted)")
		c.Flags().
			StringVar(&mcpScheduleDowntime, "schedule-downtime", "", "When the mcp should be scaled down (mutually exclusive with --schedule-uptime). Format: comma-separated entries of DAY_FROM-DAY_TO HH:MM-HH:MM. Example: 'Sat-Sun 00:00-24:00' (self-hosted)")
		c.Flags().
			StringVar(&mcpScheduleTimezone, "schedule-timezone", "", "IANA timezone for the schedule (e.g. Europe/Berlin, US/Eastern, UTC); required with --schedule-uptime or --schedule-downtime (self-hosted)")
		c.Flags().
			IntVar(&mcpScale.Replicas, "replicas", 0, "Number of replicas (mutually exclusive with autoscaling); keep 1 if the server holds sessions in memory (self-hosted, default 1)")
		c.Flags().
			IntVar(&mcpScale.AutoscalingMin, "autoscaling-min-replicas", 0, "Minimum number of replicas for autoscaling; turning autoscaling on needs min, max, and a CPU or memory target (self-hosted)")
		c.Flags().
			IntVar(&mcpScale.AutoscalingMax, "autoscaling-max-replicas", 0, "Maximum number of replicas for autoscaling; turning autoscaling on needs min, max, and a CPU or memory target (self-hosted)")
		c.Flags().
			IntVar(&mcpScale.AutoscalingCPU, "autoscaling-cpu-percentage", 0, "CPU percentage threshold for autoscaling; turning autoscaling on needs min, max, and a CPU or memory target (self-hosted)")
		c.Flags().
			IntVar(&mcpScale.AutoscalingMemory, "autoscaling-memory-percentage", 0, "Memory percentage threshold for autoscaling; turning autoscaling on needs min, max, and a CPU or memory target (self-hosted)")
		c.Flags().
			StringVar(&mcpHealthcheckPath, "healthcheck-path", "", "HTTP path for healthcheck endpoint (e.g. /health), called without the mcp's credential; without it, an open port is enough (self-hosted)")
		c.Flags().
			IntVar(&mcpHealthcheckDelay, "healthcheck-initial-delay", 0, "Initial delay in seconds before starting healthchecks (self-hosted)")
		c.Flags().
			StringArrayVar(&mcpEnvVars, "env", nil, "Environment variable (NAME=VALUE); can be repeated (self-hosted)")
		c.Flags().
			StringArrayVar(&mcpSecretRefs, "secret", nil, "Existing project secret whose keys become environment variables; repeatable (self-hosted)")
		c.Flags().
			StringVar(&mcpDescription, "description", "", "Human-readable description of the mcp")
		c.MarkFlagsMutuallyExclusive("credential", "credential-stdin")
	}

	mcpUpdateCmd.Flags().
		BoolVar(&mcpClearEnv, "clear-env", false, "Remove all environment variables from the mcp (self-hosted)")
	mcpUpdateCmd.Flags().
		BoolVar(&mcpClearSecret, "clear-secret", false, "Remove all secret references from the mcp (self-hosted)")
	mcpUpdateCmd.Flags().
		BoolVar(&mcpClearStackID, "clear-stack-id", false, "Remove the mcp from its stack (self-hosted)")
	mcpUpdateCmd.Flags().
		BoolVar(&mcpClearHealthcheck, "clear-healthcheck", false, "Remove the healthcheck configuration from the mcp (self-hosted)")
	mcpUpdateCmd.Flags().
		BoolVar(&mcpClearSchedule, "clear-schedule", false, "Remove the schedule configuration from the mcp (self-hosted)")

	addChoiceFlag(
		mcpCreateCmd, &mcpType, "type", "",
		"Mcp type; inferred from other flags if omitted", mcpTypes,
	)
	mcpCreateCmd.Flags().
		StringVar(&mcpEndpointURL, "remote-url", "", "Remote MCP server URL — not platform-owned, dialed directly (custom remote mcp)")
	mcpCreateCmd.Flags().
		StringVar(&mcpEndpointURL, "external-url", "", "Deprecated alias for --remote-url")
	_ = mcpCreateCmd.Flags().MarkDeprecated("external-url", "use --remote-url instead")
	mcpCreateCmd.Flags().
		StringVar(&mcpCatalogID, "catalog-id", "", "Catalog entry id (see 'iai mcps catalog'); derives endpoint + auth (catalog remote mcp)")
	mcpCreateCmd.MarkFlagsMutuallyExclusive("client-secret", "client-secret-stdin")
	mcpUpdateCmd.MarkFlagsMutuallyExclusive("client-secret", "client-secret-stdin")
	mcpCreateCmd.MarkFlagsMutuallyExclusive("credential-stdin", "client-secret-stdin")
	mcpUpdateCmd.MarkFlagsMutuallyExclusive("credential-stdin", "client-secret-stdin")
	mcpUpdateCmd.Flags().Lookup("env").Usage = "Replaces the environment variables (NAME=VALUE); repeat for every entry to keep (self-hosted)"
	mcpUpdateCmd.Flags().Lookup("secret").Usage = "Replaces the secret references; repeat for every entry to keep (self-hosted)"
	indexFlag(mcpUpdateCmd, "env", "replaces")
	indexFlag(mcpUpdateCmd, "secret", "replaces")
	mcpCreateCmd.MarkFlagsMutuallyExclusive("client-id", "credential")
	mcpCreateCmd.MarkFlagsMutuallyExclusive("client-id", "credential-stdin")
	for _, urlFlag := range []string{"remote-url", "external-url"} {
		mcpCreateCmd.MarkFlagsMutuallyExclusive("client-id", urlFlag)
		mcpCreateCmd.MarkFlagsMutuallyExclusive("catalog-id", urlFlag)
		mcpCreateCmd.MarkFlagsMutuallyExclusive(urlFlag, "image-name")
	}
	mcpCreateCmd.MarkFlagsMutuallyExclusive("remote-url", "external-url")
	mcpCreateCmd.MarkFlagsMutuallyExclusive("catalog-id", "image-name")
	mcpCreateCmd.MarkFlagsMutuallyExclusive("catalog-id", "auth-header")
	mcpCreateCmd.MarkFlagsMutuallyExclusive("catalog-id", "auth-header-prefix")
	mcpCreateCmd.Flags().
		BoolVar(&mcpPersonal, "personal", false, "Personal mcp: each member connects their own account, used only for their own calls. Requires --catalog-id with an entry that signs in through the InteractiveAI app or registers a sign-in client automatically; your own OAuth app can't be used. Implies --auth-type oauth. Can't be changed after create")
	for _, other := range []string{
		"client-id", "client-secret", "client-secret-stdin", "credential", "credential-stdin",
		"remote-url", "external-url", "image-name",
	} {
		mcpCreateCmd.MarkFlagsMutuallyExclusive("personal", other)
	}

	mcpRunToolCmd.Flags().
		StringVar(&mcpArgsJSON, "args", "", "Tool arguments as an inline JSON object")
	mcpRunToolCmd.Flags().
		StringVar(&mcpArgsFile, "args-file", "", "Path to a file containing the tool arguments as a JSON object")
	mcpRunToolCmd.MarkFlagsMutuallyExclusive("args", "args-file")

	mcpDeleteCmd.Flags().BoolVarP(&mcpForce, "force", "f", false, "Skip confirmation prompt")

	mcpListCmd.Flags().BoolVar(&mcpListJSON, "json", false, "Output raw API response as JSON")
	mcpListCmd.Flags().BoolVar(&mcpListYAML, "yaml", false, "Output raw API response as YAML")
	mcpListCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	mcpListCmd.Flags().StringVar(&mcpListAgent, "agent", "",
		"Filter by agent name; defaults to the selected agent")
	mcpDescribeCmd.Flags().
		BoolVar(&mcpDescribeJSON, "json", false, "Output raw API response as JSON")
	mcpDescribeCmd.Flags().
		BoolVar(&mcpDescribeYAML, "yaml", false, "Output raw API response as YAML")
	mcpDescribeCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	mcpCatalogCmd.Flags().BoolVar(&mcpCatalogJSON, "json", false, "Output the catalog as JSON")
	mcpCatalogCmd.Flags().BoolVar(&mcpCatalogYAML, "yaml", false, "Output the catalog as YAML")
	mcpCatalogCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	mcpConnectCmd.Flags().BoolVar(&mcpConnectNoBrowser, "no-browser", false,
		"Print the sign-in URL instead of opening it")

	mcpVerifyCmd.Flags().BoolVar(&mcpVerifyJSON, "json", false, "Output raw API response as JSON")
	mcpVerifyCmd.Flags().BoolVar(&mcpVerifyYAML, "yaml", false, "Output raw API response as YAML")
	mcpVerifyCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	mcpToolsCmd.Flags().BoolVar(&mcpToolsJSON, "json", false, "Output raw API response as JSON")
	mcpToolsCmd.Flags().BoolVar(&mcpToolsYAML, "yaml", false, "Output raw API response as YAML")
	mcpToolsCmd.MarkFlagsMutuallyExclusive("json", "yaml")

	rootCmd.AddCommand(mcpsCmd)
	mcpsCmd.AddCommand(
		mcpCatalogCmd,
		mcpCreateCmd,
		mcpUpdateCmd,
		mcpListCmd,
		mcpDescribeCmd,
		mcpToolsCmd,
		mcpRevisionsCmd,
		mcpDiffCmd,
		mcpConnectCmd,
		mcpDisconnectCmd,
		mcpVerifyCmd,
		mcpRunToolCmd,
		mcpDeleteCmd,
	)
}

var (
	mcpTypes      = []string{deployment.McpTypeSelfHosted, deployment.McpTypeRemote}
	mcpImageTypes = []string{"internal", "platform"}
	mcpAuthTypes  = []string{
		string(platform.McpAuthBearer), string(platform.McpAuthAPIKey),
		string(platform.McpAuthCustom), string(platform.McpAuthNone),
		string(platform.McpAuthOAuth), string(platform.McpAuthClientCredentials),
	}
)
