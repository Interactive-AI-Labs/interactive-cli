package sync

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/files"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/utils"
)

// CheckIntegrations refuses what a sync could not apply, before it changes any other resource.
func CheckIntegrations(
	ctx context.Context,
	apiClient *platform.APIClient,
	orgId, projectId string,
	agents map[string]bool,
	desired map[string]files.IntegrationConfig,
) error {
	_, err := loadIntegrations(ctx, apiClient, orgId, projectId, agents, desired)
	return err
}

// loadIntegrations returns the stack's live integrations after refusing what a sync could not apply.
func loadIntegrations(
	ctx context.Context,
	apiClient *platform.APIClient,
	orgId, projectId string,
	agents map[string]bool,
	desired map[string]files.IntegrationConfig,
) (map[string]platform.Integration, error) {
	integrations, _, err := apiClient.ListIntegrations(ctx, orgId, projectId)
	// An export from elsewhere has the key; with nothing under it there is nothing to refuse.
	var unavailable *platform.IntegrationsUnavailableError
	if len(desired) == 0 && errors.As(err, &unavailable) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to list integrations: %w", err)
	}
	var catalog []platform.IntegrationCatalogEntry
	if len(desired) > 0 {
		if catalog, _, err = apiClient.ListIntegrationCatalog(ctx, orgId, projectId); err != nil {
			return nil, err
		}
	}
	if err := checkIntegrations(integrations, catalog, agents, desired); err != nil {
		return nil, err
	}
	return files.StackIntegrations(integrations, agents), nil
}

func checkIntegrations(
	live []platform.Integration,
	catalog []platform.IntegrationCatalogEntry,
	agents map[string]bool,
	desired map[string]files.IntegrationConfig,
) error {
	exists := make(map[string]bool, len(live))
	for _, n := range live {
		exists[n.Name] = true
	}
	for _, name := range slices.Sorted(maps.Keys(desired)) {
		entry, err := platform.FindIntegrationCatalogEntry(catalog, desired[name].CatalogID)
		if err == nil && !exists[name] {
			err = entry.CheckAvailable()
		}
		if err == nil {
			err = inputs.CheckIntegrationSettings(entry, desired[name].Settings)
		}
		if err != nil {
			return fmt.Errorf("integration %q: %w", name, err)
		}
	}
	var taken []string
	for _, n := range live {
		if _, claimed := desired[n.Name]; claimed && !agents[n.Agent] {
			taken = append(taken, n.Name)
		}
	}
	if len(taken) > 0 {
		sort.Strings(taken)
		return fmt.Errorf(
			"integrations %s exist in the project for agents outside this stack; "+
				"delete them with 'iai integrations delete', or rename them in the config",
			strings.Join(taken, ", "),
		)
	}
	return nil
}

// Integrations creates and updates the stack's integrations and turns on the connected ones; agents are the stack's before and after the sync.
func Integrations(
	ctx context.Context,
	warnW io.Writer,
	apiClient *platform.APIClient,
	orgId, projectId string,
	agents map[string]bool,
	desired map[string]files.IntegrationConfig,
	opts Options,
) (*Result, error) {
	live, err := loadIntegrations(ctx, apiClient, orgId, projectId, agents, desired)
	if err != nil {
		return nil, err
	}
	result, err := syncResources(
		warnW,
		live,
		desired,
		opts,
		resourceOps[platform.Integration, files.IntegrationConfig]{
			resource:  "integration",
			allowFlag: "integrations",
			create: func(name string, cfg files.IntegrationConfig) error {
				_, _, err := apiClient.CreateIntegration(
					ctx, orgId, projectId, cfg.ToCreateRequest(name),
				)
				return err
			},
			update: func(name string, cfg files.IntegrationConfig) (bool, error) {
				patch, err := integrationPatch(live[name], cfg)
				if err != nil {
					return false, err
				}
				if len(patch) > 0 {
					if _, _, err := apiClient.UpdateIntegration(
						ctx, orgId, projectId, name, patch,
					); err != nil {
						return false, err
					}
				}
				if !switchesIntegration(live[name], cfg) {
					return len(patch) > 0, nil
				}
				if *cfg.Active {
					_, err = apiClient.ActivateIntegration(ctx, orgId, projectId, name)
				} else {
					_, err = apiClient.DeactivateIntegration(ctx, orgId, projectId, name)
				}
				return err == nil, err
			},
			delete: func(name string) error {
				return apiClient.DeleteIntegration(ctx, orgId, projectId, name)
			},
		},
	)
	result.NeedConnect = integrationsToConnect(live, desired)
	return result, err
}

// integrationPatch holds what differs from live. What the config leaves out keeps its value, since the platform fills in defaults.
func integrationPatch(
	live platform.Integration, cfg files.IntegrationConfig,
) (platform.IntegrationUpdateRequest, error) {
	fixed := func(field string) error {
		return fmt.Errorf(
			"its %s cannot change; omit it from the config, sync with --allow-delete integrations, then add it back",
			field,
		)
	}
	patch := platform.IntegrationUpdateRequest{}
	switch {
	case cfg.CatalogID != live.CatalogID:
		return nil, fixed("catalogId")
	case cfg.Kind != "" && cfg.Kind != live.Kind:
		return nil, fixed("kind")
	case cfg.Agent != live.Agent && live.Status != platform.IntegrationDraft:
		return nil, fixed("agent")
	case cfg.Agent != live.Agent:
		patch["agent"] = cfg.Agent
	}
	settings := map[string]any{}
	for name, value := range cfg.Settings {
		if !sameJSON(value, live.Settings[name]) {
			settings[name] = value
		}
	}
	if len(settings) > 0 {
		patch["settings"] = settings
	}
	if cfg.RoutineID != "" && cfg.RoutineID != utils.OrZero(live.RoutineID) {
		patch["routine_id"] = cfg.RoutineID
	}
	if cfg.RunMetadata != nil && len(cfg.RunMetadata)+len(live.RunMetadata) > 0 &&
		!sameJSON(cfg.RunMetadata, live.RunMetadata) {
		patch["run_metadata"] = cfg.RunMetadata
	}
	if cfg.RunsPerHour != nil && !sameJSON(cfg.RunsPerHour, live.RunsPerHour) {
		patch["runs_per_hour"] = cfg.RunsPerHour
	}
	if cfg.PassFiles != nil && *cfg.PassFiles != live.PassFiles {
		patch["pass_files"] = *cfg.PassFiles
	}
	return patch, nil
}

// sameJSON compares a value read from YAML with one read from JSON, whose numbers differ in type.
func sameJSON(a, b any) bool {
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	return errX == nil && errY == nil && string(x) == string(y)
}

// switchesIntegration reports whether to turn it on or off; one that is not connected stays as it is.
func switchesIntegration(live platform.Integration, cfg files.IntegrationConfig) bool {
	return cfg.Active != nil && !live.NeedsConnect() &&
		*cfg.Active != (live.Status == platform.IntegrationActive)
}

func integrationsToConnect(
	live map[string]platform.Integration, desired map[string]files.IntegrationConfig,
) []string {
	var names []string
	for _, name := range slices.Sorted(maps.Keys(desired)) {
		if n, exists := live[name]; !exists || n.NeedsConnect() {
			names = append(names, name)
		}
	}
	return names
}

// planIntegration predicts the config after a sync, and whether the sync changes anything.
func planIntegration(
	live platform.Integration, cfg files.IntegrationConfig,
) (files.IntegrationConfig, bool, error) {
	patch, err := integrationPatch(live, cfg)
	if err != nil {
		return files.IntegrationConfig{}, false, err
	}
	planned := files.IntegrationConfigFromPlatform(live)
	planned.Agent = cfg.Agent
	planned.RoutineID = cmp.Or(cfg.RoutineID, planned.RoutineID)
	planned.RunsPerHour = cmp.Or(cfg.RunsPerHour, planned.RunsPerHour)
	if cfg.RunMetadata != nil {
		planned.RunMetadata = cfg.RunMetadata
	}
	maps.Copy(planned.Settings, cfg.Settings)
	maps.DeleteFunc(planned.Settings, func(_ string, value any) bool { return value == nil })
	if cfg.PassFiles != nil {
		planned.PassFiles = cfg.PassFiles
	}
	switches := switchesIntegration(live, cfg)
	if switches {
		planned.Active = cfg.Active
	}
	return planned, len(patch) > 0 || switches, nil
}

func printIntegrationsToConnect(out io.Writer, names []string) {
	if len(names) == 0 {
		return
	}
	fmt.Fprintln(out, "\nIntegrations to connect before they can be turned on:")
	for _, name := range names {
		fmt.Fprintf(out, "  iai integrations connect %s\n", name)
	}
}
