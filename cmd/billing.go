package cmd

import (
	"fmt"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	billingOrganization string
	billingJSON         bool
	billingYAML         bool

	usagePeriod platform.CostSummaryOptions
)

const billingReadersHelp = `

Reading requires an organization owner, admin or billing user.
Requires iai login or JWT authentication.`

var billingCmd = &cobra.Command{
	Use:     "billing",
	Short:   "Show an organization's plan and credits",
	GroupID: groupGovernance,
	Long:    "Show an organization's plan and credits." + billingReadersHelp,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		chainRootPersistentPreRun(cmd, args)
		return requireLoginAuth("billing")
	},
}

var billingGetCmd = &cobra.Command{
	Use:     "get",
	Aliases: []string{"describe", "desc"},
	Short:   "Show the plan, credit balance and credit consumption",
	Long: "Show the plan, the credit balance and the credit consumption of this billing cycle." +
		billingReadersHelp,
	Example: `  iai billing get
  iai billing get --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		orgID, client, err := resolveOrganization(cmd.Context(), billingOrganization)
		if err != nil {
			return err
		}
		status, raw, err := client.GetCreditStatus(cmd.Context(), orgID)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		if billingJSON {
			return output.PrintRawJSON(out, raw)
		}
		if billingYAML {
			return output.PrintRawYAML(out, raw)
		}
		return output.PrintCreditStatus(out, status)
	},
}

var usageCmd = &cobra.Command{
	Use:     "usage",
	Short:   "Show an organization's cost for a billing cycle",
	GroupID: groupGovernance,
	Long:    "Show an organization's cost for a billing cycle or another period." + billingReadersHelp,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		chainRootPersistentPreRun(cmd, args)
		return requireLoginAuth("usage")
	},
}

var usageGetCmd = &cobra.Command{
	Use:     "get",
	Aliases: []string{"describe", "desc"},
	Short:   "Show the cost of a billing cycle or another period",
	Long: "Show the total cost of a period: the platform fee, the seats and the usage, " +
		"with the usage split into tokens and infrastructure." + billingReadersHelp,
	Example: `  iai usage get
  iai usage get --start-date 2026-11-01 --end-date 2026-11-30
  iai usage get --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Cobra counts an empty flag as set, and the empty date would then be left out of the query.
		if (usagePeriod.StartDate == "") != (usagePeriod.EndDate == "") {
			empty := "start-date"
			if usagePeriod.EndDate == "" {
				empty = "end-date"
			}
			return fmt.Errorf("if any flags in the group [start-date end-date] are set "+
				"they must all be set; empty [%s]", empty)
		}
		orgID, client, err := resolveOrganization(cmd.Context(), billingOrganization)
		if err != nil {
			return err
		}
		costs, raw, err := client.GetCostSummary(cmd.Context(), orgID, usagePeriod)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		if billingJSON {
			return output.PrintRawJSON(out, raw)
		}
		if billingYAML {
			return output.PrintRawYAML(out, raw)
		}
		return output.PrintCostSummary(out, costs)
	},
}

func init() {
	for _, c := range []*cobra.Command{billingCmd, usageCmd} {
		c.PersistentFlags().
			StringVarP(&billingOrganization, "organization", "o", "", "Organization name")
	}
	for _, c := range []*cobra.Command{billingGetCmd, usageGetCmd} {
		c.Flags().BoolVar(&billingJSON, "json", false, "Output raw API response as JSON")
		c.Flags().BoolVar(&billingYAML, "yaml", false, "Output raw API response as YAML")
		c.MarkFlagsMutuallyExclusive("json", "yaml")
	}
	usageGetCmd.Flags().StringVar(&usagePeriod.StartDate, "start-date", "",
		"First day of the period (YYYY-MM-DD, default: the current billing cycle); requires --end-date")
	usageGetCmd.Flags().StringVar(&usagePeriod.EndDate, "end-date", "",
		"Last day of the period (YYYY-MM-DD, default: the current billing cycle); requires --start-date")
	usageGetCmd.MarkFlagsRequiredTogether("start-date", "end-date")

	billingCmd.AddCommand(billingGetCmd)
	usageCmd.AddCommand(usageGetCmd)
	rootCmd.AddCommand(billingCmd, usageCmd)
}
