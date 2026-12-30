package inputs

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/google/go-cmp/cmp"
)

func writeTestFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestResolveIntegrationSettings(t *testing.T) {
	entry := &platform.IntegrationCatalogEntry{ID: "demo", Fields: []platform.IntegrationField{
		{Name: "title", Type: "string"},
		{Name: "inbox", Type: "integer"},
		{Name: "greet", Type: "boolean"},
		{Name: "domains", Type: "string_list"},
		{Name: "groups", Type: "integer_list"},
		{Name: "theme", Type: "choice", Choices: []any{"light", "dark"}},
		{Name: "extra", Type: "object"},
		{Name: "token", Type: "string", Secret: true},
	}}
	const isCredential = `"token" is a credential, not a setting; give it to 'iai integrations connect'`
	tests := []struct {
		name    string
		sets    []string
		file    string
		want    string
		wantErr string
	}{
		{name: "nothing given", want: `{}`},
		{
			name: "typed values",
			sets: []string{
				"title=a=b", "inbox=-1001234567890", "greet=false", `domains=["a","b"]`,
				"groups=[1,2]", "theme=dark", `extra={"n":1}`,
			},
			want: `{"domains":["a","b"],"extra":{"n":1},"greet":false,"groups":[1,2],` +
				`"inbox":-1001234567890,"theme":"dark","title":"a=b"}`,
		},
		{name: "a string stays a string", sets: []string{"title=123"}, want: `{"title":"123"}`},
		{name: "json file", file: `{"inbox":3}`, want: `{"inbox":3}`},
		{
			name: "set wins over the yaml file",
			sets: []string{"title=new"}, file: "title: old\ndomains: [a]\n",
			want: `{"domains":["a"],"title":"new"}`,
		},
		{name: "empty file", file: "null", sets: []string{"inbox=1"}, want: `{"inbox":1}`},
		{name: "no equals", sets: []string{"title"}, wantErr: "invalid --set: expected key=value"},
		{
			name: "unknown setting", sets: []string{"nope=1"},
			wantErr: `demo has no setting "nope" — see 'iai integrations catalog demo'`,
		},
		{name: "credential in --set", sets: []string{"token=s3cret"}, wantErr: isCredential},
		{name: "credential in the file", file: "token: s3cret", wantErr: isCredential},
		{
			name: "bad integer", sets: []string{"inbox=x"},
			wantErr: `setting "inbox" must be an integer`,
		},
		{
			name: "bad boolean", sets: []string{"greet=yes"},
			wantErr: `setting "greet" must be true or false`,
		},
		{
			name: "bad list", sets: []string{"domains=a,b"},
			wantErr: `setting "domains" must be a JSON list of strings, such as ["a","b"]`,
		},
		{
			name: "bad integer list", sets: []string{`groups=["a"]`},
			wantErr: `setting "groups" must be a JSON list of integers, such as [1,2]`,
		},
		{
			name: "bad choice", sets: []string{"theme=neon"},
			wantErr: `setting "theme" must be one of light, dark`,
		},
		{
			name: "bad object", sets: []string{"extra=[1]"},
			wantErr: `setting "extra" must be a JSON object`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := ""
			if tt.file != "" {
				path = writeTestFile(t, tt.file)
			}
			settings, err := ResolveIntegrationSettings(entry, tt.sets, path)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, _ := json.Marshal(settings)
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestResolveIntegrationCredentials(t *testing.T) {
	const secret = "s3cret"
	file := writeTestFile(t, secret+"\n")
	empty := writeTestFile(t, "\n")
	entry := func(fields ...platform.IntegrationField) *platform.IntegrationCatalogEntry {
		return &platform.IntegrationCatalogEntry{ID: "demo", Fields: fields}
	}
	title := platform.IntegrationField{Name: "title"}
	token := platform.IntegrationField{
		Name: "token", Label: "Bot token", Secret: true, Required: true,
	}
	key := platform.IntegrationField{Name: "key", Secret: true, Required: true}
	optional := platform.IntegrationField{Name: "optional", Secret: true}
	answer := func(label string) (string, error) { return "answer to " + label, nil }

	tests := []struct {
		name    string
		entry   *platform.IntegrationCatalogEntry
		files   []string
		stdin   io.Reader
		prompt  func(string) (string, error)
		want    map[string]string
		wantErr string
	}{
		{name: "no credentials", entry: entry(title), want: map[string]string{}},
		{
			name: "stdin fills the only secret", entry: entry(title, token),
			stdin: strings.NewReader(secret + "\n"), want: map[string]string{"token": secret},
		},
		{
			name: "stdin prefers the required secret", entry: entry(optional, token),
			stdin: strings.NewReader(secret), want: map[string]string{"token": secret},
		},
		{
			name: "stdin fills what a file left", entry: entry(token, key),
			files: []string{"token=@" + file}, stdin: strings.NewReader("k"),
			want: map[string]string{"token": secret, "key": "k"},
		},
		{
			name:    "stdin is ambiguous",
			entry:   entry(token, key),
			stdin:   strings.NewReader(secret),
			wantErr: "--credential-stdin fits one credential, but demo takes token, key; pass them with --credential name=@file",
		},
		{
			name: "stdin has nowhere to go", entry: entry(title), stdin: strings.NewReader(secret),
			wantErr: "demo takes no credential from --credential-stdin",
		},
		{
			name: "empty stdin", entry: entry(token), stdin: strings.NewReader("\n"),
			wantErr: `credential "token" is empty`,
		},
		{
			name: "files", entry: entry(token, key),
			files: []string{"token=@" + file, "key=@" + file},
			want:  map[string]string{"token": secret, "key": secret},
		},
		{
			name: "empty file", entry: entry(token), files: []string{"token=@" + empty},
			wantErr: `credential "token" is empty`,
		},
		{
			name:    "plain value is refused without repeating it",
			entry:   entry(token),
			files:   []string{"token=" + secret},
			wantErr: "invalid --credential: expected name=@file; a credential is never passed as a plain value",
		},
		{
			name:    "bare value is refused without repeating it",
			entry:   entry(token),
			files:   []string{secret},
			wantErr: "invalid --credential: expected name=@file; a credential is never passed as a plain value",
		},
		{
			name:    "plain value holding =@ is refused without repeating it",
			entry:   entry(token),
			files:   []string{"token=" + secret + "=@x"},
			wantErr: "invalid --credential: expected name=@file; a credential is never passed as a plain value",
		},
		{
			name: "a setting is not a credential", entry: entry(title, token),
			files:   []string{"title=@" + file},
			wantErr: `demo has no credential "title" — see 'iai integrations catalog demo'`,
		},
		{
			name: "asks for the required ones", entry: entry(token, optional, key),
			files: []string{"key=@" + file}, prompt: answer,
			want: map[string]string{"token": "answer to Bot token", "key": secret},
		},
		{
			name: "empty answer", entry: entry(token),
			prompt:  func(string) (string, error) { return "", nil },
			wantErr: `credential "token" is empty`,
		},
		{
			name:    "nobody to ask",
			entry:   entry(token, optional, key),
			wantErr: "missing credentials: token, key; pass each with --credential name=@file, or a single one with --credential-stdin",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolveIntegrationCredentials(tt.entry, IntegrationCredentialSource{
				Files: tt.files, Stdin: tt.stdin, Prompt: tt.prompt,
			})
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("credentials (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseIntegrationRunMetadata(t *testing.T) {
	tests := []struct {
		pairs   []string
		want    map[string]any
		wantErr bool
	}{
		{nil, map[string]any{}, false},
		{
			[]string{"env=dev", "q=a=b", "empty="},
			map[string]any{"env": "dev", "q": "a=b", "empty": ""},
			false,
		},
		{[]string{"env"}, nil, true},
		{[]string{"=dev"}, nil, true},
	}
	for _, tt := range tests {
		got, err := ParseIntegrationRunMetadata(tt.pairs)
		if (err != nil) != tt.wantErr {
			t.Errorf("%v: error = %v", tt.pairs, err)
		}
		if diff := cmp.Diff(tt.want, got); diff != "" {
			t.Errorf("%v (-want +got):\n%s", tt.pairs, diff)
		}
	}
}

func TestResolveReplyText(t *testing.T) {
	tests := []struct {
		name, text string
		stdin      io.Reader
		want       string
		wantErr    bool
	}{
		{name: "flag", text: "Hi", want: "Hi"},
		{name: "stdin keeps its lines", stdin: strings.NewReader("Hi\n\nBye\n"), want: "Hi\n\nBye"},
		{name: "blank flag", text: " ", wantErr: true},
		{name: "empty stdin", stdin: strings.NewReader("\n"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolveReplyText(tt.text, tt.stdin)
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("got %q, %v", got, err)
			}
		})
	}
}
