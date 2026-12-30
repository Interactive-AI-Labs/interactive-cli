package platform

import (
	"errors"
	"net/url"
	"testing"
)

func TestBillingRequests(t *testing.T) {
	// No transport knows this scheme, so each call ends before the network with its request in the error.
	client := newEvalTestClient(t, "test://platform")
	tests := []struct {
		name string
		call func() error
		want string
	}{
		{
			"billing",
			func() error {
				_, _, err := client.GetCreditStatus(t.Context(), "org/1")
				return err
			},
			"Get test://platform/api/v1/billing/organizations/org%2F1/credit-status",
		},
		{
			"usage with no dates",
			func() error {
				_, _, err := client.GetCostSummary(t.Context(), "org/1", CostSummaryOptions{})
				return err
			},
			"Get test://platform/api/v1/billing/organizations/org%2F1/cost-summary",
		},
		{
			"usage with two dates",
			func() error {
				_, _, err := client.GetCostSummary(
					t.Context(),
					"org/1",
					CostSummaryOptions{StartDate: "2026-11-01", EndDate: "2026-11-30"},
				)
				return err
			},
			"Get test://platform/api/v1/billing/organizations/org%2F1/cost-summary" +
				"?end_date=2026-11-30&start_date=2026-11-01",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sent *url.Error
			err := tt.call()
			if !errors.As(err, &sent) || sent.Op+" "+sent.URL != tt.want {
				t.Errorf("got %v, want %s", err, tt.want)
			}
		})
	}
}
