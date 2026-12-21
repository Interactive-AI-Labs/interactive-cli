package cmd

import (
	"fmt"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	alertChannelKind        string
	alertChannelName        string
	alertChannelURL         string
	alertChannelSecret      string
	alertChannelSecretStdin bool
	channelTitle            string
	channelMessage          string
	channelTo               []string
)

var alertChannelKinds = []string{"slack", "teams", "webhook"}

// The platform waits up to 75s for a slow channel to answer.
const alertChannelTestTimeout = 90 * time.Second

var channelsCmd = &cobra.Command{
	Use:     "channels",
	Aliases: []string{"channel"},
	Short:   "Manage an organization's Slack, Teams, webhook, in-app and email channels",
	GroupID: groupGovernance,
	Long: `Manage an organization's Slack, Teams and webhook channels. Alert rules notify them,
and send posts a message to one. Every organization also has the built-in in-app and
email channels, which only send uses.

Reading requires organization membership; changing, testing or sending to a channel
requires an organization owner or admin.
Requires iai login or JWT authentication.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		chainRootPersistentPreRun(cmd, args)
		return requireLoginAuth("channels")
	},
}

func init() {
	channelsCmd.PersistentFlags().
		StringVarP(&alertsOrganization, "organization", "o", "", "Organization name that owns the channels")

	list := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List an organization's channels",
		Long:    "List an organization's channels. URLs and secrets are masked.",
		Example: `  iai channels list
  iai channels list --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			orgID, client, err := resolveOrganization(cmd.Context(), alertsOrganization)
			if err != nil {
				return err
			}
			channels, raw, err := client.ListAlertChannels(cmd.Context(), orgID)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			return printAlerts(
				out,
				raw,
				func() error { return output.PrintAlertChannelList(out, channels) },
			)
		},
	}

	get := &cobra.Command{
		Use:     "get <id>",
		Aliases: []string{"describe", "desc"},
		Short:   "Show a channel",
		Long:    "Show a channel. URLs and secrets are masked.",
		Example: `  iai channels get 7d2e4b10
  iai channels get 7d2e4b10 --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			orgID, client, err := resolveOrganization(cmd.Context(), alertsOrganization)
			if err != nil {
				return err
			}
			channel, raw, err := client.GetAlertChannel(cmd.Context(), orgID, args[0])
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			return printAlerts(
				out,
				raw,
				func() error { return output.PrintAlertChannelDetail(out, channel) },
			)
		},
	}

	create := &cobra.Command{
		Use:   "create",
		Short: "Create a channel",
		Example: `  iai channels create --kind slack --name ops --url https://hooks.slack.com/services/...
  iai channels create --kind webhook --name pager --url https://example.com/hook --secret-stdin < secret.txt`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return saveAlertChannel(cmd, "")
		},
	}

	update := &cobra.Command{
		Use:   "update <id>",
		Short: "Change a channel",
		Long:  "Change a channel. Flags left out keep the channel's current value.",
		Example: `  iai channels update 7d2e4b10 --name ops-alerts
  iai channels update 7d2e4b10 --url https://hooks.slack.com/services/...`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return saveAlertChannel(cmd, args[0])
		},
	}

	del := &cobra.Command{
		Use:     "delete <id>",
		Aliases: []string{"rm"},
		Short:   "Delete a channel",
		Long:    "Delete a channel. Alert rules stop notifying it.",
		Example: `  iai channels delete 7d2e4b10
  iai channels delete 7d2e4b10 -f`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if ok, err := confirmAlertDeletion(cmd, fmt.Sprintf("channel %q", args[0])); !ok {
				return err
			}
			orgID, client, err := resolveOrganization(cmd.Context(), alertsOrganization)
			if err != nil {
				return err
			}
			if err := client.DeleteAlertChannel(cmd.Context(), orgID, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted channel %s\n", args[0])
			return nil
		},
	}

	test := &cobra.Command{
		Use:     "test <id>",
		Short:   "Send a test message to a channel",
		Example: `  iai channels test 7d2e4b10`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			orgID, client, err := resolveOrganization(
				cmd.Context(), alertsOrganization, resolveOpts{apiTimeout: alertChannelTestTimeout},
			)
			if err != nil {
				return err
			}
			if err := client.TestAlertChannel(cmd.Context(), orgID, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Sent a test message to channel %s\n", args[0])
			return nil
		},
	}

	send := &cobra.Command{
		Use:   "send <id>",
		Short: "Send a message to a channel",
		Example: `  iai channels send 7d2e4b10 --title "Deploy done" --message "v1.2.3 is live"
  iai channels send in-app --title "Deploy done" --message "v1.2.3 is live" --to Members
  iai channels send email --title "Deploy done" --message "v1.2.3 is live" --to ana@example.com
  iai channels send in-app --title "Build ready" --message "Review it" --to me`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			orgID, client, err := resolveOrganization(
				cmd.Context(), alertsOrganization, resolveOpts{apiTimeout: alertChannelTestTimeout},
			)
			if err != nil {
				return err
			}
			msg := platform.ChannelMessage{
				Title:   channelTitle,
				Message: channelMessage,
				To:      channelTo,
			}
			if err := client.SendChannelMessage(cmd.Context(), orgID, args[0], msg); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Sent a message to channel %s\n", args[0])
			return nil
		},
	}

	addAlertsOutputFlags(list, get)
	for _, c := range []*cobra.Command{create, update} {
		addChoiceFlag(c, &alertChannelKind, "kind", "", "Channel kind", alertChannelKinds)
		c.Flags().StringVar(&alertChannelName, "name", "", "Channel name")
		c.Flags().
			StringVar(&alertChannelURL, "url", "", "Incoming webhook URL the channel posts to; required when --kind changes")
		c.Flags().
			StringVar(&alertChannelSecret, "secret", "", "Secret for a webhook channel; required for a webhook and when its url changes. Prefer --secret-stdin")
		c.Flags().
			BoolVar(&alertChannelSecretStdin, "secret-stdin", false, "Read the webhook secret from stdin, keeping it out of shell history and the process list")
		c.MarkFlagsMutuallyExclusive("secret", "secret-stdin")
	}
	for _, name := range []string{"kind", "name", "url"} {
		_ = create.MarkFlagRequired(name)
	}
	del.Flags().BoolVarP(&alertsDeleteForce, "force", "f", false, "Skip the confirmation prompt")
	send.Flags().StringVar(&channelTitle, "title", "", "Message title (required)")
	send.Flags().StringVar(&channelMessage, "message", "", "Message text (required)")
	send.Flags().
		StringArrayVar(&channelTo, "to", nil, "In-app and email only: a role (Owners, Admins, Members, \"Everyone with access\"), a member email, or \"me\" (the signed-in user); repeat for more. Default: Owners and Admins")
	_ = send.MarkFlagRequired("title")
	_ = send.MarkFlagRequired("message")

	channelsCmd.AddCommand(list, get, create, update, del, test, send)
	rootCmd.AddCommand(channelsCmd)
}

func saveAlertChannel(cmd *cobra.Command, channelID string) error {
	changed := cmd.Flags().Changed
	secretGiven := changed("secret") || changed("secret-stdin")
	if channelID != "" && !changed("kind") && !changed("name") && !changed("url") && !secretGiven {
		return fmt.Errorf("no fields to update; pass at least one flag")
	}
	secret, err := inputs.ResolveCredential(
		cmd.InOrStdin(),
		alertChannelSecret,
		alertChannelSecretStdin,
	)
	if err != nil {
		return err
	}
	orgID, client, err := resolveOrganization(cmd.Context(), alertsOrganization)
	if err != nil {
		return err
	}
	var saved *platform.AlertChannelBody
	if channelID != "" {
		current, _, err := client.GetAlertChannel(cmd.Context(), orgID, channelID)
		if err != nil {
			return err
		}
		saved = &current.AlertChannelBody
	}
	given := func(ok bool, value *string) *string {
		if ok {
			return value
		}
		return nil
	}
	body := inputs.AlertChannelBody(saved, inputs.AlertChannelChanges{
		Kind:   given(changed("kind"), &alertChannelKind),
		Name:   given(changed("name"), &alertChannelName),
		URL:    given(changed("url"), &alertChannelURL),
		Secret: given(secretGiven, &secret),
	})
	channel, err := client.SaveAlertChannel(cmd.Context(), orgID, channelID, body)
	if err != nil {
		return err
	}
	verb := "Created"
	if channelID != "" {
		verb = "Updated"
	}
	fmt.Fprintf(
		cmd.OutOrStdout(),
		"%s channel %q (%s)\n",
		verb,
		output.Printable(channel.Name),
		channel.ID,
	)
	return nil
}
