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
)

var alertChannelKinds = []string{"slack", "teams", "webhook"}

// The platform waits up to 75s for a slow channel to answer.
const alertChannelTestTimeout = 90 * time.Second

var alertChannelsCmd = &cobra.Command{
	Use:     "channels",
	Aliases: []string{"channel"},
	Short:   "Manage the channels alert rules notify",
}

var alertChannelsListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List an organization's alert channels",
	Long:    "List an organization's alert channels. URLs and secrets are masked.",
	Example: `  iai alerts channels list
  iai alerts channels list --json`,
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

var alertChannelsGetCmd = &cobra.Command{
	Use:     "get <id>",
	Aliases: []string{"describe", "desc"},
	Short:   "Show an alert channel",
	Long:    "Show an alert channel. URLs and secrets are masked.",
	Example: `  iai alerts channels get 7d2e4b10
  iai alerts channels get 7d2e4b10 --json`,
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

var alertChannelsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an alert channel",
	Example: `  iai alerts channels create --kind slack --name ops --url https://hooks.slack.com/services/...
  iai alerts channels create --kind webhook --name pager --url https://example.com/hook --secret-stdin < secret.txt`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return saveAlertChannel(cmd, "")
	},
}

var alertChannelsUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Change an alert channel",
	Long:  "Change an alert channel. Flags left out keep the channel's current value.",
	Example: `  iai alerts channels update 7d2e4b10 --name ops-alerts
  iai alerts channels update 7d2e4b10 --url https://hooks.slack.com/services/...`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return saveAlertChannel(cmd, args[0])
	},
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
		"%s alert channel %q (%s)\n",
		verb,
		output.Printable(channel.Name),
		channel.ID,
	)
	return nil
}

var alertChannelsDeleteCmd = &cobra.Command{
	Use:     "delete <id>",
	Aliases: []string{"rm"},
	Short:   "Delete an alert channel",
	Long:    "Delete an alert channel. Alert rules stop notifying it.",
	Example: `  iai alerts channels delete 7d2e4b10
  iai alerts channels delete 7d2e4b10 -f`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if ok, err := confirmAlertDeletion(cmd, fmt.Sprintf("alert channel %q", args[0])); !ok {
			return err
		}
		orgID, client, err := resolveOrganization(cmd.Context(), alertsOrganization)
		if err != nil {
			return err
		}
		if err := client.DeleteAlertChannel(cmd.Context(), orgID, args[0]); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Deleted alert channel %s\n", args[0])
		return nil
	},
}

var alertChannelsTestCmd = &cobra.Command{
	Use:     "test <id>",
	Short:   "Send a test message to an alert channel",
	Example: `  iai alerts channels test 7d2e4b10`,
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
		fmt.Fprintf(cmd.OutOrStdout(), "Sent a test message to alert channel %s\n", args[0])
		return nil
	},
}

func init() {
	addAlertsOutputFlags(alertChannelsListCmd, alertChannelsGetCmd)

	for _, c := range []*cobra.Command{alertChannelsCreateCmd, alertChannelsUpdateCmd} {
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
		_ = alertChannelsCreateCmd.MarkFlagRequired(name)
	}

	alertChannelsDeleteCmd.Flags().
		BoolVarP(&alertsDeleteForce, "force", "f", false, "Skip the confirmation prompt")

	alertChannelsCmd.AddCommand(
		alertChannelsListCmd, alertChannelsGetCmd, alertChannelsCreateCmd,
		alertChannelsUpdateCmd, alertChannelsDeleteCmd, alertChannelsTestCmd,
	)
}
