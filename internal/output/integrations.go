package output

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/utils"
)

const integrationTextWidth = 60

func PrintIntegrationCatalog(out io.Writer, entries []platform.IntegrationCatalogEntry) error {
	if len(entries) == 0 {
		fmt.Fprintln(out, "No catalog entries found.")
		return nil
	}
	rows := make([][]string, len(entries))
	for i, e := range entries {
		rows[i] = []string{
			Printable(e.ID), Printable(e.Name), words(e.Status), words(strings.Join(e.Kinds, ", ")),
			words(e.Connect), Printable(e.Description),
		}
	}
	return PrintTable(
		out, []string{"ID", "NAME", "STATUS", "KINDS", "CONNECT WITH", "DESCRIPTION"}, rows,
	)
}

func PrintIntegrationCatalogEntry(out io.Writer, e platform.IntegrationCatalogEntry) error {
	peopleReply := "at the provider"
	if e.PeopleReply == platform.IntegrationReplyHere {
		peopleReply = "with 'iai integrations conversations reply'"
	}
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "ID:\t%s\n", Printable(e.ID))
	fmt.Fprintf(w, "Name:\t%s\n", Printable(e.Name))
	fmt.Fprintf(w, "Description:\t%s\n", Printable(e.Description))
	fmt.Fprintf(w, "Status:\t%s\n", words(e.Status))
	fmt.Fprintf(w, "Kinds:\t%s\n", words(strings.Join(e.Kinds, ", ")))
	fmt.Fprintf(w, "Connect With:\t%s\n", words(e.Connect))
	fmt.Fprintf(w, "People Reply:\t%s\n", peopleReply)
	if err := w.Flush(); err != nil {
		return err
	}
	var settings, credentials [][]string
	for _, f := range e.Fields {
		help := Printable(strings.TrimSpace(f.Label + " — " + f.Help))
		if f.Secret {
			credentials = append(credentials, []string{Printable(f.Name), yesNo(f.Required), help})
			continue
		}
		kind := words(f.Type)
		if len(f.Choices) > 0 {
			choices := make([]string, len(f.Choices))
			for i, c := range f.Choices {
				choices[i] = Printable(fmt.Sprint(c))
			}
			kind = strings.Join(choices, "|")
		}
		def := "-"
		if f.Default != nil {
			def = Printable(formatSummaryValue(f.Default))
		}
		settings = append(settings, []string{
			Printable(f.Name), kind, yesNo(f.Required), def, yesNo(f.Editable), help,
		})
	}
	if len(settings) > 0 {
		fmt.Fprintln(out, "\nSettings (--set name=value):")
		headers := []string{"NAME", "TYPE", "REQUIRED", "DEFAULT", "EDITABLE", "ABOUT"}
		if err := PrintTable(out, headers, settings); err != nil {
			return err
		}
	}
	if len(credentials) > 0 {
		fmt.Fprintln(out, "\nCredentials (--credential name=@file):")
		if err := PrintTable(out, []string{"NAME", "REQUIRED", "ABOUT"}, credentials); err != nil {
			return err
		}
	}
	if e.Setup != nil {
		printIntegrationSetup(out, *e.Setup)
	}
	return nil
}

func printIntegrationSetup(out io.Writer, s platform.IntegrationSetup) {
	fmt.Fprintln(out, "\nBefore connecting:")
	for i, step := range s.Steps {
		fmt.Fprintf(out, "  %d. %s\n", i+1, Printable(step))
	}
	fmt.Fprintf(out, "\nLink:\n  %s\n", Printable(s.CreateURL))
	fmt.Fprintf(
		out,
		"\nManifest, to paste by hand instead:\n%s\n",
		printableLines(strings.TrimSpace(s.Manifest), "  "),
	)
}

func PrintIntegrationList(out io.Writer, integrations []platform.Integration) error {
	if len(integrations) == 0 {
		fmt.Fprintln(out, "No integrations found.")
		return nil
	}
	rows := make([][]string, len(integrations))
	for i, n := range integrations {
		rows[i] = []string{
			Printable(n.Name), Printable(n.CatalogID), words(n.Kind), Printable(n.Agent),
			words(n.Status), words(n.Health),
			dash(n.Account), fmt.Sprint(n.WaitingConversations),
		}
	}
	return PrintTable(out, []string{
		"NAME", "CATALOG ID", "KIND", "AGENT", "STATUS", "HEALTH", "ACCOUNT", "WAITING",
	}, rows)
}

func PrintIntegrationDetail(out io.Writer, n platform.Integration) error {
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "Name:\t%s\n", Printable(n.Name))
	fmt.Fprintf(w, "Catalog ID:\t%s\n", Printable(n.CatalogID))
	fmt.Fprintf(w, "Kind:\t%s\n", Printable(n.Kind))
	fmt.Fprintf(w, "Agent:\t%s\n", Printable(n.Agent))
	if n.RoutineID != nil {
		fmt.Fprintf(w, "Routine:\t%s\n", Printable(*n.RoutineID))
	}
	fmt.Fprintf(w, "Status:\t%s\n", words(n.Status))
	fmt.Fprintf(w, "Health:\t%s\n", healthText(n.Health, n.HealthDetail))
	fmt.Fprintf(w, "Account:\t%s\n", dash(n.Account))
	fmt.Fprintf(w, "Pass Files:\t%s\n", yesNo(n.PassFiles))
	if n.Kind == platform.IntegrationKindAutomated {
		runs := "default"
		if n.RunsPerHour != nil {
			runs = fmt.Sprint(*n.RunsPerHour)
		}
		fmt.Fprintf(w, "Runs Per Hour:\t%s\n", runs)
	} else {
		fmt.Fprintf(w, "Waiting Conversations:\t%d\n", n.WaitingConversations)
	}
	fmt.Fprintf(w, "Created:\t%s\n", LocalTime(n.CreatedAt))
	fmt.Fprintf(w, "Updated:\t%s\n", LocalTime(n.UpdatedAt))
	printIntegrationValues(w, "Settings", n.Settings)
	printIntegrationValues(w, "Run Metadata", n.RunMetadata)
	if err := w.Flush(); err != nil {
		return err
	}
	printIntegrationAddresses(out, n)
	if n.NeedsConnect() {
		fmt.Fprintf(out, "\nNot connected yet:\n  iai integrations connect %s\n", Printable(n.Name))
	}
	return nil
}

func printIntegrationValues(w io.Writer, title string, values map[string]any) {
	if len(values) == 0 {
		return
	}
	fmt.Fprintf(w, "%s:\n", title)
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if values[name] == nil {
			continue
		}
		fmt.Fprintf(w, "  %s:\t%s\n", Printable(name), Printable(formatSummaryValue(values[name])))
	}
}

func printIntegrationAddresses(out io.Writer, n platform.Integration) {
	if url := utils.OrZero(n.WebhookURL); url != "" {
		fmt.Fprintf(out, "\nWebhook URL:\n  %s\n", Printable(url))
	}
	if snippet := utils.OrZero(n.EmbedSnippet); snippet != "" {
		fmt.Fprintf(out, "\nAdd this to your website:\n%s\n", printableLines(snippet, "  "))
	}
}

// PrintIntegrationConnected reports a connect call, including generated secrets the platform answers only once.
func PrintIntegrationConnected(out io.Writer, res platform.IntegrationConnectResult) {
	name := Printable(res.Integration.Name)
	signIn := utils.OrZero(res.AuthorizeURL)
	switch account := utils.OrZero(res.Integration.Account); {
	case signIn != "":
		fmt.Fprintf(out, "Open this address to sign in to %s:\n  %s\n", name, Printable(signIn))
	case account != "":
		fmt.Fprintf(out, "Connected %s — %s\n", name, Printable(account))
	default:
		fmt.Fprintf(out, "Connected %s\n", name)
	}
	printIntegrationAddresses(out, res.Integration)
	if len(res.Secrets) > 0 {
		fmt.Fprintln(out, "\nSave these now; they are not shown again:")
		for _, key := range slices.Sorted(maps.Keys(res.Secrets)) {
			fmt.Fprintf(out, "  %s: %s\n", Printable(key), Printable(res.Secrets[key]))
		}
	}
	if signIn == "" && res.Integration.Status == platform.IntegrationConnected {
		PrintIntegrationTurnOn(out, name)
	}
}

func PrintIntegrationTurnOn(out io.Writer, name string) {
	fmt.Fprintf(out, "\nTurn it on:\n  iai integrations activate %s\n", name)
}

func PrintIntegrationVerify(out io.Writer, res platform.IntegrationVerifyResult) error {
	agent := "ok"
	if !res.Agent.OK {
		agent = healthText("not reachable", res.Agent.Error)
	} else if version := utils.OrZero(res.Agent.Version); version != "" {
		agent += " (version " + Printable(version) + ")"
	}
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "Health:\t%s\n", healthText(res.Health, nil))
	fmt.Fprintf(w, "Provider:\t%s\n", healthText(res.Provider.Health, res.Provider.Detail))
	fmt.Fprintf(w, "Agent:\t%s\n", agent)
	return w.Flush()
}

func PrintIntegrationConversations(
	out io.Writer, conversations []platform.IntegrationConversation, limit int,
) error {
	if len(conversations) == 0 {
		fmt.Fprintln(out, "No conversations found.")
		return nil
	}
	rows := make([][]string, len(conversations))
	for i, c := range conversations {
		waiting := "-"
		if c.WaitingSince != nil {
			waiting = LocalTime(*c.WaitingSince)
		}
		rows[i] = []string{
			Printable(
				c.ID,
			),
			Printable(c.Integration),
			dash(c.CustomerName),
			conversationOwner(c.Owner),
			waiting,
			truncateString(dash(c.LastCustomerMessage), integrationTextWidth),
		}
	}
	err := PrintTable(out, []string{
		"ID", "INTEGRATION", "CUSTOMER", "WITH", "WAITING SINCE", "LAST CUSTOMER MESSAGE",
	}, rows)
	printIntegrationNextPage(out, len(rows), limit, conversations[len(rows)-1].ID)
	return err
}

func PrintIntegrationConversation(out io.Writer, c platform.IntegrationConversation) error {
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "ID:\t%s\n", Printable(c.ID))
	fmt.Fprintf(w, "Integration:\t%s (%s)\n", Printable(c.Integration), Printable(c.CatalogID))
	fmt.Fprintf(w, "Customer:\t%s\n", dash(c.CustomerName))
	fmt.Fprintf(w, "With:\t%s\n", conversationOwner(c.Owner))
	if c.WaitingSince != nil {
		fmt.Fprintf(w, "Waiting Since:\t%s\n", LocalTime(*c.WaitingSince))
	}
	if c.Reason != nil {
		fmt.Fprintf(w, "Reason:\t%s\n", dash(c.Reason))
	}
	fmt.Fprintf(w, "Can Reply Here:\t%s\n", yesNo(c.CanReply))
	if c.ProviderURL != nil {
		fmt.Fprintf(w, "Answer At:\t%s\n", dash(c.ProviderURL))
	}
	fmt.Fprintf(w, "Updated:\t%s\n", LocalTime(c.UpdatedAt))
	if err := w.Flush(); err != nil {
		return err
	}
	if len(c.Handoffs) > 0 {
		rows := make([][]string, len(c.Handoffs))
		for i, h := range c.Handoffs {
			givenBack := "-"
			if h.GivenBackAt != nil {
				givenBack = LocalTime(*h.GivenBackAt)
			}
			rows[i] = []string{LocalTime(h.CreatedAt), givenBack, dash(h.Reason), dash(h.Note)}
		}
		fmt.Fprintln(out, "\nHandoffs:")
		headers := []string{"HANDED OVER", "GIVEN BACK", "REASON", "NOTE"}
		if err := PrintTable(out, headers, rows); err != nil {
			return err
		}
	}
	if len(c.Messages) > 0 {
		fmt.Fprintln(out, "\nMessages:")
	}
	for _, m := range c.Messages {
		from := Printable(m.From)
		if author := utils.OrZero(m.Author); author != "" {
			from += " (" + Printable(author) + ")"
		}
		if m.CreatedAt != nil {
			from += " · " + LocalTime(*m.CreatedAt)
		}
		if delivery := utils.OrZero(m.Delivery); delivery != "" && delivery != "sent" {
			from += " · " + Printable(delivery)
		}
		fmt.Fprintf(out, "\n%s\n%s\n", from, printableLines(m.Text, "  "))
	}
	return nil
}

func PrintIntegrationEvents(out io.Writer, events []platform.IntegrationEvent, limit int) error {
	if len(events) == 0 {
		fmt.Fprintln(out, "No events found.")
		return nil
	}
	rows := make([][]string, len(events))
	for i, e := range events {
		rows[i] = []string{
			Printable(
				e.ID,
			),
			words(e.State),
			dash(e.RunID),
			fmt.Sprint(e.Attempts),
			LocalTime(e.ReceivedAt),
			truncateString(dash(e.LastError), integrationTextWidth),
		}
	}
	err := PrintTable(
		out, []string{"ID", "STATE", "RUN", "ATTEMPTS", "RECEIVED", "LAST ERROR"}, rows,
	)
	printIntegrationNextPage(out, len(rows), limit, events[len(rows)-1].ID)
	return err
}

// printIntegrationNextPage guesses from a full page: these lists do not say whether more follow.
func printIntegrationNextPage(out io.Writer, shown, limit int, last string) {
	if limit > 0 && shown >= limit {
		fmt.Fprintf(out, "\nThere may be more — next page: --cursor %s\n", Printable(last))
	}
}

func conversationOwner(owner string) string {
	if owner == platform.IntegrationOwnerPerson {
		return "people"
	}
	return Printable(owner)
}

func healthText(health string, detail *string) string {
	if text := utils.OrZero(detail); text != "" {
		return Printable(health) + " — " + Printable(text)
	}
	return Printable(health)
}

func dash(s *string) string {
	if text := utils.OrZero(s); text != "" {
		return Printable(strings.Join(strings.Fields(text), " "))
	}
	return "-"
}

func words(s string) string { return Printable(strings.ReplaceAll(s, "_", " ")) }

// printableLines keeps a text's lines, each indented and safe to print.
func printableLines(text, indent string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\t", "  "), "\n")
	for i, line := range lines {
		lines[i] = indent + Printable(strings.TrimRight(line, "\r"))
	}
	return strings.Join(lines, "\n")
}
