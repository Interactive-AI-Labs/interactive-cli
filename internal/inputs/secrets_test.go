package inputs

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestValidateSecretKey(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid key",
			key:     "API_KEY",
			wantErr: false,
		},
		{
			name:    "empty string",
			key:     "",
			wantErr: true,
			errMsg:  "key name cannot be empty",
		},
		{
			name:    "whitespace only",
			key:     "   ",
			wantErr: true,
			errMsg:  "key name cannot be empty",
		},
		{
			name:    "invalid key",
			key:     "123VAR",
			wantErr: true,
			errMsg:  `key name "123VAR" is not a valid environment variable name`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSecretKey(tt.key)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSecretKey() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err.Error() != tt.errMsg {
				t.Errorf("ValidateSecretKey() error message = %q, want %q", err.Error(), tt.errMsg)
			}
		})
	}
}

func TestValidateSecretValue(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		value   string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid value",
			key:     "API_KEY",
			value:   "my-secret-value",
			wantErr: false,
		},
		{
			name:    "empty value",
			key:     "API_KEY",
			value:   "",
			wantErr: true,
			errMsg:  `value for key "API_KEY" cannot be empty`,
		},
		{
			name:    "whitespace only value",
			key:     "API_KEY",
			value:   "   ",
			wantErr: true,
			errMsg:  `value for key "API_KEY" cannot be empty`,
		},
		{
			name:    "value wrapped in quotes",
			key:     "MY_KEY",
			value:   `"myvalue"`,
			wantErr: true,
			errMsg:  `value for key "MY_KEY" should not be wrapped in double quotes`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSecretValue(tt.key, tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSecretValue() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err.Error() != tt.errMsg {
				t.Errorf(
					"ValidateSecretValue() error message = %q, want %q",
					err.Error(),
					tt.errMsg,
				)
			}
		})
	}
}

func TestIsValidEnvVarName(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{
			name: "empty string",
			s:    "",
			want: false,
		},
		{
			name: "single uppercase letter",
			s:    "A",
			want: true,
		},
		{
			name: "single lowercase letter",
			s:    "z",
			want: true,
		},
		{
			name: "single underscore",
			s:    "_",
			want: true,
		},
		{
			name: "starts with digit",
			s:    "1VAR",
			want: false,
		},
		{
			name: "contains underscore",
			s:    "MY_VAR",
			want: true,
		},
		{
			name: "contains digit",
			s:    "VAR1",
			want: true,
		},
		{
			name: "contains hyphen",
			s:    "MY-VAR",
			want: false,
		},
		{
			name: "contains dot",
			s:    "my.var",
			want: false,
		},
		{
			name: "contains special char",
			s:    "VAR$NAME",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidEnvVarName(tt.s); got != tt.want {
				t.Errorf("isValidEnvVarName(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}

func TestIsQuoted(t *testing.T) {
	tests := []struct {
		name  string
		s     string
		quote byte
		want  bool
	}{
		{
			name:  "double quoted",
			s:     `"hello"`,
			quote: '"',
			want:  true,
		},
		{
			name:  "single quoted",
			s:     `'hello'`,
			quote: '\'',
			want:  true,
		},
		{
			name:  "not quoted",
			s:     "hello",
			quote: '"',
			want:  false,
		},
		{
			name:  "only start quote",
			s:     `"hello`,
			quote: '"',
			want:  false,
		},
		{
			name:  "single character",
			s:     `"`,
			quote: '"',
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isQuoted(tt.s, tt.quote); got != tt.want {
				t.Errorf("isQuoted() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseSecretExpiries(t *testing.T) {
	tests := []struct {
		name       string
		pairs      []string
		allowClear bool
		want       map[string]string
		wantErr    string
	}{
		{
			name:  "no pairs",
			pairs: nil,
			want:  map[string]string{},
		},
		{
			name:  "UTC time is kept",
			pairs: []string{"API_KEY=2027-01-31T00:00:00Z"},
			want:  map[string]string{"API_KEY": "2027-01-31T00:00:00Z"},
		},
		{
			name:  "offset time is converted to UTC",
			pairs: []string{"API_KEY=2027-01-31T10:30:00+02:00"},
			want:  map[string]string{"API_KEY": "2027-01-31T08:30:00Z"},
		},
		{
			name:  "fractional seconds are dropped",
			pairs: []string{"API_KEY=2027-01-31T10:30:00.5Z"},
			want:  map[string]string{"API_KEY": "2027-01-31T10:30:00Z"},
		},
		{
			name:  "date is midnight UTC",
			pairs: []string{"API_KEY=2027-01-31"},
			want:  map[string]string{"API_KEY": "2027-01-31T00:00:00Z"},
		},
		{
			name:       "empty time clears the expiry",
			pairs:      []string{"API_KEY="},
			allowClear: true,
			want:       map[string]string{"API_KEY": ""},
		},
		{
			name:    "empty time fails when clearing is not allowed",
			pairs:   []string{"API_KEY= "},
			wantErr: `--expires-at time for key "API_KEY" is empty; give a time or leave the key out`,
		},
		{
			name:  "spaces around key and time are trimmed",
			pairs: []string{" API_KEY = 2027-01-31 "},
			want:  map[string]string{"API_KEY": "2027-01-31T00:00:00Z"},
		},
		{
			name:  "last pair for a key wins",
			pairs: []string{"API_KEY=2027-01-31", "API_KEY=2027-02-28"},
			want:  map[string]string{"API_KEY": "2027-02-28T00:00:00Z"},
		},
		{
			name:       "several keys",
			pairs:      []string{"API_KEY=2027-01-31", "DB_PASS="},
			allowClear: true,
			want:       map[string]string{"API_KEY": "2027-01-31T00:00:00Z", "DB_PASS": ""},
		},
		{
			name:    "missing equals sign",
			pairs:   []string{"API_KEY"},
			wantErr: `invalid --expires-at value "API_KEY"; expected KEY=TIME`,
		},
		{
			name:    "empty key",
			pairs:   []string{"=2027-01-31"},
			wantErr: "key name cannot be empty",
		},
		{
			name:    "invalid key",
			pairs:   []string{"1KEY=2027-01-31"},
			wantErr: `key name "1KEY" is not a valid environment variable name`,
		},
		{
			name:    "time without zone",
			pairs:   []string{"API_KEY=2027-01-31T00:00:00"},
			wantErr: `invalid --expires-at time "2027-01-31T00:00:00" for key "API_KEY"; use RFC 3339 (2027-01-31T00:00:00Z) or a date (2027-01-31)`,
		},
		{
			name:    "not a time",
			pairs:   []string{"API_KEY=tomorrow"},
			wantErr: `invalid --expires-at time "tomorrow" for key "API_KEY"; use RFC 3339 (2027-01-31T00:00:00Z) or a date (2027-01-31)`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSecretExpiries(tt.pairs, tt.allowClear)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("ParseSecretExpiries() error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseSecretExpiries() unexpected error: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ParseSecretExpiries() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidateExpiryKeys(t *testing.T) {
	tests := []struct {
		name     string
		expiries map[string]string
		data     map[string]string
		wantErr  string
	}{
		{
			name: "no expiries",
			data: map[string]string{"API_KEY": "v"},
		},
		{
			name:     "every expiry key is in data",
			expiries: map[string]string{"API_KEY": "2027-01-31T00:00:00Z"},
			data:     map[string]string{"API_KEY": "v", "DB_PASS": "v"},
		},
		{
			name:     "expiry with nil data",
			expiries: map[string]string{"API_KEY": "2027-01-31T00:00:00Z"},
			wantErr:  `--expires-at key "API_KEY" is not in the secret data; add it with --data`,
		},
		{
			name:     "expiry with empty data",
			expiries: map[string]string{"API_KEY": ""},
			data:     map[string]string{},
			wantErr:  `--expires-at key "API_KEY" is not in the secret data; add it with --data`,
		},
		{
			name:     "first missing key by name is reported",
			expiries: map[string]string{"ZED": "", "OTHER": ""},
			data:     map[string]string{"API_KEY": "v"},
			wantErr:  `--expires-at key "OTHER" is not in the secret data; add it with --data`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateExpiryKeys(tt.data, tt.expiries)
			if tt.wantErr == "" && err != nil {
				t.Fatalf("ValidateExpiryKeys() unexpected error: %v", err)
			}
			if tt.wantErr != "" && (err == nil || err.Error() != tt.wantErr) {
				t.Fatalf("ValidateExpiryKeys() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestExpiryOnlyKeys(t *testing.T) {
	tests := []struct {
		name     string
		data     map[string]string
		expiries map[string]string
		want     []string
	}{
		{
			name: "no expiries",
			data: map[string]string{"A": "a"},
		},
		{
			name:     "every expiry has a value",
			data:     map[string]string{"A": "a"},
			expiries: map[string]string{"A": ""},
		},
		{
			name:     "expiry-only keys are sorted",
			data:     map[string]string{"B": "b"},
			expiries: map[string]string{"C": "", "B": "", "A": "2027-01-31T00:00:00Z"},
			want:     []string{"A", "C"},
		},
		{
			name:     "nil data",
			expiries: map[string]string{"A": ""},
			want:     []string{"A"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExpiryOnlyKeys(tt.data, tt.expiries)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ExpiryOnlyKeys() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPlanSecretKeyWrites(t *testing.T) {
	ptr := func(s string) *string { return &s }

	tests := []struct {
		name     string
		data     map[string]string
		stored   map[string]string
		expiries map[string]string
		want     []SecretKeyWrite
	}{
		{
			name: "nothing to write",
			want: []SecretKeyWrite{},
		},
		{
			name: "values only keep stored expiries",
			data: map[string]string{"B": "b", "A": "a"},
			want: []SecretKeyWrite{
				{Key: "A", Value: "a"},
				{Key: "B", Value: "b"},
			},
		},
		{
			name:     "value and expiry for the same key",
			data:     map[string]string{"A": "a"},
			expiries: map[string]string{"A": "2027-01-31T00:00:00Z"},
			want: []SecretKeyWrite{
				{Key: "A", Value: "a", ExpiresAt: ptr("2027-01-31T00:00:00Z")},
			},
		},
		{
			name:     "expiry only resends the stored value",
			stored:   map[string]string{"A": "stored"},
			expiries: map[string]string{"A": "2027-01-31T00:00:00Z"},
			want: []SecretKeyWrite{
				{Key: "A", Value: "stored", ExpiresAt: ptr("2027-01-31T00:00:00Z")},
			},
		},
		{
			name:     "empty expiry is sent to clear it",
			stored:   map[string]string{"A": "stored"},
			expiries: map[string]string{"A": ""},
			want: []SecretKeyWrite{
				{Key: "A", Value: "stored", ExpiresAt: ptr("")},
			},
		},
		{
			name:     "a new value wins over the stored one",
			data:     map[string]string{"A": "new"},
			stored:   map[string]string{"A": "stored"},
			expiries: map[string]string{"A": ""},
			want: []SecretKeyWrite{
				{Key: "A", Value: "new", ExpiresAt: ptr("")},
			},
		},
		{
			name:     "mixed keys are sorted",
			data:     map[string]string{"C": "c", "A": "a"},
			stored:   map[string]string{"B": "stored"},
			expiries: map[string]string{"B": "", "C": "2027-01-31T00:00:00Z"},
			want: []SecretKeyWrite{
				{Key: "A", Value: "a"},
				{Key: "B", Value: "stored", ExpiresAt: ptr("")},
				{Key: "C", Value: "c", ExpiresAt: ptr("2027-01-31T00:00:00Z")},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PlanSecretKeyWrites(tt.data, tt.stored, tt.expiries)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("PlanSecretKeyWrites() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
