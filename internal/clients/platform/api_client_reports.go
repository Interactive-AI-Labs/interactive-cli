package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients"
	"github.com/google/go-querystring/query"
)

// Error codes of the reports API the CLI explains.
const (
	ReportChangedCode   = "REPORT_CHANGED"
	ReportNameTakenCode = "REPORT_NAME_TAKEN"
)

// Report is a saved report as the platform returns it.
type Report struct {
	ID           string            `json:"id"`
	ProjectID    string            `json:"project_id"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	FolderID     *string           `json:"folder_id"`
	AgentIDs     []string          `json:"agent_ids"`
	AllAgents    bool              `json:"all_agents"`
	ShowTerms    bool              `json:"show_terms"`
	DefaultRange string            `json:"default_range"`
	CanUndo      bool              `json:"can_undo"`
	CreatedAt    string            `json:"created_at"`
	UpdatedAt    string            `json:"updated_at"`
	UpdatedBy    string            `json:"updated_by"`
	UpdatedVia   string            `json:"updated_via"`
	Terms        map[string]string `json:"terms,omitempty"`
	Definition   map[string]any    `json:"definition,omitempty"`
	Filters      []any             `json:"filters,omitempty"`
	// DraftRevision is the revision of the caller's open draft the report shows, or a save
	// went into; nil for the saved report.
	DraftRevision *int64 `json:"draft_revision"`
}

type ReportFolder struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// DefaultReportRange is the range the platform saves when a report names none.
const DefaultReportRange = "last7Days"

// ApplyReportBody is the body of POST …/reports/apply: with an id it replaces that report.
type ApplyReportBody struct {
	ID                string `json:"id,omitempty"`
	ExpectedUpdatedAt string `json:"expected_updated_at,omitempty"`
	Force             bool   `json:"force,omitempty"`
	UpdatedVia        string `json:"updated_via"`
	// DraftRevision saves into the caller's open draft, refused unless it is still at this revision.
	DraftRevision *int64 `json:"draft_revision,omitempty"`
	// FolderID is absent to keep the folder, null to unfile, or a quoted id to move.
	FolderID     json.RawMessage   `json:"folder_id,omitempty"`
	Folder       string            `json:"folder,omitempty"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	AgentIDs     []string          `json:"agent_ids,omitempty"`
	AllAgents    *bool             `json:"all_agents,omitempty"`
	Terms        map[string]string `json:"terms,omitempty"`
	ShowTerms    *bool             `json:"show_terms,omitempty"`
	DefaultRange string            `json:"default_range,omitempty"`
	Definition   map[string]any    `json:"definition"`
	Filters      []any             `json:"filters,omitempty"`
}

// RestoreReportBody is the body of POST …/reports/{id}/undo.
type RestoreReportBody struct {
	ExpectedUpdatedAt string `json:"expected_updated_at"`
	UpdatedVia        string `json:"updated_via"`
}

// ReportError is a refusal of the reports API, with its code and details.
type ReportError struct {
	Code    string
	Message string
	Details map[string]any
}

func (e *ReportError) Error() string { return e.Message }

// reportRefusal reads a refusal of action: {"detail": {"error": …}} or {"error": …}.
func reportRefusal(action string) func(status int, body []byte) error {
	return func(status int, body []byte) error {
		type refusal struct {
			Code    string         `json:"code"`
			Details map[string]any `json:"details"`
		}
		var parsed struct {
			Detail struct {
				Error refusal `json:"error"`
			} `json:"detail"`
			Error refusal `json:"error"`
		}
		_ = json.Unmarshal(body, &parsed)
		r := parsed.Detail.Error
		if r.Code == "" {
			r = parsed.Error
		}
		message := clients.ExtractServerMessage(body)
		if message == "" {
			message = fmt.Sprintf(
				"failed to %s: server returned %d %s", action, status, http.StatusText(status),
			)
		}
		return &ReportError{Code: r.Code, Message: message, Details: r.Details}
	}
}

func reportsPath(projectID string, segments ...string) string {
	path := fmt.Sprintf("/api/platform/v1/projects/%s/reports", url.PathEscape(projectID))
	for _, s := range segments {
		path += "/" + url.PathEscape(s)
	}
	return path
}

// reportsCall sends a reports request and answers its data decoded into T, and as sent.
// Numbers keep their exact value, so a document printed back is the one saved.
func reportsCall[T any](
	c *APIClient,
	ctx context.Context,
	method, path string,
	opts any,
	body any,
	action string,
) (T, json.RawMessage, error) {
	var zero T
	req, err := c.newJSONRequest(ctx, method, path, body)
	if err != nil {
		return zero, nil, err
	}
	q, err := query.Values(opts)
	if err != nil {
		return zero, nil, fmt.Errorf("failed to encode query parameters: %w", err)
	}
	req.URL.RawQuery = q.Encode()
	respBody, err := c.doAndReadWith(req, action, reportRefusal(action))
	if err != nil {
		return zero, nil, err
	}
	data, err := decodeSuccess[json.RawMessage](respBody, action)
	if err != nil {
		return zero, nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&zero); err != nil {
		return zero, nil, fmt.Errorf("failed to decode %s response: %w", action, err)
	}
	return zero, data, nil
}

// ReportListOptions filter GET …/reports; FolderID "none" lists those in no folder.
type ReportListOptions struct {
	FolderID string `url:"folder_id,omitempty"`
	Agent    string `url:"agent,omitempty"`
}

func (c *APIClient) ListReports(
	ctx context.Context,
	projectID string,
	opts ReportListOptions,
) ([]Report, json.RawMessage, error) {
	return reportsCall[[]Report](
		c, ctx, http.MethodGet, reportsPath(projectID), opts, nil, "list reports",
	)
}

func (c *APIClient) GetReport(
	ctx context.Context,
	projectID, reportID string,
) (Report, json.RawMessage, error) {
	return reportsCall[Report](
		c, ctx, http.MethodGet, reportsPath(projectID, reportID), nil, nil, "get report",
	)
}

type reportGetOptions struct {
	Include string `url:"include,omitempty"`
}

// GetReportOrDraft reads a report; with draft, as the caller's open draft has it, if any.
// The answer never carries a draft key, so a printed document can be saved back.
func (c *APIClient) GetReportOrDraft(
	ctx context.Context,
	projectID, reportID string,
	draft bool,
) (Report, json.RawMessage, error) {
	var opts reportGetOptions
	if draft {
		opts.Include = "draft"
	}
	_, raw, err := reportsCall[json.RawMessage](
		c, ctx, http.MethodGet, reportsPath(projectID, reportID), opts, nil, "get report",
	)
	if err != nil {
		return Report{}, nil, err
	}
	var report Report
	raw, err = OverlayDraft(raw)
	if err == nil {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		err = dec.Decode(&report)
	}
	if err != nil {
		return Report{}, nil, fmt.Errorf("failed to decode get report response: %w", err)
	}
	return report, raw, nil
}

// OverlayDraft is a report read with ?include=draft as the draft shows it: the draft's
// document, always whole, over the report's fields, with its revision as draft_revision.
func OverlayDraft(raw json.RawMessage) (json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	var draft *struct {
		Revision json.RawMessage            `json:"revision"`
		Document map[string]json.RawMessage `json:"document"`
	}
	if d := fields["draft"]; len(d) > 0 {
		if err := json.Unmarshal(d, &draft); err != nil {
			return nil, err
		}
	}
	delete(fields, "draft")
	if draft != nil {
		maps.Copy(fields, draft.Document)
		fields["draft_revision"] = draft.Revision
	}
	return json.Marshal(fields)
}

func (c *APIClient) ApplyReport(
	ctx context.Context,
	projectID string,
	body ApplyReportBody,
) (Report, error) {
	report, _, err := reportsCall[Report](
		c, ctx, http.MethodPost, reportsPath(projectID, "apply"), nil, body, "save report",
	)
	return report, err
}

// RestoreReport swaps a report with its previous version.
func (c *APIClient) RestoreReport(
	ctx context.Context,
	projectID, reportID string,
	body RestoreReportBody,
) (Report, error) {
	report, _, err := reportsCall[Report](
		c, ctx, http.MethodPost, reportsPath(projectID, reportID, "undo"), nil, body,
		"restore report",
	)
	return report, err
}

// DeleteReport deletes a report and answers it as it was, as sent.
func (c *APIClient) DeleteReport(
	ctx context.Context,
	projectID, reportID string,
) (json.RawMessage, error) {
	_, raw, err := reportsCall[json.RawMessage](
		c, ctx, http.MethodDelete, reportsPath(projectID, reportID), nil, nil, "delete report",
	)
	return raw, err
}

func (c *APIClient) ListReportFolders(
	ctx context.Context,
	projectID string,
) ([]ReportFolder, error) {
	folders, _, err := reportsCall[[]ReportFolder](
		c, ctx, http.MethodGet, reportsPath(projectID, "folders"), nil, nil, "list report folders",
	)
	return folders, err
}

// ReportRules are the legal widget selections and the report limits.
type ReportRules struct {
	Version json.Number `json:"version"`
	Sources []struct {
		ID         string `json:"id"`
		Label      string `json:"label"`
		AgentScope bool   `json:"agent_scope"`
		Combinable bool   `json:"combinable"`
	} `json:"sources"`
	Combined struct {
		View       string   `json:"view"`
		Sources    []string `json:"sources"`
		MinSources int      `json:"min_sources"`
		MaxSources int      `json:"max_sources"`
	} `json:"combined"`
	ChartTypes []struct {
		ID string `json:"id"`
	} `json:"chart_types"`
	Selections []struct {
		View        string   `json:"view"`
		Sources     []string `json:"sources"`
		Measure     string   `json:"measure"`
		Aggregation string   `json:"aggregation"`
		Breakdown   *string  `json:"breakdown"`
		ChartTypes  []string `json:"chart_types"`
		AgentScope  bool     `json:"agent_scope"`
	} `json:"selections"`
	Limits              map[string]json.Number `json:"limits"`
	DefaultRanges       []string               `json:"default_ranges"`
	ReportFilterColumns []string               `json:"report_filter_columns"`
}

func (c *APIClient) GetReportWidgetRules(
	ctx context.Context,
	projectID string,
) (ReportRules, json.RawMessage, error) {
	return reportsCall[ReportRules](
		c,
		ctx,
		http.MethodGet,
		reportsPath(projectID, "widget-rules"),
		nil,
		nil,
		"get widget rules",
	)
}

// QueryReportWidgetBody is the body of POST …/reports/execute.
type QueryReportWidgetBody struct {
	Widget        map[string]any `json:"widget"`
	FromTimestamp string         `json:"fromTimestamp"`
	ToTimestamp   string         `json:"toTimestamp"`
	Scope         ReportScope    `json:"scope"`
	Filters       []any          `json:"filters,omitempty"`
}

// ReportScope limits a query to agents; empty reads the whole project.
type ReportScope struct {
	Agents []string `json:"agents"`
}

// Reasons a widget has no data to show that the CLI explains.
const (
	ReportNoAccess             = "no_access"
	ReportNoDataYet            = "no_data_yet"
	ReportSourceUnavailable    = "source_unavailable"
	ReportQueryTooLarge        = "query_too_large"
	ReportUnsupportedWidget    = "unsupported_widget"
	ReportMixedCurrency        = "mixed_currency"
	ReportFXRateMissing        = "fx_rate_missing"
	ReportBeforePricingHistory = "before_pricing_history"
)

// ReportWidgetData is what a widget shows over a time range.
type ReportWidgetData struct {
	Granularity string `json:"granularity"`
	Currency    string `json:"currency"`
	FullyPriced bool   `json:"fully_priced"`
	Estimate    bool   `json:"estimate"`
	// Rows hold the time bucket, the breakdown value and one <aggregation>_<measure> per metric.
	Rows        []map[string]any  `json:"rows"`
	Totals      map[string]any    `json:"totals"`
	OthersCount json.Number       `json:"others_count"`
	Labels      map[string]string `json:"labels"`
	Segments    []any             `json:"segments"`
	// Units and RowUnits name a metric's unit where it differs from the metric's own.
	Units             map[string]string            `json:"units"`
	RowUnits          map[string]map[string]string `json:"row_units"`
	UnavailableReason string                       `json:"unavailable_reason"`
}

func (c *APIClient) QueryReportWidget(
	ctx context.Context,
	projectID string,
	body QueryReportWidgetBody,
) (ReportWidgetData, json.RawMessage, error) {
	return reportsCall[ReportWidgetData](
		c, ctx, http.MethodPost, reportsPath(projectID, "execute"), nil, body, "query widget",
	)
}
