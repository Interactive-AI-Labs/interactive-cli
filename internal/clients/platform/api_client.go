package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/auth"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients"
)

type APIClient struct {
	token             string
	apiKey            string
	cookies           []*http.Cookie
	httpClient        *http.Client
	hostname          string
	isApiKeyMode      bool
	cachedOrgId       string
	cachedOrgName     string
	cachedProjectId   string
	cachedProjectName string
	nameCachePath     string
}

type Organization struct {
	Id           string `json:"id"`
	Name         string `json:"name"`
	ProjectCount int    `json:"project_count"`
	Role         string `json:"role"`
}

type Project struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type CreatedProject struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	OrgId string `json:"orgId"`
}

func NewAPIClient(
	hostname string,
	timeout time.Duration,
	token string,
	apiKey string,
	cookies []*http.Cookie,
) (*APIClient, error) {
	if token == "" && apiKey == "" && len(cookies) == 0 {
		return nil, fmt.Errorf(
			"no authentication method available: provide a token, API key, or log in",
		)
	}

	client := &APIClient{
		token:        token,
		apiKey:       apiKey,
		cookies:      cookies,
		httpClient:   &http.Client{Timeout: timeout},
		hostname:     hostname,
		isApiKeyMode: apiKey != "" && token == "",
	}

	if client.isApiKeyMode {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		if err := client.validateApiKey(ctx); err != nil {
			return nil, err
		}
	}

	return client, nil
}

func (c *APIClient) WithTimeout(timeout time.Duration) *APIClient {
	slow := *c
	httpClient := *c.httpClient
	httpClient.Timeout = timeout
	slow.httpClient = &httpClient
	return &slow
}

const maxRetries = 4

const retryBaseDelay = time.Second

// retryDelay honours a Retry-After in seconds, else backs off exponentially with jitter.
func retryDelay(retryAfter string, attempt int) time.Duration {
	if secs, err := strconv.Atoi(strings.TrimSpace(retryAfter)); err == nil && secs >= 0 {
		return time.Duration(min(secs, 30)) * time.Second
	}
	d := retryBaseDelay << attempt
	return d + rand.N(d/2+1)
}

func shouldRetry(status, attempt int, replayable bool) bool {
	return status == http.StatusTooManyRequests && attempt < maxRetries && replayable
}

func (c *APIClient) do(req *http.Request) (*http.Response, error) {
	if err := clients.ApplyRequestHeaders(req, c.token, c.apiKey, c.cookies); err != nil {
		return nil, err
	}
	ctx := req.Context()
	replayable := req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
	for attempt := 0; ; attempt++ {
		resp, err := c.httpClient.Do(req)
		if err != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			return nil, err
		}
		if !shouldRetry(resp.StatusCode, attempt, replayable) {
			return resp, nil
		}
		wait := retryDelay(resp.Header.Get("Retry-After"), attempt)
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
		if req.GetBody != nil {
			if req.Body, err = req.GetBody(); err != nil {
				return nil, err
			}
		}
	}
}

func (c *APIClient) newRequest(ctx context.Context, method, rawPath string) (*http.Request, error) {
	u, err := url.Parse(c.hostname)
	if err != nil {
		return nil, fmt.Errorf("failed to parse API hostname: %w", err)
	}
	decodedPath, _ := url.PathUnescape(rawPath)
	u.Path = decodedPath
	u.RawPath = rawPath
	return http.NewRequestWithContext(ctx, method, u.String(), nil)
}

func (c *APIClient) newJSONRequest(
	ctx context.Context,
	method, rawPath string,
	body any,
) (*http.Request, error) {
	req, err := c.newRequest(ctx, method, rawPath)
	if err != nil {
		return nil, err
	}

	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to encode request body: %w", err)
		}
		clients.SetJSONBody(req, bodyBytes)
	}

	return req, nil
}

// requireAPIKeyMode refuses action unless the client sends a project API key.
func (c *APIClient) requireAPIKeyMode(action string) error {
	if c.isApiKeyMode {
		return nil
	}

	return fmt.Errorf(
		"this command requires API key authentication; a session login or token is not supported for %s. "+
			"Create a project API key in the web app and pass it with --api-key or INTERACTIVE_API_KEY, or do this in the web app",
		action,
	)
}

func (c *APIClient) validateApiKey(ctx context.Context) error {
	req, err := c.newRequest(ctx, http.MethodGet, "/api/v1/validate-api-key")
	if err != nil {
		return fmt.Errorf("failed to create validation request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("API key validation request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		if msg := clients.ExtractServerMessage(body); msg != "" {
			return fmt.Errorf("API key validation failed: %s", msg)
		}
		return fmt.Errorf("API key validation failed with status %s", resp.Status)
	}

	c.cachedOrgId = resp.Header.Get("x-org-id")
	c.cachedOrgName = resp.Header.Get("x-org-name")
	c.cachedProjectName = resp.Header.Get("x-project-name")
	c.cachedProjectId = resp.Header.Get("x-project-id")

	if c.cachedOrgId == "" || c.cachedOrgName == "" || c.cachedProjectId == "" ||
		c.cachedProjectName == "" {
		return fmt.Errorf("API key validation failed")
	}

	return nil
}

func (c *APIClient) ListOrganizations(ctx context.Context) ([]Organization, error) {
	if c.isApiKeyMode {
		return []Organization{{
			Id:   c.cachedOrgId,
			Name: c.cachedOrgName,
		}}, nil
	}

	req, err := c.newRequest(ctx, http.MethodGet, "/api/v1/session/organizations")
	if err != nil {
		return nil, fmt.Errorf("failed to create organizations request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("organizations request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		if msg := clients.ExtractServerMessage(body); msg != "" {
			return nil, fmt.Errorf("failed to list organizations: %s", msg)
		}
		return nil, fmt.Errorf("failed to list organizations: server returned %s", resp.Status)
	}

	var payload struct {
		Organizations []Organization `json:"organizations"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("failed to decode organizations response: %w", err)
	}

	return payload.Organizations, nil
}

func (c *APIClient) GetOrgIdByName(ctx context.Context, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("organization name cannot be empty")
	}

	if c.isApiKeyMode {
		if c.cachedOrgName != "" && !strings.EqualFold(name, c.cachedOrgName) {
			return "", fmt.Errorf(
				"organization %q not found; API key is scoped to organization %q",
				name,
				c.cachedOrgName,
			)
		}
		if c.cachedOrgName != "" && strings.EqualFold(name, c.cachedOrgName) {
			return c.cachedOrgId, nil
		}
		if c.cachedOrgName == "" && strings.EqualFold(name, c.cachedOrgId) {
			return c.cachedOrgId, nil
		}
		return "", fmt.Errorf(
			"organization %q not found; API key is scoped to organization ID %q",
			name,
			c.cachedOrgId,
		)
	}

	cacheKey := "org:" + name
	if id, ok := c.cachedId(cacheKey); ok {
		return id, nil
	}

	orgs, err := c.ListOrganizations(ctx)
	if err != nil {
		return "", err
	}

	if len(orgs) == 0 {
		return "", fmt.Errorf("no organizations found in your session")
	}

	var matched []Organization
	for _, org := range orgs {
		if strings.EqualFold(org.Name, name) {
			matched = append(matched, org)
		}
	}

	if len(matched) == 0 {
		names := make([]string, len(orgs))
		for i, org := range orgs {
			names[i] = org.Name
		}
		return "", notFound("organization", name, names)
	}
	if len(matched) > 1 {
		return "", fmt.Errorf("organization name %q is ambiguous; please use a unique name", name)
	}

	c.storeId(cacheKey, matched[0].Id)
	return matched[0].Id, nil
}

func (c *APIClient) ListProjects(ctx context.Context, orgId string) ([]Project, error) {
	if c.isApiKeyMode {
		return []Project{{
			Id:   c.cachedProjectId,
			Name: c.cachedProjectName,
		}}, nil
	}

	req, err := c.newRequest(
		ctx,
		http.MethodGet,
		fmt.Sprintf("/api/v1/session/organizations/%s/projects", orgId),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create projects request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("projects request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		if msg := clients.ExtractServerMessage(body); msg != "" {
			return nil, fmt.Errorf("failed to list projects: %s", msg)
		}
		return nil, fmt.Errorf("failed to list projects: server returned %s", resp.Status)
	}

	var payload struct {
		Projects []Project `json:"projects"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("failed to decode projects response: %w", err)
	}

	return payload.Projects, nil
}

// mayHaveRun reports whether the platform may have done part of the work, unlike when it refused.
func mayHaveRun(err error) bool {
	var lost *lostAnswerError
	var failed *serverFailureError
	return errors.As(err, &lost) || errors.As(err, &failed)
}

// projectWriteError says the write may have happened when its answer was lost or the platform failed.
func projectWriteError(err error, done string) error {
	if !mayHaveRun(err) {
		return err
	}
	return fmt.Errorf(
		"the project may still have been %s; check 'iai projects list' before trying again: %w",
		done,
		err,
	)
}

func (c *APIClient) CreateProject(
	ctx context.Context,
	orgId, name string,
) (CreatedProject, error) {
	req, err := c.newJSONRequest(
		ctx,
		http.MethodPost,
		"/api/v1/enforcement/projects/create",
		map[string]string{"name": name, "orgId": orgId},
	)
	if err != nil {
		return CreatedProject{}, err
	}
	body, err := c.doAndRead(req, "create project")
	if err != nil {
		return CreatedProject{}, projectWriteError(err, "created")
	}
	var project CreatedProject
	if err := json.Unmarshal(body, &project); err != nil {
		return CreatedProject{}, fmt.Errorf("failed to decode created project: %w", err)
	}
	return project, nil
}

// projectDeleteError says the project may be deleted, or partly: its files and router keys go first.
func projectDeleteError(err error) error {
	if !mayHaveRun(err) {
		return err
	}
	return fmt.Errorf(
		"the project may be partly or fully deleted; if 'iai projects list' still shows it, run the command again: %w",
		err,
	)
}

// projectDeleteRefusal marks the one 409 the platform sends after it has removed files and router keys.
func projectDeleteRefusal(status int, body []byte) error {
	err := platformRefusal("delete project")(status, body)
	var refusal struct {
		Detail struct {
			ErrorType string `json:"error_type"`
		} `json:"detail"`
	}
	if json.Unmarshal(body, &refusal) == nil &&
		refusal.Detail.ErrorType == "project_infrastructure_deletion_failed" {
		return &serverFailureError{err}
	}
	return err
}

func (c *APIClient) DeleteProject(ctx context.Context, projectId string) error {
	req, err := c.newRequest(ctx, http.MethodDelete, "/api/v1/projects/"+url.PathEscape(projectId))
	if err != nil {
		return err
	}
	// Even on an error: the deletion may have happened.
	defer c.clearNameCache()
	if _, err := c.doAndReadWith(req, "delete project", projectDeleteRefusal); err != nil {
		return projectDeleteError(err)
	}
	return nil
}

// RenameProject returns the name the platform stored.
func (c *APIClient) RenameProject(ctx context.Context, projectId, name string) (string, error) {
	req, err := c.newJSONRequest(
		ctx,
		http.MethodPatch,
		"/api/v1/projects/"+url.PathEscape(projectId),
		map[string]string{"name": name},
	)
	if err != nil {
		return "", err
	}
	// Even on an error: the rename may have happened.
	defer c.clearNameCache()
	body, err := c.doAndRead(req, "rename project")
	if err != nil {
		return "", projectWriteError(err, "renamed")
	}
	var project struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(body, &project); err != nil {
		return "", fmt.Errorf("failed to decode renamed project: %w", err)
	}
	return project.Name, nil
}

func (c *APIClient) GetProjectByName(
	ctx context.Context,
	orgId, projectName string,
) (string, error) {
	projectName = strings.TrimSpace(projectName)
	if projectName == "" {
		return "", fmt.Errorf("project name cannot be empty")
	}

	if c.isApiKeyMode {
		if orgId != c.cachedOrgId {
			return "", fmt.Errorf(
				"API key is scoped to organization ID %q, not %q",
				c.cachedOrgId,
				orgId,
			)
		}
		if c.cachedProjectName != "" && !strings.EqualFold(projectName, c.cachedProjectName) {
			return "", fmt.Errorf(
				"project %q not found; API key is scoped to project %q",
				projectName,
				c.cachedProjectName,
			)
		}
		if c.cachedProjectName != "" && strings.EqualFold(projectName, c.cachedProjectName) {
			return c.cachedProjectId, nil
		}
		if c.cachedProjectName == "" && strings.EqualFold(projectName, c.cachedProjectId) {
			return c.cachedProjectId, nil
		}
		return "", fmt.Errorf(
			"project %q not found; API key is scoped to project ID %q",
			projectName,
			c.cachedProjectId,
		)
	}

	cacheKey := "project:" + orgId + ":" + projectName
	if id, ok := c.cachedId(cacheKey); ok {
		return id, nil
	}

	projects, err := c.ListProjects(ctx, orgId)
	if err != nil {
		return "", err
	}

	if len(projects) == 0 {
		return "", fmt.Errorf("no projects found in organization")
	}

	var matched []Project
	for _, proj := range projects {
		if strings.EqualFold(proj.Name, projectName) {
			matched = append(matched, proj)
		}
	}

	if len(matched) == 0 {
		names := make([]string, len(projects))
		for i, proj := range projects {
			names[i] = proj.Name
		}
		return "", notFound("project", projectName, names)
	}
	if len(matched) > 1 {
		return "", fmt.Errorf("project name %q is ambiguous; please use a unique name", projectName)
	}

	c.storeId(cacheKey, matched[0].Id)
	return matched[0].Id, nil
}

type TraceInfo struct {
	ID               string          `json:"id"`
	Timestamp        string          `json:"timestamp"`
	Name             string          `json:"name"`
	SessionID        string          `json:"session_id"`
	UserID           string          `json:"user_id"`
	Release          string          `json:"release"`
	Version          string          `json:"version"`
	Public           bool            `json:"public"`
	Environment      string          `json:"environment"`
	Tags             []string        `json:"tags"`
	HtmlPath         string          `json:"html_path"`
	LatencyMs        *float64        `json:"latency_ms"`
	TotalCost        *float64        `json:"total_cost"`
	ObservationCount *int            `json:"observation_count"`
	InputTokens      *int            `json:"input_tokens"`
	OutputTokens     *int            `json:"output_tokens"`
	TotalTokens      *int            `json:"total_tokens"`
	Level            string          `json:"level"`
	Input            json.RawMessage `json:"input,omitempty"`
	Output           json.RawMessage `json:"output,omitempty"`
}

type TraceDetail struct {
	TraceInfo
	// Only fields unique to the detail endpoint; IO lives on the embedded TraceInfo.
	Metadata json.RawMessage `json:"metadata"`
}

type TraceMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

type traceListData struct {
	Traces []TraceInfo `json:"traces"`
	Meta   TraceMeta   `json:"meta"`
}

type traceWrapper struct {
	Trace TraceDetail `json:"trace"`
}

type TraceListOptions struct {
	Page          int      `url:"page,omitempty"`
	Limit         int      `url:"limit,omitempty"`
	UserID        string   `url:"user_id,omitempty"`
	Name          string   `url:"name,omitempty"`
	SessionID     string   `url:"session_id,omitempty"`
	FromTimestamp string   `url:"from_timestamp,omitempty"`
	ToTimestamp   string   `url:"to_timestamp,omitempty"`
	OrderBy       string   `url:"order_by,omitempty"`
	Order         string   `url:"order,omitempty"`
	Tags          []string `url:"tags,omitempty"`
	Version       string   `url:"version,omitempty"`
	Release       string   `url:"release,omitempty"`
	Environment   []string `url:"environment,omitempty"`
	MinCost       *float64 `url:"min_cost,omitempty"`
	MaxCost       *float64 `url:"max_cost,omitempty"`
	MinLatency    *float64 `url:"min_latency,omitempty"`
	MaxLatency    *float64 `url:"max_latency,omitempty"`
	MinTokens     *int     `url:"min_tokens,omitempty"`
	MaxTokens     *int     `url:"max_tokens,omitempty"`
	Model         string   `url:"model,omitempty"`
	HasError      *bool    `url:"has_error,omitempty"`
	Level         string   `url:"level,omitempty"`
	Search        string   `url:"search,omitempty"`
	Fields        string   `url:"fields,omitempty"`
	Agent         string   `url:"agent,omitempty"`
}

// ObservationInfo represents an observation returned by the list endpoint.
type ObservationInfo struct {
	ID                  string          `json:"id"`
	TraceID             string          `json:"trace_id"`
	Type                string          `json:"type"`
	Name                string          `json:"name"`
	StartTime           string          `json:"start_time"`
	EndTime             string          `json:"end_time"`
	ParentObservationID string          `json:"parent_observation_id"`
	Level               string          `json:"level"`
	StatusMessage       string          `json:"status_message"`
	Model               string          `json:"model"`
	InputTokens         *int            `json:"input_tokens"`
	OutputTokens        *int            `json:"output_tokens"`
	TotalTokens         *int            `json:"total_tokens"`
	TotalCost           *float64        `json:"total_cost"`
	LatencyMs           *float64        `json:"latency_ms"`
	Input               json.RawMessage `json:"input,omitempty"`
	Output              json.RawMessage `json:"output,omitempty"`
	Metadata            json.RawMessage `json:"metadata,omitempty"`
}

// ObservationDetail represents a single observation from the get endpoint.
type ObservationDetail struct {
	ObservationInfo
	ModelParameters json.RawMessage `json:"model_parameters,omitempty"`
	PromptName      string          `json:"prompt_name"`
	PromptVersion   *int            `json:"prompt_version"`
}

type observationListData struct {
	Observations []ObservationInfo `json:"observations"`
}

type observationWrapper struct {
	Observation ObservationDetail `json:"observation"`
}

type CursorMeta struct {
	NextCursor string `json:"next_cursor"`
}

type PageMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

type StandaloneObservationInfo struct {
	ID                  string   `json:"id"`
	TraceID             string   `json:"trace_id"`
	Type                string   `json:"type"`
	Name                string   `json:"name"`
	Model               string   `json:"model"`
	Environment         string   `json:"environment"`
	UserID              string   `json:"user_id"`
	Version             string   `json:"version"`
	StartTime           string   `json:"start_time"`
	EndTime             string   `json:"end_time"`
	ParentObservationID string   `json:"parent_observation_id"`
	Level               string   `json:"level"`
	StatusMessage       string   `json:"status_message"`
	InputTokens         *int     `json:"input_tokens"`
	OutputTokens        *int     `json:"output_tokens"`
	TotalTokens         *int     `json:"total_tokens"`
	TotalCost           *float64 `json:"total_cost"`
	LatencyMs           *float64 `json:"latency_ms"`
}

type ObservationSearchOptions struct {
	FromTimestamp       string `url:"from_start_time,omitempty"`
	ToTimestamp         string `url:"to_start_time,omitempty"`
	Cursor              string `url:"cursor,omitempty"`
	Limit               int    `url:"limit,omitempty"`
	Fields              string `url:"fields,omitempty"`
	Type                string `url:"type,omitempty"`
	Name                string `url:"name,omitempty"`
	Level               string `url:"level,omitempty"`
	Model               string `url:"model,omitempty"`
	Environment         string `url:"environment,omitempty"`
	TraceID             string `url:"trace_id,omitempty"`
	ParentObservationID string `url:"parent_observation_id,omitempty"`
	Version             string `url:"version,omitempty"`
	UserID              string `url:"user_id,omitempty"`
	Agent               string `url:"agent,omitempty"`
}

type observationSearchData struct {
	Observations []StandaloneObservationInfo `json:"observations"`
	Meta         CursorMeta                  `json:"meta"`
}

type SessionInfo struct {
	ID              string   `json:"id"`
	CreatedAt       string   `json:"created_at"`
	UpdatedAt       string   `json:"updated_at"`
	Environment     string   `json:"environment"`
	UserID          string   `json:"user_id"`
	TraceCount      *int     `json:"trace_count"`
	DurationSeconds *float64 `json:"duration_seconds"`
	TotalCost       *float64 `json:"total_cost"`
	InputTokens     *int     `json:"input_tokens"`
	OutputTokens    *int     `json:"output_tokens"`
	TotalTokens     *int     `json:"total_tokens"`
}

type SessionTraceSummary struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Timestamp        string   `json:"timestamp"`
	LatencyMs        *float64 `json:"latency_ms"`
	TotalCost        *float64 `json:"total_cost"`
	ObservationCount *int     `json:"observation_count"`
	TotalTokens      *int     `json:"total_tokens"`
	Level            string   `json:"level"`
}

type SessionDetail struct {
	SessionInfo
	Traces []SessionTraceSummary `json:"traces"`
}

type SessionListOptions struct {
	FromTimestamp string `url:"from_timestamp,omitempty"`
	ToTimestamp   string `url:"to_timestamp,omitempty"`
	Page          int    `url:"page,omitempty"`
	Limit         int    `url:"limit,omitempty"`
	Environment   string `url:"environment,omitempty"`
	Agent         string `url:"agent,omitempty"`
}

type sessionListData struct {
	Sessions []SessionInfo `json:"sessions"`
	Meta     PageMeta      `json:"meta"`
}

type sessionWrapper struct {
	Session SessionDetail `json:"session"`
}

type ScoreInfo struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	DataType      string          `json:"data_type"`
	Value         json.RawMessage `json:"value"`
	Source        string          `json:"source"`
	Timestamp     string          `json:"timestamp"`
	TraceID       string          `json:"trace_id"`
	ObservationID string          `json:"observation_id"`
	SessionID     string          `json:"session_id"`
	Environment   string          `json:"environment"`
	ConfigID      string          `json:"config_id"`
	QueueID       string          `json:"queue_id"`
	UserID        string          `json:"user_id"`
	Comment       string          `json:"comment"`
	Metadata      json.RawMessage `json:"metadata"`
}

type ScoreListOptions struct {
	FromTimestamp string   `url:"from_timestamp,omitempty"`
	ToTimestamp   string   `url:"to_timestamp,omitempty"`
	Cursor        string   `url:"cursor,omitempty"`
	Limit         int      `url:"limit,omitempty"`
	Fields        string   `url:"fields,omitempty"`
	Name          string   `url:"name,omitempty"`
	TraceID       string   `url:"trace_id,omitempty"`
	ObservationID string   `url:"observation_id,omitempty"`
	SessionID     string   `url:"session_id,omitempty"`
	Source        string   `url:"source,omitempty"`
	DataType      string   `url:"data_type,omitempty"`
	Environment   string   `url:"environment,omitempty"`
	ConfigID      string   `url:"config_id,omitempty"`
	MinValue      *float64 `url:"min_value,omitempty"`
	MaxValue      *float64 `url:"max_value,omitempty"`
	ScoreIDs      []string `url:"score_id,omitempty"`
	UserID        string   `url:"user_id,omitempty"`
	TraceTags     []string `url:"trace_tag,omitempty"`
	Agent         string   `url:"agent,omitempty"`
	Value         string   `url:"value,omitempty"`
	Operator      string   `url:"operator,omitempty"`
}

type ScoreCreateBody struct {
	ID            string `json:"id,omitempty"`
	Name          string `json:"name"`
	TraceID       string `json:"trace_id,omitempty"`
	ObservationID string `json:"observation_id,omitempty"`
	SessionID     string `json:"session_id,omitempty"`
	DataType      string `json:"data_type,omitempty"`
	Value         any    `json:"value"`
	Comment       string `json:"comment,omitempty"`
	Metadata      any    `json:"metadata,omitempty"`
	Environment   string `json:"environment,omitempty"`
	ConfigID      string `json:"config_id,omitempty"`
	QueueID       string `json:"queue_id,omitempty"`
}

type scoreListData struct {
	Scores []ScoreInfo `json:"scores"`
	Meta   CursorMeta  `json:"meta"`
}

type DailyMetric struct {
	Date              string       `json:"date"`
	CountTraces       *int         `json:"count_traces"`
	CountObservations *int         `json:"count_observations"`
	TotalCost         *float64     `json:"total_cost"`
	TotalTokens       *int         `json:"total_tokens"`
	Models            []ModelUsage `json:"models"`
}

type ModelUsage struct {
	Model             string   `json:"model"`
	CountObservations *int     `json:"count_observations"`
	TotalCost         *float64 `json:"total_cost"`
	TotalTokens       *int     `json:"total_tokens"`
}

type MetricsDailyOptions struct {
	FromTimestamp string   `url:"from_timestamp,omitempty"`
	ToTimestamp   string   `url:"to_timestamp,omitempty"`
	Page          int      `url:"page,omitempty"`
	Limit         int      `url:"limit,omitempty"`
	TraceName     string   `url:"trace_name,omitempty"`
	UserID        string   `url:"user_id,omitempty"`
	Tags          []string `url:"tags,omitempty"`
	Environment   string   `url:"environment,omitempty"`
	Agent         string   `url:"agent,omitempty"`
}

type metricsDailyData struct {
	Metrics []DailyMetric `json:"metrics"`
	Meta    PageMeta      `json:"meta"`
}

type DeleteMessageResponse struct {
	Message string `json:"message"`
}

// The platform rejects "ids".
type BulkTraceDeleteBody struct {
	TraceIDs []string `json:"trace_ids"`
}

// ListTraces calls the platform trace exploration API.
func (c *APIClient) ListTraces(
	ctx context.Context,
	orgID, projectID string,
	opts TraceListOptions,
) ([]TraceInfo, TraceMeta, json.RawMessage, error) {
	path := evalBasePath(orgID, projectID) + "/traces"
	data, raw, err := doList[traceListData](c, ctx, path, opts, "list traces")
	if err != nil {
		return nil, TraceMeta{}, nil, err
	}
	return data.Traces, data.Meta, raw, nil
}

// ListAllTraces pages through every trace matching opts. maxPages guards against a
// mis-reported TotalPages driving an unbounded loop; truncated is true when it's hit.
func (c *APIClient) ListAllTraces(
	ctx context.Context,
	orgID, projectID string,
	opts TraceListOptions,
	maxPages int,
) (traces []TraceInfo, truncated bool, err error) {
	all := make([]TraceInfo, 0, opts.Limit)
	for page := 1; page <= maxPages; page++ {
		opts.Page = page
		batch, meta, _, err := c.ListTraces(ctx, orgID, projectID, opts)
		if err != nil {
			return nil, false, err
		}
		all = append(all, batch...)
		if meta.TotalPages <= page || len(batch) == 0 {
			return all, false, nil
		}
	}
	return all, true, nil
}

// GetTrace retrieves a single trace from the platform API.
func (c *APIClient) GetTrace(
	ctx context.Context,
	orgID, projectID, traceID, fields string,
) (*TraceDetail, json.RawMessage, error) {
	path := evalBasePath(orgID, projectID) + "/traces/" + url.PathEscape(traceID)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}
	if fields != "" {
		q := req.URL.Query()
		q.Set("fields", fields)
		req.URL.RawQuery = q.Encode()
	}
	body, err := c.doAndRead(req, "get trace")
	if err != nil {
		return nil, nil, err
	}
	data, err := decodeSuccess[traceWrapper](body, "get trace")
	if err != nil {
		return nil, nil, err
	}
	return &data.Trace, json.RawMessage(body), nil
}

// ListObservations retrieves observations for a trace.
func (c *APIClient) ListObservations(
	ctx context.Context,
	orgID, projectID, traceID string,
	includeIO bool,
) ([]ObservationInfo, json.RawMessage, error) {
	path := evalBasePath(orgID, projectID) + "/traces/" +
		url.PathEscape(traceID) + "/observations"
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}
	if includeIO {
		q := req.URL.Query()
		q.Set("include_io", "true")
		req.URL.RawQuery = q.Encode()
	}
	body, err := c.doAndRead(req, "list observations")
	if err != nil {
		return nil, nil, err
	}
	data, err := decodeSuccess[observationListData](body, "list observations")
	if err != nil {
		return nil, nil, err
	}
	return data.Observations, json.RawMessage(body), nil
}

// GetObservation retrieves a single observation by ID.
func (c *APIClient) GetObservation(
	ctx context.Context,
	orgID, projectID, observationID string,
) (*ObservationDetail, json.RawMessage, error) {
	path := evalBasePath(orgID, projectID) + "/observations/" +
		url.PathEscape(observationID)
	data, raw, err := doGet[observationWrapper](c, ctx, path, "get observation")
	if err != nil {
		return nil, nil, err
	}
	return &data.Observation, raw, nil
}

// SearchObservations queries observations across all traces.
func (c *APIClient) SearchObservations(
	ctx context.Context,
	orgID, projectID string,
	opts ObservationSearchOptions,
) ([]StandaloneObservationInfo, CursorMeta, json.RawMessage, error) {
	path := evalBasePath(orgID, projectID) + "/observations"
	data, raw, err := doList[observationSearchData](
		c, ctx, path, opts, "search observations",
	)
	if err != nil {
		return nil, CursorMeta{}, nil, err
	}
	return data.Observations, data.Meta, raw, nil
}

// ListSessions retrieves paginated sessions for a project.
func (c *APIClient) ListSessions(
	ctx context.Context,
	orgID, projectID string,
	opts SessionListOptions,
) ([]SessionInfo, PageMeta, json.RawMessage, error) {
	path := evalBasePath(orgID, projectID) + "/sessions"
	data, raw, err := doList[sessionListData](c, ctx, path, opts, "list sessions")
	if err != nil {
		return nil, PageMeta{}, nil, err
	}
	return data.Sessions, data.Meta, raw, nil
}

// GetSession retrieves a single session with optional trace summaries.
func (c *APIClient) GetSession(
	ctx context.Context,
	orgID, projectID, sessionID, fields string,
) (*SessionDetail, json.RawMessage, error) {
	path := evalBasePath(orgID, projectID) + "/sessions/" + url.PathEscape(sessionID)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}
	if fields != "" {
		q := req.URL.Query()
		q.Set("fields", fields)
		req.URL.RawQuery = q.Encode()
	}
	body, err := c.doAndRead(req, "get session")
	if err != nil {
		return nil, nil, err
	}
	data, err := decodeSuccess[sessionWrapper](body, "get session")
	if err != nil {
		return nil, nil, err
	}
	return &data.Session, json.RawMessage(body), nil
}

// ListScores retrieves scores with cursor-based pagination.
func (c *APIClient) ListScores(
	ctx context.Context,
	orgID, projectID string,
	opts ScoreListOptions,
) ([]ScoreInfo, CursorMeta, json.RawMessage, error) {
	path := evalBasePath(orgID, projectID) + "/scores"
	data, raw, err := doList[scoreListData](c, ctx, path, opts, "list scores")
	if err != nil {
		return nil, CursorMeta{}, nil, err
	}
	return data.Scores, data.Meta, raw, nil
}

// AnnotationBody is a score written by the signed-in user; Platform derives the stored value from its config.
type AnnotationBody struct {
	Name          string   `json:"name"`
	TraceID       string   `json:"trace_id,omitempty"`
	ObservationID string   `json:"observation_id,omitempty"`
	SessionID     string   `json:"session_id,omitempty"`
	DataType      string   `json:"data_type"`
	Value         *float64 `json:"value"`
	StringValue   string   `json:"string_value,omitempty"`
	Comment       string   `json:"comment,omitempty"`
	Metadata      any      `json:"metadata,omitempty"`
	Environment   string   `json:"environment,omitempty"`
	ConfigID      string   `json:"config_id"`
	QueueID       string   `json:"queue_id,omitempty"`
}

// AnnotationUpdateBody edits the value or comment of an annotation; a nil Comment or QueueID keeps the stored one.
type AnnotationUpdateBody struct {
	Value       *float64 `json:"value"`
	StringValue string   `json:"string_value,omitempty"`
	Comment     *string  `json:"comment,omitempty"`
	QueueID     *string  `json:"queue_id,omitempty"`
}

// AnnotationFromScore maps a parsed score onto the annotation route: labels for BOOLEAN, CATEGORICAL and TEXT.
func AnnotationFromScore(body ScoreCreateBody) AnnotationBody {
	annotation := AnnotationBody{
		Name:          body.Name,
		TraceID:       body.TraceID,
		ObservationID: body.ObservationID,
		SessionID:     body.SessionID,
		DataType:      body.DataType,
		Comment:       body.Comment,
		Metadata:      body.Metadata,
		Environment:   body.Environment,
		ConfigID:      body.ConfigID,
		QueueID:       body.QueueID,
	}
	switch value := body.Value.(type) {
	case float64:
		annotation.Value = &value
	case int:
		annotation.StringValue = map[int]string{1: "True", 0: "False"}[value]
	case string:
		annotation.StringValue = value
	}
	return annotation
}

// UsesAPIKey reports whether calls run as a project API key rather than a signed-in user.
func (c *APIClient) UsesAPIKey() bool {
	return c.isApiKeyMode
}

// CreateScore creates a score: an API key writes an API score, a signed-in user an annotation by them.
func (c *APIClient) CreateScore(
	ctx context.Context,
	orgID, projectID string,
	body ScoreCreateBody,
) (*ScoreInfo, json.RawMessage, error) {
	if !c.isApiKeyMode {
		path := evalBasePath(orgID, projectID) + "/annotations"
		data, raw, err := doCreate[ScoreInfo](
			c,
			ctx,
			path,
			AnnotationFromScore(body),
			"create score",
		)
		if err != nil {
			return nil, nil, err
		}
		return &data, raw, nil
	}
	path := evalBasePath(orgID, projectID) + "/scores"
	data, raw, err := doCreate[ScoreInfo](c, ctx, path, body, "create score")
	if err != nil {
		return nil, nil, err
	}
	// The route answers only the id.
	value, _ := json.Marshal(body.Value)
	data.Name, data.DataType, data.Value, data.Comment = body.Name, body.DataType, value, body.Comment
	data.TraceID, data.ObservationID, data.SessionID = body.TraceID, body.ObservationID, body.SessionID
	return &data, raw, nil
}

// UpdateAnnotation edits an annotation, whoever wrote it. Requires a signed-in user.
func (c *APIClient) UpdateAnnotation(
	ctx context.Context,
	orgID, projectID, scoreID string,
	body AnnotationUpdateBody,
) (*ScoreInfo, json.RawMessage, error) {
	if c.isApiKeyMode {
		return nil, nil, auth.LoginRequiredError("updating scores")
	}
	path := evalBasePath(orgID, projectID) + "/annotations/" + url.PathEscape(scoreID)
	data, raw, err := doUpdate[ScoreInfo](c, ctx, path, body, "update score")
	if err != nil {
		return nil, nil, err
	}
	return &data, raw, nil
}

// DeleteScore deletes a score by ID. Requires API key authentication.
func (c *APIClient) DeleteScore(
	ctx context.Context,
	orgID, projectID, scoreID string,
) (string, error) {
	if err := c.requireAPIKeyMode("deleting scores"); err != nil {
		return "", err
	}
	path := evalBasePath(orgID, projectID) + "/scores/" + url.PathEscape(scoreID)
	return c.doDelete(ctx, path, "delete score")
}

// ListMetricsDaily retrieves daily metrics with optional per-model breakdown.
func (c *APIClient) ListMetricsDaily(
	ctx context.Context,
	orgID, projectID string,
	opts MetricsDailyOptions,
) ([]DailyMetric, PageMeta, json.RawMessage, error) {
	path := evalBasePath(orgID, projectID) + "/metrics/daily"
	data, raw, err := doList[metricsDailyData](c, ctx, path, opts, "list daily metrics")
	if err != nil {
		return nil, PageMeta{}, nil, err
	}
	return data.Metrics, data.Meta, raw, nil
}

// DeleteTrace deletes a single trace.
func (c *APIClient) DeleteTrace(
	ctx context.Context,
	orgID, projectID, traceID string,
) (string, error) {
	path := evalBasePath(orgID, projectID) + "/traces/" + url.PathEscape(traceID)
	return c.doDelete(ctx, path, "delete trace")
}

// DeleteTraces bulk-deletes up to 500 traces.
func (c *APIClient) DeleteTraces(
	ctx context.Context,
	orgID, projectID string,
	body BulkTraceDeleteBody,
) (string, error) {
	path := evalBasePath(orgID, projectID) + "/traces"
	req, err := c.newJSONRequest(ctx, http.MethodDelete, path, body)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	respBody, err := c.doAndRead(req, "delete traces")
	if err != nil {
		return "", err
	}
	return checkSuccess(respBody, "delete traces")
}

func (c *APIClient) GetProjectId(
	ctx context.Context,
	orgName, projectName string,
) (string, string, error) {
	orgName = strings.TrimSpace(orgName)
	projectName = strings.TrimSpace(projectName)

	if orgName == "" {
		return "", "", fmt.Errorf("organization name cannot be empty")
	}
	if projectName == "" {
		return "", "", fmt.Errorf("project name cannot be empty")
	}

	if c.isApiKeyMode {
		orgMatch := false
		if c.cachedOrgName != "" {
			orgMatch = strings.EqualFold(orgName, c.cachedOrgName)
		} else {
			orgMatch = strings.EqualFold(orgName, c.cachedOrgId)
		}

		if !orgMatch {
			if c.cachedOrgName != "" {
				return "", "", fmt.Errorf(
					"organization %q not found; API key is scoped to organization %q",
					orgName,
					c.cachedOrgName,
				)
			}
			return "", "", fmt.Errorf(
				"organization %q not found; API key is scoped to organization ID %q",
				orgName,
				c.cachedOrgId,
			)
		}

		projectMatch := false
		if c.cachedProjectName != "" {
			projectMatch = strings.EqualFold(projectName, c.cachedProjectName)
		} else {
			projectMatch = strings.EqualFold(projectName, c.cachedProjectId)
		}

		if !projectMatch {
			if c.cachedProjectName != "" {
				return "", "", fmt.Errorf(
					"project %q not found; API key is scoped to project %q",
					projectName,
					c.cachedProjectName,
				)
			}
			return "", "", fmt.Errorf(
				"project %q not found; API key is scoped to project ID %q",
				projectName,
				c.cachedProjectId,
			)
		}

		return c.cachedOrgId, c.cachedProjectId, nil
	}

	orgId, err := c.GetOrgIdByName(ctx, orgName)
	if err != nil {
		return "", "", err
	}

	projectId, err := c.GetProjectByName(ctx, orgId, projectName)
	if err != nil {
		return "", "", err
	}

	return orgId, projectId, nil
}

// Scope of a prompt read. ScopeProject is the default and is never sent;
// ScopeAll asks the listing for both scopes at once.
const (
	ScopeAll     = "all"
	ScopeGlobal  = "global"
	ScopeProject = "project"
)

// promptError types a failed prompt read: only a 404 becomes NotFoundError, so a
// refusal or an outage is never reported as a missing prompt.
func promptError(statusCode int, status string, body []byte) error {
	msg := clients.ExtractServerMessage(body)
	if msg == "" {
		msg = fmt.Sprintf("failed to get prompt: server returned %s", status)
	}
	if statusCode == http.StatusNotFound {
		return &NotFoundError{Message: msg}
	}
	return errors.New(msg)
}

// NotFoundError is a 404, so callers can tell a missing prompt from a failed request.
type NotFoundError struct{ Message string }

func (e *NotFoundError) Error() string { return e.Message }

const RowTypeFolder = "folder"

type PromptInfo struct {
	Name          string   `json:"name"`
	RowType       string   `json:"row_type"`
	Versions      []int    `json:"versions,omitempty"` // absent on global skills
	Labels        []string `json:"labels"`
	Tags          []string `json:"tags"`
	LastUpdatedAt string   `json:"lastUpdatedAt"`
	Scope         string   `json:"scope,omitempty"` // echoed per row when both scopes are listed
}

type PromptDetail struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	// omitempty: global skills have no version, and 0 would read as one.
	Version        int             `json:"version,omitempty"`
	Scope          string          `json:"scope,omitempty"` // echoed by the server
	ProjectId      string          `json:"projectId"`
	Prompt         json.RawMessage `json:"prompt"`
	Config         json.RawMessage `json:"config"`
	Labels         []string        `json:"labels"`
	Tags           []string        `json:"tags"`
	CreatedAt      string          `json:"createdAt"`
	UpdatedAt      string          `json:"updatedAt"`
	ExpectedFormat string          `json:"expectedFormat"`
	SchemaVersion  string          `json:"schemaVersion,omitempty"`
}

type CreatePromptBody struct {
	Name          string         `json:"name"`
	Prompt        string         `json:"prompt"`
	Labels        []string       `json:"labels,omitempty"`
	Tags          []string       `json:"tags,omitempty"`
	PromptType    string         `json:"promptType,omitempty"`
	Config        map[string]any `json:"config,omitempty"`
	SchemaVersion string         `json:"schemaVersion,omitempty"`
	CommitMessage string         `json:"commitMessage,omitempty"`
}

type PromptVersionMeta struct {
	Version       int    `json:"version"`
	CommitMessage string `json:"commitMessage"`
	CreatedAt     string `json:"createdAt"`
	CreatedBy     string `json:"createdBy"`
	Creator       string `json:"creator"`
}

type promptVersionsData struct {
	PromptVersions []PromptVersionMeta `json:"promptVersions"`
}

type promptAPIResponse struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
}

type promptListData struct {
	Prompts    []PromptInfo `json:"prompts"`
	TotalCount int          `json:"totalCount"`
	Scope      string       `json:"scope"`
}

type PromptListResponse struct {
	Prompts    []PromptInfo `json:"prompts"`
	TotalCount int          `json:"totalCount"`
	Scope      string       `json:"scope,omitempty"` // echoed by the server; absent means project
}

// genericPromptFolder is the folder the generic /prompts endpoint filters on to exclude typed prompts.
const genericPromptFolder = "prompts"

type PromptListOptions struct {
	Page      int
	Limit     int
	Subfolder string // optional user-supplied sub-path for folder browsing
	Scope     string // ScopeAll lists both scopes, ScopeGlobal only the shared skills
	Agent     string
}

// PromptGetOptions selects which record to read; the zero value is the server's default.
type PromptGetOptions struct {
	Version int
	Label   string
	Scope   string // ScopeGlobal reads the skills served to every project
}

func promptBasePath(projectId, routeSegment string) string {
	base := fmt.Sprintf("/api/platform/v1/projects/%s/prompts", url.PathEscape(projectId))
	if routeSegment != "" {
		return base + "/" + url.PathEscape(routeSegment)
	}
	return base
}

func (c *APIClient) CreatePrompt(
	ctx context.Context,
	projectId string,
	routeSegment string,
	body CreatePromptBody,
) (*PromptDetail, error) {
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to encode request body: %w", err)
	}

	path := promptBasePath(projectId, routeSegment)
	req, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	clients.SetJSONBody(req, bodyBytes)

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("prompt creation request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if msg := clients.ExtractServerMessage(respBody); msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("prompt creation failed with status %s", resp.Status)
	}

	var envelope promptAPIResponse
	if err := json.Unmarshal(respBody, &envelope); err != nil {
		return nil, fmt.Errorf("failed to decode prompt response: %w", err)
	}

	var result PromptDetail
	if err := json.Unmarshal(envelope.Data, &result); err != nil {
		return nil, fmt.Errorf("failed to decode prompt data: %w", err)
	}

	return &result, nil
}

func (c *APIClient) ListPrompts(
	ctx context.Context,
	projectId string,
	routeSegment string,
	opts PromptListOptions,
) (*PromptListResponse, error) {
	path := promptBasePath(projectId, routeSegment)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	q, err := promptListQuery(routeSegment, opts)
	if err != nil {
		return nil, err
	}
	req.URL.RawQuery = q.Encode()

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("prompt list request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if msg := clients.ExtractServerMessage(respBody); msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("failed to list prompts: server returned %s", resp.Status)
	}

	var envelope promptAPIResponse
	if err := json.Unmarshal(respBody, &envelope); err != nil {
		return nil, fmt.Errorf("failed to decode prompts response: %w", err)
	}

	var listData promptListData
	if err := json.Unmarshal(envelope.Data, &listData); err != nil {
		return nil, fmt.Errorf("failed to decode prompts data: %w", err)
	}

	return &PromptListResponse{
		Prompts:    listData.Prompts,
		TotalCount: listData.TotalCount,
		Scope:      listData.Scope,
	}, nil
}

func promptListQuery(routeSegment string, opts PromptListOptions) (url.Values, error) {
	q := url.Values{}

	// The generic /prompts endpoint (empty routeSegment) expects all query
	// parameters encoded as a JSON object in a single "input" query param.
	// Typed endpoints use flat query parameters.
	if routeSegment == "" {
		inputMap := map[string]interface{}{
			"filter":  []interface{}{},
			"orderBy": map[string]interface{}{},
		}
		inputMap["folder"] = genericPromptFolder
		if opts.Subfolder != "" {
			inputMap["subfolder"] = opts.Subfolder
		}
		if opts.Page > 0 {
			inputMap["page"] = opts.Page
		}
		if opts.Limit > 0 {
			inputMap["limit"] = opts.Limit
		}
		inputBytes, err := json.Marshal(inputMap)
		if err != nil {
			return nil, fmt.Errorf("failed to encode list parameters: %w", err)
		}
		q.Set("input", string(inputBytes))
	} else {
		if opts.Subfolder != "" {
			q.Set("subfolder", opts.Subfolder)
		}
		if opts.Page > 0 {
			q.Set("page", fmt.Sprintf("%d", opts.Page))
		}
		if opts.Limit > 0 {
			q.Set("limit", fmt.Sprintf("%d", opts.Limit))
		}
		if opts.Agent != "" && routeSegment != "macros" {
			filter, err := json.Marshal([]map[string]any{{
				"column": "Agents", "type": "arrayOptions", "operator": "any of",
				"value": []string{opts.Agent},
			}})
			if err != nil {
				return nil, fmt.Errorf("failed to encode agent filter: %w", err)
			}
			q.Set("filter", string(filter))
		}
	}
	// Macros and plain prompts carry no agent labels; the platform reads the agent's manifest.
	if opts.Agent != "" && (routeSegment == "" || routeSegment == "macros") {
		q.Set("agent", opts.Agent)
	}
	if opts.Scope != "" {
		q.Set("scope", opts.Scope)
	}
	return q, nil
}

func (c *APIClient) GetPrompt(
	ctx context.Context,
	projectId string,
	routeSegment string,
	name string,
	opts PromptGetOptions,
) (*PromptDetail, error) {
	path := promptBasePath(projectId, routeSegment) + "/" + url.PathEscape(name)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	q := req.URL.Query()
	// The project scope is the server's default and predates the parameter.
	if opts.Scope != "" && opts.Scope != ScopeProject {
		q.Set("scope", opts.Scope)
	}
	if opts.Version > 0 {
		q.Set("version", fmt.Sprintf("%d", opts.Version))
	}
	if opts.Label != "" {
		q.Set("label", opts.Label)
	}
	req.URL.RawQuery = q.Encode()

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("prompt get request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, promptError(resp.StatusCode, resp.Status, respBody)
	}

	var envelope promptAPIResponse
	if err := json.Unmarshal(respBody, &envelope); err != nil {
		return nil, fmt.Errorf("failed to decode prompt response: %w", err)
	}

	var result PromptDetail
	if err := json.Unmarshal(envelope.Data, &result); err != nil {
		return nil, fmt.Errorf("failed to decode prompt data: %w", err)
	}

	// A server that does not know the parameter ignores it and answers from the
	// project. Returning that as the global record is worse than failing.
	if opts.Scope == ScopeGlobal && result.Scope != ScopeGlobal {
		return nil, fmt.Errorf(
			"failed to read global %s: the server answered from the project scope",
			routeSegment,
		)
	}

	return &result, nil
}

// deletePromptRequest sends explicit version and label values as given; the server validates them.
func deletePromptRequest(
	projectId, routeSegment, name string,
	version *int,
	label *string,
) (string, url.Values) {
	query := url.Values{}
	if version != nil {
		query.Set("version", fmt.Sprintf("%d", *version))
	}
	if label != nil {
		query.Set("label", *label)
	}
	return promptBasePath(projectId, routeSegment) + "/by-name/" + url.PathEscape(name), query
}

func (c *APIClient) DeletePrompt(
	ctx context.Context,
	projectId string,
	routeSegment string,
	name string,
	version *int,
	label *string,
) error {
	path, query := deletePromptRequest(projectId, routeSegment, name, version, label)
	req, err := c.newRequest(ctx, http.MethodDelete, path)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.URL.RawQuery = query.Encode()

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("prompt deletion request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if msg := clients.ExtractServerMessage(respBody); msg != "" {
			return fmt.Errorf("%s", msg)
		}
		return fmt.Errorf("prompt deletion failed with status %s", resp.Status)
	}

	return nil
}

type SchemaResponse struct {
	Schema        json.RawMessage `json:"schema"`
	SchemaVersion string          `json:"schemaVersion"`
}

// GetPromptSchema fetches the JSON Schema for a prompt type from the public
// schemas endpoint. No authentication is required.
func GetPromptSchema(
	ctx context.Context,
	hostname string,
	timeout time.Duration,
	typeName string,
	version string,
) (*SchemaResponse, error) {
	u, err := url.Parse(hostname)
	if err != nil {
		return nil, fmt.Errorf("failed to parse hostname: %w", err)
	}
	rawPath := fmt.Sprintf("/api/platform/v1/prompts/schemas/%s", url.PathEscape(typeName))
	decodedPath, _ := url.PathUnescape(rawPath)
	u.Path = decodedPath
	u.RawPath = rawPath

	if version != "" {
		q := u.Query()
		q.Set("schema_version", version)
		u.RawQuery = q.Encode()
	}

	httpClient := &http.Client{Timeout: timeout}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create schema request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not fetch schema, ensure --hostname is correct: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read schema response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if msg := clients.ExtractServerMessage(body); msg != "" {
			return nil, fmt.Errorf("failed to fetch schema: %s", msg)
		}
		return nil, fmt.Errorf("failed to fetch schema: server returned %s", resp.Status)
	}

	// Prompt schema endpoint wraps the response in a {success, data} envelope,
	// unlike the agent schema endpoint which returns SchemaResponse directly.
	var envelope struct {
		Success bool           `json:"success"`
		Data    SchemaResponse `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("failed to decode schema response: %w", err)
	}

	if !envelope.Success {
		return nil, fmt.Errorf("schema endpoint returned success=false")
	}

	return &envelope.Data, nil
}

type CompatibilityEntry struct {
	AgentVersion  string `json:"agentVersion"`
	SchemaVersion string `json:"schemaVersion"`
}

func GetAgentCompatibilityMatrix(
	ctx context.Context,
	hostname string,
	timeout time.Duration,
) ([]CompatibilityEntry, error) {
	u, err := url.Parse(hostname)
	if err != nil {
		return nil, fmt.Errorf("failed to parse hostname: %w", err)
	}
	u.Path = "/api/platform/v1/agents/compatibility-matrix"

	httpClient := &http.Client{Timeout: timeout}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to create compatibility-matrix request: %w",
			err,
		)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(
			"could not fetch compatibility matrix, ensure --hostname is correct: %w",
			err,
		)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read compatibility-matrix response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if msg := clients.ExtractServerMessage(body); msg != "" {
			return nil, fmt.Errorf("failed to fetch compatibility matrix: %s", msg)
		}
		return nil, fmt.Errorf(
			"failed to fetch compatibility matrix: server returned %s",
			resp.Status,
		)
	}

	var matrix []CompatibilityEntry
	if err := json.Unmarshal(body, &matrix); err != nil {
		return nil, fmt.Errorf(
			"failed to decode compatibility-matrix response: %w",
			err,
		)
	}

	return matrix, nil
}

// GetAgentSchema fetches the JSON Schema for agent configuration from the
// platform API. Requires authentication with prompts:read capability.
func (c *APIClient) GetAgentSchema(
	ctx context.Context,
	version string,
) (*SchemaResponse, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/api/platform/v1/agents/schema")
	if err != nil {
		return nil, fmt.Errorf("failed to create schema request: %w", err)
	}
	if version != "" {
		q := req.URL.Query()
		q.Set("schema_version", version)
		req.URL.RawQuery = q.Encode()
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("could not fetch schema, ensure --hostname is correct: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read schema response: %w", err)
	}

	// Agent schema endpoint returns SchemaResponse directly, without the
	// {success, data} envelope used by the prompt schema endpoint.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if msg := clients.ExtractServerMessage(body); msg != "" {
			return nil, fmt.Errorf("failed to fetch schema: %s", msg)
		}
		return nil, fmt.Errorf("failed to fetch schema: server returned %s", resp.Status)
	}

	var result SchemaResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to decode schema response: %w", err)
	}

	return &result, nil
}

// ListPromptVersions returns a version history; the endpoint 501s for API-key callers, so those get numbers only.
func (c *APIClient) ListPromptVersions(
	ctx context.Context,
	projectId string,
	routeSegment string,
	name string,
) ([]PromptVersionMeta, error) {
	if c.isApiKeyMode {
		return c.listPromptVersionNumbers(ctx, projectId, routeSegment, name)
	}

	basePath := promptBasePath(projectId, routeSegment)
	path := basePath + "/by-name/" + url.PathEscape(name) + "/versions"
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("prompt versions request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if msg := clients.ExtractServerMessage(respBody); msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("failed to list prompt versions: server returned %s", resp.Status)
	}

	var envelope promptAPIResponse
	if err := json.Unmarshal(respBody, &envelope); err != nil {
		return nil, fmt.Errorf("failed to decode prompt versions response: %w", err)
	}

	var versionsData promptVersionsData
	if err := json.Unmarshal(envelope.Data, &versionsData); err != nil {
		return nil, fmt.Errorf("failed to decode prompt versions data: %w", err)
	}

	return versionsData.PromptVersions, nil
}

const promptScanLimit = 1000

// listPromptVersionNumbers is the API-key fallback; it cannot see folder contents and gives up past promptScanLimit.
func (c *APIClient) listPromptVersionNumbers(
	ctx context.Context,
	projectId string,
	routeSegment string,
	name string,
) ([]PromptVersionMeta, error) {
	opts := PromptListOptions{Limit: promptScanLimit}
	result, err := c.ListPrompts(ctx, projectId, routeSegment, opts)
	if err != nil {
		return nil, err
	}

	for _, p := range result.Prompts {
		if p.Name != name {
			continue
		}
		versions := make([]PromptVersionMeta, len(p.Versions))
		for i, v := range p.Versions {
			versions[i] = PromptVersionMeta{Version: v}
		}
		return versions, nil
	}

	if len(result.Prompts) == promptScanLimit {
		return nil, errors.New(
			"could not search this project's prompts under API-key authentication",
		)
	}

	return nil, nil
}

// notFound lists the existing names so the caller can retry with a real one.
func notFound(kind, name string, names []string) error {
	sort.Strings(names)
	// ponytail: first 20 alphabetically; rank by similarity if lists grow.
	if len(names) > 20 {
		names = append(names[:20:20], "…")
	}
	return fmt.Errorf("%s %q not found; existing: %s", kind, name, strings.Join(names, ", "))
}

// AgentDraft is an agent saved in the platform's Build wizard and not yet deployed.
type AgentDraft struct {
	Id           string `json:"id"`
	Name         string `json:"name"`
	ProjectId    string `json:"projectId"`
	Status       string `json:"status"`
	AgentConfig  any    `json:"agentConfig"`
	AgentVersion string `json:"agentVersion"`
	Description  string `json:"description"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

func (c *APIClient) ListAgentDrafts(ctx context.Context, projectID string) ([]AgentDraft, error) {
	res, _, err := getBody[struct {
		Items []AgentDraft `json:"items"`
	}](c, ctx, agentDraftsPath(projectID), nil, "list agent drafts")
	return res.Items, err
}

func (c *APIClient) GetAgentDraft(ctx context.Context, projectID, name string) (AgentDraft, error) {
	draft, _, err := getBody[AgentDraft](
		c, ctx, agentDraftsPath(projectID)+"/"+url.PathEscape(name), nil, "get agent draft",
	)
	return draft, err
}

func agentDraftsPath(projectID string) string {
	return "/api/platform/v1/projects/" + url.PathEscape(projectID) + "/build-agent-configs"
}

// ProjectMember is someone with access to a project; UserID matches the user ids on scores and traces.
type ProjectMember struct {
	UserID      string `json:"user_id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	ProjectRole string `json:"project_role"`
	OrgRole     string `json:"org_role"`
}

// ListProjectMembers returns the project's members, without pending invitations.
func (c *APIClient) ListProjectMembers(
	ctx context.Context,
	projectID string,
) ([]ProjectMember, error) {
	req, err := c.newRequest(
		ctx,
		http.MethodGet,
		"/api/v1/members/project/"+url.PathEscape(projectID),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create members request: %w", err)
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("members request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		if msg := clients.ExtractServerMessage(body); msg != "" {
			return nil, fmt.Errorf("failed to list project members: %s", msg)
		}
		return nil, fmt.Errorf("failed to list project members: server returned %s", resp.Status)
	}

	return decodeProjectMembers(resp.Body)
}

// decodeProjectMembers drops pending invitations, which have no user id yet.
func decodeProjectMembers(body io.Reader) ([]ProjectMember, error) {
	var payload struct {
		Members []struct {
			RowType     string  `json:"row_type"`
			UserID      *string `json:"user_id"`
			Email       *string `json:"email"`
			OrgRole     string  `json:"org_role"`
			ProjectRole *string `json:"project_role"`
			User        *struct {
				Name *string `json:"name"`
			} `json:"user"`
		} `json:"members"`
	}
	if err := json.NewDecoder(body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("failed to decode members response: %w", err)
	}

	str := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	members := []ProjectMember{}
	for _, m := range payload.Members {
		if m.RowType != "member" {
			continue
		}
		member := ProjectMember{
			UserID:      str(m.UserID),
			Email:       str(m.Email),
			ProjectRole: str(m.ProjectRole),
			OrgRole:     m.OrgRole,
		}
		if m.User != nil {
			member.Name = str(m.User.Name)
		}
		members = append(members, member)
	}
	return members, nil
}
