package files

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/utils"
)

// IntegrationConfigs is written even when empty, since the key says the file manages integrations.
type IntegrationConfigs map[string]IntegrationConfig

// IsZero tells yaml's omitempty and json's omitzero to leave out only a nil map.
func (c IntegrationConfigs) IsZero() bool { return c == nil }

// IntegrationConfig never holds credentials; 'iai integrations connect' takes them.
type IntegrationConfig struct {
	Agent       string         `yaml:"agent"                 json:"agent"`
	CatalogID   string         `yaml:"catalogId"             json:"catalogId"`
	Kind        string         `yaml:"kind,omitempty"        json:"kind,omitempty"`
	Settings    map[string]any `yaml:"settings,omitempty"    json:"settings,omitempty"`
	RoutineID   string         `yaml:"routineId,omitempty"   json:"routineId,omitempty"`
	RunMetadata map[string]any `yaml:"runMetadata,omitempty" json:"runMetadata,omitempty"`
	RunsPerHour *int           `yaml:"runsPerHour,omitempty" json:"runsPerHour,omitempty"`
	PassFiles   *bool          `yaml:"passFiles,omitempty"   json:"passFiles,omitempty"`
	Active      *bool          `yaml:"active,omitempty"      json:"active,omitempty"`
	// Read only to refuse it: yaml would drop an unknown key without a word.
	Credentials any `yaml:"credentials,omitempty" json:"-"`
}

func validateIntegration(name string, cfg IntegrationConfig, agents map[string]AgentConfig) error {
	switch {
	case cfg.Credentials != nil:
		return fmt.Errorf(
			"integration %q: credentials do not go in a stack file; give them to 'iai integrations connect %s'",
			name,
			name,
		)
	case cfg.CatalogID == "":
		return fmt.Errorf("integration %q: catalogId is required", name)
	case cfg.Agent == "":
		return fmt.Errorf("integration %q: agent is required", name)
	}
	// An integration belongs to the stack of its agent.
	if _, ok := agents[cfg.Agent]; !ok {
		return fmt.Errorf(
			"integration %q: agent %q is not one of this file's agents", name, cfg.Agent,
		)
	}
	return nil
}

func (c IntegrationConfig) ToCreateRequest(name string) platform.IntegrationCreateRequest {
	return platform.IntegrationCreateRequest{
		Name:        name,
		CatalogID:   c.CatalogID,
		Agent:       c.Agent,
		Kind:        c.Kind,
		RoutineID:   c.RoutineID,
		Settings:    c.Settings,
		RunMetadata: c.RunMetadata,
		RunsPerHour: c.RunsPerHour,
		PassFiles:   c.PassFiles,
	}
}

func IntegrationConfigFromPlatform(n platform.Integration) IntegrationConfig {
	return IntegrationConfig{
		Agent:       n.Agent,
		CatalogID:   n.CatalogID,
		Kind:        n.Kind,
		Settings:    setValues(n.Settings),
		RoutineID:   utils.OrZero(n.RoutineID),
		RunMetadata: setValues(n.RunMetadata),
		RunsPerHour: n.RunsPerHour,
		PassFiles:   utils.ToPtr(n.PassFiles),
		Active:      utils.ToPtr(n.Status == platform.IntegrationActive),
	}
}

// setValues leaves out nulls and turns whole numbers back into integers, which YAML would write as 1e+12.
func setValues(values map[string]any) map[string]any {
	out := make(map[string]any, len(values))
	for name, value := range values {
		if value != nil {
			out[name] = wholeNumbers(value)
		}
	}
	return out
}

func wholeNumbers(value any) any {
	switch v := value.(type) {
	case float64:
		if v == math.Trunc(v) && math.Abs(v) < 1<<53 {
			return int64(v)
		}
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = wholeNumbers(item)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(v))
		for name, item := range v {
			out[name] = wholeNumbers(item)
		}
		return out
	}
	return value
}

// StackAgentNames lists the agents whose integrations belong to the stack: the live ones and the config's.
func StackAgentNames(
	ctx context.Context,
	deployClient *deployment.DeploymentClient,
	orgId, projectId, stackId string,
	local map[string]AgentConfig,
) (map[string]bool, error) {
	live, err := deployClient.ListAgents(ctx, orgId, projectId, stackId)
	if err != nil {
		return nil, fmt.Errorf("failed to list agents: %w", err)
	}
	names := make(map[string]bool, len(live)+len(local))
	for _, agent := range live {
		names[agent.Name] = true
	}
	for name := range local {
		names[name] = true
	}
	return names, nil
}

// StackIntegrations keeps the integrations of a stack's agents, by name.
func StackIntegrations(
	integrations []platform.Integration, agents map[string]bool,
) map[string]platform.Integration {
	byName := make(map[string]platform.Integration)
	for _, n := range integrations {
		if agents[n.Agent] {
			byName[n.Name] = n
		}
	}
	return byName
}

// AddLiveIntegrations exports the integrations of the config's agents; false means this environment has none to offer.
func AddLiveIntegrations(
	ctx context.Context,
	apiClient *platform.APIClient,
	orgId, projectId string,
	cfg *StackConfig,
) (bool, error) {
	integrations, _, err := apiClient.ListIntegrations(ctx, orgId, projectId)
	var unavailable *platform.IntegrationsUnavailableError
	if errors.As(err, &unavailable) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to list integrations: %w", err)
	}
	agents := make(map[string]bool, len(cfg.Agents))
	for name := range cfg.Agents {
		agents[name] = true
	}
	cfg.Integrations = make(IntegrationConfigs)
	for name, n := range StackIntegrations(integrations, agents) {
		cfg.Integrations[name] = IntegrationConfigFromPlatform(n)
	}
	return true, nil
}
