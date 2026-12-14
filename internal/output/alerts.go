package output

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

func PrintAlertRuleList(out io.Writer, rules []platform.AlertRule) error {
	if len(rules) == 0 {
		fmt.Fprintln(out, "No alert rules found.")
		return nil
	}
	rows := make([][]string, len(rules))
	for i, r := range rules {
		rows[i] = []string{
			r.ID, Printable(r.Name), r.Metric, strconv.FormatBool(r.Enabled), r.Breakdown,
		}
	}
	return PrintTable(out, []string{"ID", "NAME", "METRIC", "ENABLED", "BREAKDOWN"}, rows)
}

func PrintAlertChannelList(out io.Writer, channels []platform.AlertChannel) error {
	if len(channels) == 0 {
		fmt.Fprintln(out, "No alert channels found.")
		return nil
	}
	rows := make([][]string, len(channels))
	for i, c := range channels {
		lastError := ""
		if c.Status != nil {
			lastError = Printable(stringValue(c.Status.LastError))
		}
		rows[i] = []string{c.ID, Printable(c.Name), c.Kind, lastError}
	}
	return PrintTable(out, []string{"ID", "NAME", "KIND", "LAST ERROR"}, rows)
}

func PrintAlertRuleDetail(out io.Writer, r platform.AlertRule) error {
	thresholds := make([]string, len(r.Thresholds))
	for i, t := range r.Thresholds {
		thresholds[i] = strconv.FormatFloat(t, 'f', -1, 64)
	}
	targets := "all"
	if len(r.Targets) > 0 {
		targets = alertList(r.Targets)
	}
	channels := "all"
	if r.ChannelIDs != nil {
		channels = alertList(r.ChannelIDs)
	}
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "ID:\t%s\n", r.ID)
	fmt.Fprintf(w, "Name:\t%s\n", Printable(r.Name))
	fmt.Fprintf(w, "Metric:\t%s\n", r.Metric)
	fmt.Fprintf(w, "Enabled:\t%t\n", r.Enabled)
	fmt.Fprintf(w, "Breakdown:\t%s\n", r.Breakdown)
	fmt.Fprintf(w, "Targets:\t%s\n", targets)
	fmt.Fprintf(w, "Thresholds:\t%s\n", strings.Join(thresholds, ", "))
	fmt.Fprintf(w, "Window:\t%s\n", Printable(r.Window))
	fmt.Fprintf(w, "Remind:\t%t\n", r.Remind)
	fmt.Fprintf(w, "Recover:\t%t\n", r.Recover)
	fmt.Fprintf(w, "In-App:\t%s\n", alertNotification(r.InApp, "people", r.InApp.People))
	fmt.Fprintf(w, "Email:\t%s\n", alertNotification(r.Email, "addresses", r.Email.Addresses))
	fmt.Fprintf(w, "Channels:\t%s\n", channels)
	return w.Flush()
}

func PrintAlertChannelDetail(out io.Writer, c platform.AlertChannel) error {
	secret := "not set"
	if stringValue(c.Secret) != "" {
		secret = "set"
	}
	var status platform.AlertChannelStatus
	if c.Status != nil {
		status = *c.Status
	}
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "ID:\t%s\n", c.ID)
	fmt.Fprintf(w, "Name:\t%s\n", Printable(c.Name))
	fmt.Fprintf(w, "Kind:\t%s\n", c.Kind)
	fmt.Fprintf(w, "URL:\t%s\n", Printable(c.URL))
	fmt.Fprintf(w, "Secret:\t%s\n", secret)
	fmt.Fprintf(w, "Last Attempt:\t%s\n", LocalTime(stringValue(status.LastAttemptAt)))
	fmt.Fprintf(w, "Last Error:\t%s\n", Printable(stringValue(status.LastError)))
	return w.Flush()
}

func alertNotification(n platform.AlertNotification, label string, others []string) string {
	if !n.On {
		return "off"
	}
	return fmt.Sprintf("on; roles: %s; %s: %s", alertList(n.Roles), label, alertList(others))
}

func alertList(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return Printable(strings.Join(items, ", "))
}
