package cmd

import (
	"encoding/json"
	"fmt"
	"io"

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
)

func addAlertsOutputFlags(cmds ...*cobra.Command) {
	for _, c := range cmds {
		c.Flags().BoolVar(&alertsJSON, "json", false, "Output raw API response as JSON")
		c.Flags().BoolVar(&alertsYAML, "yaml", false, "Output raw API response as YAML")
		c.MarkFlagsMutuallyExclusive("json", "yaml")
	}
}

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

Reading requires organization membership; changing them or testing a channel requires an
organization owner or admin.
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
		return printAlerts(out, raw, func() error { return output.PrintAlertRuleDetail(out, rule) })
	},
}

const alertRuleFileLong = `

The rule is a YAML or JSON object, as 'iai alerts rules get --yaml' or '--json' prints it,
for example:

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
	Short: "Create an alert rule from a file",
	Long:  "Create an alert rule from a file." + alertRuleFileLong,
	Example: `  iai alerts rules create --file rule.json
  iai alerts rules create --file - < rule.json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return saveAlertRule(cmd, "")
	},
}

var alertRulesUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Replace an alert rule with a file",
	Long:  "Replace an alert rule with a file holding every field." + alertRuleFileLong,
	Example: `  iai alerts rules get 3f9c1a2b --json > rule.json
  iai alerts rules update 3f9c1a2b --file rule.json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return saveAlertRule(cmd, args[0])
	},
}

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

func init() {
	alertsCmd.PersistentFlags().
		StringVarP(&alertsOrganization, "organization", "o", "", "Organization name that owns the alerts")

	addAlertsOutputFlags(alertRulesListCmd, alertRulesGetCmd)

	for _, c := range []*cobra.Command{alertRulesCreateCmd, alertRulesUpdateCmd} {
		c.Flags().
			StringVar(&alertRuleFile, "file", "", "Path to the YAML or JSON alert rule; - reads stdin")
		_ = c.MarkFlagRequired("file")
		indexFlag(c, "file", "- reads stdin")
	}

	alertRulesDeleteCmd.Flags().
		BoolVarP(&alertsDeleteForce, "force", "f", false, "Skip the confirmation prompt")

	alertRulesCmd.AddCommand(
		alertRulesListCmd, alertRulesGetCmd, alertRulesCreateCmd, alertRulesUpdateCmd,
		alertRulesDeleteCmd,
	)
	alertChannelsCmd := &cobra.Command{
		Use:        "channels",
		Aliases:    []string{"channel"},
		Short:      "Manage channels; use 'iai channels' instead",
		Deprecated: "use 'iai channels' instead",
	}
	alertChannelsCmd.AddCommand(channelCommands(true)...)
	alertsCmd.AddCommand(alertRulesCmd, alertChannelsCmd)
	rootCmd.AddCommand(alertsCmd)
}
