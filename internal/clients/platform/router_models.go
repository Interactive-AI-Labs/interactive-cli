package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/google/go-querystring/query"
)

const (
	RouterModelRegionUS = "us"
	RouterModelRegionEU = "eu"
)

// ModelRow is a GET /api/v1/models row; fields are named for meaning, so ID is the id GET /api/v1/models/{id} takes.
type ModelRow struct {
	ModelName        string         `json:"id"`
	ID               string         `json:"model_uuid"`
	Developer        string         `json:"provider"`
	ContextLength    *int           `json:"context_length"`
	InputModalities  []string       `json:"input_modalities"`
	OutputModalities []string       `json:"output_modalities"`
	Region           string         `json:"region"`
	Recommendations  map[string]int `json:"recommendations"`
	ProviderNames    []string       `json:"provider_names"`
}

type RouterModelPercentiles struct {
	P50 *float64 `json:"p50"`
}

type RouterModelProvider struct {
	Name              string                  `json:"name"`
	Tag               *string                 `json:"tag"`
	Location          *string                 `json:"location"`
	ZDR               *bool                   `json:"zdr"` // nil from a backend that predates it
	Prices            map[string]float64      `json:"prices"`
	ContextLength     *int                    `json:"contextLength"`
	MaxOutputTokens   *int                    `json:"maxOutputTokens"`
	UptimeLastDay     *float64                `json:"uptimeLastDay"`
	LatencyLast30m    *RouterModelPercentiles `json:"latencyLast30m"`    // ms to first token
	ThroughputLast30m *RouterModelPercentiles `json:"throughputLast30m"` // tokens per second
}

// RouterModelDetail is the GET /api/v1/models/{id} answer; it takes projectId as a query parameter and has no envelope.
type RouterModelDetail struct {
	ID               string                `json:"id"`
	ModelName        string                `json:"modelName"`
	MarketingName    string                `json:"marketingName"`
	Developer        string                `json:"developer"`
	Description      string                `json:"description"`
	ContextLength    *int                  `json:"contextLength"`
	InputModalities  []string              `json:"inputModalities"`
	OutputModalities []string              `json:"outputModalities"`
	Prices           map[string]float64    `json:"prices"`
	TokenizerID      string                `json:"tokenizerId"`
	CreatedAt        string                `json:"createdAt"`
	Region           string                `json:"region"`
	HasOtherRegion   bool                  `json:"hasOtherRegion"`
	Recommendations  map[string]int        `json:"recommendations"`
	ProviderNames    []string              `json:"providerNames"`
	Providers        []RouterModelProvider `json:"providers"`
}

type RouterModelListOptions struct {
	// Page is 0-indexed; omitempty drops page=0 from the query, which the API
	// treats as the default first page.
	Page           int    `url:"page,omitempty"`
	Limit          int    `url:"limit,omitempty"`
	Search         string `url:"search,omitempty"`
	Region         string `url:"region,omitempty"`
	InputModality  string `url:"inputModality,omitempty"`
	OutputModality string `url:"outputModality,omitempty"`
}

type modelListBody struct {
	TotalCount *int        `json:"total_count"`
	Data       *[]ModelRow `json:"data"`
}

func (c *APIClient) ListRouterModels(
	ctx context.Context,
	projectID string,
	opts RouterModelListOptions,
) ([]ModelRow, PageMeta, json.RawMessage, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/api/v1/models")
	if err != nil {
		return nil, PageMeta{}, nil, fmt.Errorf("failed to create request: %w", err)
	}

	q, err := query.Values(opts)
	if err != nil {
		return nil, PageMeta{}, nil, fmt.Errorf("failed to encode query parameters: %w", err)
	}
	q.Set("projectId", projectID)
	req.URL.RawQuery = q.Encode()

	body, err := c.doAndRead(req, "list router models")
	if err != nil {
		return nil, PageMeta{}, nil, err
	}

	return decodeRouterModelList(body, opts)
}

// decodeRouterModelList returns the whole body as raw, which --json and --yaml print.
func decodeRouterModelList(
	body []byte,
	opts RouterModelListOptions,
) ([]ModelRow, PageMeta, json.RawMessage, error) {
	var data modelListBody
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, PageMeta{}, nil, fmt.Errorf(
			"failed to decode list router models response: %w",
			err,
		)
	}
	// A platform that predates the one model list answers without total_count, unpaged.
	if data.TotalCount == nil {
		return nil, PageMeta{}, nil, errors.New(
			"this platform does not support 'iai router models list' yet",
		)
	}
	if data.Data == nil {
		return nil, PageMeta{}, nil, errors.New(
			"failed to decode list router models response: no data in the response",
		)
	}

	total := *data.TotalCount
	meta := PageMeta{Page: opts.Page + 1, Limit: opts.Limit, TotalItems: total}
	if opts.Limit > 0 {
		meta.TotalPages = (total + opts.Limit - 1) / opts.Limit
	}
	return *data.Data, meta, json.RawMessage(body), nil
}

func routerModelPath(modelID string) string {
	return "/api/v1/models/" + url.PathEscape(modelID)
}

// GetRouterModelByID retrieves a single router model by its local UUID.
func (c *APIClient) GetRouterModelByID(
	ctx context.Context,
	projectID, modelID string,
) (*RouterModelDetail, json.RawMessage, error) {
	req, err := c.newRequest(ctx, http.MethodGet, routerModelPath(modelID))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}

	q := req.URL.Query()
	q.Set("projectId", projectID)
	req.URL.RawQuery = q.Encode()

	body, err := c.doAndRead(req, "get router model")
	if err != nil {
		return nil, nil, err
	}

	var model RouterModelDetail
	if err := json.Unmarshal(body, &model); err != nil {
		return nil, nil, fmt.Errorf("failed to decode router model response: %w", err)
	}
	return &model, json.RawMessage(body), nil
}
