package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/google/go-querystring/query"
)

const (
	IntegrationDraft            = "draft"
	IntegrationWaitingForSignIn = "waiting_for_sign_in"
	IntegrationConnected        = "connected"
	IntegrationActive           = "active"

	IntegrationAvailable     = "available"
	IntegrationHealthFailing = "failing"
	IntegrationKindAutomated = "automation"
	IntegrationReplyHere     = "here"
	IntegrationOwnerPerson   = "person"
)

type IntegrationField struct {
	Name        string  `json:"name"`
	Label       string  `json:"label"`
	Help        string  `json:"help"`
	Type        string  `json:"type"`
	Required    bool    `json:"required"`
	Secret      bool    `json:"secret"`
	Choices     []any   `json:"choices"`
	Default     any     `json:"default"`
	Placeholder *string `json:"placeholder"`
	Editable    bool    `json:"editable"`
}

// IntegrationSetup is what a person makes at the provider before connecting, such as their own Slack app.
type IntegrationSetup struct {
	Steps     []string `json:"steps"`
	CreateURL string   `json:"create_url"`
	Manifest  string   `json:"manifest"`
}

type IntegrationCatalogEntry struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Status      string             `json:"status"`
	Kinds       []string           `json:"kinds"`
	Connect     string             `json:"connect"`
	PeopleReply string             `json:"people_reply"`
	Fields      []IntegrationField `json:"fields"`
	Setup       *IntegrationSetup  `json:"setup"`
}

func (e *IntegrationCatalogEntry) CheckAvailable() error {
	if e.Status != IntegrationAvailable {
		return fmt.Errorf("%s cannot be used here yet — see 'iai integrations catalog'", e.ID)
	}
	return nil
}

type Integration struct {
	Name                 string         `json:"name"`
	CatalogID            string         `json:"catalog_id"`
	Kind                 string         `json:"kind"`
	Agent                string         `json:"agent"`
	RoutineID            *string        `json:"routine_id"`
	Status               string         `json:"status"`
	Health               string         `json:"health"`
	HealthDetail         *string        `json:"health_detail"`
	Account              *string        `json:"account"`
	Settings             map[string]any `json:"settings"`
	RunMetadata          map[string]any `json:"run_metadata"`
	RunsPerHour          *int           `json:"runs_per_hour"`
	PassFiles            bool           `json:"pass_files"`
	WebhookURL           *string        `json:"webhook_url"`
	EmbedSnippet         *string        `json:"embed_snippet"`
	WaitingConversations int            `json:"waiting_conversations"`
	CreatedAt            string         `json:"created_at"`
	UpdatedAt            string         `json:"updated_at"`
}

// NeedsConnect reports whether the integration still lacks an account at its provider.
func (i Integration) NeedsConnect() bool {
	return i.Status != IntegrationConnected && i.Status != IntegrationActive
}

type IntegrationCreateRequest struct {
	Name        string         `json:"name"`
	CatalogID   string         `json:"catalog_id"`
	Agent       string         `json:"agent"`
	Kind        string         `json:"kind,omitempty"`
	RoutineID   string         `json:"routine_id,omitempty"`
	Settings    map[string]any `json:"settings,omitempty"`
	RunMetadata map[string]any `json:"run_metadata,omitempty"`
	RunsPerHour *int           `json:"runs_per_hour,omitempty"`
	PassFiles   *bool          `json:"pass_files,omitempty"`
}

// IntegrationUpdateRequest holds only the changed fields; a null runs_per_hour restores the default.
type IntegrationUpdateRequest = map[string]any

type IntegrationConnectResult struct {
	Integration  Integration       `json:"integration"`
	AuthorizeURL *string           `json:"authorize_url"`
	Secrets      map[string]string `json:"secrets"` // generated values, answered only once
}

type IntegrationVerifyResult struct {
	Health   string `json:"health"`
	Provider struct {
		Health string  `json:"health"`
		Detail *string `json:"detail"`
	} `json:"provider"`
	Agent struct {
		OK      bool    `json:"ok"`
		Version *string `json:"version"`
		Error   *string `json:"error"`
	} `json:"agent"`
}

type IntegrationConversation struct {
	ID                  string               `json:"id"`
	Integration         string               `json:"integration"`
	CatalogID           string               `json:"catalog_id"`
	CustomerName        *string              `json:"customer_name"`
	Owner               string               `json:"owner"`
	WaitingSince        *string              `json:"waiting_since"`
	Reason              *string              `json:"reason"`
	LastCustomerMessage *string              `json:"last_customer_message"`
	CanReply            bool                 `json:"can_reply"`
	ProviderURL         *string              `json:"provider_url"` // where people answer, when not here
	CreatedAt           string               `json:"created_at"`
	UpdatedAt           string               `json:"updated_at"`
	Messages            []IntegrationMessage `json:"messages"` // oldest first; absent in lists
	Handoffs            []IntegrationHandoff `json:"handoffs"`
}

type IntegrationMessage struct {
	ID        string  `json:"id"`
	From      string  `json:"from"`
	Author    *string `json:"author"`
	Text      string  `json:"text"`
	CreatedAt *string `json:"created_at"`
	Delivery  *string `json:"delivery"` // sending, sent or failed; nil for the customer's
}

type IntegrationHandoff struct {
	ID          string  `json:"id"`
	CreatedAt   string  `json:"created_at"`
	Reason      *string `json:"reason"`
	Note        *string `json:"note"`
	GivenBackAt *string `json:"given_back_at"`
}

type IntegrationConversationListOptions struct {
	Waiting     bool   `url:"waiting,omitempty"`
	Integration string `url:"integration,omitempty"`
	Limit       int    `url:"limit,omitempty"`
	Before      string `url:"before,omitempty"`
}

type IntegrationReply struct {
	Text           string `json:"text"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

type IntegrationEvent struct {
	ID         string  `json:"id"`
	State      string  `json:"state"`
	RunID      *string `json:"run_id"`
	Attempts   int     `json:"attempts"`
	LastError  *string `json:"last_error"`
	ReceivedAt string  `json:"received_at"`
}

type IntegrationEventListOptions struct {
	State  string `url:"state,omitempty"`
	Limit  int    `url:"limit,omitempty"`
	Before string `url:"before,omitempty"`
}

type IntegrationEventsRetry struct {
	Queued int `json:"queued"`
	Left   int `json:"left"`
}

type IntegrationEventRetry struct {
	EventID string `json:"event_id"`
	State   string `json:"state"`
}

type IntegrationRerun struct {
	RunID     string `json:"run_id"`
	RerunOf   string `json:"rerun_of"`
	Status    string `json:"status"`
	RoutineID string `json:"routine_id"`
}

type integrationItems[T any] struct {
	Items []T `json:"items"`
}

func integrationPath(orgID, projectID, resource string, segments ...string) string {
	path := evalBasePath(orgID, projectID) + "/" + resource
	for _, s := range segments {
		path += "/" + url.PathEscape(s)
	}
	return path
}

// sendIntegration calls an integrations endpoint; none of them use the success envelope.
func sendIntegration[T any](
	c *APIClient, ctx context.Context, method, path string, body any, action string,
) (T, json.RawMessage, error) {
	req, err := c.newJSONRequest(ctx, method, path, body)
	if err != nil {
		var zero T
		return zero, nil, fmt.Errorf("failed to create request: %w", err)
	}
	return decodeBody[T](c, req, action)
}

// postIntegration is sendIntegration for a call whose answer nobody reads, which may be empty.
func postIntegration(
	c *APIClient,
	ctx context.Context,
	path string,
	body any,
	action string,
) error {
	req, err := c.newJSONRequest(ctx, http.MethodPost, path, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	_, err = c.doAndRead(req, action)
	return err
}

func listIntegrationItems[T any](
	c *APIClient, ctx context.Context, path string, opts any, action string,
) ([]T, json.RawMessage, error) {
	q, err := query.Values(opts)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to encode query parameters: %w", err)
	}
	list, raw, err := getBody[integrationItems[T]](c, ctx, path, q, action)
	return list.Items, raw, err
}

func (c *APIClient) ListIntegrationCatalog(
	ctx context.Context, orgID, projectID string,
) ([]IntegrationCatalogEntry, json.RawMessage, error) {
	return listIntegrationItems[IntegrationCatalogEntry](
		c, ctx, integrationPath(orgID, projectID, "integration-catalog"), nil,
		"list the integration catalog",
	)
}

func (c *APIClient) IntegrationCatalogEntry(
	ctx context.Context, orgID, projectID, id string,
) (*IntegrationCatalogEntry, error) {
	entries, _, err := c.ListIntegrationCatalog(ctx, orgID, projectID)
	if err != nil {
		return nil, err
	}
	return FindIntegrationCatalogEntry(entries, id)
}

// FindIntegrationCatalogEntry resolves one entry by id, naming the command that lists them.
func FindIntegrationCatalogEntry(
	entries []IntegrationCatalogEntry, id string,
) (*IntegrationCatalogEntry, error) {
	for i := range entries {
		if entries[i].ID == id {
			return &entries[i], nil
		}
	}
	return nil, fmt.Errorf("no catalog entry %q — see 'iai integrations catalog'", id)
}

// integrationsNotOffered is the platform's own answer where integrations are not set up.
const integrationsNotOffered = "Integrations are not available in this environment"

// IntegrationsUnavailableError marks a platform that offers no integrations here.
type IntegrationsUnavailableError struct{ error }

func (e *IntegrationsUnavailableError) Unwrap() error { return e.error }

func (c *APIClient) ListIntegrations(
	ctx context.Context, orgID, projectID string,
) ([]Integration, json.RawMessage, error) {
	const action = "list integrations"
	req, err := c.newRequest(
		ctx, http.MethodGet, integrationPath(orgID, projectID, "integrations"),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}
	body, err := c.doAndReadWith(req, action, integrationListRefusal(action))
	if err != nil {
		return nil, nil, err
	}
	var list integrationItems[Integration]
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, nil, fmt.Errorf("failed to decode %s response: %w", action, err)
	}
	return list.Items, body, nil
}

// integrationListRefusal types an older platform's 404 and that answer; any other 503 is an outage to report.
func integrationListRefusal(action string) func(status int, body []byte) error {
	return func(status int, body []byte) error {
		err := serverRefusal(action)(status, body)
		if status == http.StatusNotFound ||
			status == http.StatusServiceUnavailable && err.Error() == integrationsNotOffered {
			return &IntegrationsUnavailableError{err}
		}
		return err
	}
}

func (c *APIClient) GetIntegration(
	ctx context.Context, orgID, projectID, name string,
) (Integration, json.RawMessage, error) {
	return sendIntegration[Integration](
		c, ctx, http.MethodGet, integrationPath(orgID, projectID, "integrations", name), nil,
		"get integration",
	)
}

func (c *APIClient) CreateIntegration(
	ctx context.Context, orgID, projectID string, create IntegrationCreateRequest,
) (Integration, json.RawMessage, error) {
	return sendIntegration[Integration](
		c, ctx, http.MethodPost, integrationPath(orgID, projectID, "integrations"), create,
		"create integration",
	)
}

func (c *APIClient) UpdateIntegration(
	ctx context.Context, orgID, projectID, name string, patch IntegrationUpdateRequest,
) (Integration, json.RawMessage, error) {
	return sendIntegration[Integration](
		c, ctx, http.MethodPatch, integrationPath(orgID, projectID, "integrations", name), patch,
		"update integration",
	)
}

func (c *APIClient) DeleteIntegration(ctx context.Context, orgID, projectID, name string) error {
	path := integrationPath(orgID, projectID, "integrations", name)
	req, err := c.newRequest(ctx, http.MethodDelete, path)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	_, err = c.doAndRead(req, "delete integration")
	return err
}

func (c *APIClient) ConnectIntegration(
	ctx context.Context, orgID, projectID, name string, credentials map[string]string,
) (IntegrationConnectResult, json.RawMessage, error) {
	if credentials == nil {
		credentials = map[string]string{}
	}
	return sendIntegration[IntegrationConnectResult](
		c, ctx, http.MethodPost, integrationPath(orgID, projectID, "integrations", name, "connect"),
		map[string]any{"credentials": credentials}, "connect integration",
	)
}

func (c *APIClient) VerifyIntegration(
	ctx context.Context, orgID, projectID, name string,
) (IntegrationVerifyResult, json.RawMessage, error) {
	return sendIntegration[IntegrationVerifyResult](
		c, ctx, http.MethodPost, integrationPath(orgID, projectID, "integrations", name, "verify"),
		nil, "verify integration",
	)
}

func (c *APIClient) ActivateIntegration(
	ctx context.Context, orgID, projectID, name string,
) (Integration, error) {
	res, _, err := sendIntegration[Integration](
		c,
		ctx,
		http.MethodPost,
		integrationPath(orgID, projectID, "integrations", name, "activate"),
		nil,
		"activate integration",
	)
	return res, err
}

func (c *APIClient) DeactivateIntegration(
	ctx context.Context, orgID, projectID, name string,
) (Integration, error) {
	res, _, err := sendIntegration[Integration](
		c, ctx, http.MethodPost,
		integrationPath(orgID, projectID, "integrations", name, "deactivate"),
		nil, "deactivate integration",
	)
	return res, err
}

func (c *APIClient) ListIntegrationEvents(
	ctx context.Context, orgID, projectID, name string, opts IntegrationEventListOptions,
) ([]IntegrationEvent, json.RawMessage, error) {
	return listIntegrationItems[IntegrationEvent](
		c, ctx, integrationPath(orgID, projectID, "integrations", name, "events"), opts,
		"list integration events",
	)
}

func (c *APIClient) RetryIntegrationEvents(
	ctx context.Context, orgID, projectID, name string,
) (IntegrationEventsRetry, error) {
	res, _, err := sendIntegration[IntegrationEventsRetry](
		c, ctx, http.MethodPost,
		integrationPath(orgID, projectID, "integrations", name, "events", "retry"),
		nil, "retry integration events",
	)
	return res, err
}

func (c *APIClient) RetryIntegrationEvent(
	ctx context.Context, orgID, projectID, name, eventID string, allowSecondRun bool,
) (IntegrationEventRetry, error) {
	res, _, err := sendIntegration[IntegrationEventRetry](
		c, ctx, http.MethodPost,
		integrationPath(orgID, projectID, "integrations", name, "events", eventID, "retry"),
		map[string]any{"allow_second_run": allowSecondRun}, "retry integration event",
	)
	return res, err
}

func (c *APIClient) RerunIntegrationRun(
	ctx context.Context, orgID, projectID, name, runID string, allowSecondRun bool,
) (IntegrationRerun, error) {
	res, _, err := sendIntegration[IntegrationRerun](
		c, ctx, http.MethodPost,
		integrationPath(orgID, projectID, "integrations", name, "runs", runID, "rerun"),
		map[string]any{"allow_second_run": allowSecondRun}, "rerun integration run",
	)
	return res, err
}

func (c *APIClient) ListIntegrationConversations(
	ctx context.Context, orgID, projectID string, opts IntegrationConversationListOptions,
) ([]IntegrationConversation, json.RawMessage, error) {
	return listIntegrationItems[IntegrationConversation](
		c, ctx, integrationPath(orgID, projectID, "integration-conversations"), opts,
		"list integration conversations",
	)
}

func (c *APIClient) GetIntegrationConversation(
	ctx context.Context, orgID, projectID, id string,
) (IntegrationConversation, json.RawMessage, error) {
	return sendIntegration[IntegrationConversation](
		c, ctx, http.MethodGet, integrationPath(orgID, projectID, "integration-conversations", id),
		nil, "get integration conversation",
	)
}

func (c *APIClient) ReplyIntegrationConversation(
	ctx context.Context, orgID, projectID, id string, reply IntegrationReply,
) error {
	return postIntegration(
		c, ctx, integrationPath(orgID, projectID, "integration-conversations", id, "reply"),
		reply, "reply to integration conversation",
	)
}

func (c *APIClient) GiveBackIntegrationConversation(
	ctx context.Context, orgID, projectID, id string,
) error {
	return postIntegration(
		c, ctx, integrationPath(orgID, projectID, "integration-conversations", id, "give-back"),
		nil, "give back integration conversation",
	)
}
