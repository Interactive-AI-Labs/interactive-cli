package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type AlertRule struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Metric     string            `json:"metric"`
	Enabled    bool              `json:"enabled"`
	Breakdown  string            `json:"breakdown"`
	Targets    []string          `json:"targets"`
	Thresholds []float64         `json:"thresholds"`
	Window     string            `json:"window"`
	Remind     bool              `json:"remind"`
	Recover    bool              `json:"recover"`
	InApp      AlertNotification `json:"inApp"`
	Email      AlertNotification `json:"email"`
	ChannelIDs []string          `json:"channelIds"`
}

// AlertNotification is a rule's in-app or email notice; People is in-app only, Addresses email only.
type AlertNotification struct {
	On        bool     `json:"on"`
	Roles     []string `json:"roles"`
	People    []string `json:"people"`
	Addresses []string `json:"addresses"`
}

// AlertChannelBody is a notification channel as the CLI sends it; reads come back with url and secret masked.
type AlertChannelBody struct {
	Kind   string  `json:"kind"`
	Name   string  `json:"name"`
	URL    string  `json:"url"`
	Secret *string `json:"secret,omitempty"`
}

type AlertChannel struct {
	ID string `json:"id"`
	AlertChannelBody
	Status *AlertChannelStatus `json:"status"`
}

type AlertChannelStatus struct {
	LastAttemptAt *string `json:"lastAttemptAt"`
	LastError     *string `json:"lastError"`
}

func alertsPath(orgID string, segments ...string) string {
	return orgPath(orgID, append([]string{"alerts"}, segments...)...)
}

func channelsPath(orgID string, segments ...string) string {
	return orgPath(orgID, append([]string{"channels"}, segments...)...)
}

func orgPath(orgID string, segments ...string) string {
	path := "/api/platform/v1/organizations/" + url.PathEscape(orgID)
	for _, s := range segments {
		path += "/" + url.PathEscape(s)
	}
	return path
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
	req, err := c.newJSONRequest(ctx, http.MethodGet, alertsPath(orgID, "rules"), nil)
	if err != nil {
		return nil, nil, err
	}
	list, raw, err := decodeBody[struct {
		Rules []AlertRule `json:"rules"`
	}](c, req, "list alert rules")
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

func (c *APIClient) SaveAlertRule(
	ctx context.Context,
	orgID, ruleID string,
	body json.RawMessage,
) (AlertRule, error) {
	method, path, action := http.MethodPost, alertsPath(orgID, "rules"), "create alert rule"
	if ruleID != "" {
		method, path = http.MethodPut, alertsPath(orgID, "rules", ruleID)
		action = "update alert rule"
	}
	req, err := c.newJSONRequest(ctx, method, path, body)
	if err != nil {
		return AlertRule{}, err
	}
	rule, _, err := decodeBody[AlertRule](c, req, action)
	return rule, err
}

func (c *APIClient) DeleteAlertRule(ctx context.Context, orgID, ruleID string) error {
	req, err := c.newJSONRequest(ctx, http.MethodDelete, alertsPath(orgID, "rules", ruleID), nil)
	if err != nil {
		return err
	}
	_, err = c.doAndRead(req, "delete alert rule")
	return err
}

func (c *APIClient) ListAlertChannels(
	ctx context.Context,
	orgID string,
) ([]AlertChannel, json.RawMessage, error) {
	req, err := c.newJSONRequest(ctx, http.MethodGet, channelsPath(orgID), nil)
	if err != nil {
		return nil, nil, err
	}
	list, raw, err := decodeBody[struct {
		Channels []AlertChannel `json:"channels"`
	}](c, req, "list channels")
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
	return alertByID[AlertChannel](raw, "channels", "channel", channelID)
}

func (c *APIClient) SaveAlertChannel(
	ctx context.Context,
	orgID, channelID string,
	body AlertChannelBody,
) (AlertChannel, error) {
	method, path, action := http.MethodPost, channelsPath(orgID), "create channel"
	if channelID != "" {
		method, path = http.MethodPut, channelsPath(orgID, channelID)
		action = "update channel"
	}
	req, err := c.newJSONRequest(ctx, method, path, body)
	if err != nil {
		return AlertChannel{}, err
	}
	channel, _, err := decodeBody[AlertChannel](c, req, action)
	return channel, err
}

func (c *APIClient) DeleteAlertChannel(ctx context.Context, orgID, channelID string) error {
	req, err := c.newJSONRequest(
		ctx,
		http.MethodDelete,
		channelsPath(orgID, channelID),
		nil,
	)
	if err != nil {
		return err
	}
	_, err = c.doAndRead(req, "delete channel")
	return err
}

func (c *APIClient) TestAlertChannel(ctx context.Context, orgID, channelID string) error {
	req, err := c.newJSONRequest(
		ctx,
		http.MethodPost,
		channelsPath(orgID, channelID, "test"),
		nil,
	)
	if err != nil {
		return err
	}
	_, err = c.doAndRead(req, "test channel")
	return err
}

// ChannelMessage is what send posts to a channel.
type ChannelMessage struct {
	Title   string   `json:"title"`
	Message string   `json:"message"`
	To      []string `json:"to,omitempty"`
}

func (c *APIClient) SendChannelMessage(
	ctx context.Context,
	orgID, channelID string,
	msg ChannelMessage,
) error {
	req, err := c.newJSONRequest(ctx, http.MethodPost, channelsPath(orgID, channelID, "send"), msg)
	if err != nil {
		return err
	}
	_, err = c.doAndRead(req, "send channel message")
	return err
}
