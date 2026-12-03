package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// AlertRule is the part of an alert rule the CLI reads; output prints the rest as sent.
type AlertRule struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Metric    string `json:"metric"`
	Enabled   bool   `json:"enabled"`
	Breakdown string `json:"breakdown"`
}

// AlertChannelBody is a notification channel as the CLI sends it; the platform masks url and secret.
type AlertChannelBody struct {
	Kind   string  `json:"kind"`
	Name   string  `json:"name"`
	URL    string  `json:"url"`
	Secret *string `json:"secret,omitempty"`
}

type AlertChannel struct {
	ID string `json:"id"`
	AlertChannelBody
	Status *struct {
		LastAttemptAt *string `json:"lastAttemptAt"`
		LastError     *string `json:"lastError"`
	} `json:"status"`
}

func alertsPath(orgID string, segments ...string) string {
	path := fmt.Sprintf("/api/platform/v1/organizations/%s/alerts", url.PathEscape(orgID))
	for _, s := range segments {
		path += "/" + url.PathEscape(s)
	}
	return path
}

// alertsCall sends an alerts request and answers its body decoded into T, and as sent.
func alertsCall[T any](
	c *APIClient,
	ctx context.Context,
	method, path string,
	body any,
	action string,
) (T, json.RawMessage, error) {
	var zero T
	req, err := c.newJSONRequest(ctx, method, path, body)
	if err != nil {
		return zero, nil, err
	}
	raw, err := c.doAndRead(req, action)
	if err != nil || len(raw) == 0 {
		return zero, raw, err
	}
	if err := json.Unmarshal(raw, &zero); err != nil {
		return zero, nil, fmt.Errorf("failed to decode %s response: %w", action, err)
	}
	return zero, raw, nil
}

// alertByID picks the item with id from a list answered as {"<key>": [...]}; there is no GET-one.
func alertByID[T any](list json.RawMessage, key, kind, id string) (T, json.RawMessage, error) {
	var zero T
	var items map[string][]json.RawMessage
	if err := json.Unmarshal(list, &items); err != nil {
		return zero, nil, fmt.Errorf("failed to decode %ss: %w", kind, err)
	}
	for _, item := range items[key] {
		var probe struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(item, &probe) == nil && probe.ID == id {
			err := json.Unmarshal(item, &zero)
			return zero, item, err
		}
	}
	return zero, nil, &NotFoundError{Message: fmt.Sprintf("%s %q not found", kind, id)}
}

func (c *APIClient) ListAlertRules(
	ctx context.Context,
	orgID string,
) ([]AlertRule, json.RawMessage, error) {
	list, raw, err := alertsCall[struct {
		Rules []AlertRule `json:"rules"`
	}](c, ctx, http.MethodGet, alertsPath(orgID, "rules"), nil, "list alert rules")
	return list.Rules, raw, err
}

func (c *APIClient) GetAlertRule(
	ctx context.Context,
	orgID, ruleID string,
) (AlertRule, json.RawMessage, error) {
	_, raw, err := c.ListAlertRules(ctx, orgID)
	if err != nil {
		return AlertRule{}, nil, err
	}
	return alertByID[AlertRule](raw, "rules", "alert rule", ruleID)
}

// SaveAlertRule creates the rule in body, or with a ruleID replaces that rule.
func (c *APIClient) SaveAlertRule(
	ctx context.Context,
	orgID, ruleID string,
	body json.RawMessage,
) (AlertRule, error) {
	method, path, action := http.MethodPost, alertsPath(orgID, "rules"), "create alert rule"
	if ruleID != "" {
		method, path, action = http.MethodPut, alertsPath(
			orgID,
			"rules",
			ruleID,
		), "update alert rule"
	}
	rule, _, err := alertsCall[AlertRule](c, ctx, method, path, body, action)
	return rule, err
}

func (c *APIClient) DeleteAlertRule(ctx context.Context, orgID, ruleID string) error {
	_, _, err := alertsCall[struct{}](
		c, ctx, http.MethodDelete, alertsPath(orgID, "rules", ruleID), nil, "delete alert rule",
	)
	return err
}

func (c *APIClient) ListAlertChannels(
	ctx context.Context,
	orgID string,
) ([]AlertChannel, json.RawMessage, error) {
	list, raw, err := alertsCall[struct {
		Channels []AlertChannel `json:"channels"`
	}](c, ctx, http.MethodGet, alertsPath(orgID, "channels"), nil, "list alert channels")
	return list.Channels, raw, err
}

func (c *APIClient) GetAlertChannel(
	ctx context.Context,
	orgID, channelID string,
) (AlertChannel, json.RawMessage, error) {
	_, raw, err := c.ListAlertChannels(ctx, orgID)
	if err != nil {
		return AlertChannel{}, nil, err
	}
	return alertByID[AlertChannel](raw, "channels", "alert channel", channelID)
}

// SaveAlertChannel creates the channel in body, or with a channelID replaces that channel.
func (c *APIClient) SaveAlertChannel(
	ctx context.Context,
	orgID, channelID string,
	body AlertChannelBody,
) (AlertChannel, error) {
	method, path, action := http.MethodPost, alertsPath(orgID, "channels"), "create alert channel"
	if channelID != "" {
		method, path = http.MethodPut, alertsPath(orgID, "channels", channelID)
		action = "update alert channel"
	}
	channel, _, err := alertsCall[AlertChannel](c, ctx, method, path, body, action)
	return channel, err
}

func (c *APIClient) DeleteAlertChannel(ctx context.Context, orgID, channelID string) error {
	_, _, err := alertsCall[struct{}](
		c, ctx, http.MethodDelete, alertsPath(orgID, "channels", channelID), nil,
		"delete alert channel",
	)
	return err
}

func (c *APIClient) TestAlertChannel(ctx context.Context, orgID, channelID string) error {
	_, _, err := alertsCall[struct{}](
		c, ctx, http.MethodPost, alertsPath(orgID, "channels", channelID, "test"), nil,
		"test alert channel",
	)
	return err
}
