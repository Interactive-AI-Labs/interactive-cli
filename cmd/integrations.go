package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/utils"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const (
	// Connecting, verifying and turning on reach the provider and the agent before answering.
	integrationProviderTimeout = 90 * time.Second
	integrationSignInTimeout   = 5 * time.Minute
	integrationSignInInterval  = 3 * time.Second
)

var integrationKinds = []string{"chat", "automation"}

var (
	integrationOrganization string
	integrationProject      string
	integrationJSON         bool
	integrationYAML         bool

	integrationCatalogID        string
	integrationAgent            string
	integrationKind             string
	integrationRoutine          string
	integrationSettings         []string
	integrationSettingsFile     string
	integrationRunMetadata      []string
	integrationRunsPerHour      int
	integrationPassFiles        bool
	integrationClearRunMetadata bool
	integrationClearRunsPerHour bool

	integrationCredentials     []string
	integrationCredentialStdin bool
	integrationWait            bool
	integrationForce           bool
)

var integrationsCmd = &cobra.Command{
	Use:     "integrations",
	Aliases: []string{"integration"},
	Short:   "Connect agents to outside channels and tools",
	GroupID: groupConnectors,
	Long: `Manage a project's integrations. An integration joins an outside channel or tool,
such as Telegram, Slack or a website chat, to one agent.

Create one, connect it to the provider's account, then turn it on with
'iai integrations activate'. A chat integration carries conversations; an automation
integration starts a routine for each event it receives.

An mcp is different: it is a tool the agent calls. See 'iai mcps'.`,
}

var integrationCatalogCmd = &cobra.Command{
	Use:   "catalog [id]",
	Short: "Browse the channels and tools an agent can be connected to",
	Long: `List the integrations available to create. With an id, show that entry's settings
and credentials.`,
	Example: `  iai integrations catalog
  iai integrations catalog telegram
  iai integrations catalog telegram --json`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		entries, raw, err := client.ListIntegrationCatalog(
			cmd.Context(), pCtx.orgId, pCtx.projectId,
		)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		if len(args) == 0 {
			return printIntegration(out, raw, func() error {
				return output.PrintIntegrationCatalog(out, entries)
			})
		}
		entry, err := platform.FindIntegrationCatalogEntry(entries, args[0])
		if err != nil {
			return err
		}
		if raw, err = json.Marshal(entry); err != nil {
			return err
		}
		return printIntegration(out, raw, func() error {
			return output.PrintIntegrationCatalogEntry(out, *entry)
		})
	},
}

var integrationListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List integrations in a project",
	Example: `  iai integrations list
  iai integrations list --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		integrations, raw, err := client.ListIntegrations(
			cmd.Context(), pCtx.orgId, pCtx.projectId,
		)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		return printIntegration(out, raw, func() error {
			return output.PrintIntegrationList(out, integrations)
		})
	},
}

var integrationGetCmd = &cobra.Command{
	Use:     "get <name>",
	Aliases: []string{"describe", "desc"},
	Short:   "Show an integration",
	Long: `Show an integration's settings, status and health, and the webhook URL or website
snippet it needs. Credentials are never shown.`,
	Example: `  iai integrations get support-telegram
  iai integrations get support-telegram --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		integration, raw, err := client.GetIntegration(
			cmd.Context(), pCtx.orgId, pCtx.projectId, args[0],
		)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		return printIntegration(out, raw, func() error {
			return output.PrintIntegrationDetail(out, integration)
		})
	},
}

var integrationCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create an integration for an agent",
	Long: `Create an integration as a draft, without contacting the provider. Pass a credential
flag to connect it in the same command, or run 'iai integrations connect' afterwards.

See 'iai integrations catalog <id>' for an entry's settings and credentials.`,
	Example: `  iai integrations create support-telegram --catalog-id telegram --agent support --credential-stdin < token.txt
  iai integrations create site --catalog-id widget --agent support --set 'allowed_domains=["shop.example"]'
  iai integrations create orders --catalog-id webhook --agent ops --kind automation --routine new-order --runs-per-hour 60`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		entry, err := client.IntegrationCatalogEntry(
			cmd.Context(), pCtx.orgId, pCtx.projectId, integrationCatalogID,
		)
		if err != nil {
			return err
		}
		if err := entry.CheckAvailable(); err != nil {
			return err
		}
		create, err := integrationCreateRequest(cmd, entry, args[0])
		if err != nil {
			return err
		}
		// Bad credentials stop here, before anything is created.
		connect := integrationCredentialsGiven(cmd)
		var credentials map[string]string
		if connect {
			if credentials, err = integrationCredentialValues(cmd, entry); err != nil {
				return err
			}
		}
		return createIntegration(cmd, client, pCtx, entry, create, credentials, connect)
	},
}

var integrationUpdateCmd = &cobra.Command{
	Use:   "update <name>",
	Short: "Update an integration",
	Long: `Update an integration. Only the flags you pass are applied; settings you leave out
keep their values. The kind and the catalog entry cannot change.`,
	Example: `  iai integrations update site --set 'greeting=Hello!'
  iai integrations update orders --routine new-order-v2 --runs-per-hour 120
  iai integrations update orders --clear-runs-per-hour`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		patch, err := integrationPatch(cmd)
		if err != nil {
			return err
		}
		changesSettings := len(integrationSettings) > 0 || integrationSettingsFile != ""
		if len(patch) == 0 && !changesSettings {
			return errors.New("no fields to update; pass at least one flag")
		}
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		if changesSettings {
			_, entry, err := integrationWithEntry(cmd.Context(), client, pCtx, args[0])
			if err != nil {
				return err
			}
			if patch["settings"], err = inputs.ResolveIntegrationSettings(
				entry, integrationSettings, integrationSettingsFile,
			); err != nil {
				return err
			}
		}
		updated, _, err := client.UpdateIntegration(
			cmd.Context(), pCtx.orgId, pCtx.projectId, args[0], patch,
		)
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Updated %s\n", updated.Name)
		return nil
	},
}

var integrationConnectCmd = &cobra.Command{
	Use:   "connect <name>",
	Short: "Connect an integration to the provider's account",
	Long: `Give the provider's credentials, or sign in, so the integration can be used. In a
terminal, required credentials you leave out are asked for without showing them.

When the provider signs you in, the command prints the address to open.
Connecting may generate secrets, such as the one a webhook signs with. They are
shown once.`,
	Example: `  iai integrations connect support-telegram
  iai integrations connect support-telegram --credential-stdin < token.txt
  iai integrations connect helpdesk --credential api_token=@token.txt --credential signing_key=@key.txt
  iai integrations connect team-slack --wait`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		ctx, out := cmd.Context(), cmd.OutOrStdout()
		_, entry, err := integrationWithEntry(ctx, client, pCtx, args[0])
		if err != nil {
			return err
		}
		credentials, err := integrationCredentialValues(cmd, entry)
		if err != nil {
			return err
		}
		res, raw, err := client.WithTimeout(integrationProviderTimeout).ConnectIntegration(
			ctx, pCtx.orgId, pCtx.projectId, args[0], credentials,
		)
		if err != nil {
			return err
		}
		if err := printIntegration(out, raw, func() error {
			output.PrintIntegrationConnected(out, res)
			return nil
		}); err != nil || integrationJSON || integrationYAML || utils.OrZero(res.AuthorizeURL) == "" {
			return err
		}
		return finishIntegrationSignIn(cmd, client, pCtx, args[0])
	},
}

var integrationVerifyCmd = &cobra.Command{
	Use:   "verify <name>",
	Short: "Check an integration's connection to its provider and its agent",
	Long: `Check that the provider still accepts the credentials and that the agent answers.
Exits non-zero when the health is failing.`,
	Example: `  iai integrations verify support-telegram
  iai integrations verify support-telegram --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		res, raw, err := client.WithTimeout(integrationProviderTimeout).VerifyIntegration(
			cmd.Context(), pCtx.orgId, pCtx.projectId, args[0],
		)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		if err := printIntegration(out, raw, func() error {
			return output.PrintIntegrationVerify(out, res)
		}); err != nil {
			return err
		}
		if res.Health == platform.IntegrationHealthFailing {
			return fmt.Errorf("integration %q is failing", args[0])
		}
		return nil
	},
}

var integrationActivateCmd = &cobra.Command{
	Use:   "activate <name>",
	Short: "Turn an integration on",
	Long: `Turn a connected integration on, so its agent starts answering or its routine starts
running. It is checked first and stays off when the check fails.`,
	Example: `  iai integrations activate support-telegram`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		res, err := client.WithTimeout(integrationProviderTimeout).ActivateIntegration(
			cmd.Context(), pCtx.orgId, pCtx.projectId, args[0],
		)
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Activated %s\n", res.Name)
		return nil
	},
}

var integrationDeactivateCmd = &cobra.Command{
	Use:     "deactivate <name>",
	Short:   "Turn an integration off",
	Long:    "Turn an integration off. It stays connected and can be turned on again.",
	Example: `  iai integrations deactivate support-telegram`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		res, err := client.DeactivateIntegration(
			cmd.Context(), pCtx.orgId, pCtx.projectId, args[0],
		)
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Deactivated %s\n", res.Name)
		return nil
	},
}

var integrationDeleteCmd = &cobra.Command{
	Use:     "delete <name>",
	Aliases: []string{"rm"},
	Short:   "Delete an integration",
	Long:    "Delete an integration and its credentials, and disconnect it at the provider.",
	Example: `  iai integrations delete support-telegram
  iai integrations delete support-telegram -f`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		if !integrationForce {
			confirmed, err := confirmDeletion(
				cmd.InOrStdin(), out, fmt.Sprintf("integration %q", args[0]),
			)
			if err != nil {
				return err
			}
			if !confirmed {
				fmt.Fprintln(out, "Aborted.")
				return nil
			}
		}
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		if err := client.WithTimeout(integrationProviderTimeout).DeleteIntegration(
			cmd.Context(), pCtx.orgId, pCtx.projectId, args[0],
		); err != nil {
			return err
		}
		fmt.Fprintf(out, "Deleted integration %s\n", args[0])
		return nil
	},
}

// createIntegration creates the draft and, when credentials were given, connects it.
func createIntegration(
	cmd *cobra.Command,
	client *platform.APIClient,
	pCtx *projectContext,
	entry *platform.IntegrationCatalogEntry,
	create platform.IntegrationCreateRequest,
	credentials map[string]string,
	connect bool,
) error {
	ctx, out := cmd.Context(), cmd.OutOrStdout()
	created, _, err := client.CreateIntegration(ctx, pCtx.orgId, pCtx.projectId, create)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Created %s — %s for agent %s\n", created.Name, entry.Name, created.Agent)
	if !connect {
		fmt.Fprintf(out, "Connect it next:\n  iai integrations connect %s\n", created.Name)
		return nil
	}
	res, _, err := client.WithTimeout(integrationProviderTimeout).ConnectIntegration(
		ctx, pCtx.orgId, pCtx.projectId, created.Name, credentials,
	)
	if err != nil {
		return fmt.Errorf(
			"%s was created but not connected: %w; try again with 'iai integrations connect %s'",
			created.Name, err, created.Name,
		)
	}
	output.PrintIntegrationConnected(out, res)
	return nil
}

// finishIntegrationSignIn waits for the sign-in with --wait, else says how to check it.
func finishIntegrationSignIn(
	cmd *cobra.Command, client *platform.APIClient, pCtx *projectContext, name string,
) error {
	ctx, out := cmd.Context(), cmd.OutOrStdout()
	if !integrationWait {
		fmt.Fprintf(
			out, "\nOnce you have signed in, check it with:\n  iai integrations get %s\n", name,
		)
		return nil
	}
	fmt.Fprintln(out, "\nWaiting for the sign-in...")
	connected, err := waitForIntegration(ctx, func() (platform.Integration, error) {
		n, _, err := client.GetIntegration(ctx, pCtx.orgId, pCtx.projectId, name)
		return n, err
	}, integrationSignInTimeout, integrationSignInInterval)
	if err != nil {
		return err
	}
	output.PrintIntegrationConnected(out, platform.IntegrationConnectResult{Integration: connected})
	return nil
}

func integrationProjectClient(
	cmd *cobra.Command,
) (*projectContext, *platform.APIClient, error) {
	pCtx, client, _, err := resolveProject(
		cmd.Context(), integrationOrganization, integrationProject,
	)
	return pCtx, client, err
}

// printIntegration renders the raw answer when asked for, else the table.
func printIntegration(out io.Writer, raw json.RawMessage, table func() error) error {
	if integrationJSON {
		return output.PrintRawJSON(out, raw)
	}
	if integrationYAML {
		return output.PrintRawYAML(out, raw)
	}
	return table()
}

func integrationWithEntry(
	ctx context.Context, client *platform.APIClient, pCtx *projectContext, name string,
) (platform.Integration, *platform.IntegrationCatalogEntry, error) {
	integration, _, err := client.GetIntegration(ctx, pCtx.orgId, pCtx.projectId, name)
	if err != nil {
		return integration, nil, err
	}
	entry, err := client.IntegrationCatalogEntry(
		ctx, pCtx.orgId, pCtx.projectId, integration.CatalogID,
	)
	return integration, entry, err
}

func integrationCreateRequest(
	cmd *cobra.Command, entry *platform.IntegrationCatalogEntry, name string,
) (platform.IntegrationCreateRequest, error) {
	settings, err := inputs.ResolveIntegrationSettings(
		entry, integrationSettings, integrationSettingsFile,
	)
	if err != nil {
		return platform.IntegrationCreateRequest{}, err
	}
	metadata, err := inputs.ParseIntegrationRunMetadata(integrationRunMetadata)
	if err != nil {
		return platform.IntegrationCreateRequest{}, err
	}
	create := platform.IntegrationCreateRequest{
		Name: name, CatalogID: entry.ID, Agent: integrationAgent, Kind: integrationKind,
		RoutineID: integrationRoutine, Settings: settings, RunMetadata: metadata,
	}
	if cmd.Flags().Changed("runs-per-hour") {
		create.RunsPerHour = &integrationRunsPerHour
	}
	if cmd.Flags().Changed("pass-files") {
		create.PassFiles = &integrationPassFiles
	}
	return create, nil
}

// integrationPatch holds the changed fields, except settings, which need the catalog entry.
func integrationPatch(cmd *cobra.Command) (platform.IntegrationUpdateRequest, error) {
	metadata, err := inputs.ParseIntegrationRunMetadata(integrationRunMetadata)
	if err != nil {
		return nil, err
	}
	patch := platform.IntegrationUpdateRequest{}
	for _, field := range []struct {
		flag, key string
		value     any
	}{
		{"agent", "agent", integrationAgent},
		{"routine", "routine_id", integrationRoutine},
		{"run-metadata", "run_metadata", metadata},
		{"clear-run-metadata", "run_metadata", map[string]any{}},
		{"runs-per-hour", "runs_per_hour", integrationRunsPerHour},
		{"clear-runs-per-hour", "runs_per_hour", nil},
		{"pass-files", "pass_files", integrationPassFiles},
	} {
		if cmd.Flags().Changed(field.flag) {
			patch[field.key] = field.value
		}
	}
	return patch, nil
}

func integrationCredentialsGiven(cmd *cobra.Command) bool {
	return cmd.Flags().Changed("credential") || integrationCredentialStdin
}

func integrationCredentialValues(
	cmd *cobra.Command, entry *platform.IntegrationCatalogEntry,
) (map[string]string, error) {
	source := inputs.IntegrationCredentialSource{Files: integrationCredentials}
	in := cmd.InOrStdin()
	if integrationCredentialStdin {
		source.Stdin = in
	} else if f, ok := in.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		source.Prompt = func(label string) (string, error) {
			// stderr, so --json output stays clean.
			fmt.Fprintf(cmd.ErrOrStderr(), "%s: ", label)
			value, err := term.ReadPassword(int(f.Fd()))
			fmt.Fprintln(cmd.ErrOrStderr())
			if err != nil {
				return "", fmt.Errorf("failed to read %s: %w", label, err)
			}
			return string(value), nil
		}
	}
	return inputs.ResolveIntegrationCredentials(entry, source)
}

// waitForIntegration polls until the sign-in finishes; a draft again means it was refused or expired.
func waitForIntegration(
	ctx context.Context,
	get func() (platform.Integration, error),
	timeout, interval time.Duration,
) (platform.Integration, error) {
	timedOut := time.After(timeout)
	for {
		integration, err := get()
		if err != nil || !integration.NeedsConnect() {
			return integration, err
		}
		again := fmt.Sprintf("try again with 'iai integrations connect %s'", integration.Name)
		if integration.Status == platform.IntegrationDraft {
			return integration, fmt.Errorf("the sign-in was not completed; %s", again)
		}
		select {
		case <-ctx.Done():
			return integration, ctx.Err()
		case <-timedOut:
			return integration, fmt.Errorf("timed out waiting for the sign-in; %s", again)
		case <-time.After(interval):
		}
	}
}

func addIntegrationOutputFlags(cmds ...*cobra.Command) {
	for _, c := range cmds {
		c.Flags().BoolVar(&integrationJSON, "json", false, "Output raw API response as JSON")
		c.Flags().BoolVar(&integrationYAML, "yaml", false, "Output raw API response as YAML")
		c.MarkFlagsMutuallyExclusive("json", "yaml")
	}
}

func init() {
	integrationsCmd.PersistentFlags().
		StringVarP(&integrationProject, "project", "p", "", "Project name that owns the integrations")
	integrationsCmd.PersistentFlags().
		StringVarP(&integrationOrganization, "organization", "o", "", "Organization name that owns the project")

	addIntegrationOutputFlags(
		integrationCatalogCmd, integrationListCmd, integrationGetCmd, integrationConnectCmd,
		integrationVerifyCmd,
	)
	for _, c := range []*cobra.Command{integrationCreateCmd, integrationUpdateCmd} {
		c.Flags().
			StringVar(&integrationRoutine, "routine", "", "ID of the routine each event starts (automation)")
		c.Flags().
			StringArrayVar(&integrationSettings, "set", nil, "Setting as key=value, repeatable; lists and objects as JSON. Applied on top of --settings-file")
		c.Flags().
			StringVar(&integrationSettingsFile, "settings-file", "", "Path to a JSON or YAML file with the settings")
		c.Flags().
			StringArrayVar(&integrationRunMetadata, "run-metadata", nil, "Metadata added to every run, as key=value; repeatable (automation)")
		c.Flags().
			IntVar(&integrationRunsPerHour, "runs-per-hour", 0, "Most runs started in an hour (automation)")
		c.Flags().
			BoolVar(&integrationPassFiles, "pass-files", false, "Pass the files customers send on to the agent")
	}
	for _, c := range []*cobra.Command{integrationCreateCmd, integrationConnectCmd} {
		c.Flags().
			StringArrayVar(&integrationCredentials, "credential", nil, "Credential read from a file, as name=@file; repeatable")
		c.Flags().
			BoolVar(&integrationCredentialStdin, "credential-stdin", false, "Read the one credential from stdin, keeping it out of shell history and the process list")
	}

	integrationCreateCmd.Flags().
		StringVar(&integrationCatalogID, "catalog-id", "", "Catalog entry id (see 'iai integrations catalog')")
	integrationCreateCmd.Flags().
		StringVar(&integrationAgent, "agent", "", "Name of the agent to connect")
	_ = integrationCreateCmd.MarkFlagRequired("catalog-id")
	_ = integrationCreateCmd.MarkFlagRequired("agent")
	addChoiceFlag(
		integrationCreateCmd, &integrationKind, "kind", "",
		"What it does with what it receives; needed when the catalog entry offers both",
		integrationKinds,
	)

	integrationUpdateCmd.Flags().
		StringVar(&integrationAgent, "agent", "", "Name of the agent to connect; only while it is a draft")
	integrationUpdateCmd.Flags().Lookup("run-metadata").Usage = "Replaces the metadata added to every run (key=value); repeat for every entry to keep (automation)"
	indexFlag(integrationUpdateCmd, "run-metadata", "replaces")
	integrationUpdateCmd.Flags().
		BoolVar(&integrationClearRunMetadata, "clear-run-metadata", false, "Remove all run metadata")
	integrationUpdateCmd.Flags().
		BoolVar(&integrationClearRunsPerHour, "clear-runs-per-hour", false, "Go back to the default limit")
	integrationUpdateCmd.MarkFlagsMutuallyExclusive("run-metadata", "clear-run-metadata")
	integrationUpdateCmd.MarkFlagsMutuallyExclusive("runs-per-hour", "clear-runs-per-hour")

	integrationConnectCmd.Flags().
		BoolVar(&integrationWait, "wait", false, "Wait until you have signed in at the provider")
	integrationConnectCmd.MarkFlagsMutuallyExclusive("wait", "json")
	integrationConnectCmd.MarkFlagsMutuallyExclusive("wait", "yaml")

	integrationDeleteCmd.Flags().
		BoolVarP(&integrationForce, "force", "f", false, "Skip confirmation prompt")

	integrationsCmd.AddCommand(
		integrationCatalogCmd,
		integrationListCmd,
		integrationGetCmd,
		integrationCreateCmd,
		integrationUpdateCmd,
		integrationConnectCmd,
		integrationVerifyCmd,
		integrationActivateCmd,
		integrationDeactivateCmd,
		integrationDeleteCmd,
	)
	rootCmd.AddCommand(integrationsCmd)
}
