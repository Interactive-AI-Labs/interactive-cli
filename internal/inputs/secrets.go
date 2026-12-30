package inputs

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
)

// SecretKeyWrite is one key update; a nil Value or ExpiresAt keeps the stored one.
type SecretKeyWrite struct {
	Key       string
	Value     *string
	ExpiresAt *string
}

func ValidateSecretValue(key, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("value for key %q cannot be empty", key)
	}
	if isQuoted(value, '"') {
		return fmt.Errorf("value for key %q should not be wrapped in double quotes", key)
	}
	if isQuoted(value, '\'') {
		return fmt.Errorf("value for key %q should not be wrapped in single quotes", key)
	}
	return nil
}

func ValidateSecretKey(key string) error {
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("key name cannot be empty")
	}

	if !isValidEnvVarName(key) {
		return fmt.Errorf("key name %q is not a valid environment variable name", key)
	}

	return nil
}

// envVarNameRegex matches valid POSIX environment variable names:
// must start with a letter or underscore, followed by letters, digits, or underscores.
var envVarNameRegex = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func isValidEnvVarName(name string) bool {
	return envVarNameRegex.MatchString(name)
}

// isQuoted returns true if the string starts and ends with the given quote character
func isQuoted(s string, quote byte) bool {
	if len(s) < 2 {
		return false
	}
	return s[0] == quote && s[len(s)-1] == quote
}

// ParseSecretExpiries parses KEY=TIME pairs into UTC RFC 3339 times; an empty TIME clears the expiry if allowClear.
func ParseSecretExpiries(pairs []string, allowClear bool) (map[string]string, error) {
	expiries := make(map[string]string, len(pairs))
	for _, p := range pairs {
		key, text, ok := strings.Cut(p, "=")
		if !ok {
			return nil, fmt.Errorf("invalid --expires-at value %q; expected KEY=TIME", p)
		}
		key = strings.TrimSpace(key)
		if err := ValidateSecretKey(key); err != nil {
			return nil, err
		}
		text = strings.TrimSpace(text)
		if text == "" {
			if !allowClear {
				return nil, fmt.Errorf(
					"--expires-at time for key %q is empty; give a time or leave the key out",
					key,
				)
			}
			expiries[key] = ""
			continue
		}
		at, err := time.Parse(time.RFC3339, text)
		if err != nil {
			// A bare date is midnight UTC, like the platform's date picker.
			at, err = time.Parse(time.DateOnly, text)
		}
		if err != nil {
			return nil, fmt.Errorf(
				"invalid --expires-at time %q for key %q; use RFC 3339 (2027-01-31T00:00:00Z) or a date (2027-01-31)",
				text,
				key,
			)
		}
		expiries[key] = at.UTC().Format(time.RFC3339)
	}
	return expiries, nil
}

func ValidateExpiryKeys(data, expiries map[string]string) error {
	if keys := ExpiryOnlyKeys(data, expiries); len(keys) > 0 {
		return fmt.Errorf(
			"--expires-at key %q is not in the secret data; add it with --data",
			keys[0],
		)
	}
	return nil
}

// ExpiryOnlyKeys returns the keys given an expiry but no value, sorted.
func ExpiryOnlyKeys(data, expiries map[string]string) []string {
	var keys []string
	for _, key := range slices.Sorted(maps.Keys(expiries)) {
		if _, ok := data[key]; !ok {
			keys = append(keys, key)
		}
	}
	return keys
}

// PlanSecretKeyWrites returns sorted writes, or none if a listed secret lacks an expiry-only key; the server rejects unlisted ones.
func PlanSecretKeyWrites(
	secrets []deployment.SecretInfo,
	secretName string,
	data, expiries map[string]string,
) ([]SecretKeyWrite, error) {
	expiryOnly := ExpiryOnlyKeys(data, expiries)
	for _, secret := range secrets {
		if secret.Name != secretName {
			continue
		}
		for _, key := range expiryOnly {
			if !slices.Contains(secret.Keys, key) {
				return nil, fmt.Errorf(
					"key %q not found in secret %q; nothing was updated",
					key,
					secretName,
				)
			}
		}
	}

	keys := slices.Sorted(maps.Keys(data))
	keys = append(keys, expiryOnly...)
	slices.Sort(keys)

	writes := make([]SecretKeyWrite, 0, len(keys))
	for _, key := range keys {
		write := SecretKeyWrite{Key: key}
		if value, ok := data[key]; ok {
			write.Value = &value
		}
		if at, ok := expiries[key]; ok {
			write.ExpiresAt = &at
		}
		writes = append(writes, write)
	}
	return writes, nil
}
