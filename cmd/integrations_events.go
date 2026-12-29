package cmd

import (
	"errors"
	"fmt"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	integrationEventList      platform.IntegrationEventListOptions
	integrationAllowSecondRun bool
)

var integrationEventsCmd = &cobra.Command{
	Use:     "events",
	Aliases: []string{"event"},
	Short:   "See and retry the events an automation integration received",
	Long: `See the events an automation integration received and the runs they started, retry
events that failed, and rerun a run.`,
}

var integrationEventListCmd = &cobra.Command{
	Use:     "list <name>",
	Aliases: []string{"ls"},
	Short:   "List an integration's events",
	Long:    "List an integration's events, newest first. Use --json to see each event's runs.",
	Example: `  iai integrations events list orders
  iai integrations events list orders --state failed --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		events, raw, err := client.ListIntegrationEvents(
			cmd.Context(), pCtx.orgId, pCtx.projectId, args[0], integrationEventList,
		)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		return printIntegration(out, raw, func() error {
			return output.PrintIntegrationEvents(out, events, integrationEventList.Limit)
		})
	},
}

var integrationEventRetryCmd = &cobra.Command{
	Use:   "retry <name> [event_id]",
	Short: "Retry failed events",
	Long:  "Retry one event, or every failed event when no event is given.",
	Example: `  iai integrations events retry orders
  iai integrations events retry orders 5f0c1a2e --allow-second-run`,
	Args: cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 1 && integrationAllowSecondRun {
			return errors.New("--allow-second-run needs an event id")
		}
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		ctx, out := cmd.Context(), cmd.OutOrStdout()
		if len(args) == 1 {
			res, err := client.RetryIntegrationEvents(ctx, pCtx.orgId, pCtx.projectId, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "Queued %d event(s) again, %d left\n", res.Queued, res.Left)
			return nil
		}
		res, err := client.RetryIntegrationEvent(
			ctx, pCtx.orgId, pCtx.projectId, args[0], args[1], integrationAllowSecondRun,
		)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Event %s is %s\n", res.EventID, res.State)
		return nil
	},
}

var integrationEventRerunCmd = &cobra.Command{
	Use:   "rerun <name> <run_id>",
	Short: "Run the routine again for the event behind a run",
	Example: `  iai integrations events rerun orders run-42
  iai integrations events rerun orders run-42 --allow-second-run`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		res, err := client.RerunIntegrationRun(
			cmd.Context(), pCtx.orgId, pCtx.projectId, args[0], args[1], integrationAllowSecondRun,
		)
		if err != nil {
			return err
		}
		fmt.Fprintf(
			cmd.OutOrStdout(), "Started run %s of routine %s (%s)\n",
			res.RunID, res.RoutineID, res.Status,
		)
		return nil
	},
}

func init() {
	addIntegrationOutputFlags(integrationEventListCmd)
	f := integrationEventListCmd.Flags()
	f.StringVar(&integrationEventList.State, "state", "", "Only events in this state")
	f.IntVar(&integrationEventList.Limit, "limit", 50, "Events per page")
	f.StringVar(&integrationEventList.Before, "cursor", "",
		"ID of the last event on the previous page")
	for _, c := range []*cobra.Command{integrationEventRetryCmd, integrationEventRerunCmd} {
		c.Flags().BoolVar(&integrationAllowSecondRun, "allow-second-run", false,
			"Run it even when an earlier run may have started, which can repeat its effects")
	}
	integrationEventsCmd.AddCommand(
		integrationEventListCmd, integrationEventRetryCmd, integrationEventRerunCmd,
	)
	integrationsCmd.AddCommand(integrationEventsCmd)
}
