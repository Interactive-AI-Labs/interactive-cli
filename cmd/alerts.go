package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	alertsOrganization string
	alertsJSON         bool
	alertsYAML         bool
	alertsDeleteForce  bool

	alertRuleFile string

	alertChannelKind   string
	alertChannelName   string
	alertChannelURL    string
	alertChannelSecret string
	alertChannelStdin  bool
)

var alertChannelKinds = []string{"slack", "teams", "webhook"}

// The platform waits up to 75s for a slow channel to answer.
const alertChannelTestTimeout = 90 * time.Second

// printAlerts prints the response as sent with --json or --yaml, else the table.
func printAlerts(out io.Writer, raw json.RawMessage, table func() error) error {
	switch {
	case alertsJSON:
		return output.PrintRawJSON(out, raw)
	case alertsYAML:
		return output.PrintRawYAML(out, raw)
	}
	return table()
}

// confirmAlertDeletion asks unless --force; false means the user declined.
func confirmAlertDeletion(cmd *cobra.Command, target string) (bool, error) {
	if alertsDeleteForce {
		return true, nil
	}
	confirmed, err := confirmDeletion(cmd.InOrStdin(), cmd.OutOrStdout(), target)
	if err == nil && !confirmed {
		fmt.Fprintln(cmd.OutOrStdout(), "Aborted.")
	}
	return confirmed, err
}

var alertsCmd = &cobra.Command{
	Use:     "alerts",
	Aliases: []string{"alert"},
	Short:   "Manage an organization's alert rules and notification channels",
	GroupID: groupGovernance,
	Long: `Manage an organization's alert rules, which watch a metric and notify when it
crosses a threshold, and the Slack, Teams or webhook channels they notify.

Reading requires organization membership; changing requires an organization owner or admin.
Requires iai login or JWT authentication.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		chainRootPersistentPreRun(cmd, args)
		return requireLoginAuth("alerts")
	},
}

var alertRulesCmd = &cobra.Command{
	Use:     "rules",
	Aliases: []string{"rule"},
	Short:   "Manage alert rules",
}

var alertRulesListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List an organization's alert rules",
	Example: `  iai alerts rules list
  iai alerts rules list --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		orgID, client, err := resolveOrganization(cmd.Context(), alertsOrganization)
		if err != nil {
			return err
		}
		rules, raw, err := client.ListAlertRules(cmd.Context(), orgID)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		return printAlerts(out, raw, func() error { return output.PrintAlertRuleList(out, rules) })
	},
}

var alertRulesGetCmd = &cobra.Command{
	Use:     "get <id>",
	Aliases: []string{"describe", "desc"},
	Short:   "Show an alert rule",
	Long: `Show an alert rule. --json prints the whole rule, which 'iai alerts rules update --file'
reads back.`,
	Example: `  iai alerts rules get 3f9c1a2b
  iai alerts rules get 3f9c1a2b --json > rule.json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		orgID, client, err := resolveOrganization(cmd.Context(), alertsOrganization)
		if err != nil {
			return err
		}
		rule, raw, err := client.GetAlertRule(cmd.Context(), orgID, args[0])
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		return printAlerts(out, raw, func() error {
			return output.PrintAlertRuleList(out, []platform.AlertRule{rule})
		})
	},
}

const alertRuleFileLong = `

The rule is a JSON object, as 'iai alerts rules get --json' prints it, for example:

  {
    "name": "Database disk at 80%",
    "metric": "databaseDisk",
    "enabled": true,
    "breakdown": "organisation",
    "targets": [],
    "thresholds": [80],
    "window": "",
    "remind": true,
    "recover": true,
    "inApp": {"on": true, "roles": ["Owners", "Admins"], "people": []},
    "email": {"on": false, "roles": [], "addresses": []},
    "channelIds": null
  }

metric is resourceStatus or databaseDisk. breakdown is organisation, project, agent or
database; targets names the projects, agents or databases it watches (empty for all).
channelIds null notifies every channel, including ones added later; [] notifies none.`

var alertRulesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an alert rule from a JSON file",
	Long:  "Create an alert rule from a JSON file." + alertRuleFileLong,
	Example: `  iai alerts rules create --file rule.json
  iai alerts rules create --file - < rule.json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return saveAlertRule(cmd, "")
	},
}

var alertRulesUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Replace an alert rule with a JSON file",
	Long:  "Replace an alert rule with a JSON file holding every field." + alertRuleFileLong,
	Example: `  iai alerts rules get 3f9c1a2b --json > rule.json
  iai alerts rules update 3f9c1a2b --file rule.json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return saveAlertRule(cmd, args[0])
	},
}

// saveAlertRule creates the rule in --file, or with a ruleID replaces that rule.
func saveAlertRule(cmd *cobra.Command, ruleID string) error {
	body, err := inputs.ReadAlertRule(alertRuleFile, cmd.InOrStdin())
	if err != nil {
		return err
	}
	orgID, client, err := resolveOrganization(cmd.Context(), alertsOrganization)
	if err != nil {
		return err
	}
	rule, err := client.SaveAlertRule(cmd.Context(), orgID, ruleID, body)
	if err != nil {
		return err
	}
	verb := "Created"
	if ruleID != "" {
		verb = "Updated"
	}
	fmt.Fprintf(
		cmd.OutOrStdout(),
		"%s alert rule %q (%s)\n",
		verb,
		output.Printable(rule.Name),
		rule.ID,
	)
	return nil
}

var alertRulesDeleteCmd = &cobra.Command{
	Use:     "delete <id>",
	Aliases: []string{"rm"},
	Short:   "Delete an alert rule",
	Example: `  iai alerts rules delete 3f9c1a2b
  iai alerts rules delete 3f9c1a2b -f`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if ok, err := confirmAlertDeletion(cmd, fmt.Sprintf("alert rule %q", args[0])); !ok {
			return err
		}
		orgID, client, err := resolveOrganization(cmd.Context(), alertsOrganization)
		if err != nil {
			return err
		}
		if err := client.DeleteAlertRule(cmd.Context(), orgID, args[0]); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Deleted alert rule %s\n", args[0])
		return nil
	},
}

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
		return printAlerts(out, raw, func() error {
			return output.PrintAlertChannelList(out, []platform.AlertChannel{channel})
		})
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

// saveAlertChannel creates a channel from the flags, or with a channelID changes the flags given.
func saveAlertChannel(cmd *cobra.Command, channelID string) error {
	changed := cmd.Flags().Changed
	if channelID != "" && !changed("kind") && !changed("name") && !changed("url") &&
		!changed("secret") && !alertChannelStdin {
		return fmt.Errorf("no fields to update; pass at least one flag")
	}
	secret, err := inputs.ResolveCredential(cmd.InOrStdin(), alertChannelSecret, alertChannelStdin)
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
	given := func(name string, value *string) *string {
		if changed(name) || (name == "secret" && alertChannelStdin) {
			return value
		}
		return nil
	}
	body := inputs.AlertChannelBody(saved, inputs.AlertChannelChanges{
		Kind:   given("kind", &alertChannelKind),
		Name:   given("name", &alertChannelName),
		URL:    given("url", &alertChannelURL),
		Secret: given("secret", &secret),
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
	alertsCmd.PersistentFlags().
		StringVarP(&alertsOrganization, "organization", "o", "", "Organization name that owns the alerts")

	for _, c := range []*cobra.Command{
		alertRulesListCmd, alertRulesGetCmd, alertChannelsListCmd, alertChannelsGetCmd,
	} {
		c.Flags().BoolVar(&alertsJSON, "json", false, "Output raw API response as JSON")
		c.Flags().BoolVar(&alertsYAML, "yaml", false, "Output raw API response as YAML")
		c.MarkFlagsMutuallyExclusive("json", "yaml")
	}

	for _, c := range []*cobra.Command{alertRulesCreateCmd, alertRulesUpdateCmd} {
		c.Flags().
			StringVar(&alertRuleFile, "file", "", "Path to the JSON alert rule; - reads stdin")
		_ = c.MarkFlagRequired("file")
		indexFlag(c, "file", "- reads stdin")
	}

	for _, c := range []*cobra.Command{alertChannelsCreateCmd, alertChannelsUpdateCmd} {
		addChoiceFlag(c, &alertChannelKind, "kind", "", "Channel kind", alertChannelKinds)
		c.Flags().StringVar(&alertChannelName, "name", "", "Channel name")
		c.Flags().
			StringVar(&alertChannelURL, "url", "", "Incoming webhook URL the channel posts to")
		c.Flags().
			StringVar(&alertChannelSecret, "secret", "", "Secret for a webhook channel. Prefer --secret-stdin")
		c.Flags().
			BoolVar(&alertChannelStdin, "secret-stdin", false, "Read the webhook secret from stdin, keeping it out of shell history and the process list")
		c.MarkFlagsMutuallyExclusive("secret", "secret-stdin")
	}
	for _, name := range []string{"kind", "name", "url"} {
		_ = alertChannelsCreateCmd.MarkFlagRequired(name)
	}

	for _, c := range []*cobra.Command{alertRulesDeleteCmd, alertChannelsDeleteCmd} {
		c.Flags().BoolVarP(&alertsDeleteForce, "force", "f", false, "Skip the confirmation prompt")
	}

	alertRulesCmd.AddCommand(
		alertRulesListCmd, alertRulesGetCmd, alertRulesCreateCmd, alertRulesUpdateCmd,
		alertRulesDeleteCmd,
	)
	alertChannelsCmd.AddCommand(
		alertChannelsListCmd, alertChannelsGetCmd, alertChannelsCreateCmd,
		alertChannelsUpdateCmd, alertChannelsDeleteCmd, alertChannelsTestCmd,
	)
	alertsCmd.AddCommand(alertRulesCmd, alertChannelsCmd)
	rootCmd.AddCommand(alertsCmd)
}
