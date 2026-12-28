package deployment

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients"
)

type DeploymentClient struct {
	token      string
	apiKey     string
	cookies    []*http.Cookie
	httpClient *http.Client
	hostname   string
}

type servicesResponse struct {
	Services []ServiceOutput `json:"services"`
}

type secretsResponse struct {
	Secrets []SecretInfo `json:"secrets"`
}

type imagesResponse struct {
	Images []ImageInfo `json:"images"`
}

type replicasResponse struct {
	Replicas []ReplicaInfo `json:"replicas"`
}

type SecretInfo struct {
	Name      string            `json:"name"`
	Type      string            `json:"type"`
	CreatedAt string            `json:"createdAt"`
	Keys      []string          `json:"keys"`
	Data      map[string]string `json:"data,omitempty"`
	ExpiresAt map[string]string `json:"expiresAt,omitempty"`
}

type ImageInfo struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

type ReplicaInfo struct {
	Name      string `json:"name"`
	Phase     string `json:"phase"`
	Status    string `json:"status"`
	Ready     bool   `json:"ready"`
	CPU       string `json:"cpu"`
	Memory    string `json:"memory"`
	StartTime string `json:"startTime,omitempty"`
}

type ReplicaStatus struct {
	Name                 string                  `json:"name"`
	Ready                bool                    `json:"ready"`
	Status               string                  `json:"status"`
	StartTime            string                  `json:"startTime,omitempty"`
	RestartCount         int                     `json:"restartCount"`
	LastTerminationState *ReplicaLastTermination `json:"lastTerminationState,omitempty"`
	Resources            *ReplicaResources       `json:"resources,omitempty"`
	Healthcheck          *ReplicaHealthcheck     `json:"healthcheck,omitempty"`
	Events               []ReplicaEvent          `json:"events,omitempty"`
}

type ReplicaLastTermination struct {
	Reason     string `json:"reason"`
	ExitCode   int32  `json:"exitCode"`
	StartedAt  string `json:"startedAt,omitempty"`
	FinishedAt string `json:"finishedAt,omitempty"`
}

type ReplicaResources struct {
	CPU    string `json:"cpu"`
	Memory string `json:"memory"`
}

type ReplicaHealthcheck struct {
	Path                string `json:"path"`
	InitialDelaySeconds int    `json:"initialDelaySeconds"`
}

type ReplicaEvent struct {
	Type           string `json:"type"`
	Reason         string `json:"reason"`
	Message        string `json:"message"`
	Count          int    `json:"count"`
	FirstTimestamp string `json:"firstTimestamp"`
	LastTimestamp  string `json:"lastTimestamp"`
}

func NewDeploymentClient(
	hostname string,
	timeout time.Duration,
	token string,
	apiKey string,
	cookies []*http.Cookie,
) (*DeploymentClient, error) {
	if token == "" && apiKey == "" && len(cookies) == 0 {
		return nil, fmt.Errorf(
			"no authentication method available: provide a token, API key, or log in",
		)
	}

	return &DeploymentClient{
		token:      token,
		apiKey:     apiKey,
		cookies:    cookies,
		httpClient: &http.Client{Timeout: timeout},
		hostname:   hostname,
	}, nil
}

func (c *DeploymentClient) do(req *http.Request) (*http.Response, error) {
	if err := clients.ApplyRequestHeaders(req, c.token, c.apiKey, c.cookies); err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil && req.Context().Err() != nil {
		return nil, req.Context().Err()
	}
	return resp, err
}

func (c *DeploymentClient) newRequest(
	ctx context.Context,
	method, path string,
) (*http.Request, error) {
	base, err := url.Parse(c.hostname)
	if err != nil {
		return nil, fmt.Errorf("failed to parse deployment hostname: %w", err)
	}
	rel, err := url.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("failed to parse request path: %w", err)
	}
	return http.NewRequestWithContext(ctx, method, base.ResolveReference(rel).String(), nil)
}

// sendJSONRequest sends method/path with an optional JSON body and returns the raw response body, surfacing the server's message on a non-2xx status.
func (c *DeploymentClient) sendJSONRequest(
	ctx context.Context,
	method, path string,
	body any,
) ([]byte, error) {
	var reqHTTP *http.Request
	var err error
	if body != nil {
		bodyBytes, marshalErr := json.Marshal(body)
		if marshalErr != nil {
			return nil, fmt.Errorf("failed to encode request body: %w", marshalErr)
		}
		reqHTTP, err = c.newRequest(ctx, method, path)
		if err == nil {
			clients.SetJSONBody(reqHTTP, bodyBytes)
		}
	} else {
		reqHTTP, err = c.newRequest(ctx, method, path)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(reqHTTP)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if msg := clients.ExtractServerMessage(respBody); msg != "" {
			return nil, fmt.Errorf("%s", c.namedHost(resp.StatusCode, msg))
		}
		return nil, fmt.Errorf("request failed with status %s", resp.Status)
	}
	return respBody, nil
}

// sendJSONInto issues a request with optional JSON body and decodes into dst.
func (c *DeploymentClient) sendJSONInto(
	ctx context.Context,
	method, path string,
	body []byte,
	action string,
	dst any,
) error {
	req, err := c.newRequest(ctx, method, path)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	if body != nil {
		clients.SetJSONBody(req, body)
	}

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("%s request failed: %w", action, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return collectionErr(resp, action)
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("failed to decode %s response: %w", action, err)
	}
	return nil
}

type CreateServiceBody struct {
	ServicePort int          `json:"servicePort"`
	Image       ImageSpec    `json:"image"`
	Resources   Resources    `json:"resources"`
	Env         []EnvVar     `json:"env,omitempty"`
	SecretRefs  []SecretRef  `json:"secretRefs,omitempty"`
	Endpoint    bool         `json:"endpoint,omitempty"`
	Replicas    int          `json:"replicas,omitempty"`
	Autoscaling *Autoscaling `json:"autoscaling,omitempty"`
	Healthcheck *Healthcheck `json:"healthcheck,omitempty"`
	Schedule    *Schedule    `json:"schedule,omitempty"`
	StackId     string       `json:"stackId,omitempty"`
}

type Resources struct {
	Memory string `json:"memory" yaml:"memory"`
	CPU    string `json:"cpu"    yaml:"cpu"`
}

type Autoscaling struct {
	MinReplicas      int  `json:"minReplicas,omitempty"      yaml:"minReplicas,omitempty"`
	MaxReplicas      int  `json:"maxReplicas,omitempty"      yaml:"maxReplicas,omitempty"`
	CPUPercentage    *int `json:"cpuPercentage,omitempty"    yaml:"cpuPercentage,omitempty"`
	MemoryPercentage *int `json:"memoryPercentage,omitempty" yaml:"memoryPercentage,omitempty"`
}

type Healthcheck struct {
	Path                string `json:"path,omitempty"                yaml:"path,omitempty"`
	InitialDelaySeconds *int   `json:"initialDelaySeconds,omitempty" yaml:"initialDelaySeconds,omitempty"`
}

type Schedule struct {
	Uptime   string `json:"uptime,omitempty"   yaml:"uptime,omitempty"`
	Downtime string `json:"downtime,omitempty" yaml:"downtime,omitempty"`
	Timezone string `json:"timezone,omitempty" yaml:"timezone,omitempty"`
}

type ImageSpec struct {
	Type       string `json:"type"                 yaml:"type"`
	Repository string `json:"repository,omitempty" yaml:"repository,omitempty"`
	Name       string `json:"name"                 yaml:"name"`
	Tag        string `json:"tag"                  yaml:"tag"`
}

type EnvVar struct {
	Name      string           `json:"name"                yaml:"name"`
	Value     string           `json:"value"               yaml:"value"`
	ValueFrom *EnvVarValueFrom `json:"valueFrom,omitempty" yaml:"valueFrom,omitempty"`
}

type EnvVarValueFrom struct {
	SecretKeyRef SecretKeyRef `json:"secretKeyRef" yaml:"secretKeyRef"`
}

type SecretKeyRef struct {
	Name string `json:"name" yaml:"name"`
	Key  string `json:"key"  yaml:"key"`
}

type SecretRef struct {
	SecretName string `json:"secretName" yaml:"secretName"`
}

type Endpoint struct {
	Private string `json:"private,omitempty"`
	Public  string `json:"public,omitempty"`
}

type ServiceOutput struct {
	Name      string `json:"name"`
	ProjectId string `json:"projectId"`
	Revision  int    `json:"revision"`
	Status    string `json:"status"`
	Updated   string `json:"updated,omitempty"`
}

type DescribeServiceResponse struct {
	ServiceOutput

	Message     string       `json:"message,omitempty"`
	Endpoint    *Endpoint    `json:"endpoint,omitempty"`
	ServicePort int          `json:"servicePort"`
	Image       ImageSpec    `json:"image"`
	Resources   Resources    `json:"resources"`
	Env         []EnvVar     `json:"env,omitempty"`
	SecretRefs  []SecretRef  `json:"secretRefs,omitempty"`
	Replicas    int          `json:"replicas,omitempty"`
	StackId     string       `json:"stackId,omitempty"`
	Autoscaling *Autoscaling `json:"autoscaling,omitempty"`
	Healthcheck *Healthcheck `json:"healthcheck,omitempty"`
	Schedule    *Schedule    `json:"schedule,omitempty"`
}

func (c *DeploymentClient) CreateService(
	ctx context.Context,
	orgId,
	projectId string,
	serviceName string,
	req CreateServiceBody,
) (string, error) {
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to encode request body: %w", err)
	}

	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/services/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(serviceName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	clients.SetJSONBody(reqHTTP, bodyBytes)

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("service creation request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if serverMessage != "" {
			return "", fmt.Errorf("%s", serverMessage)
		}
		return "", fmt.Errorf("service creation failed with status %s", resp.Status)
	}

	return serverMessage, nil
}

// UpdatePatch is a partial-update body; omitted fields are kept, `null` clears.
type UpdatePatch map[string]json.RawMessage

// decodeChanged reads the `changed` flag a successful PUT returns; only an explicit false means the live resource already matched.
func decodeChanged(respBody []byte) bool {
	var result struct {
		Changed *bool `json:"changed"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil || result.Changed == nil {
		return true
	}
	return *result.Changed
}

// decodeWarning reads the optional `warning` a successful change or dry run returns.
func decodeWarning(respBody []byte) string {
	var result struct {
		Warning string `json:"warning"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return ""
	}
	return result.Warning
}

// Plan is what replacing a resource would do: whether anything changes and the configuration the server would store.
type Plan[T any] struct {
	Changed bool
	Config  T
	Warning string
}

// decodePlan reads a dry-run response: the `changed` flag with the configuration beside it.
func decodePlan[T any](respBody []byte) (*Plan[T], error) {
	var config T
	if err := json.Unmarshal(respBody, &config); err != nil {
		return nil, fmt.Errorf("failed to decode dry-run response: %w", err)
	}
	return &Plan[T]{
		Changed: decodeChanged(respBody),
		Config:  config,
		Warning: decodeWarning(respBody),
	}, nil
}

// PutService PUTs the full service spec; the server resets omitted fields and reports whether anything changed.
func (c *DeploymentClient) PutService(
	ctx context.Context,
	orgId,
	projectId string,
	serviceName string,
	body CreateServiceBody,
) (bool, error) {
	path := servicePath(orgId, projectId, serviceName)
	respBody, err := c.sendJSONRequest(ctx, http.MethodPut, path, body)
	if err != nil {
		return false, err
	}
	return decodeChanged(respBody), nil
}

// dryRunPath marks a query-free resource path as a replacement preview.
func dryRunPath(path string) string {
	return path + "?dryRun=true"
}

// PlanService asks what PutService would do without applying it.
func (c *DeploymentClient) PlanService(
	ctx context.Context,
	orgId,
	projectId string,
	serviceName string,
	body CreateServiceBody,
) (*Plan[DescribeServiceResponse], error) {
	path := dryRunPath(servicePath(orgId, projectId, serviceName))
	respBody, err := c.sendJSONRequest(ctx, http.MethodPut, path, body)
	if err != nil {
		return nil, err
	}
	return decodePlan[DescribeServiceResponse](respBody)
}

// PatchService PATCHes a partial update; only present fields are applied.
func (c *DeploymentClient) PatchService(
	ctx context.Context,
	orgId,
	projectId string,
	serviceName string,
	patch UpdatePatch,
) (string, error) {
	path := servicePath(orgId, projectId, serviceName)
	respBody, err := c.sendJSONRequest(ctx, http.MethodPatch, path, patch)
	if err != nil {
		return "", err
	}
	return clients.ExtractServerMessage(respBody), nil
}

func servicePath(orgId, projectId, serviceName string) string {
	return fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/services/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(serviceName),
	)
}

func (c *DeploymentClient) DeleteService(
	ctx context.Context,
	orgId,
	projectId string,
	serviceName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/services/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(serviceName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodDelete, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("service deletion request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if serverMessage != "" {
			return "", fmt.Errorf("%s", serverMessage)
		}
		return "", fmt.Errorf("service deletion failed with status %s", resp.Status)
	}

	return serverMessage, nil
}

func (c *DeploymentClient) RestartService(
	ctx context.Context,
	orgId,
	projectId string,
	serviceName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/services/%s/restart",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(serviceName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("service restart request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return serverMessage, nil
	}

	if serverMessage != "" {
		return "", fmt.Errorf("%s", serverMessage)
	}
	return "", fmt.Errorf("service restart failed with status %s", resp.Status)
}

func (c *DeploymentClient) DeactivateService(
	ctx context.Context,
	orgId,
	projectId string,
	serviceName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/services/%s/deactivate",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(serviceName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("service deactivate request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return serverMessage, nil
	}

	if serverMessage != "" {
		return "", fmt.Errorf("%s", serverMessage)
	}
	return "", fmt.Errorf("service deactivate failed with status %s", resp.Status)
}

func (c *DeploymentClient) ActivateService(
	ctx context.Context,
	orgId,
	projectId string,
	serviceName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/services/%s/activate",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(serviceName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("service activate request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return serverMessage, nil
	}

	if serverMessage != "" {
		return "", fmt.Errorf("%s", serverMessage)
	}
	return "", fmt.Errorf("service activate failed with status %s", resp.Status)
}

func (c *DeploymentClient) ListServices(
	ctx context.Context,
	orgId,
	projectId string,
	stackId string,
) ([]ServiceOutput, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/services",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
	)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if stackId != "" {
		q := req.URL.Query()
		q.Set("stackId", stackId)
		req.URL.RawQuery = q.Encode()
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("service list request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("service listing failed with status %s", resp.Status)
	}

	var result servicesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode services response: %w", err)
	}

	return result.Services, nil
}

func (c *DeploymentClient) DescribeService(
	ctx context.Context,
	orgId,
	projectId,
	serviceName string,
) (*DescribeServiceResponse, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/services/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(serviceName),
	)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("service describe request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("service describe failed with status %s", resp.Status)
	}

	var result DescribeServiceResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode service response: %w", err)
	}

	return &result, nil
}

func (c *DeploymentClient) CreateSecret(
	ctx context.Context,
	orgId,
	projectId,
	secretName string,
	data, expiresAt map[string]string,
) (string, error) {
	reqBody := struct {
		Data      map[string]string `json:"data"`
		ExpiresAt map[string]string `json:"expiresAt,omitempty"`
	}{
		Data:      data,
		ExpiresAt: expiresAt,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to encode request body: %w", err)
	}

	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/secrets/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(secretName),
	)
	req, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	clients.SetJSONBody(req, bodyBytes)

	resp, err := c.do(req)
	if err != nil {
		return "", fmt.Errorf("secret creation request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if serverMessage != "" {
			return "", fmt.Errorf("%s", serverMessage)
		}
		return "", fmt.Errorf("secret creation failed with status %s", resp.Status)
	}

	return serverMessage, nil
}

func (c *DeploymentClient) ReplaceSecret(
	ctx context.Context,
	orgId,
	projectId,
	secretName string,
	data, expiresAt map[string]string,
) (string, error) {
	reqBody := struct {
		Data      map[string]string `json:"data"`
		ExpiresAt map[string]string `json:"expiresAt,omitempty"`
	}{
		Data:      data,
		ExpiresAt: expiresAt,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to encode request body: %w", err)
	}

	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/secrets/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(secretName),
	)
	req, err := c.newRequest(ctx, http.MethodPut, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	clients.SetJSONBody(req, bodyBytes)

	resp, err := c.do(req)
	if err != nil {
		return "", fmt.Errorf("secret replace request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if serverMessage != "" {
			return "", fmt.Errorf("%s", serverMessage)
		}
		return "", fmt.Errorf("secret replace failed with status %s", resp.Status)
	}

	return serverMessage, nil
}

func (c *DeploymentClient) DeleteSecret(
	ctx context.Context,
	orgId,
	projectId,
	secretName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/secrets/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(secretName),
	)
	req, err := c.newRequest(ctx, http.MethodDelete, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return "", fmt.Errorf("secret delete request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if serverMessage != "" {
			return "", fmt.Errorf("%s", serverMessage)
		}
		return "", fmt.Errorf("secret delete failed with status %s", resp.Status)
	}

	return serverMessage, nil
}

func (c *DeploymentClient) DeleteSecretKey(
	ctx context.Context,
	orgId,
	projectId,
	secretName,
	keyName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/secrets/%s/keys/%s",
		url.PathEscape(
			orgId,
		),
		url.PathEscape(projectId),
		url.PathEscape(secretName),
		url.PathEscape(keyName),
	)
	req, err := c.newRequest(ctx, http.MethodDelete, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return "", fmt.Errorf("secret key delete request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return serverMessage, nil
	}

	if serverMessage != "" {
		return "", fmt.Errorf("%s", serverMessage)
	}
	return "", fmt.Errorf("secret key delete failed with status %s", resp.Status)
}

func (c *DeploymentClient) UpdateSecretKey(
	ctx context.Context,
	orgId,
	projectId,
	secretName,
	keyName,
	value string,
	expiresAt *string,
) (string, error) {
	reqBody := struct {
		Value     string  `json:"value"`
		ExpiresAt *string `json:"expiresAt,omitempty"`
	}{
		Value:     value,
		ExpiresAt: expiresAt,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to encode request body: %w", err)
	}

	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/secrets/%s/keys/%s",
		url.PathEscape(
			orgId,
		),
		url.PathEscape(projectId),
		url.PathEscape(secretName),
		url.PathEscape(keyName),
	)
	req, err := c.newRequest(ctx, http.MethodPut, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	clients.SetJSONBody(req, bodyBytes)

	resp, err := c.do(req)
	if err != nil {
		return "", fmt.Errorf("secret key update request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if serverMessage != "" {
			return "", fmt.Errorf("%s", serverMessage)
		}
		return "", fmt.Errorf("secret key update failed with status %s", resp.Status)
	}

	return serverMessage, nil
}

func (c *DeploymentClient) GetSecret(
	ctx context.Context,
	orgId,
	projectId,
	secretName string,
) (*SecretInfo, error) {
	secret, err := c.getEncodedSecret(ctx, orgId, projectId, secretName)
	if err != nil {
		return nil, err
	}

	if len(secret.Keys) == 0 && len(secret.Data) > 0 {
		for k := range secret.Data {
			secret.Keys = append(secret.Keys, k)
		}
		sort.Strings(secret.Keys)
	}

	decodeSecretData(secret.Data)

	return secret, nil
}

// SecretKeyValues reads the secret once and returns the stored values of keys, all of them or none.
func (c *DeploymentClient) SecretKeyValues(
	ctx context.Context,
	orgId,
	projectId,
	secretName string,
	keys []string,
) (map[string]string, error) {
	secret, err := c.getEncodedSecret(ctx, orgId, projectId, secretName)
	if err != nil {
		return nil, err
	}
	return storedSecretValues(secret.Data, keys)
}

func storedSecretValues(encoded map[string]string, keys []string) (map[string]string, error) {
	values := make(map[string]string, len(keys))
	for _, key := range keys {
		raw, ok := encoded[key]
		if !ok {
			return nil, fmt.Errorf("key %q not found", key)
		}
		value, ok := decodeSecretValue(raw)
		if !ok {
			return nil, fmt.Errorf(
				"the value of key %q is not text; pass it with --data KEY=VALUE",
				key,
			)
		}
		values[key] = value
	}
	return values, nil
}

func (c *DeploymentClient) getEncodedSecret(
	ctx context.Context,
	orgId,
	projectId,
	secretName string,
) (*SecretInfo, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/secrets/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(secretName),
	)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("secret request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("failed to get secret: server returned %s", resp.Status)
	}

	var raw map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode secret response: %w", err)
	}

	var secret SecretInfo
	if val, ok := raw["secret"]; ok {
		if err := json.Unmarshal(val, &secret); err != nil {
			return nil, fmt.Errorf("failed to decode secret object: %w", err)
		}
	} else {
		rawBytes, _ := json.Marshal(raw)
		if err := json.Unmarshal(rawBytes, &secret); err != nil {
			return nil, fmt.Errorf("failed to decode secret object: %w", err)
		}
	}

	return &secret, nil
}

// decodeSecretData undoes the base64 the API applies to every value. A value that
// is not valid encoded UTF-8 is left as sent rather than replaced with mojibake.
func decodeSecretData(data map[string]string) {
	for key, value := range data {
		if decoded, ok := decodeSecretValue(value); ok {
			data[key] = decoded
		}
	}
}

func decodeSecretValue(value string) (string, bool) {
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil || !utf8.Valid(decoded) {
		return "", false
	}
	return string(decoded), true
}

func (c *DeploymentClient) ListSecrets(
	ctx context.Context,
	orgId,
	projectId string,
) ([]SecretInfo, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/secrets",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
	)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("secrets request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("failed to list secrets: server returned %s", resp.Status)
	}

	var result secretsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode secrets response: %w", err)
	}

	return result.Secrets, nil
}

func (c *DeploymentClient) ListImages(
	ctx context.Context,
	orgId,
	projectId string,
) ([]ImageInfo, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/images",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
	)
	body, err := c.sendJSONRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var result imagesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return result.Images, nil
}

func (c *DeploymentClient) DeleteImage(
	ctx context.Context,
	orgId,
	projectId,
	imageName,
	tag string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/images/%s?%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(imageName),
		url.Values{"tag": {tag}}.Encode(),
	)
	body, err := c.sendJSONRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	return clients.ExtractServerMessage(body), nil
}

// replicasPath addresses a project's replicas regardless of whether they back a service or an MCP.
func replicasPath(orgId, projectId string) string {
	return fmt.Sprintf("/v1/organizations/%s/projects/%s/replicas",
		url.PathEscape(orgId), url.PathEscape(projectId))
}

func replicaListPath(orgId, projectId, resourceName string) string {
	return replicasPath(orgId, projectId) + "?resource=" + url.QueryEscape(resourceName)
}

func (c *DeploymentClient) ListReplicas(
	ctx context.Context,
	orgId, projectId, resourceName string,
) ([]ReplicaInfo, error) {
	path := replicaListPath(orgId, projectId, resourceName)

	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("replicas request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("replicas request failed with status %s", resp.Status)
	}

	var result replicasResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode replicas response: %w", err)
	}

	return result.Replicas, nil
}

func (c *DeploymentClient) DescribeReplica(
	ctx context.Context,
	orgId, projectId, replicaName string,
) (*ReplicaStatus, error) {
	path := replicasPath(orgId, projectId) + "/" + url.PathEscape(replicaName)

	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("describe replica request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("describe replica request failed with status %s", resp.Status)
	}

	var result ReplicaStatus
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode replica status response: %w", err)
	}

	return &result, nil
}

type LogsOptions struct {
	Follow    bool
	Since     string
	StartTime string
	EndTime   string
	Limit     int // entries to request; 0 leaves it to the server default
	Message   string
	Level     string
}

func (o LogsOptions) query() url.Values {
	q := url.Values{}
	if o.Follow {
		q.Set("follow", "true")
	}

	for key, value := range map[string]string{
		"since": o.Since, "start-time": o.StartTime, "end-time": o.EndTime,
		"message": o.Message, "level": o.Level,
	} {
		if value != "" {
			q.Set(key, value)
		}
	}

	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}

	return q
}

// LogsResponse wraps the log body stream together with metadata returned by the server.
type LogsResponse struct {
	Body      io.ReadCloser
	Start     string // effective start timestamp (from X-Log-Start header)
	End       string // effective end timestamp (from X-Log-End header)
	Truncated bool   // true when the server hit the entry limit (X-Log-Truncated header)
	Empty     bool   // true when there are no logs (X-Log-Empty header)
	Limit     int    // the entry limit the server applied (from X-Log-Limit header)
}

func (c *DeploymentClient) GetReplicaLogs(
	ctx context.Context,
	orgId, projectId, replicaName string,
	opts LogsOptions,
) (*LogsResponse, error) {
	path := replicasPath(orgId, projectId) + "/" + url.PathEscape(replicaName) + "/logs"

	return c.fetchLogs(ctx, path, opts)
}

func (c *DeploymentClient) GetServiceLogs(
	ctx context.Context,
	orgId,
	projectId,
	serviceName string,
	opts LogsOptions,
) (*LogsResponse, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/services/%s/logs",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(serviceName),
	)
	return c.fetchLogs(ctx, path, opts)
}

func (c *DeploymentClient) fetchLogs(
	ctx context.Context,
	path string,
	opts LogsOptions,
) (*LogsResponse, error) {
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.URL.RawQuery = opts.query().Encode()

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("logs request failed: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("logs request failed with status %s", resp.Status)
	}

	limit, _ := strconv.Atoi(resp.Header.Get("X-Log-Limit"))
	if limit <= 0 {
		limit = 1000 // server default when the X-Log-Limit header is absent (pre-header operator)
	}
	return &LogsResponse{
		Body:      resp.Body,
		Start:     resp.Header.Get("X-Log-Start"),
		End:       resp.Header.Get("X-Log-End"),
		Truncated: resp.Header.Get("X-Log-Truncated") == "true",
		Empty:     resp.Header.Get("X-Log-Empty") == "true",
		Limit:     limit,
	}, nil
}

// Agents

type RevisionActor struct {
	Type        string `json:"type"`
	ID          string `json:"id,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
}

type RevisionSource struct {
	Type    string `json:"type"`
	Version string `json:"version,omitempty"`
}

type RevisionMeta struct {
	Revision  int             `json:"revision"`
	Updated   string          `json:"updated,omitempty"`
	Status    string          `json:"status"`
	Actor     *RevisionActor  `json:"actor,omitempty"`
	Source    *RevisionSource `json:"source,omitempty"`
	RequestID string          `json:"requestId,omitempty"`
}

type revisionsResponse struct {
	Revisions []RevisionMeta `json:"revisions"`
}

type AgentRevisionResponse struct {
	RevisionMeta
	Id             string           `json:"id"`
	Version        string           `json:"version"`
	Description    string           `json:"description,omitempty"`
	Appearance     *AgentAppearance `json:"appearance,omitempty"`
	AgentConfig    any              `json:"agentConfig"`
	SecretRefs     []SecretRef      `json:"secretRefs,omitempty"`
	Endpoint       *Endpoint        `json:"endpoint,omitempty"`
	Schedule       *Schedule        `json:"schedule,omitempty"`
	Env            []EnvVar         `json:"env,omitempty"`
	StackId        string           `json:"stackId,omitempty"`
	AllowedDomains *[]string        `json:"allowedDomains,omitempty"`
}

type ServiceRevisionResponse struct {
	RevisionMeta
	ServicePort int          `json:"servicePort"`
	Image       ImageSpec    `json:"image"`
	Resources   Resources    `json:"resources"`
	Env         []EnvVar     `json:"env,omitempty"`
	SecretRefs  []SecretRef  `json:"secretRefs,omitempty"`
	Endpoint    *Endpoint    `json:"endpoint,omitempty"`
	Replicas    int          `json:"replicas,omitempty"`
	StackId     string       `json:"stackId,omitempty"`
	Autoscaling *Autoscaling `json:"autoscaling,omitempty"`
	Healthcheck *Healthcheck `json:"healthcheck,omitempty"`
	Schedule    *Schedule    `json:"schedule,omitempty"`
}

type CreateAgentBody struct {
	Id          string      `json:"id"`
	Version     string      `json:"version"`
	AgentConfig any         `json:"agentConfig"`
	SecretRefs  []SecretRef `json:"secretRefs,omitempty"`
	Endpoint    bool        `json:"endpoint,omitempty"`
	Schedule    *Schedule   `json:"schedule,omitempty"`
	Env         []EnvVar    `json:"env,omitempty"`
	StackId     string      `json:"stackId,omitempty"`
	// Domains the agent can connect to; omitted keeps the stored list on PUT.
	AllowedDomains *[]string `json:"allowedDomains,omitempty"`
}

type AgentOutput struct {
	Name      string `json:"name"`
	ProjectId string `json:"projectId"`
	Revision  *int   `json:"revision,omitempty"` // nil for a draft
	Status    string `json:"status"`
	Updated   string `json:"updated,omitempty"`
}

type DescribeAgentResponse struct {
	Name        string           `json:"name"`
	ProjectId   string           `json:"projectId"`
	Revision    *int             `json:"revision,omitempty"` // nil for a draft
	Status      string           `json:"status"`
	Message     string           `json:"message,omitempty"`
	Updated     string           `json:"updated,omitempty"`
	Id          string           `json:"id"`
	Version     string           `json:"version"`
	Description string           `json:"description,omitempty"`
	Appearance  *AgentAppearance `json:"appearance,omitempty"`
	AgentConfig any              `json:"agentConfig"`
	SecretRefs  []SecretRef      `json:"secretRefs,omitempty"`
	Endpoint    *Endpoint        `json:"endpoint,omitempty"`
	Schedule    *Schedule        `json:"schedule,omitempty"`
	Env         []EnvVar         `json:"env,omitempty"`
	StackId     string           `json:"stackId,omitempty"`
	// The agent's own allowed domains; nil when it uses the environment default.
	AllowedDomains *[]string `json:"allowedDomains,omitempty"`
}

// AgentAppearance is the agent's avatar: icon and colour keys from the platform palette.
type AgentAppearance struct {
	Icon  string `json:"icon"`
	Color string `json:"color"`
}

type agentsResponse struct {
	Agents []AgentOutput `json:"agents"`
}

// agentValidationEnvelope is the error envelope for 422 responses.
type agentValidationEnvelope struct {
	Message string          `json:"message"`
	Detail  json.RawMessage `json:"detail"`
}

type structValidationField struct {
	Loc []any  `json:"loc"`
	Msg string `json:"msg"`
}

type refValidationDetail struct {
	Detail string               `json:"detail"`
	Errors []refValidationError `json:"errors"`
}

type refValidationError struct {
	Path              string  `json:"path"`
	Id                string  `json:"id"`
	Version           int     `json:"version"`
	ExpectedType      *string `json:"expected_type"`
	Reason            string  `json:"reason"`
	ActualType        string  `json:"actual_type,omitempty"`
	AvailableVersions []int   `json:"available_versions,omitempty"`
	Message           string  `json:"message"`
}

// fmtAgentValErr parses a 422 response into a human-readable error message.
func fmtAgentValErr(body []byte) string {
	var envelope agentValidationEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil || len(envelope.Detail) == 0 {
		return clients.ExtractServerMessage(body)
	}

	var inner any
	if err := json.Unmarshal(envelope.Detail, &inner); err != nil {
		return clients.ExtractServerMessage(body)
	}

	switch v := inner.(type) {
	case string:
		msg, reason := strings.TrimSpace(envelope.Message), strings.TrimSpace(v)
		if msg == "" || reason == "" {
			return clients.ExtractServerMessage(body)
		}
		return msg + ": " + reason

	case []any:
		var fields []structValidationField
		if err := json.Unmarshal(envelope.Detail, &fields); err != nil {
			return clients.ExtractServerMessage(body)
		}
		return formatStructErrors(fields)

	case map[string]any:
		var ref refValidationDetail
		if err := json.Unmarshal(envelope.Detail, &ref); err != nil {
			return clients.ExtractServerMessage(body)
		}
		return formatRefErrors(ref)

	default:
		return clients.ExtractServerMessage(body)
	}
}

func formatStructErrors(fields []structValidationField) string {
	var b strings.Builder
	b.WriteString("Agent configuration validation failed:")
	for _, f := range fields {
		b.WriteString("\n  - ")
		b.WriteString(f.formatPath())
		b.WriteString(": ")
		b.WriteString(f.Msg)
	}
	return b.String()
}

func (f structValidationField) formatPath() string {
	parts := make([]string, len(f.Loc))
	for i, loc := range f.Loc {
		parts[i] = fmt.Sprintf("%v", loc)
	}
	return strings.Join(parts, ".")
}

func formatRefErrors(ref refValidationDetail) string {
	var b strings.Builder
	b.WriteString(ref.Detail)
	for _, e := range ref.Errors {
		b.WriteString("\n  - ")
		b.WriteString(e.Path)
		b.WriteString(": ")
		b.WriteString(e.formatMessage())
	}
	return b.String()
}

func (e refValidationError) formatMessage() string {
	if e.Message != "" {
		return e.Message
	}
	switch e.Reason {
	case "version_not_found":
		versions := make([]string, len(e.AvailableVersions))
		for i, v := range e.AvailableVersions {
			versions[i] = fmt.Sprintf("%d", v)
		}
		return fmt.Sprintf(
			"%q version %d not found (available: %s)",
			e.Id, e.Version, strings.Join(versions, ", "),
		)
	case "not_found":
		return fmt.Sprintf("%q version %d not found", e.Id, e.Version)
	case "wrong_type":
		return fmt.Sprintf("%q is type %q, expected %q", e.Id, e.ActualType, *e.ExpectedType)
	case "priority_unresolved":
		return fmt.Sprintf("%q version %d: priority reference not in manifest", e.Id, e.Version)
	default:
		return fmt.Sprintf("%q: %s", e.Id, e.Reason)
	}
}

func (c *DeploymentClient) CreateAgent(
	ctx context.Context,
	orgId,
	projectId string,
	agentName string,
	req CreateAgentBody,
) (message, warning string, err error) {
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return "", "", fmt.Errorf("failed to encode request body: %w", err)
	}

	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/agents/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(agentName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", "", fmt.Errorf("failed to create request: %w", err)
	}

	clients.SetJSONBody(reqHTTP, bodyBytes)

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", "", fmt.Errorf("agent creation request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode == http.StatusUnprocessableEntity {
		return "", "", fmt.Errorf("%s", fmtAgentValErr(respBody))
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if serverMessage != "" {
			return "", "", fmt.Errorf("%s", serverMessage)
		}
		return "", "", fmt.Errorf("agent creation failed with status %s", resp.Status)
	}

	return serverMessage, decodeWarning(respBody), nil
}

// PutAgent PUTs the full agent spec; the server resets omitted fields and reports whether anything changed.
func (c *DeploymentClient) PutAgent(
	ctx context.Context,
	orgId,
	projectId string,
	agentName string,
	body CreateAgentBody,
) (changed bool, warning string, err error) {
	path := agentPath(orgId, projectId, agentName)
	respBody, err := c.sendAgentUpdate(ctx, http.MethodPut, path, body)
	if err != nil {
		return false, "", err
	}
	return decodeChanged(respBody), decodeWarning(respBody), nil
}

// PlanAgent asks what PutAgent would do without applying it.
func (c *DeploymentClient) PlanAgent(
	ctx context.Context,
	orgId,
	projectId string,
	agentName string,
	body CreateAgentBody,
) (*Plan[DescribeAgentResponse], error) {
	path := dryRunPath(agentPath(orgId, projectId, agentName))
	respBody, err := c.sendAgentUpdate(ctx, http.MethodPut, path, body)
	if err != nil {
		return nil, err
	}
	return decodePlan[DescribeAgentResponse](respBody)
}

// PatchAgent PATCHes a partial update; only present fields are applied.
func (c *DeploymentClient) PatchAgent(
	ctx context.Context,
	orgId,
	projectId string,
	agentName string,
	patch UpdatePatch,
) (message, warning string, err error) {
	path := agentPath(orgId, projectId, agentName)
	respBody, err := c.sendAgentUpdate(ctx, http.MethodPatch, path, patch)
	if err != nil {
		return "", "", err
	}
	return clients.ExtractServerMessage(respBody), decodeWarning(respBody), nil
}

func agentPath(orgId, projectId, agentName string) string {
	return fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/agents/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(agentName),
	)
}

func (c *DeploymentClient) sendAgentUpdate(
	ctx context.Context,
	method, path string,
	body any,
) ([]byte, error) {
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to encode request body: %w", err)
	}

	reqHTTP, err := c.newRequest(ctx, method, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	clients.SetJSONBody(reqHTTP, bodyBytes)

	resp, err := c.do(reqHTTP)
	if err != nil {
		return nil, fmt.Errorf("agent update request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode == http.StatusUnprocessableEntity {
		return nil, fmt.Errorf("%s", fmtAgentValErr(respBody))
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if msg := clients.ExtractServerMessage(respBody); msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("agent update failed with status %s", resp.Status)
	}

	return respBody, nil
}

func (c *DeploymentClient) DeleteAgent(
	ctx context.Context,
	orgId,
	projectId string,
	agentName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/agents/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(agentName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodDelete, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("agent deletion request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if serverMessage != "" {
			return "", fmt.Errorf("%s", serverMessage)
		}
		return "", fmt.Errorf("agent deletion failed with status %s", resp.Status)
	}

	return serverMessage, nil
}

func (c *DeploymentClient) ListAgents(
	ctx context.Context,
	orgId,
	projectId string,
	stackId string,
) ([]AgentOutput, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/agents",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
	)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if stackId != "" {
		q := req.URL.Query()
		q.Set("stackId", stackId)
		req.URL.RawQuery = q.Encode()
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("agent list request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("agent listing failed with status %s", resp.Status)
	}

	var result agentsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode agents response: %w", err)
	}

	return result.Agents, nil
}

// NotFoundError is a 404 from the operator; it reads as the server's message.
type NotFoundError struct{ error }

func (c *DeploymentClient) DescribeAgent(
	ctx context.Context,
	orgId,
	projectId,
	agentName string,
) (*DescribeAgentResponse, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/agents/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(agentName),
	)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("agent describe request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		err = fmt.Errorf("agent describe failed with status %s", resp.Status)
		if msg := clients.ExtractServerMessage(respBody); msg != "" {
			err = errors.New(msg)
		}
		if resp.StatusCode == http.StatusNotFound {
			err = NotFoundError{err}
		}
		return nil, err
	}

	var result DescribeAgentResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode agent response: %w", err)
	}

	return &result, nil
}

func (c *DeploymentClient) RestartAgent(
	ctx context.Context,
	orgId,
	projectId string,
	agentName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/agents/%s/restart",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(agentName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("agent restart request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return serverMessage, nil
	}

	if serverMessage != "" {
		return "", fmt.Errorf("%s", serverMessage)
	}
	return "", fmt.Errorf("agent restart failed with status %s", resp.Status)
}

func (c *DeploymentClient) DeactivateAgent(
	ctx context.Context,
	orgId,
	projectId string,
	agentName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/agents/%s/deactivate",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(agentName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("agent deactivate request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return serverMessage, nil
	}

	if serverMessage != "" {
		return "", fmt.Errorf("%s", serverMessage)
	}
	return "", fmt.Errorf("agent deactivate failed with status %s", resp.Status)
}

func (c *DeploymentClient) ActivateAgent(
	ctx context.Context,
	orgId,
	projectId string,
	agentName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/agents/%s/activate",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(agentName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("agent activate request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return serverMessage, nil
	}

	if serverMessage != "" {
		return "", fmt.Errorf("%s", serverMessage)
	}
	return "", fmt.Errorf("agent activate failed with status %s", resp.Status)
}

func (c *DeploymentClient) GetAgentLogs(
	ctx context.Context,
	orgId,
	projectId,
	agentName string,
	opts LogsOptions,
) (*LogsResponse, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/agents/%s/logs",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(agentName),
	)
	return c.fetchLogs(ctx, path, opts)
}

// GetAgentLogSummary returns the server's per-level log counts for the same window and filters.
func (c *DeploymentClient) GetAgentLogSummary(
	ctx context.Context, orgId, projectId, agentName string, opts LogsOptions,
) ([]byte, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/agents/%s/logs/summary?%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(agentName),
		opts.query().Encode(),
	)
	return c.sendJSONRequest(ctx, http.MethodGet, path, nil)
}

type catalogAgentsResponse struct {
	Agents []CatalogAgent `json:"agents"`
}

type CatalogAgent struct {
	Id string `json:"id"`
}

type catalogVersionsResponse struct {
	Versions []string `json:"versions"`
}

func (c *DeploymentClient) ListCatalogAgents(
	ctx context.Context,
) ([]CatalogAgent, error) {
	var result catalogAgentsResponse
	if err := c.getCatalog(ctx, "/v1/catalog/agents", &result); err != nil {
		return nil, err
	}
	return result.Agents, nil
}

func (c *DeploymentClient) ListCatalogAgentVersions(
	ctx context.Context,
	agentId string,
) ([]string, error) {
	var result catalogVersionsResponse
	path := fmt.Sprintf("/v1/catalog/agents/%s", url.PathEscape(agentId))
	if err := c.getCatalog(ctx, path, &result); err != nil {
		return nil, err
	}
	return result.Versions, nil
}

// getCatalog performs an unscoped catalog GET and decodes the response into out.
func (c *DeploymentClient) getCatalog(ctx context.Context, path string, out any) error {
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("catalog request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read error response: %w", err)
		}
		if msg := clients.ExtractServerMessage(respBody); msg != "" {
			return fmt.Errorf("%s", msg)
		}
		return fmt.Errorf("catalog request failed with status %s", resp.Status)
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("failed to decode catalog response: %w", err)
	}
	return nil
}

func (c *DeploymentClient) ListAgentRevisions(
	ctx context.Context,
	orgId, projectId, agentName string,
) ([]RevisionMeta, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/agents/%s/revisions",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(agentName),
	)
	return c.fetchRevisions(ctx, path, "agent revisions")
}

func (c *DeploymentClient) DescribeAgentRevision(
	ctx context.Context,
	orgId, projectId, agentName string,
	revision int,
) (*AgentRevisionResponse, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/agents/%s/revisions/%d",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(agentName),
		revision,
	)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("agent revision request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("agent revision request failed with status %s", resp.Status)
	}

	var result AgentRevisionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode agent revision response: %w", err)
	}

	return &result, nil
}

func (c *DeploymentClient) ListServiceRevisions(
	ctx context.Context,
	orgId, projectId, serviceName string,
) ([]RevisionMeta, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/services/%s/revisions",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(serviceName),
	)
	return c.fetchRevisions(ctx, path, "service revisions")
}

func (c *DeploymentClient) DescribeServiceRevision(
	ctx context.Context,
	orgId, projectId, serviceName string,
	revision int,
) (*ServiceRevisionResponse, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/services/%s/revisions/%d",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(serviceName),
		revision,
	)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("service revision request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("service revision request failed with status %s", resp.Status)
	}

	var result ServiceRevisionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode service revision response: %w", err)
	}

	return &result, nil
}

// namedHost identifies which configured host rejected authentication.
func (c *DeploymentClient) namedHost(status int, msg string) string {
	if status != http.StatusUnauthorized && status != http.StatusForbidden {
		return msg
	}
	return fmt.Sprintf("%s (from %s)", msg, c.hostname)
}

func (c *DeploymentClient) fetchRevisions(
	ctx context.Context,
	path, label string,
) ([]RevisionMeta, error) {
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("%s request failed: %w", label, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", c.namedHost(resp.StatusCode, msg))
		}
		return nil, fmt.Errorf("%s request failed with status %s", label, resp.Status)
	}

	var result revisionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode %s response: %w", label, err)
	}

	return result.Revisions, nil
}

// Databases

type databasesResponse struct {
	Databases []DatabaseOutput `json:"databases"`
}

type backupsResponse struct {
	Backups []BackupOutput `json:"backups"`
}

type DatabaseOutput struct {
	Name     string `json:"name"`
	Revision int    `json:"revision"`
	Updated  string `json:"updated,omitempty"`
	Status   string `json:"status"`
}

type DatabaseStorageConfig struct {
	Size string `json:"size"`
}

type DatabaseBackupConfig struct {
	Schedule        string `json:"schedule"`
	RetentionPolicy string `json:"retentionPolicy"`
}

type DatabaseBackupStatus struct {
	Enabled bool `json:"enabled"`
	DatabaseBackupConfig
}

type CreateDatabaseBody struct {
	Instances       int                   `json:"instances"`
	PostgresVersion string                `json:"postgresVersion,omitempty"`
	Resources       Resources             `json:"resources"`
	MaxConnections  *int                  `json:"maxConnections,omitempty"`
	Storage         DatabaseStorageConfig `json:"storage"`
	Extensions      []string              `json:"extensions,omitempty"`
	Backup          *DatabaseBackupConfig `json:"backup,omitempty"`
	StackId         string                `json:"stackId,omitempty"`
}

type RestoreDatabaseBody struct {
	CreateDatabaseBody
	SourceDatabase string `json:"sourceDatabase"`
	TargetTime     string `json:"targetTime,omitempty"`
}

type DescribeDatabaseResponse struct {
	Name              string                `json:"name"`
	Revision          int                   `json:"revision"`
	Updated           string                `json:"updated,omitempty"`
	Replicas          int                   `json:"replicas"`
	HighAvailability  bool                  `json:"highAvailability"`
	PostgresVersion   string                `json:"postgresVersion"`
	Resources         Resources             `json:"resources"`
	MaxConnections    *int                  `json:"maxConnections,omitempty"`
	Storage           DatabaseStorageConfig `json:"storage"`
	Extensions        []string              `json:"extensions,omitempty"`
	Backup            DatabaseBackupStatus  `json:"backup"`
	StackId           string                `json:"stackId,omitempty"`
	CredentialsSecret string                `json:"credentialsSecret"`
	Status            string                `json:"status"`
	Message           string                `json:"message,omitempty"`
}

type BackupOutput struct {
	Name      string `json:"name"`
	Phase     string `json:"phase"`
	StartedAt string `json:"startedAt,omitempty"`
	StoppedAt string `json:"stoppedAt,omitempty"`
	Error     string `json:"error,omitempty"`
}

func (c *DeploymentClient) CreateDatabase(
	ctx context.Context,
	orgId,
	projectId,
	databaseName string,
	req CreateDatabaseBody,
) (string, error) {
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to encode request body: %w", err)
	}

	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/databases/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(databaseName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	clients.SetJSONBody(reqHTTP, bodyBytes)

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("database creation request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if serverMessage != "" {
			return "", fmt.Errorf("%s", serverMessage)
		}
		return "", fmt.Errorf("database creation failed with status %s", resp.Status)
	}

	return serverMessage, nil
}

// PutDatabase PUTs the full database spec; the server resets omitted fields and reports whether anything changed.
func (c *DeploymentClient) PutDatabase(
	ctx context.Context,
	orgId,
	projectId string,
	databaseName string,
	body CreateDatabaseBody,
) (bool, error) {
	path := databasePath(orgId, projectId, databaseName)
	respBody, err := c.sendJSONRequest(ctx, http.MethodPut, path, body)
	if err != nil {
		return false, err
	}
	return decodeChanged(respBody), nil
}

// PlanDatabase asks what PutDatabase would do without applying it.
func (c *DeploymentClient) PlanDatabase(
	ctx context.Context,
	orgId,
	projectId string,
	databaseName string,
	body CreateDatabaseBody,
) (*Plan[DescribeDatabaseResponse], error) {
	path := dryRunPath(databasePath(orgId, projectId, databaseName))
	respBody, err := c.sendJSONRequest(ctx, http.MethodPut, path, body)
	if err != nil {
		return nil, err
	}
	return decodePlan[DescribeDatabaseResponse](respBody)
}

func (c *DeploymentClient) PatchDatabase(
	ctx context.Context,
	orgId,
	projectId string,
	databaseName string,
	patch UpdatePatch,
) (string, error) {
	path := databasePath(orgId, projectId, databaseName)
	respBody, err := c.sendJSONRequest(ctx, http.MethodPatch, path, patch)
	if err != nil {
		return "", err
	}
	return clients.ExtractServerMessage(respBody), nil
}

func databasePath(orgId, projectId, databaseName string) string {
	return fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/databases/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(databaseName),
	)
}

func (c *DeploymentClient) DeleteDatabase(
	ctx context.Context,
	orgId,
	projectId,
	databaseName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/databases/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(databaseName),
	)
	req, err := c.newRequest(ctx, http.MethodDelete, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return "", fmt.Errorf("database deletion request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if serverMessage != "" {
			return "", fmt.Errorf("%s", serverMessage)
		}
		return "", fmt.Errorf("database deletion failed with status %s", resp.Status)
	}

	return serverMessage, nil
}

func (c *DeploymentClient) DeactivateDatabase(
	ctx context.Context,
	orgId,
	projectId string,
	databaseName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/databases/%s/deactivate",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(databaseName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("database deactivate request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return serverMessage, nil
	}

	if serverMessage != "" {
		return "", fmt.Errorf("%s", serverMessage)
	}
	return "", fmt.Errorf("database deactivate failed with status %s", resp.Status)
}

func (c *DeploymentClient) ActivateDatabase(
	ctx context.Context,
	orgId,
	projectId string,
	databaseName string,
) (string, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/databases/%s/activate",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(databaseName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("database activate request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return serverMessage, nil
	}

	if serverMessage != "" {
		return "", fmt.Errorf("%s", serverMessage)
	}
	return "", fmt.Errorf("database activate failed with status %s", resp.Status)
}

func (c *DeploymentClient) ListDatabases(
	ctx context.Context,
	orgId,
	projectId string,
	stackId string,
) ([]DatabaseOutput, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/databases",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
	)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if stackId != "" {
		q := req.URL.Query()
		q.Set("stackId", stackId)
		req.URL.RawQuery = q.Encode()
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("database list request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("failed to list databases: server returned %s", resp.Status)
	}

	var result databasesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode databases response: %w", err)
	}

	return result.Databases, nil
}

func (c *DeploymentClient) DescribeDatabase(
	ctx context.Context,
	orgId,
	projectId,
	databaseName string,
) (*DescribeDatabaseResponse, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/databases/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(databaseName),
	)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("describe database request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("failed to describe database: server returned %s", resp.Status)
	}

	var result DescribeDatabaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode database response: %w", err)
	}

	return &result, nil
}

func (c *DeploymentClient) GetDatabaseLogs(
	ctx context.Context,
	orgId,
	projectId,
	databaseName string,
	opts LogsOptions,
) (*LogsResponse, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/databases/%s/logs",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(databaseName),
	)
	return c.fetchLogs(ctx, path, opts)
}

func (c *DeploymentClient) TriggerDatabaseBackup(
	ctx context.Context,
	orgId,
	projectId,
	databaseName string,
) (*BackupOutput, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/databases/%s/backups",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(databaseName),
	)
	req, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("trigger backup request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("trigger backup failed with status %s", resp.Status)
	}

	var result BackupOutput
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode backup response: %w", err)
	}

	return &result, nil
}

func (c *DeploymentClient) ListDatabaseBackups(
	ctx context.Context,
	orgId,
	projectId,
	databaseName string,
) ([]BackupOutput, error) {
	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/databases/%s/backups",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(databaseName),
	)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("list backups request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error response: %w", err)
		}
		msg := clients.ExtractServerMessage(respBody)
		if msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("failed to list backups: server returned %s", resp.Status)
	}

	var result backupsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode backups response: %w", err)
	}

	return result.Backups, nil
}

func databaseBackupPath(orgId, projectId, databaseName, backupName string) string {
	return fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/databases/%s/backups/%s",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(databaseName),
		url.PathEscape(backupName),
	)
}

func (c *DeploymentClient) DeleteDatabaseBackup(
	ctx context.Context,
	orgId, projectId, databaseName, backupName string,
) (string, error) {
	path := databaseBackupPath(orgId, projectId, databaseName, backupName)
	data, err := c.sendJSONRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	return clients.ExtractServerMessage(data), nil
}

func (c *DeploymentClient) RestoreDatabase(
	ctx context.Context,
	orgId,
	projectId,
	databaseName string,
	req RestoreDatabaseBody,
) (string, error) {
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to encode request body: %w", err)
	}

	path := fmt.Sprintf(
		"/v1/organizations/%s/projects/%s/databases/%s/restore",
		url.PathEscape(orgId),
		url.PathEscape(projectId),
		url.PathEscape(databaseName),
	)
	reqHTTP, err := c.newRequest(ctx, http.MethodPost, path)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	clients.SetJSONBody(reqHTTP, bodyBytes)

	resp, err := c.do(reqHTTP)
	if err != nil {
		return "", fmt.Errorf("database restore request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	serverMessage := clients.ExtractServerMessage(respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if serverMessage != "" {
			return "", fmt.Errorf("%s", serverMessage)
		}
		return "", fmt.Errorf("database restore failed with status %s", resp.Status)
	}

	return serverMessage, nil
}
