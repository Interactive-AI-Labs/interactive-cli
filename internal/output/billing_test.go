package output

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

const (
	unavailableAmount = `{"kind":"unavailable","reason":"deployment_cost_unavailable"}`
	asOfAmount        = `{"kind":"amount","money":{"amount":"87.34","currency":"USD"},"as_of":"2026-12-30T08:00:00Z"}`
)

func TestPrintCreditStatus(t *testing.T) {
	tests := []struct {
		name, consumption, want string
	}{
		{
			"all amounts",
			usd("87.34"),
			"Plan:                                          Business\n" +
				"Credit Balance:                                412.50 USD\n" +
				"Total Credit Consumption This Billing Cycle:   87.34 USD\n",
		},
		{
			"one amount unavailable",
			unavailableAmount,
			"Plan:                                          Business\n" +
				"Credit Balance:                                412.50 USD\n" +
				"Total Credit Consumption This Billing Cycle:   unavailable\n",
		},
		{
			"one amount with an as_of time",
			asOfAmount,
			"Plan:                                          Business\n" +
				"Credit Balance:                                412.50 USD\n" +
				"Total Credit Consumption This Billing Cycle:   87.34 USD (as of 2026-12-30T08:00:00Z)\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := `{"tier_name":"Business","balance":` + usd("412.50") +
				`,"consumption":` + tt.consumption + `}`
			var status platform.CreditStatus
			if err := json.Unmarshal([]byte(body), &status); err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			if err := PrintCreditStatus(&buf, status); err != nil || buf.String() != tt.want {
				t.Errorf("error %v, got:\n%s\nwant:\n%s", err, buf.String(), tt.want)
			}
		})
	}
}

func TestPrintCostSummary(t *testing.T) {
	tests := []struct {
		name                              string
		fee, seats, usage, storage, total string
		want                              string
	}{
		{
			"all amounts",
			usd("500.00"), usd("40.00"), usd("87.34"), usd("2.24"), usd("627.34"),
			"Period:           2026-12-01 to 2026-12-31\n" +
				"Platform Fee:     500.00 USD\n" +
				"Seats:            40.00 USD\n" +
				"Usage:            87.34 USD\n" +
				"Tokens:           60.10 USD\n" +
				"  Agents:         41.00 USD\n" +
				"  Copilot:        15.10 USD\n" +
				"  Translations:   1.00 USD\n" +
				"  API:            3.00 USD\n" +
				"Infrastructure:   27.24 USD\n" +
				"  Deployment:     25.00 USD\n" +
				"  Storage:        2.24 USD\n" +
				"Total cost:       627.34 USD\n",
		},
		{
			"no platform fee and seats",
			"null", "null", usd("87.34"), usd("2.24"), usd("87.34"),
			"Period:           2026-12-01 to 2026-12-31\n" +
				"Usage:            87.34 USD\n" +
				"Tokens:           60.10 USD\n" +
				"  Agents:         41.00 USD\n" +
				"  Copilot:        15.10 USD\n" +
				"  Translations:   1.00 USD\n" +
				"  API:            3.00 USD\n" +
				"Infrastructure:   27.24 USD\n" +
				"  Deployment:     25.00 USD\n" +
				"  Storage:        2.24 USD\n" +
				"Total cost:       87.34 USD\n",
		},
		{
			"one amount unavailable",
			usd("500.00"), usd("40.00"), usd("87.34"), unavailableAmount, usd("627.34"),
			"Period:           2026-12-01 to 2026-12-31\n" +
				"Platform Fee:     500.00 USD\n" +
				"Seats:            40.00 USD\n" +
				"Usage:            87.34 USD\n" +
				"Tokens:           60.10 USD\n" +
				"  Agents:         41.00 USD\n" +
				"  Copilot:        15.10 USD\n" +
				"  Translations:   1.00 USD\n" +
				"  API:            3.00 USD\n" +
				"Infrastructure:   27.24 USD\n" +
				"  Deployment:     25.00 USD\n" +
				"  Storage:        unavailable\n" +
				"Total cost:       627.34 USD\n",
		},
		{
			"one amount with an as_of time",
			usd("500.00"), usd("40.00"), asOfAmount, usd("2.24"), usd("627.34"),
			"Period:           2026-12-01 to 2026-12-31\n" +
				"Platform Fee:     500.00 USD\n" +
				"Seats:            40.00 USD\n" +
				"Usage:            87.34 USD (as of 2026-12-30T08:00:00Z)\n" +
				"Tokens:           60.10 USD\n" +
				"  Agents:         41.00 USD\n" +
				"  Copilot:        15.10 USD\n" +
				"  Translations:   1.00 USD\n" +
				"  API:            3.00 USD\n" +
				"Infrastructure:   27.24 USD\n" +
				"  Deployment:     25.00 USD\n" +
				"  Storage:        2.24 USD\n" +
				"Total cost:       627.34 USD\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := `{"start_date":"2026-12-01","end_date":"2026-12-31",` +
				`"fee":` + tt.fee + `,"seats":` + tt.seats +
				`,"consumption":` + tt.usage + `,"total":` + tt.total +
				`,"groups":{"tokens":{"total":` + usd("60.10") +
				`,"parts":{"agents":` + usd("41.00") + `,"copilot":` + usd("15.10") +
				`,"translations":` + usd("1.00") + `,"api":` + usd("3.00") + `}},` +
				`"infrastructure":{"total":` + usd("27.24") +
				`,"parts":{"deployment":` + usd("25.00") + `,"storage":` + tt.storage + `}}}}`
			var costs platform.CostSummary
			if err := json.Unmarshal([]byte(body), &costs); err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			if err := PrintCostSummary(&buf, costs); err != nil || buf.String() != tt.want {
				t.Errorf("error %v, got:\n%s\nwant:\n%s", err, buf.String(), tt.want)
			}
		})
	}
}
