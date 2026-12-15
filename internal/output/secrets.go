package output

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"sort"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
)

func PrintSecretList(out io.Writer, secrets []deployment.SecretInfo) error {
	if len(secrets) == 0 {
		fmt.Fprintln(out, "No secrets found.")
		return nil
	}

	headers := []string{"NAME", "TYPE", "CREATED", "KEYS", "NEXT EXPIRY"}
	rows := make([][]string, len(secrets))
	for i, s := range secrets {
		rows[i] = []string{
			s.Name,
			s.Type,
			LocalTime(s.CreatedAt),
			formatSecretKeys(s.Keys, 2),
			nextSecretExpiry(s.ExpiresAt, time.Now()),
		}
	}

	return PrintTable(out, headers, rows)
}

func PrintSecretData(out io.Writer, data, expiresAt map[string]string) error {
	if len(data) == 0 {
		fmt.Fprintln(out, "No data found in secret.")
		return nil
	}

	headers := []string{"KEYS", "VALUES", "EXPIRES"}

	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	rows := make([][]string, 0, len(data))
	for _, k := range keys {
		at := expiresAt[k]
		rows = append(rows, []string{k, data[k], formatExpiresAt(&at)})
	}

	return PrintTable(out, headers, rows)
}

// nextSecretExpiry names the soonest future expiry, or the latest one marked expired when all have passed.
func nextSecretExpiry(expiresAt map[string]string, now time.Time) string {
	var nextKey, lastKey string
	var next, last time.Time
	for _, key := range slices.Sorted(maps.Keys(expiresAt)) {
		at, ok := parseTimestamp(expiresAt[key])
		switch {
		case !ok:
		case !at.Before(now) && (nextKey == "" || at.Before(next)):
			nextKey, next = key, at
		case at.Before(now) && (lastKey == "" || at.After(last)):
			lastKey, last = key, at
		}
	}
	if nextKey != "" {
		return fmt.Sprintf("%s (%s)", LocalTime(expiresAt[nextKey]), nextKey)
	}
	if lastKey != "" {
		return fmt.Sprintf("%s (%s, expired)", LocalTime(expiresAt[lastKey]), lastKey)
	}
	return "never"
}
