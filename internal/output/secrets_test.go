package output

import (
	"bytes"
	"testing"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
)

func TestPrintSecretList(t *testing.T) {
	tests := []struct {
		name    string
		secrets []deployment.SecretInfo
		want    string
	}{
		{
			name:    "empty list prints message",
			secrets: []deployment.SecretInfo{},
			want:    "No secrets found.\n",
		},
		{
			name:    "nil list prints message",
			secrets: nil,
			want:    "No secrets found.\n",
		},
		{
			name: "single secret with few keys",
			secrets: []deployment.SecretInfo{
				{
					Name:      "db-creds",
					Type:      "project",
					CreatedAt: "2024-01-01",
					Keys:      []string{"USER", "PASS"},
				},
			},
			want: "NAME       TYPE      CREATED      KEYS         NEXT EXPIRY\n" +
				"db-creds   project   2024-01-01   USER, PASS   never\n",
		},
		{
			name: "secret with many keys truncates",
			secrets: []deployment.SecretInfo{
				{
					Name:      "big-secret",
					Type:      "database",
					CreatedAt: "2024-06-01",
					Keys:      []string{"A", "B", "C", "D", "E"},
				},
			},
			want: "NAME         TYPE       CREATED      KEYS             NEXT EXPIRY\n" +
				"big-secret   database   2024-06-01   A, B (+3 more)   never\n",
		},
		{
			name: "secret with exactly 3 keys truncates to 2 visible",
			secrets: []deployment.SecretInfo{
				{
					Name:      "three-keys",
					Type:      "database-superuser",
					CreatedAt: "2024-06-01",
					Keys:      []string{"X", "Y", "Z"},
				},
			},
			want: "NAME         TYPE                 CREATED      KEYS             NEXT EXPIRY\n" +
				"three-keys   database-superuser   2024-06-01   X, Y (+1 more)   never\n",
		},
		{
			name: "secret with no keys shows empty",
			secrets: []deployment.SecretInfo{
				{
					Name:      "empty-secret",
					Type:      "project",
					CreatedAt: "2024-06-01",
					Keys:      []string{},
				},
			},
			want: "NAME           TYPE      CREATED      KEYS   NEXT EXPIRY\n" +
				"empty-secret   project   2024-06-01          never\n",
		},
		{
			name: "secret with key expiries shows the soonest",
			secrets: []deployment.SecretInfo{
				{
					Name:      "api",
					Type:      "project",
					CreatedAt: "2024-06-01",
					Keys:      []string{"A", "B"},
					ExpiresAt: map[string]string{
						"A": "2099-03-01T00:00:00Z",
						"B": "2099-01-31T00:00:00Z",
					},
				},
			},
			want: "NAME   TYPE      CREATED      KEYS   NEXT EXPIRY\n" +
				"api    project   2024-06-01   A, B   2099-01-31 01:00:00 CET (B)\n",
		},
	}

	t.Setenv("TZ", "Europe/Madrid")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := PrintSecretList(&buf, tt.secrets)
			if err != nil {
				t.Fatalf("PrintSecretList() error = %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("output mismatch\ngot:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestPrintSecretData(t *testing.T) {
	t.Setenv("TZ", "Europe/Madrid")

	tests := []struct {
		name      string
		data      map[string]string
		expiresAt map[string]string
		want      string
	}{
		{
			name: "empty data prints message",
			data: map[string]string{},
			want: "No data found in secret.\n",
		},
		{
			name: "nil data prints message",
			data: nil,
			want: "No data found in secret.\n",
		},
		{
			// The client decodes; a value that happens to look encoded is a value.
			name: "values print exactly as given",
			data: map[string]string{
				"API_KEY":       "my-secret-key",
				"LOOKS_ENCODED": "dGVzdA==",
			},
			want: "KEYS            VALUES          EXPIRES\n" +
				"API_KEY         my-secret-key   never\n" +
				"LOOKS_ENCODED   dGVzdA==        never\n",
		},
		{
			name: "keys are sorted alphabetically",
			data: map[string]string{
				"ZEBRA": "z",
				"ALPHA": "a",
				"MANGO": "m",
			},
			want: "KEYS    VALUES   EXPIRES\n" +
				"ALPHA   a        never\n" +
				"MANGO   m        never\n" +
				"ZEBRA   z        never\n",
		},
		{
			name:      "expiries print in local time next to their key",
			data:      map[string]string{"API_KEY": "k", "DB_PASS": "p"},
			expiresAt: map[string]string{"API_KEY": "2027-07-01T10:00:00Z"},
			want: "KEYS      VALUES   EXPIRES\n" +
				"API_KEY   k        2027-07-01 12:00:00 CEST\n" +
				"DB_PASS   p        never\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := PrintSecretData(&buf, tt.data, tt.expiresAt)
			if err != nil {
				t.Fatalf("PrintSecretData() error = %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("output mismatch\ngot:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestFormatSecretKeys(t *testing.T) {
	tests := []struct {
		name       string
		keys       []string
		maxVisible int
		want       string
	}{
		{
			name:       "empty keys",
			keys:       []string{},
			maxVisible: 3,
			want:       "",
		},
		{
			name:       "nil keys",
			keys:       nil,
			maxVisible: 3,
			want:       "",
		},
		{
			name:       "fewer than max",
			keys:       []string{"A", "B"},
			maxVisible: 3,
			want:       "A, B",
		},
		{
			name:       "exactly max",
			keys:       []string{"A", "B", "C"},
			maxVisible: 3,
			want:       "A, B, C",
		},
		{
			name:       "more than max",
			keys:       []string{"A", "B", "C", "D", "E"},
			maxVisible: 3,
			want:       "A, B, C (+2 more)",
		},
		{
			name:       "one over max",
			keys:       []string{"X", "Y", "Z", "W"},
			maxVisible: 3,
			want:       "X, Y, Z (+1 more)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatSecretKeys(tt.keys, tt.maxVisible)
			if got != tt.want {
				t.Errorf("formatSecretKeys() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNextSecretExpiry(t *testing.T) {
	t.Setenv("TZ", "Europe/Madrid")
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		expiresAt map[string]string
		want      string
	}{
		{
			name: "no expiries",
			want: "never",
		},
		{
			name:      "single key",
			expiresAt: map[string]string{"API_KEY": "2027-01-31T00:00:00Z"},
			want:      "2027-01-31 01:00:00 CET (API_KEY)",
		},
		{
			name: "soonest key wins",
			expiresAt: map[string]string{
				"LATER":  "2027-06-01T00:00:00Z",
				"SOONER": "2027-01-31T00:00:00Z",
			},
			want: "2027-01-31 01:00:00 CET (SOONER)",
		},
		{
			name: "tie goes to the first key by name",
			expiresAt: map[string]string{
				"ZED":   "2027-01-31T00:00:00Z",
				"ALPHA": "2027-01-31T00:00:00Z",
			},
			want: "2027-01-31 01:00:00 CET (ALPHA)",
		},
		{
			name: "unparsable time is skipped",
			expiresAt: map[string]string{
				"BAD":  "soon",
				"GOOD": "2027-01-31T00:00:00Z",
			},
			want: "2027-01-31 01:00:00 CET (GOOD)",
		},
		{
			name: "times without a zone are UTC, as in LocalTime",
			expiresAt: map[string]string{
				"BARE":  "2027-01-30T23:30:00",
				"RFC":   "2027-01-31T00:00:00Z",
				"MICRO": "2027-02-01T00:00:00.000000",
			},
			want: "2027-01-31 00:30:00 CET (BARE)",
		},
		{
			name:      "only unparsable times",
			expiresAt: map[string]string{"BAD": "soon"},
			want:      "never",
		},
		{
			name: "an expired key does not hide the next one due",
			expiresAt: map[string]string{
				"OLD":  "2026-12-01T00:00:00Z",
				"NEXT": "2027-01-31T00:00:00Z",
			},
			want: "2027-01-31 01:00:00 CET (NEXT)",
		},
		{
			name: "all expired shows the latest, marked expired",
			expiresAt: map[string]string{
				"OLDER": "2026-11-01T00:00:00Z",
				"OLD":   "2026-12-01T00:00:00Z",
			},
			want: "2026-12-01 01:00:00 CET (OLD, expired)",
		},
		{
			name:      "expiring right now is not expired yet",
			expiresAt: map[string]string{"NOW": "2026-12-15T12:00:00Z"},
			want:      "2026-12-15 13:00:00 CET (NOW)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nextSecretExpiry(tt.expiresAt, now); got != tt.want {
				t.Errorf("nextSecretExpiry() = %q, want %q", got, tt.want)
			}
		})
	}
}
