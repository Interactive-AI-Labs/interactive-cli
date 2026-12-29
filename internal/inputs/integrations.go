package inputs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"gopkg.in/yaml.v3"
)

// ResolveIntegrationSettings reads the settings file, then applies each key=value on top, typed by the catalog entry.
func ResolveIntegrationSettings(
	entry *platform.IntegrationCatalogEntry, sets []string, file string,
) (map[string]any, error) {
	settings := map[string]any{}
	if file != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("failed to read settings file: %w", err)
		}
		if err := yaml.Unmarshal(data, &settings); err != nil {
			return nil, fmt.Errorf("settings file %s must hold a JSON or YAML object", file)
		}
		if err := CheckIntegrationSettings(entry, settings); err != nil {
			return nil, err
		}
	}
	for _, set := range sets {
		name, raw, ok := strings.Cut(set, "=")
		if !ok || name == "" {
			return nil, errors.New("invalid --set: expected key=value")
		}
		field, err := integrationSetting(entry, name)
		if err != nil {
			return nil, err
		}
		if settings == nil {
			settings = map[string]any{}
		}
		if settings[name], err = parseIntegrationValue(field, raw); err != nil {
			return nil, err
		}
	}
	return settings, nil
}

// CheckIntegrationSettings refuses unknown settings and credentials given as settings.
func CheckIntegrationSettings(
	entry *platform.IntegrationCatalogEntry, settings map[string]any,
) error {
	for _, name := range slices.Sorted(maps.Keys(settings)) {
		if _, err := integrationSetting(entry, name); err != nil {
			return err
		}
	}
	return nil
}

func integrationSetting(
	entry *platform.IntegrationCatalogEntry, name string,
) (platform.IntegrationField, error) {
	for _, f := range entry.Fields {
		if f.Name != name {
			continue
		}
		if f.Secret {
			return f, fmt.Errorf(
				"%q is a credential, not a setting; give it to 'iai integrations connect'", name,
			)
		}
		return f, nil
	}
	return platform.IntegrationField{}, fmt.Errorf(
		"%s has no setting %q — see 'iai integrations catalog %s'", entry.ID, name, entry.ID,
	)
}

func parseIntegrationValue(field platform.IntegrationField, raw string) (any, error) {
	refuse := func(want string) error {
		return fmt.Errorf("setting %q must be %s", field.Name, want)
	}
	switch field.Type {
	case "integer":
		n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil {
			return nil, refuse("an integer")
		}
		return n, nil
	case "boolean":
		switch strings.TrimSpace(raw) {
		case "true":
			return true, nil
		case "false":
			return false, nil
		}
		return nil, refuse("true or false")
	case "string_list":
		var list []string
		if err := json.Unmarshal([]byte(raw), &list); err != nil || list == nil {
			return nil, refuse(`a JSON list of strings, such as ["a","b"]`)
		}
		return list, nil
	case "integer_list":
		var list []int64
		if err := json.Unmarshal([]byte(raw), &list); err != nil || list == nil {
			return nil, refuse("a JSON list of integers, such as [1,2]")
		}
		return list, nil
	case "object":
		var object map[string]json.RawMessage
		if err := json.Unmarshal([]byte(raw), &object); err != nil || object == nil {
			return nil, refuse("a JSON object")
		}
		return object, nil
	case "choice":
		choices := make([]string, len(field.Choices))
		for i, choice := range field.Choices {
			choices[i] = fmt.Sprint(choice)
			if choices[i] == raw {
				return choice, nil
			}
		}
		return nil, refuse("one of " + strings.Join(choices, ", "))
	}
	return raw, nil
}

// IntegrationCredentialSource is where credentials come from; Prompt is nil when nobody can answer.
type IntegrationCredentialSource struct {
	Files  []string // name=@file
	Stdin  io.Reader
	Prompt func(label string) (string, error)
}

// ResolveIntegrationCredentials collects the entry's secret fields; its errors never repeat a given value.
func ResolveIntegrationCredentials(
	entry *platform.IntegrationCatalogEntry, source IntegrationCredentialSource,
) (map[string]string, error) {
	credentials := map[string]string{}
	secret := map[string]bool{}
	for _, f := range entry.Fields {
		if f.Secret {
			secret[f.Name] = true
		}
	}
	for _, given := range source.Files {
		name, path, ok := strings.Cut(given, "=@")
		if !ok || name == "" || path == "" || strings.Contains(name, "=") {
			return nil, errors.New(
				"invalid --credential: expected name=@file; a credential is never passed as a plain value",
			)
		}
		if !secret[name] {
			return nil, fmt.Errorf(
				"%s has no credential %q — see 'iai integrations catalog %s'",
				entry.ID, name, entry.ID,
			)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("failed to read credential %q: %w", name, err)
		}
		if credentials[name] = strings.TrimRight(string(data), "\r\n"); credentials[name] == "" {
			return nil, fmt.Errorf("credential %q is empty", name)
		}
	}
	if source.Stdin != nil {
		name, err := stdinIntegrationCredential(entry, credentials)
		if err != nil {
			return nil, err
		}
		if credentials[name], err = ResolveCredential(source.Stdin, "", true); err != nil {
			return nil, err
		}
		if credentials[name] == "" {
			return nil, fmt.Errorf("credential %q is empty", name)
		}
	}
	var missing []string
	for _, f := range entry.Fields {
		if !f.Secret || !f.Required || credentials[f.Name] != "" {
			continue
		}
		if source.Prompt == nil {
			missing = append(missing, f.Name)
			continue
		}
		label := f.Label
		if label == "" {
			label = f.Name
		}
		value, err := source.Prompt(label)
		if err != nil {
			return nil, err
		}
		if value == "" {
			return nil, fmt.Errorf("credential %q is empty", f.Name)
		}
		credentials[f.Name] = value
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf(
			"missing credentials: %s; pass each with --credential name=@file, or a single one with --credential-stdin",
			strings.Join(missing, ", "),
		)
	}
	return credentials, nil
}

// stdinIntegrationCredential picks the one field stdin can only mean: the sole one left, else the sole required one.
func stdinIntegrationCredential(
	entry *platform.IntegrationCatalogEntry, given map[string]string,
) (string, error) {
	var left, required []string
	for _, f := range entry.Fields {
		if _, ok := given[f.Name]; !f.Secret || ok {
			continue
		}
		left = append(left, f.Name)
		if f.Required {
			required = append(required, f.Name)
		}
	}
	switch {
	case len(left) == 0:
		return "", fmt.Errorf("%s takes no credential from --credential-stdin", entry.ID)
	case len(left) == 1:
		return left[0], nil
	case len(required) == 1:
		return required[0], nil
	}
	return "", fmt.Errorf(
		"--credential-stdin fits one credential, but %s takes %s; pass them with --credential name=@file",
		entry.ID,
		strings.Join(left, ", "),
	)
}

func ParseIntegrationRunMetadata(pairs []string) (map[string]any, error) {
	metadata := map[string]any{}
	for _, pair := range pairs {
		name, value, ok := strings.Cut(pair, "=")
		if !ok || name == "" {
			return nil, fmt.Errorf("invalid --run-metadata %q: expected key=value", pair)
		}
		metadata[name] = value
	}
	return metadata, nil
}

// ResolveReplyText returns the reply from the flag, or from stdin when given.
func ResolveReplyText(text string, stdin io.Reader) (string, error) {
	if stdin != nil {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return "", fmt.Errorf("failed to read the reply from stdin: %w", err)
		}
		text = strings.TrimRight(string(data), "\r\n")
	}
	if strings.TrimSpace(text) == "" {
		return "", errors.New("the reply is empty")
	}
	return text, nil
}
