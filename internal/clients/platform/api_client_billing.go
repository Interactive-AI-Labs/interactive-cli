package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/google/go-querystring/query"
)

type CreditStatus struct {
	TierName    string `json:"tier_name"`
	Balance     Figure `json:"balance"`
	Consumption Figure `json:"consumption"`
}

// CostSummaryOptions holds the first and last day (YYYY-MM-DD); without them it is the current billing cycle.
type CostSummaryOptions struct {
	StartDate string `url:"start_date,omitempty"`
	EndDate   string `url:"end_date,omitempty"`
}

type CostSummary struct {
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	Fee         *Figure `json:"fee"`
	Seats       *Figure `json:"seats"`
	Consumption Figure  `json:"consumption"`
	Total       Figure  `json:"total"`
	Groups      struct {
		Tokens struct {
			Total Figure `json:"total"`
			Parts struct {
				Agents       Figure `json:"agents"`
				Copilot      Figure `json:"copilot"`
				Translations Figure `json:"translations"`
				API          Figure `json:"api"`
			} `json:"parts"`
		} `json:"tokens"`
		Infrastructure struct {
			Total Figure `json:"total"`
			Parts struct {
				Deployment Figure `json:"deployment"`
				Storage    Figure `json:"storage"`
			} `json:"parts"`
		} `json:"infrastructure"`
	} `json:"groups"`
}

func billingPath(orgID, resource string) string {
	return "/api/v1/billing/organizations/" + url.PathEscape(orgID) + "/" + resource
}

func (c *APIClient) GetCreditStatus(
	ctx context.Context,
	orgID string,
) (CreditStatus, json.RawMessage, error) {
	return getBody[CreditStatus](c, ctx, billingPath(orgID, "credit-status"), nil, "get billing")
}

func (c *APIClient) GetCostSummary(
	ctx context.Context,
	orgID string,
	opts CostSummaryOptions,
) (CostSummary, json.RawMessage, error) {
	q, err := query.Values(opts)
	if err != nil {
		return CostSummary{}, nil, fmt.Errorf("failed to encode query parameters: %w", err)
	}
	return getBody[CostSummary](c, ctx, billingPath(orgID, "cost-summary"), q, "get usage")
}
