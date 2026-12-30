package output

import (
	"fmt"
	"io"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

func PrintCreditStatus(out io.Writer, s platform.CreditStatus) error {
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "Plan:\t%s\n", Printable(s.TierName))
	fmt.Fprintf(w, "Credit Balance:\t%s\n", billingAmount(s.Balance))
	fmt.Fprintf(
		w,
		"Total Credit Consumption This Billing Cycle:\t%s\n",
		billingAmount(s.Consumption),
	)
	return w.Flush()
}

func PrintCostSummary(out io.Writer, s platform.CostSummary) error {
	tokens, infrastructure := s.Groups.Tokens, s.Groups.Infrastructure
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "Period:\t%s to %s\n", s.StartDate, s.EndDate)
	for _, row := range []struct {
		label  string
		amount *platform.Figure
	}{
		{"Platform Fee", s.Fee},
		{"Seats", s.Seats},
		{"Usage", &s.Consumption},
		{"Tokens", &tokens.Total},
		{"  Agents", &tokens.Parts.Agents},
		{"  Copilot", &tokens.Parts.Copilot},
		{"  Translations", &tokens.Parts.Translations},
		{"  API", &tokens.Parts.API},
		{"Infrastructure", &infrastructure.Total},
		{"  Deployment", &infrastructure.Parts.Deployment},
		{"  Storage", &infrastructure.Parts.Storage},
		{"Total cost", &s.Total},
	} {
		if row.amount != nil {
			fmt.Fprintf(w, "%s:\t%s\n", row.label, billingAmount(*row.amount))
		}
	}
	return w.Flush()
}

// billingAmount says unavailable where formatFigure prints a dash, which could read as nothing spent.
func billingAmount(f platform.Figure) string {
	if f.Money == nil {
		return "unavailable"
	}
	if f.AsOf != "" {
		return formatFigure(f) + " (as of " + f.AsOf + ")"
	}
	return formatFigure(f)
}
