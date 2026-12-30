package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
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

// orgSession is the config, session and API client every org-scoped command starts from.
type orgSession struct {
	cfg     *files.StackConfig
	sess    *session.Session
	cookies []*http.Cookie
	client  *platform.APIClient
	orgName string
}

func loadOrgSession(org string, opts []resolveOpts) (*orgSession, error) {
	cfg, err := files.LoadStackConfig(cfgFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config file: %w", err)
	}
	cookies, err := files.LoadSessionCookies(cfgDirName, sessionFileName)
	if err != nil {
		return nil, fmt.Errorf("failed to load session: %w", err)
	}
	apiTimeout := defaultHTTPTimeout
	if len(opts) > 0 && opts[0].apiTimeout != 0 {
		apiTimeout = opts[0].apiTimeout
	}
	client, err := platform.NewAPIClient(hostname, apiTimeout, token, apiKey, cookies)
	if err != nil {
		return nil, err
	}
	if cacheNames {
		useNameCache(client)
	}
	sess := session.NewSession(cfgDirName)
	orgName, err := sess.ResolveOrganization(cfg.Organization, org)
	if err != nil {
		return nil, err
	}
	return &orgSession{
		cfg:     cfg,
		sess:    sess,
		cookies: cookies,
		client:  client,
		orgName: orgName,
	}, nil
}

func useNameCache(client *platform.APIClient) {
	if home, err := os.UserHomeDir(); err == nil {
		client.UseNameCache(filepath.Join(home, cfgDirName))
	}
}

func resolveProject(
	ctx context.Context,
	org, project string,
	opts ...resolveOpts,
) (*projectContext, *platform.APIClient, *deployment.DeploymentClient, error) {
	s, err := loadOrgSession(org, opts)
	if err != nil {
		return nil, nil, nil, err
	}

	deployTimeout := defaultHTTPTimeout
	if len(opts) > 0 {
		deployTimeout = opts[0].deployTimeout
	}
	deployClient, err := deployment.NewDeploymentClient(
		deploymentHostname,
		deployTimeout,
		token,
		apiKey,
		s.cookies,
	)
	if err != nil {
		return nil, nil, nil, err
	}

	projectName, err := s.sess.ResolveProject(s.cfg.Project, project)
	if err != nil {
		return nil, nil, nil, err
	}

	orgId, projectId, err := s.client.GetProjectId(ctx, s.orgName, projectName)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to resolve project %q: %w", projectName, err)
	}

	return &projectContext{
		orgId:       orgId,
		orgName:     s.orgName,
		projectId:   projectId,
		projectName: projectName,
	}, s.client, deployClient, nil
}

// resolveOrganization resolves the organization for commands that need no project.
func resolveOrganization(
	ctx context.Context,
	org string,
	opts ...resolveOpts,
) (string, *platform.APIClient, error) {
	s, err := loadOrgSession(org, opts)
	if err != nil {
		return "", nil, err
	}
	orgId, err := s.client.GetOrgIdByName(ctx, s.orgName)
	if err != nil {
		return "", nil, fmt.Errorf("failed to resolve organization %q: %w", s.orgName, err)
	}
	return orgId, s.client, nil
}
