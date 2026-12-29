package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
)

type McpBackend string

const (
	McpBackendInternal McpBackend = "internal"
	McpBackendExternal McpBackend = "external"
)

// Accept both API naming sets while retaining legacy values for requests.
func (backend *McpBackend) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch value {
	case "self-hosted":
		*backend = McpBackendInternal
	case "remote":
		*backend = McpBackendExternal
	default:
		*backend = McpBackend(value)
	}
	return nil
}

// McpAuthType is how an mcp sends its credential. The platform owns the set; a
// value it does not know is refused there, so these exist to keep the CLI's own
// comparisons honest rather than to validate.
type McpAuthType string

const (
	McpAuthNone              McpAuthType = "none"
	McpAuthBearer            McpAuthType = "bearer"
	McpAuthAPIKey            McpAuthType = "api_key"
	McpAuthCustom            McpAuthType = "custom"
	McpAuthOAuth             McpAuthType = "oauth"
	McpAuthClientCredentials McpAuthType = "client_credentials"
)

// McpCredentialPerUser marks a personal mcp: each member connects their own account.
const McpCredentialPerUser = "per_user"

type McpSchema struct {
	Name             string      `json:"name"`
	Backend          McpBackend  `json:"backend"`
	Description      *string     `json:"description,omitempty"`
	EndpointURL      *string     `json:"endpoint_url,omitempty"`
	Endpoint         *string     `json:"endpoint,omitempty"`
	Transport        *string     `json:"transport,omitempty"`
	AuthType         *string     `json:"auth_type,omitempty"`
	AuthHeaderName   *string     `json:"auth_header_name,omitempty"`
	AuthHeaderPrefix *string     `json:"auth_header_prefix,omitempty"`
	HasCredential    bool        `json:"has_credential"`
	CatalogID        *string     `json:"catalog_id,omitempty"`
	Status           *string     `json:"status,omitempty"`
	StatusMessage    *string     `json:"status_message,omitempty"`
	VerifyStatus     *string     `json:"verify_status,omitempty"`
	ToolCount        *int        `json:"tool_count"` // nil when the platform has not counted
	AttachedAgents   []string    `json:"attached_agents"`
	StackId          *string     `json:"stack_id,omitempty"`
	CredentialScope  *string     `json:"credential_scope,omitempty"`
	Env              []McpEnvVar `json:"env,omitempty"`
	// Secret names, never values.
	SecretRefs []string     `json:"secret_refs,omitempty"`
	Image      *McpImage    `json:"image,omitempty"`
	Schedule   *McpSchedule `json:"schedule,omitempty"`
	// Nil when autoscaled.
	Replicas    *int            `json:"replicas,omitempty"`
	Autoscaling *McpAutoscaling `json:"autoscaling,omitempty"`
	Healthcheck *McpHealthcheck `json:"healthcheck,omitempty"`
}

// Personal reports whether each member connects their own account; HasCredential is then the caller's.
func (m McpSchema) Personal() bool {
	return m.Backend != McpBackendInternal && m.CredentialScope != nil &&
		*m.CredentialScope == McpCredentialPerUser
}

type McpToolSchema struct {
	Name        string          `json:"name"`
	Description *string         `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema,omitempty"`
}

type McpListData struct {
	Mcps              []McpSchema `json:"mcps"`
	InternalAvailable bool        `json:"internal_available"`
}

type McpDetailData struct {
	Mcp McpSchema `json:"mcp"`
}

type McpToolsData struct {
	Name    string          `json:"name"`
	Backend McpBackend      `json:"backend"`
	Tools   []McpToolSchema `json:"tools"`
}

type McpVerifyData struct {
	Name       string     `json:"name"`
	Backend    McpBackend `json:"backend"`
	Status     string     `json:"status"`
	ToolCount  int        `json:"tool_count"`
	ErrorClass *string    `json:"error_class,omitempty"`
}

type McpToolCallData struct {
	Name       string          `json:"name"`
	Backend    McpBackend      `json:"backend"`
	Tool       string          `json:"tool"`
	Status     string          `json:"status"`
	Result     json.RawMessage `json:"result"`
	ErrorClass *string         `json:"error_class,omitempty"`
}

type McpDeleteData struct {
	Name    string `json:"name"`
	Deleted bool   `json:"deleted"`
}

type McpAuth struct {
	Type            McpAuthType `json:"type"`
	Credential      *string     `json:"credential,omitempty"`
	HeaderName      *string     `json:"header_name,omitempty"`
	HeaderPrefix    *string     `json:"header_prefix,omitempty"`
	ClientID        *string     `json:"client_id,omitempty"`
	ClientSecret    *string     `json:"client_secret,omitempty"`
	CredentialScope *string     `json:"credential_scope,omitempty"`
}

type McpEnvVar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// McpImage mirrors deployment.ImageSpec; kept here so this package doesn't import deployment.
type McpImage struct {
	Type       string `json:"type"`
	Repository string `json:"repository,omitempty"`
	Name       string `json:"name"`
	Tag        string `json:"tag"`
}

// McpSchedule mirrors deployment.Schedule; kept here so this package doesn't import deployment.
type McpSchedule struct {
	Uptime   string `json:"uptime,omitempty"`
	Downtime string `json:"downtime,omitempty"`
	Timezone string `json:"timezone,omitempty"`
}

// McpAutoscaling leaves unset fields out, so an update can carry only some of them.
type McpAutoscaling struct {
	MinReplicas      *int `json:"min_replicas,omitempty"`
	MaxReplicas      *int `json:"max_replicas,omitempty"`
	CPUPercentage    *int `json:"cpu_percentage,omitempty"`
	MemoryPercentage *int `json:"memory_percentage,omitempty"`
}

// McpHealthcheck leaves unset fields out, so an update can carry only some of them.
type McpHealthcheck struct {
	Path                *string `json:"path,omitempty"`
	InitialDelaySeconds *int    `json:"initial_delay_seconds,omitempty"`
}

type McpCreateWorkload struct {
	Image    any         `json:"image"` // McpImage, or the deprecated "name:tag" string for an internal image
	Port     int         `json:"port"`
	Endpoint bool        `json:"endpoint"`
	Path     string      `json:"path"`
	Memory   string      `json:"memory"`
	CPU      string      `json:"cpu"`
	StackId  string      `json:"stack_id,omitempty"`
	Env      []McpEnvVar `json:"env,omitempty"`
	// Secret names, never values.
	SecretRefs  []string        `json:"secret_refs,omitempty"`
	Schedule    *McpSchedule    `json:"schedule,omitempty"`
	Replicas    *int            `json:"replicas,omitempty"`
	Autoscaling *McpAutoscaling `json:"autoscaling,omitempty"`
	Healthcheck *McpHealthcheck `json:"healthcheck,omitempty"`
}

type McpCreateRequest struct {
	Name        string             `json:"name"`
	Backend     McpBackend         `json:"backend"`
	Description *string            `json:"description,omitempty"`
	CatalogID   *string            `json:"catalog_id,omitempty"`
	EndpointURL *string            `json:"endpoint_url,omitempty"`
	Transport   string             `json:"transport"`
	Auth        McpAuth            `json:"auth"`
	Workload    *McpCreateWorkload `json:"workload,omitempty"`
	// StackID groups a remote MCP into a stack; a self-hosted MCP's stack travels in Workload.
	StackID *string `json:"stack_id,omitempty"`
}

type McpUpdateRequest = map[string]any

type McpCatalogEntry struct {
	ID                  string          `json:"id"`
	Name                string          `json:"name"`
	Category            string          `json:"category"`
	Description         string          `json:"description,omitempty"`
	Type                string          `json:"type"`
	IconKey             string          `json:"icon_key,omitempty"`
	EndpointURL         string          `json:"endpoint_url,omitempty"`
	DocsURL             string          `json:"docs_url,omitempty"`
	AuthMethods         []string        `json:"auth_methods"`
	GrantsAllowed       []string        `json:"grants_allowed,omitempty"`
	ScopesSupported     []string        `json:"scopes_supported,omitempty"`
	PermissionsAreAMenu *bool           `json:"permissions_are_a_menu,omitempty"`
	ScopesSelectable    *bool           `json:"scopes_selectable,omitempty"`
	SelfRegisters       map[string]bool `json:"self_registers,omitempty"`
	PersonalOnly        bool            `json:"personal_only,omitempty"`
	TokenRenewal        string          `json:"token_renewal,omitempty"`
}

type McpCatalogImage struct {
	ID string `json:"id"`
}

type McpCatalogListData struct {
	Images          []McpCatalogImage `json:"images"`
	Entries         []McpCatalogEntry `json:"entries"`
	ImagesAvailable bool              `json:"images_available"`
}

type mcpImageVersionsData struct {
	Versions []string `json:"versions"`
}

type McpSignInData struct {
	Name         string `json:"name"`
	AuthorizeURL string `json:"authorization_url"`
}

type mcpConnectionData struct {
	Connected bool `json:"connected"`
}

func (c *APIClient) mcpPath(orgID, projectID, name string) string {
	path := evalBasePath(orgID, projectID) + "/mcps"
	if name != "" {
		path += "/" + url.PathEscape(name)
	}
	return path
}

func (c *APIClient) ListMcpCatalog(
	ctx context.Context, orgID, projectID string,
) (*McpCatalogListData, json.RawMessage, error) {
	path := evalBasePath(orgID, projectID) + "/mcp-catalog"
	data, raw, err := doGet[McpCatalogListData](c, ctx, path, "list mcp catalog")
	if err != nil {
		return nil, nil, err
	}
	return &data, raw, nil
}

func (c *APIClient) ListMcpImageVersions(
	ctx context.Context, orgID, projectID, imageID string,
) ([]string, error) {
	path := evalBasePath(orgID, projectID) +
		"/mcp-catalog/images/" + url.PathEscape(imageID) + "/versions"
	data, _, err := doGet[mcpImageVersionsData](c, ctx, path, "list mcp image versions")
	if err != nil {
		return nil, err
	}
	return data.Versions, nil
}

func (c *APIClient) McpCatalogEntry(
	ctx context.Context, orgID, projectID, catalogID string,
) (*McpCatalogEntry, error) {
	catalog, _, err := c.ListMcpCatalog(ctx, orgID, projectID)
	if err != nil {
		return nil, err
	}
	return FindMcpCatalogEntry(catalog.Entries, catalogID)
}

// FindMcpCatalogEntry resolves one entry by id, naming the command that lists them.
func FindMcpCatalogEntry(entries []McpCatalogEntry, catalogID string) (*McpCatalogEntry, error) {
	for i := range entries {
		if entries[i].ID == catalogID {
			return &entries[i], nil
		}
	}
	return nil, fmt.Errorf("no catalog entry %q — see 'iai mcps catalog'", catalogID)
}

func (c *APIClient) ListMcps(
	ctx context.Context, orgID, projectID string,
) (*McpListData, json.RawMessage, error) {
	data, raw, err := doGet[McpListData](c, ctx, c.mcpPath(orgID, projectID, ""), "list mcps")
	if err != nil {
		return nil, nil, err
	}
	return &data, raw, nil
}

// ListRemoteMcps returns the project's remote MCPs, narrowed to one stack when stackID is set; the platform has no stack filter.
func (c *APIClient) ListRemoteMcps(
	ctx context.Context, orgID, projectID, stackID string,
) ([]McpSchema, error) {
	data, _, err := c.ListMcps(ctx, orgID, projectID)
	if err != nil {
		return nil, err
	}
	return RemoteStackMcps(data.Mcps, stackID), nil
}

// RemoteStackMcps keeps the remote MCPs of one stack, or every remote MCP when stackID is empty.
func RemoteStackMcps(mcps []McpSchema, stackID string) []McpSchema {
	var remote []McpSchema
	for _, mcp := range mcps {
		if mcp.Backend != McpBackendExternal {
			continue
		}
		if stackID != "" && (mcp.StackId == nil || *mcp.StackId != stackID) {
			continue
		}
		remote = append(remote, mcp)
	}
	return remote
}

// AgentMcps keeps the MCPs attached to agent in data and in its raw response; the platform has no agent filter.
func AgentMcps(data *McpListData, raw json.RawMessage, agent string) (json.RawMessage, error) {
	var envelope, body map[string]json.RawMessage
	var items []json.RawMessage
	err := json.Unmarshal(raw, &envelope)
	if err == nil {
		err = json.Unmarshal(envelope["data"], &body)
	}
	if err == nil {
		err = json.Unmarshal(body["mcps"], &items)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to decode list mcps response: %w", err)
	}
	attached := func(m McpSchema) bool { return slices.Contains(m.AttachedAgents, agent) }
	data.Mcps = slices.DeleteFunc(data.Mcps, func(m McpSchema) bool { return !attached(m) })
	items = slices.DeleteFunc(items, func(item json.RawMessage) bool {
		var m McpSchema
		return json.Unmarshal(item, &m) != nil || !attached(m)
	})
	if body["mcps"], err = json.Marshal(items); err == nil {
		if envelope["data"], err = json.Marshal(body); err == nil {
			return json.Marshal(envelope)
		}
	}
	return nil, err
}

func (c *APIClient) DescribeMcp(
	ctx context.Context, orgID, projectID, name string,
) (*McpSchema, json.RawMessage, error) {
	data, raw, err := doGet[McpDetailData](
		c,
		ctx,
		c.mcpPath(orgID, projectID, name),
		"describe mcp",
	)
	if err != nil {
		return nil, nil, err
	}
	return &data.Mcp, raw, nil
}

func (c *APIClient) CreateMcp(
	ctx context.Context, orgID, projectID string, create McpCreateRequest,
) (*McpSchema, json.RawMessage, error) {
	data, raw, err := doCreate[McpDetailData](
		c, ctx, c.mcpPath(orgID, projectID, ""), create, "create mcp",
	)
	if err != nil {
		return nil, nil, err
	}
	return &data.Mcp, raw, nil
}

func (c *APIClient) ListMcpTools(
	ctx context.Context, orgID, projectID, name string,
) (*McpToolsData, json.RawMessage, error) {
	path := c.mcpPath(orgID, projectID, name) + "/tools"
	data, raw, err := doGet[McpToolsData](c, ctx, path, "list mcp tools")
	if err != nil {
		return nil, nil, err
	}
	return &data, raw, nil
}

func (c *APIClient) VerifyMcp(
	ctx context.Context, orgID, projectID, name string,
) (*McpVerifyData, json.RawMessage, error) {
	path := c.mcpPath(orgID, projectID, name) + "/verify"
	data, raw, err := doCreate[McpVerifyData](c, ctx, path, nil, "verify mcp")
	if err != nil {
		return nil, nil, err
	}
	return &data, raw, nil
}

func (c *APIClient) RunMcpTool(
	ctx context.Context,
	orgID, projectID, name, tool string,
	arguments map[string]any,
) (*McpToolCallData, json.RawMessage, error) {
	path := c.mcpPath(orgID, projectID, name) + "/tools/" + url.PathEscape(tool) + "/run"
	var sent atomic.Bool
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		GetConn:      func(string) { sent.Store(false) }, // a retry starts over
		WroteRequest: func(info httptrace.WroteRequestInfo) { sent.Store(info.Err == nil) },
	})
	data, raw, err := doCreate[McpToolCallData](
		c, ctx, path, map[string]any{"arguments": arguments}, "run mcp tool",
	)
	var lost *lostAnswerError
	if sent.Load() && errors.As(err, &lost) {
		return nil, nil, fmt.Errorf(
			"tool %q on mcp %q may still be running; check whether it took effect before running it again: %w",
			tool,
			name,
			err,
		)
	}
	if err != nil {
		return nil, nil, err
	}
	return &data, raw, nil
}

func (c *APIClient) DeleteMcp(
	ctx context.Context, orgID, projectID, name string,
) (*McpDeleteData, json.RawMessage, error) {
	req, err := c.newRequest(ctx, http.MethodDelete, c.mcpPath(orgID, projectID, name))
	if err != nil {
		return nil, nil, err
	}
	body, err := c.doAndRead(req, "delete mcp")
	if err != nil {
		return nil, nil, err
	}
	data, err := decodeSuccess[McpDeleteData](body, "delete mcp")
	if err != nil {
		return nil, json.RawMessage(body), err
	}
	return &data, json.RawMessage(body), nil
}

func (c *APIClient) BeginMcpSignIn(
	ctx context.Context, orgID, projectID, name string,
) (*McpSignInData, json.RawMessage, error) {
	path := c.mcpPath(orgID, projectID, name) + "/connect"
	data, raw, err := doCreate[McpSignInData](c, ctx, path, nil, "connect mcp")
	if err != nil {
		return nil, nil, err
	}
	return &data, raw, nil
}

func (c *APIClient) ConnectionStatus(
	ctx context.Context, orgID, projectID, name string,
) (bool, error) {
	path := c.mcpPath(orgID, projectID, name) + "/connection"
	data, _, err := doGet[mcpConnectionData](c, ctx, path, "get mcp connection")
	return data.Connected, err
}

func (c *APIClient) Disconnect(ctx context.Context, orgID, projectID, name string) error {
	_, err := c.doDelete(ctx, c.mcpPath(orgID, projectID, name)+"/connection", "disconnect mcp")
	return err
}

// McpMemberConnection is one member signed in to a personal mcp, never with their credential.
type McpMemberConnection struct {
	UserID      string  `json:"user_id"`
	Email       *string `json:"email,omitempty"`
	Name        *string `json:"name,omitempty"`
	ConnectedAt *string `json:"connected_at,omitempty"`
	ExpiresAt   *string `json:"expires_at,omitempty"`
	Expired     *bool   `json:"expired,omitempty"`
}

type McpConnectionsData struct {
	Name        string                `json:"name"`
	Connections []McpMemberConnection `json:"connections"`
}

func (c *APIClient) ListMcpConnections(
	ctx context.Context, orgID, projectID, name string,
) (*McpConnectionsData, json.RawMessage, error) {
	path := c.mcpPath(orgID, projectID, name) + "/connections"
	data, raw, err := doGet[McpConnectionsData](c, ctx, path, "list mcp connections")
	if err != nil {
		return nil, nil, err
	}
	return &data, raw, nil
}

func (c *APIClient) RevokeMcpConnection(
	ctx context.Context, orgID, projectID, name, userID string,
) error {
	path := c.mcpPath(orgID, projectID, name) + "/connections/" + url.PathEscape(userID)
	_, err := c.doDelete(ctx, path, "revoke mcp connection")
	return err
}

// FindMcpConnection matches a member by user id or, ignoring case, by email.
func FindMcpConnection(
	connections []McpMemberConnection, mcpName, member string,
) (*McpMemberConnection, error) {
	for i, conn := range connections {
		if conn.UserID == member || (conn.Email != nil && strings.EqualFold(*conn.Email, member)) {
			return &connections[i], nil
		}
	}
	return nil, fmt.Errorf(
		"%s has no connection to %s — see 'iai mcps connections list %s'", member, mcpName, mcpName,
	)
}

func (c *APIClient) UpdateMcp(
	ctx context.Context,
	orgID, projectID, name string,
	patch McpUpdateRequest,
) (*McpSchema, json.RawMessage, error) {
	data, raw, err := doUpdate[McpDetailData](
		c, ctx, c.mcpPath(orgID, projectID, name), patch, "update mcp",
	)
	if err != nil {
		return nil, nil, err
	}
	return &data.Mcp, raw, nil
}
