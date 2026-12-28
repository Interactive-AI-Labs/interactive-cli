package output

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

const reportTimeColumn = "time_dimension"

// ReportWidgetError explains why a widget has no data to show; nil when it has, or none yet.
func ReportWidgetError(reason string) error {
	switch reason {
	case "", platform.ReportNoDataYet:
		return nil
	case platform.ReportNoAccess:
		return errors.New("you don't have access to this widget's data")
	case platform.ReportSourceUnavailable:
		return errors.New("the data is temporarily unavailable; try again shortly")
	case platform.ReportQueryTooLarge:
		return errors.New("too much data to read; use a shorter range or add filters to the widget")
	case platform.ReportUnsupportedWidget:
		return errors.New(
			"the widget has an unknown field or is not a legal selection; run 'iai reports schema' for the legal ones " +
				"(when limited to agents, only those with AGENT SCOPE yes)",
		)
	case platform.ReportMixedCurrency:
		return errors.New(
			"can't add up this cost: the range spans more than one billing currency",
		)
	case platform.ReportFXRateMissing:
		return errors.New(
			"can't convert this cost: a billing cycle in the range has no exchange rate yet",
		)
	case platform.ReportBeforePricingHistory:
		return errors.New("no prices for this range: costs are priced from a later date")
	}
	return fmt.Errorf("the widget has no data to show: %s", Printable(reason))
}

// PrintReportWidgetData prints a widget's rows; agents says whether the query named some.
func PrintReportWidgetData(
	out io.Writer,
	widget map[string]any,
	data platform.ReportWidgetData,
	agents bool,
) error {
	if data.UnavailableReason == platform.ReportNoDataYet {
		fmt.Fprintln(out, "Data for this range has not been recorded yet.")
		return nil
	}
	if len(data.Rows) == 0 {
		fmt.Fprintln(out, "No data in this range.")
		if agents {
			fmt.Fprintln(out, "Check the --agents names with 'iai agents list'.")
		}
		return nil
	}
	columns, breakdown := reportWidgetColumns(widget, data.Rows)
	headers := make([]string, len(columns))
	for i, col := range columns {
		headers[i] = reportColumnHeader(col, data.Currency)
	}
	var rows [][]string
	othersListed := false
	for _, r := range data.Rows {
		row := make([]string, len(columns))
		for i, col := range columns {
			switch col {
			case reportTimeColumn:
				start := reportText(r[col])
				row[i] = LocalTime(start)
				// Longer buckets start on a UTC date, which local time could show as the day before.
				if t, ok := parseTimestamp(start); ok && data.Granularity != "hour" {
					row[i] = t.UTC().Format("2006-01-02 MST")
				}
			case breakdown:
				switch id := reportText(r[col]); id {
				case "", "__none__":
					row[i] = "(none)"
				case "__others__":
					othersListed = true
					row[i] = fmt.Sprintf("others (%s)", data.OthersCount)
				default:
					row[i] = Printable(cmp.Or(data.Labels[id], id))
				}
			default:
				unit := cmp.Or(data.RowUnits[reportText(r[breakdown])][col], data.Units[col])
				row[i] = reportFigure(r[col], unit)
			}
		}
		rows = append(rows, row)
	}
	keyed := columns[0] == reportTimeColumn || columns[0] == breakdown
	// Rows in different units have no total, and an outcome's total is its first part alone.
	if keyed && len(data.Totals) > 0 && len(data.RowUnits) == 0 && breakdown != "outcome" {
		total := make([]string, len(columns))
		for i, col := range columns {
			if v, ok := data.Totals[col]; ok {
				total[i] = reportFigure(v, data.Units[col])
			}
		}
		total[0] = "Total"
		rows = append(rows, total)
	}
	if err := PrintTable(out, headers, rows); err != nil {
		return err
	}
	// Values that can't be added up, such as averages, come without an others row.
	if n, _ := data.OthersCount.Int64(); n > 0 && !othersListed {
		fmt.Fprintf(out, "\nGroups not listed: %d\n", n)
	}
	if data.Estimate {
		fmt.Fprintln(out, "\nToday's cost is an estimate.")
	}
	if !data.FullyPriced {
		fmt.Fprintln(out, "\nSome usage has no price yet, so the cost is incomplete.")
	}
	if len(data.Segments) > 0 {
		fmt.Fprintln(out, "\nThis is the latest state; --json lists every change in the range.")
	}
	return nil
}

func reportWidgetColumns(
	widget map[string]any,
	rows []map[string]any,
) (columns []string, breakdown string) {
	// A status widget with no breakdown lists each workload.
	breakdown = "workload"
	order := []string{reportTimeColumn}
	for _, d := range reportMaps(widget["dimensions"]) {
		breakdown = reportText(d["field"])
	}
	order = append(order, breakdown)
	for _, m := range reportMaps(widget["metrics"]) {
		order = append(order, reportText(m["aggregation"])+"_"+reportText(m["measure"]))
	}
	rank := func(col string) int {
		if i := slices.Index(order, col); i >= 0 {
			return i
		}
		return len(order)
	}
	present := map[string]any{}
	for _, r := range rows {
		maps.Copy(present, r)
	}
	columns = slices.SortedFunc(maps.Keys(present), func(a, b string) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a, b))
	})
	return columns, breakdown
}

func reportMaps(v any) []map[string]any {
	items, _ := v.([]any)
	var found []map[string]any
	for _, item := range items {
		if m, ok := item.(map[string]any); ok {
			found = append(found, m)
		}
	}
	return found
}

// reportColumnHeader words a column: sum_totalCost is SUM TOTAL COST (USD), count_count is COUNT.
func reportColumnHeader(col, currency string) string {
	if col == reportTimeColumn {
		return "TIME"
	}
	if aggregation, measure, ok := strings.Cut(col, "_"); ok && aggregation == measure {
		col = measure
	}
	var b strings.Builder
	for _, r := range Printable(col) {
		switch {
		case r == '_':
			b.WriteRune(' ')
			continue
		case unicode.IsUpper(r):
			b.WriteRune(' ')
		}
		b.WriteRune(unicode.ToUpper(r))
	}
	if currency != "" && strings.HasSuffix(strings.ToLower(col), "cost") {
		b.WriteString(" (" + Printable(currency) + ")")
	}
	return b.String()
}

func reportFigure(v any, unit string) string {
	text := cmp.Or(Printable(reportText(v)), "-")
	if n, ok := v.(json.Number); ok {
		// A whole number stays exact; a fraction loses float noise such as 0.30000000000000004.
		if f, err := n.Float64(); err == nil && strings.ContainsAny(text, ".eE") {
			text = strconv.FormatFloat(roundSignificant(f, 15), 'f', -1, 64)
		}
		if unit != "" {
			text += " " + strings.ReplaceAll(Printable(unit), "_", " ")
		}
	}
	return text
}
