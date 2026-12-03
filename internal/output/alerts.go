package output

import (
	"fmt"
	"io"
	"strconv"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

func PrintAlertRuleList(out io.Writer, rules []platform.AlertRule) error {
	if len(rules) == 0 {
		fmt.Fprintln(out, "No alert rules found.")
		return nil
	}
	return PrintTable(
		out,
		[]string{"ID", "NAME", "METRIC", "ENABLED", "BREAKDOWN"},
		alertRuleRows(rules),
	)
}

func alertRuleRows(rules []platform.AlertRule) [][]string {
	rows := make([][]string, len(rules))
	for i, r := range rules {
		rows[i] = []string{
			r.ID, Printable(r.Name), r.Metric, strconv.FormatBool(r.Enabled), r.Breakdown,
		}
	}
	return rows
}

func PrintAlertChannelList(out io.Writer, channels []platform.AlertChannel) error {
	if len(channels) == 0 {
		fmt.Fprintln(out, "No alert channels found.")
		return nil
	}
	return PrintTable(out, []string{"ID", "NAME", "KIND", "LAST ERROR"}, alertChannelRows(channels))
}

func alertChannelRows(channels []platform.AlertChannel) [][]string {
	rows := make([][]string, len(channels))
	for i, c := range channels {
		lastError := ""
		if c.Status != nil {
			lastError = Printable(stringValue(c.Status.LastError))
		}
		rows[i] = []string{c.ID, Printable(c.Name), c.Kind, lastError}
	}
	return rows
}
