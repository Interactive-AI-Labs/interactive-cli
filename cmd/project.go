package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/files"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/session"
)

type projectContext struct {
	orgId       string
	orgName     string
	projectId   string
	projectName string
}

type resolveOpts struct {
	deployTimeout time.Duration
	apiTimeout    time.Duration
}

func resolveProject(
	ctx context.Context,
	org, project string,
	opts ...resolveOpts,
) (*projectContext, *platform.APIClient, *deployment.DeploymentClient, error) {
	cfg, err := files.LoadStackConfig(cfgFilePath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to load config file: %w", err)
	}

	cookies, err := files.LoadSessionCookies(cfgDirName, sessionFileName)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to load session: %w", err)
	}

	deployTimeout := defaultHTTPTimeout
	apiTimeout := defaultHTTPTimeout
	if len(opts) > 0 {
		deployTimeout = opts[0].deployTimeout
		if opts[0].apiTimeout != 0 {
			apiTimeout = opts[0].apiTimeout
		}
	}

	apiClient, err := platform.NewAPIClient(hostname, apiTimeout, token, apiKey, cookies)
	if err != nil {
		return nil, nil, nil, err
	}

	deployClient, err := deployment.NewDeploymentClient(
		deploymentHostname,
		deployTimeout,
		token,
		apiKey,
		cookies,
	)
	if err != nil {
		return nil, nil, nil, err
	}

	sess := session.NewSession(cfgDirName)

	orgName, err := sess.ResolveOrganization(cfg.Organization, org)
	if err != nil {
		return nil, nil, nil, err
	}

	projectName, err := sess.ResolveProject(cfg.Project, project)
	if err != nil {
		return nil, nil, nil, err
	}

	orgId, projectId, err := apiClient.GetProjectId(ctx, orgName, projectName)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to resolve project %q: %w", projectName, err)
	}

	return &projectContext{
		orgId:       orgId,
		orgName:     orgName,
		projectId:   projectId,
		projectName: projectName,
	}, apiClient, deployClient, nil
}

// resolveOrganization resolves the organization for commands that need no project.
func resolveOrganization(
	ctx context.Context,
	org string,
	opts ...resolveOpts,
) (string, *platform.APIClient, error) {
	cfg, err := files.LoadStackConfig(cfgFilePath)
	if err != nil {
		return "", nil, fmt.Errorf("failed to load config file: %w", err)
	}
	cookies, err := files.LoadSessionCookies(cfgDirName, sessionFileName)
	if err != nil {
		return "", nil, fmt.Errorf("failed to load session: %w", err)
	}
	apiTimeout := defaultHTTPTimeout
	if len(opts) > 0 && opts[0].apiTimeout != 0 {
		apiTimeout = opts[0].apiTimeout
	}
	apiClient, err := platform.NewAPIClient(hostname, apiTimeout, token, apiKey, cookies)
	if err != nil {
		return "", nil, err
	}
	orgName, err := session.NewSession(cfgDirName).ResolveOrganization(cfg.Organization, org)
	if err != nil {
		return "", nil, err
	}
	orgId, err := apiClient.GetOrgIdByName(ctx, orgName)
	if err != nil {
		return "", nil, fmt.Errorf("failed to resolve organization %q: %w", orgName, err)
	}
	return orgId, apiClient, nil
}
