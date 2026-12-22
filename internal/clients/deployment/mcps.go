package deployment

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients"
)

// MCP types users see; every operator accepts the older "internal" and "external" values.
const (
	McpTypeSelfHosted = "self-hosted"
	McpTypeRemote     = "remote"
)

// McpTypeName maps an MCP type, current or older name, to the name users see.
func McpTypeName(mcpType string) string {
	switch mcpType = strings.TrimSpace(mcpType); mcpType {
	case "internal":
		return McpTypeSelfHosted
	case "external":
		return McpTypeRemote
	}
	return mcpType
}

// McpTypeValue maps an MCP type to the older value that every operator accepts.
func McpTypeValue(mcpType string) string {
	switch mcpType = strings.TrimSpace(mcpType); mcpType {
	case McpTypeSelfHosted:
		return "internal"
	case McpTypeRemote:
		return "external"
	}
	return mcpType
}

// CreateMcpBody mirrors the operator's CreateMcpRequest; fields are mutually exclusive by type.
type CreateMcpBody struct {
	Type string `json:"type,omitempty"` // "internal" (default) | "external"

	// internal only
	Port       int         `json:"port,omitempty"`
	Path       string      `json:"path,omitempty"` // default "/mcp"
	Image      ImageSpec   `json:"image,omitempty"`
	Resources  Resources   `json:"resources,omitempty"`
	Env        []EnvVar    `json:"env,omitempty"`
	SecretRefs []SecretRef `json:"secretRefs,omitempty"`
	Endpoint   bool        `json:"endpoint,omitempty"`

	// external only — endpointUrl and catalogId are mutually exclusive.
	EndpointURL string `json:"endpointUrl,omitempty"`
	CatalogID   string `json:"catalogId,omitempty"`

	// Auth is how the credential is sent.
	Auth McpAuthBody `json:"auth"`
	// Headers are extra non-secret request headers.
	Headers  map[string]string `json:"headers,omitempty"`
	StackId  string            `json:"stackId,omitempty"`
	Schedule *Schedule         `json:"schedule,omitempty"`

	// internal only; replicas is a pointer so an explicit 0 is refused instead of read as unset.
	Replicas    *int         `json:"replicas,omitempty"`
	Autoscaling *Autoscaling `json:"autoscaling,omitempty"`
	Healthcheck *Healthcheck `json:"healthcheck,omitempty"`
}

// McpAuthBody is the auth block of a create/update request.
type McpAuthBody struct {
	Type string `json:"type,omitempty" yaml:"type,omitempty"` // bearer | api_key | custom | none
	// Credential is required for bearer, api_key and custom, forbidden for none.
	Credential string `json:"credential,omitempty" yaml:"credential,omitempty"`
	// Header is the header a custom credential is sent in; the other types imply their own.
	Header string `json:"header,omitempty" yaml:"header,omitempty"`
	// HeaderPrefix is the value prefix of a custom credential.
	HeaderPrefix string `json:"headerPrefix,omitempty" yaml:"headerPrefix,omitempty"`
}

// McpAuthInfo describes how an mcp's credential is sent — never the credential.
type McpAuthInfo struct {
	Type         string `json:"type"`
	Header       string `json:"header,omitempty"`
	HeaderPrefix string `json:"headerPrefix,omitempty"`
}

type McpVerifyState struct {
	Status     string `json:"status,omitempty"`
	VerifiedAt string `json:"verifiedAt,omitempty"`
	Error      string `json:"error,omitempty"`
	ToolCount  int    `json:"toolCount"`
	Truncated  bool   `json:"truncated,omitempty"`
}

type McpOutput struct {
	Name      string `json:"name"`
	ProjectId string `json:"projectId"`
	Revision  int    `json:"revision"`
	Updated   string `json:"updated,omitempty"`

	Type           string         `json:"type"`
	Auth           McpAuthInfo    `json:"auth"`
	EndpointURL    string         `json:"endpointUrl"`
	Slug           string         `json:"slug"`
	CatalogID      string         `json:"catalogId,omitempty"`
	StackId        string         `json:"stackId,omitempty"`
	Status         string         `json:"status,omitempty"` // internal only
	Verify         McpVerifyState `json:"verify"`
	AttachedAgents []string       `json:"attachedAgents,omitempty"`
}

type DescribeMcpResponse struct {
	McpOutput

	Transport     string            `json:"transport"`
	Path          string            `json:"path"`
	Headers       map[string]string `json:"headers,omitempty"`
	HasCredential bool              `json:"hasCredential"`
	Endpoint      *Endpoint         `json:"endpoint,omitempty"`
	Port          int               `json:"port,omitempty"`
	Image         ImageSpec         `json:"image,omitempty"`
	Resources     Resources         `json:"resources,omitempty"`
	Env           []EnvVar          `json:"env,omitempty"`
	SecretRefs    []SecretRef       `json:"secretRefs,omitempty"`
	Schedule      *Schedule         `json:"schedule,omitempty"`
	Replicas      *int              `json:"replicas,omitempty"`
	Autoscaling   *Autoscaling      `json:"autoscaling,omitempty"`
	Healthcheck   *Healthcheck      `json:"healthcheck,omitempty"`
	// Tool count is in Verify.ToolCount; the full list comes from GetMcpTools.
}

// McpToolsResponse is the mcp's cached tool list plus verify state, from GET .../mcps/{name}/tools.
type McpToolsResponse struct {
	Status          string           `json:"status,omitempty"`
	VerifiedAt      string           `json:"verifiedAt,omitempty"`
	Error           string           `json:"error,omitempty"`
	ProtocolVersion string           `json:"protocolVersion,omitempty"`
	Tools           []map[string]any `json:"tools"`
	Truncated       bool             `json:"truncated,omitempty"`
	// Names-level diff vs the previous verify snapshot.
	ToolsAdded          []string `json:"toolsAdded,omitempty"`
	ToolsRemoved        []string `json:"toolsRemoved,omitempty"`
	ChangedFromRevision string   `json:"changedFromRevision,omitempty"`
}

type listMcpsResponse struct {
	Mcps []McpOutput `json:"mcps"`
}

type RunMcpToolResult struct {
	Mcp  string `json:"mcp"`
	Tool string `json:"tool"`
	// kept raw: a tool may return an object, array, or scalar at the top level
	Result json.RawMessage `json:"result,omitempty"`
	// Error is set instead of Result when the MCP reached but returned a JSON-RPC error.
	Error *McpToolError `json:"error,omitempty"`
}

type McpToolError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type VerifyMcpResponse struct {
	Message         string           `json:"message"`
	ToolCount       int              `json:"toolCount"`
	Tools           []map[string]any `json:"tools"`
	ProtocolVersion string           `json:"protocolVersion,omitempty"`
	Truncated       bool             `json:"truncated,omitempty"`
}

func mcpsPath(orgId, projectId, mcpName string) string {
	base := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/mcps",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
	)
	if mcpName == "" {
		return base
	}
	return base + "/" + url.PathEscape(mcpName)
}

// McpAction submits a restart, activate, or deactivate request to the operator.
func (c *DeploymentClient) McpAction(
	ctx context.Context, orgId, projectId, mcpName, action string,
) (string, error) {
	body, err := c.sendJSONRequest(ctx, http.MethodPost,
		mcpsPath(orgId, projectId, mcpName)+"/"+url.PathEscape(action), nil)
	if err != nil {
		return "", err
	}
	return clients.ExtractServerMessage(body), nil
}

func (c *DeploymentClient) GetMcpLogs(
	ctx context.Context, orgId, projectId, mcpName string, opts LogsOptions,
) (*LogsResponse, error) {
	return c.fetchLogs(ctx, mcpsPath(orgId, projectId, mcpName)+"/logs", opts)
}

// CreateMcp deploys an internal MCP or registers an external one (custom endpoint or catalog-backed).
func (c *DeploymentClient) CreateMcp(
	ctx context.Context,
	orgId, projectId, mcpName string,
	body CreateMcpBody,
) (string, error) {
	respBody, err := c.sendJSONRequest(
		ctx,
		http.MethodPost,
		mcpsPath(orgId, projectId, mcpName),
		body,
	)
	if err != nil {
		return "", err
	}
	return clients.ExtractServerMessage(respBody), nil
}

// PutMcp fully replaces an MCP's spec and reports whether anything changed; a credential change rotates the Secret and restarts the MCP and every attached agent.
func (c *DeploymentClient) PutMcp(
	ctx context.Context,
	orgId, projectId, mcpName string,
	body CreateMcpBody,
) (bool, error) {
	respBody, err := c.sendJSONRequest(
		ctx,
		http.MethodPut,
		mcpsPath(orgId, projectId, mcpName),
		body,
	)
	if err != nil {
		return false, err
	}
	return decodeChanged(respBody), nil
}

// PlanMcp asks what PutMcp would do without applying it.
func (c *DeploymentClient) PlanMcp(
	ctx context.Context,
	orgId, projectId, mcpName string,
	body CreateMcpBody,
) (*Plan[DescribeMcpResponse], error) {
	respBody, err := c.sendJSONRequest(
		ctx,
		http.MethodPut,
		dryRunPath(mcpsPath(orgId, projectId, mcpName)),
		body,
	)
	if err != nil {
		return nil, err
	}
	return decodePlan[DescribeMcpResponse](respBody)
}

// PatchMcp applies a partial update; a credential change rotates the Secret and restarts the MCP and every attached agent.
func (c *DeploymentClient) PatchMcp(
	ctx context.Context,
	orgId, projectId, mcpName string,
	patch UpdatePatch,
) (string, error) {
	respBody, err := c.sendJSONRequest(
		ctx,
		http.MethodPatch,
		mcpsPath(orgId, projectId, mcpName),
		patch,
	)
	if err != nil {
		return "", err
	}
	return decodeMcpUpdateMessage(respBody), nil
}

// decodeMcpUpdateMessage handles PatchMcp's optional {restarted: [...]} on top of the usual {message, warning}.
func decodeMcpUpdateMessage(respBody []byte) string {
	var result map[string]any
	if jsonErr := json.Unmarshal(respBody, &result); jsonErr == nil {
		if restarted, ok := result["restarted"].([]any); ok && len(restarted) > 0 {
			names := make([]string, 0, len(restarted))
			for _, r := range restarted {
				if name, ok := r.(string); ok {
					names = append(names, name)
				}
			}
			msg, _ := result["message"].(string)
			return fmt.Sprintf("%s (restarted: %s)", msg, strings.Join(names, ", "))
		}
	}
	return decodeMcpMessage(respBody)
}

// decodeMcpMessage extracts the {message, warning} pair, appending the warning (e.g. dangling agent refs) when present.
func decodeMcpMessage(respBody []byte) string {
	var result map[string]any
	if jsonErr := json.Unmarshal(respBody, &result); jsonErr == nil {
		msg, _ := result["message"].(string)
		if warning, ok := result["warning"].(string); ok && warning != "" {
			return fmt.Sprintf("%s\nWarning: %s", msg, warning)
		}
		return msg
	}
	return clients.ExtractServerMessage(respBody)
}

// DeleteMcp uninstalls the mcp's release; force bypasses the 409 for still-attached agents, returning a dangling-agents warning.
func (c *DeploymentClient) DeleteMcp(
	ctx context.Context,
	orgId, projectId, mcpName string,
	force bool,
) (string, error) {
	path := mcpsPath(orgId, projectId, mcpName)
	if force {
		path += "?force=true"
	}
	respBody, err := c.sendJSONRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	return decodeMcpMessage(respBody), nil
}

func (c *DeploymentClient) ListMcps(
	ctx context.Context,
	orgId, projectId, stackId string,
) ([]McpOutput, error) {
	path := mcpsPath(orgId, projectId, "")
	if stackId != "" {
		path += "?stackId=" + url.QueryEscape(stackId)
	}
	respBody, err := c.sendJSONRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	var result listMcpsResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to decode mcps response: %w", err)
	}
	return result.Mcps, nil
}

// DescribeMcp returns the mcp's record, verify state, and cached tools.
func (c *DeploymentClient) DescribeMcp(
	ctx context.Context,
	orgId, projectId, mcpName string,
) (*DescribeMcpResponse, error) {
	respBody, err := c.sendJSONRequest(
		ctx, http.MethodGet, mcpsPath(orgId, projectId, mcpName), nil,
	)
	if err != nil {
		return nil, err
	}
	var result DescribeMcpResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to decode mcp response: %w", err)
	}
	return &result, nil
}

// GetMcpTools returns the mcp's cached tool list and verify state.
func (c *DeploymentClient) GetMcpTools(
	ctx context.Context,
	orgId, projectId, mcpName string,
) (*McpToolsResponse, error) {
	respBody, err := c.sendJSONRequest(
		ctx, http.MethodGet, mcpsPath(orgId, projectId, mcpName)+"/tools", nil,
	)
	if err != nil {
		return nil, err
	}
	var result McpToolsResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to decode mcp tools response: %w", err)
	}
	return &result, nil
}

// VerifyMcp re-dials the MCP and refreshes its cached tools.
func (c *DeploymentClient) VerifyMcp(
	ctx context.Context,
	orgId, projectId, mcpName string,
) (*VerifyMcpResponse, error) {
	respBody, err := c.sendJSONRequest(
		ctx, http.MethodPost, mcpsPath(orgId, projectId, mcpName)+"/verify", nil,
	)
	if err != nil {
		return nil, err
	}
	var result VerifyMcpResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to decode verify response: %w", err)
	}
	return &result, nil
}

// RunMcpTool executes one tool; external MCPs work from anywhere, internal MCPs need the in-cluster operator.
func (c *DeploymentClient) RunMcpTool(
	ctx context.Context,
	orgId, projectId, mcpName, tool string,
	args map[string]any,
) (*RunMcpToolResult, error) {
	body := map[string]any{"tool": tool, "args": args}
	respBody, err := c.sendJSONRequest(
		ctx, http.MethodPost, mcpsPath(orgId, projectId, mcpName)+"/run-tool", body,
	)
	if err != nil {
		return nil, err
	}
	var result RunMcpToolResult
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to decode run-tool response: %w", err)
	}
	return &result, nil
}

// ListMcpRevisions returns past revisions of an mcp, newest-first.
func (c *DeploymentClient) ListMcpRevisions(
	ctx context.Context,
	orgId, projectId, mcpName string,
) ([]RevisionMeta, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/mcps/%s/revisions",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(mcpName),
	)
	return c.fetchRevisions(ctx, path, "mcp revisions")
}

// DescribeMcpRevision returns one revision's config snapshot as a plain map, so PrintRevisionDiff can diff any pair directly.
func (c *DeploymentClient) DescribeMcpRevision(
	ctx context.Context,
	orgId, projectId, mcpName string,
	revision int,
) (map[string]any, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/mcps/%s/revisions/%d",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(mcpName),
		revision,
	)
	respBody, err := c.sendJSONRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to decode mcp revision response: %w", err)
	}
	return result, nil
}
