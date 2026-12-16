package platform

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// scripted answers each request with the next status and counts requests per path.
type scripted struct {
	statuses []int
	calls    map[string]int
}

func (s *scripted) RoundTrip(r *http.Request) (*http.Response, error) {
	s.calls[r.URL.Path]++
	status := http.StatusOK
	if len(s.statuses) > 0 {
		status, s.statuses = s.statuses[0], s.statuses[1:]
	}
	body := `{"organizations":[{"id":"org-1","name":"Acme"}],"projects":[{"id":"proj-1","name":"Support"}]}`
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}

func newScriptedClient(t *testing.T, statuses ...int) (*APIClient, *scripted) {
	rt := &scripted{statuses: statuses, calls: map[string]int{}}
	c, err := NewAPIClient("http://platform.test", time.Second, "token", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	c.httpClient.Transport = rt
	c.UseNameCache(t.TempDir())
	return c, rt
}

func TestNameCache(t *testing.T) {
	tests := []struct {
		name     string
		age      time.Duration // age of a pre-seeded cache entry; 0 means no entry
		wantList int           // list calls the second resolution makes
	}{
		{"cold cache lists", 0, 2},
		{"fresh entry skips listing", time.Minute, 0},
		{"expired entry lists again", nameCacheTTL + time.Second, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, rt := newScriptedClient(t)
			if tt.age > 0 {
				c.storeId("org:acme", "org-1")
				c.storeId("project:org-1:support", "proj-1")
				entries := c.readNameCache()
				for k, e := range entries {
					e.At = time.Now().Add(-tt.age).Unix()
					entries[k] = e
				}
				writeEntries(t, c, entries)
			}
			orgId, projectId, err := c.GetProjectId(context.Background(), "ACME", "support")
			got := [4]any{
				orgId,
				projectId,
				err,
				rt.calls["/api/v1/session/organizations"] + rt.calls["/api/v1/session/organizations/org-1/projects"],
			}
			if want := [4]any{"org-1", "proj-1", nil, tt.wantList}; got != want {
				t.Fatalf("got %v, want %v", got, want)
			}
		})
	}
}

func TestNameCacheDroppedOn404(t *testing.T) {
	c, _ := newScriptedClient(t, http.StatusOK, http.StatusOK, http.StatusNotFound)
	ctx := context.Background()
	if _, _, err := c.GetProjectId(ctx, "Acme", "Support"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.GetProjectId(ctx, "Acme", "Support"); err != nil {
		t.Fatal(err)
	}
	req, _ := c.newRequest(ctx, http.MethodGet, "/api/v1/traces/x")
	resp, err := c.do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if n := len(c.readNameCache()); n != 0 {
		t.Fatalf("cache has %d entries after a 404, want 0", n)
	}
}

func writeEntries(t *testing.T, c *APIClient, entries map[string]nameCacheEntry) {
	t.Helper()
	data, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(c.nameCachePath, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestDoRetries429(t *testing.T) {
	retryBaseDelay = time.Millisecond
	tests := []struct {
		name     string
		statuses []int
		want     [2]int // final status, requests sent
	}{
		{"200 first try", []int{200}, [2]int{200, 1}},
		{"429 then 200", []int{429, 200}, [2]int{200, 2}},
		{"retries exhausted", []int{429, 429, 429, 429, 429, 200}, [2]int{429, maxRetries + 1}},
		{"other errors not retried", []int{500, 200}, [2]int{500, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, rt := newScriptedClient(t, tt.statuses...)
			req, _ := c.newJSONRequest(
				context.Background(),
				http.MethodPost,
				"/api/v1/x",
				map[string]string{"a": "b"},
			)
			resp, err := c.do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if got := [2]int{resp.StatusCode, rt.calls["/api/v1/x"]}; got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRetryDelay(t *testing.T) {
	retryBaseDelay = time.Second
	tests := []struct {
		retryAfter string
		attempt    int
		min, max   time.Duration
	}{
		{"3", 0, 3 * time.Second, 3 * time.Second},
		{"600", 0, 30 * time.Second, 30 * time.Second},
		{"", 0, time.Second, 1500 * time.Millisecond},
		{"", 2, 4 * time.Second, 6 * time.Second},
		{"Wed, 21 Oct 2015 07:28:00 GMT", 1, 2 * time.Second, 3 * time.Second},
	}
	for _, tt := range tests {
		if d := retryDelay(tt.retryAfter, tt.attempt); d < tt.min || d > tt.max {
			t.Errorf(
				"retryDelay(%q, %d) = %v, want [%v, %v]",
				tt.retryAfter,
				tt.attempt,
				d,
				tt.min,
				tt.max,
			)
		}
	}
}
