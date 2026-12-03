package inputs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"gopkg.in/yaml.v3"
)

// ReadAlertRule reads a YAML or JSON rule from path, or from stdin when path is "-"; the platform validates it.
func ReadAlertRule(path string, stdin io.Reader) (json.RawMessage, error) {
	var raw []byte
	var err error
	if path == "-" {
		raw, err = io.ReadAll(stdin)
	} else {
		raw, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read alert rule: %w", err)
	}
	var doc any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("failed to parse the alert rule as YAML/JSON: %w", err)
	}
	rule, ok := stringifyKeys(doc).(map[string]any)
	if !ok {
		return nil, errors.New("the alert rule must be a JSON object")
	}
	return json.Marshal(rule)
}

// AlertChannelChanges holds the channel flags given; nil means left out.
type AlertChannelChanges struct{ Kind, Name, URL, Secret *string }

// AlertChannelBody applies changes to the saved channel; "[REDACTED]" keeps its masked url and secret.
func AlertChannelBody(
	saved *platform.AlertChannelBody,
	changes AlertChannelChanges,
) platform.AlertChannelBody {
	var body platform.AlertChannelBody
	if saved != nil {
		redacted := "[REDACTED]"
		body = platform.AlertChannelBody{
			Kind: saved.Kind, Name: saved.Name, URL: redacted, Secret: &redacted,
		}
	}
	if changes.Kind != nil {
		body.Kind = *changes.Kind
	}
	if changes.Name != nil {
		body.Name = *changes.Name
	}
	if changes.URL != nil {
		body.URL = *changes.URL
	}
	if changes.Secret != nil {
		body.Secret = changes.Secret
	}
	return body
}
