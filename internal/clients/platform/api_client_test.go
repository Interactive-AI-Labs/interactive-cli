package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-querystring/query"
)

func TestNewAPIClient(t *testing.T) {
	t.Run("creates client with cookies", func(t *testing.T) {
		cookies := []*http.Cookie{{Name: "session", Value: "abc123"}}
		client, err := NewAPIClient("https://api.example.com", 30*time.Second, "", "", cookies)
		if err != nil {
			t.Fatalf("NewAPIClient() error = %v", err)
		}
		if client == nil {
			t.Fatal("expected non-nil client")
		}
		if client.isApiKeyMode {
			t.Error("expected isApiKeyMode to be false")
		}
	})

	t.Run("creates client with token", func(t *testing.T) {
		client, err := NewAPIClient(
			"https://api.example.com",
			30*time.Second,
			"fake-token",
			"",
			nil,
		)
		if err != nil {
			t.Fatalf("NewAPIClient() error = %v", err)
		}
		if client == nil {
			t.Fatal("expected non-nil client")
		}
		if client.token != "fake-token" {
			t.Errorf("token = %q, want %q", client.token, "fake-token")
		}
		if client.isApiKeyMode {
			t.Error("expected isApiKeyMode to be false when using token")
		}
	})

	t.Run("token disables api key mode even with api key present", func(t *testing.T) {
		// When both token and api key are provided, token takes precedence
		// and isApiKeyMode should be false (skipping validateApiKey call).
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("no HTTP calls expected when token is present")
		}))
		defer server.Close()

		client, err := NewAPIClient(server.URL, 5*time.Second, "fake-token", "fake-api-key", nil)
		if err != nil {
			t.Fatalf("NewAPIClient() error = %v", err)
		}
		if client.isApiKeyMode {
			t.Error("expected isApiKeyMode to be false when token is set")
		}
	})

	t.Run("returns error with no auth", func(t *testing.T) {
		_, err := NewAPIClient("https://api.example.com", 30*time.Second, "", "", nil)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "no authentication method available") {
			t.Errorf("error should mention 'no authentication method available', got: %v", err)
		}
	})
}

func TestAPIClientGetOrgIdByName(t *testing.T) {
	t.Run("returns error for empty name", func(t *testing.T) {
		cookies := []*http.Cookie{{Name: "session", Value: "abc123"}}
		client, err := NewAPIClient("https://api.example.com", 30*time.Second, "", "", cookies)
		if err != nil {
			t.Fatalf("NewAPIClient() error = %v", err)
		}

		ctx := context.Background()
		_, err = client.GetOrgIdByName(ctx, "")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "organization name cannot be empty") {
			t.Errorf("error should mention 'organization name cannot be empty', got: %v", err)
		}
	})

	t.Run("trims whitespace", func(t *testing.T) {
		cookies := []*http.Cookie{{Name: "session", Value: "abc123"}}
		client, err := NewAPIClient("https://api.example.com", 30*time.Second, "", "", cookies)
		if err != nil {
			t.Fatalf("NewAPIClient() error = %v", err)
		}

		ctx := context.Background()
		_, err = client.GetOrgIdByName(ctx, "   ")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "organization name cannot be empty") {
			t.Errorf("error should mention 'organization name cannot be empty', got: %v", err)
		}
	})
}

func TestAPIClientGetProjectByName(t *testing.T) {
	t.Run("returns error for empty name", func(t *testing.T) {
		cookies := []*http.Cookie{{Name: "session", Value: "abc123"}}
		client, err := NewAPIClient("https://api.example.com", 30*time.Second, "", "", cookies)
		if err != nil {
			t.Fatalf("NewAPIClient() error = %v", err)
		}

		ctx := context.Background()
		_, err = client.GetProjectByName(ctx, "org-123", "")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "project name cannot be empty") {
			t.Errorf("error should mention 'project name cannot be empty', got: %v", err)
		}
	})

	t.Run("trims whitespace", func(t *testing.T) {
		cookies := []*http.Cookie{{Name: "session", Value: "abc123"}}
		client, err := NewAPIClient("https://api.example.com", 30*time.Second, "", "", cookies)
		if err != nil {
			t.Fatalf("NewAPIClient() error = %v", err)
		}

		ctx := context.Background()
		_, err = client.GetProjectByName(ctx, "org-123", "   ")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "project name cannot be empty") {
			t.Errorf("error should mention 'project name cannot be empty', got: %v", err)
		}
	})
}

func TestAPIClientGetProjectId(t *testing.T) {
	t.Run("returns error for empty org name", func(t *testing.T) {
		cookies := []*http.Cookie{{Name: "session", Value: "abc123"}}
		client, err := NewAPIClient("https://api.example.com", 30*time.Second, "", "", cookies)
		if err != nil {
			t.Fatalf("NewAPIClient() error = %v", err)
		}

		ctx := context.Background()
		_, _, err = client.GetProjectId(ctx, "", "project")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "organization name cannot be empty") {
			t.Errorf("error should mention 'organization name cannot be empty', got: %v", err)
		}
	})

	t.Run("returns error for empty project name", func(t *testing.T) {
		cookies := []*http.Cookie{{Name: "session", Value: "abc123"}}
		client, err := NewAPIClient("https://api.example.com", 30*time.Second, "", "", cookies)
		if err != nil {
			t.Fatalf("NewAPIClient() error = %v", err)
		}

		ctx := context.Background()
		_, _, err = client.GetProjectId(ctx, "org", "")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "project name cannot be empty") {
			t.Errorf("error should mention 'project name cannot be empty', got: %v", err)
		}
	})

	t.Run("trims whitespace", func(t *testing.T) {
		cookies := []*http.Cookie{{Name: "session", Value: "abc123"}}
		client, err := NewAPIClient("https://api.example.com", 30*time.Second, "", "", cookies)
		if err != nil {
			t.Fatalf("NewAPIClient() error = %v", err)
		}

		ctx := context.Background()
		_, _, err = client.GetProjectId(ctx, "  ", "  ")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestAPIClientSearchObservations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/platform/v1/organizations/org-1/projects/proj-1/observations" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		query := r.URL.Query()
		if query.Get("from_start_time") != "2025-01-01T00:00:00Z" {
			t.Fatalf("from_start_time = %q", query.Get("from_start_time"))
		}
		if query.Get("limit") != "20" {
			t.Fatalf("limit = %q", query.Get("limit"))
		}
		if query.Get("trace_id") != "trace-1" {
			t.Fatalf("trace_id = %q", query.Get("trace_id"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(
			w,
			`{"success":true,"data":{"observations":[{"id":"obs-1","trace_id":"trace-1"}],"meta":{"next_cursor":"cursor-2"}}}`,
		)
	}))
	defer server.Close()

	client, err := NewAPIClient(
		server.URL,
		5*time.Second,
		"",
		"",
		[]*http.Cookie{{Name: "session", Value: "abc"}},
	)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	observations, meta, _, err := client.SearchObservations(
		context.Background(),
		"org-1",
		"proj-1",
		ObservationSearchOptions{
			FromTimestamp: "2025-01-01T00:00:00Z",
			Limit:         20,
			TraceID:       "trace-1",
		},
	)
	if err != nil {
		t.Fatalf("SearchObservations() error = %v", err)
	}
	if len(observations) != 1 || observations[0].ID != "obs-1" {
		t.Fatalf("unexpected observations: %#v", observations)
	}
	if meta.NextCursor != "cursor-2" {
		t.Fatalf("next cursor = %q", meta.NextCursor)
	}
}

func TestAPIClientListSessions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/platform/v1/organizations/org-1/projects/proj-1/sessions" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("page") != "2" {
			t.Fatalf("page = %q", r.URL.Query().Get("page"))
		}
		_, _ = io.WriteString(
			w,
			`{"success":true,"data":{"sessions":[{"id":"sess-1"}],"meta":{"page":2,"limit":10,"total_items":11,"total_pages":2}}}`,
		)
	}))
	defer server.Close()

	client, err := NewAPIClient(
		server.URL,
		5*time.Second,
		"",
		"",
		[]*http.Cookie{{Name: "session", Value: "abc"}},
	)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	sessions, meta, _, err := client.ListSessions(
		context.Background(),
		"org-1",
		"proj-1",
		SessionListOptions{Page: 2, Limit: 10},
	)
	if err != nil {
		t.Fatalf("ListSessions() error = %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != "sess-1" {
		t.Fatalf("unexpected sessions: %#v", sessions)
	}
	if meta.Page != 2 || meta.TotalItems != 11 {
		t.Fatalf("unexpected meta: %#v", meta)
	}
}

func TestAPIClientListScores(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/platform/v1/organizations/org-1/projects/proj-1/scores" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		query := r.URL.Query()
		if query.Get("cursor") != "cursor-1" {
			t.Fatalf("cursor = %q", query.Get("cursor"))
		}
		if query.Get("trace_id") != "trace-1" {
			t.Fatalf("trace_id = %q", query.Get("trace_id"))
		}
		if query.Get("trace_tag") != "tag-1" {
			t.Fatalf("trace_tag = %q", query.Get("trace_tag"))
		}
		_, _ = io.WriteString(
			w,
			`{"success":true,"data":{"scores":[{"id":"score-1","value":0.95}],"meta":{"next_cursor":"cursor-2"}}}`,
		)
	}))
	defer server.Close()

	client, err := NewAPIClient(
		server.URL,
		5*time.Second,
		"",
		"",
		[]*http.Cookie{{Name: "session", Value: "abc"}},
	)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	scores, meta, _, err := client.ListScores(
		context.Background(),
		"org-1",
		"proj-1",
		ScoreListOptions{
			Cursor:    "cursor-1",
			TraceID:   "trace-1",
			TraceTags: []string{"tag-1"},
		},
	)
	if err != nil {
		t.Fatalf("ListScores() error = %v", err)
	}
	if len(scores) != 1 || scores[0].ID != "score-1" {
		t.Fatalf("unexpected scores: %#v", scores)
	}
	if meta.NextCursor != "cursor-2" {
		t.Fatalf("next cursor = %q", meta.NextCursor)
	}
}

func TestAPIClientCreateScoreAndDeleteTraces(t *testing.T) {
	var capturedCreateBody ScoreCreateBody
	var capturedDeleteBody string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/validate-api-key":
			w.Header().Set("x-org-id", "org-1")
			w.Header().Set("x-org-name", "Org 1")
			w.Header().Set("x-project-id", "proj-1")
			w.Header().Set("x-project-name", "Project 1")
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && r.URL.Path == "/api/platform/v1/organizations/org-1/projects/proj-1/scores":
			body, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(body, &capturedCreateBody); err != nil {
				t.Fatalf("failed to decode create body: %v", err)
			}
			_, _ = io.WriteString(
				w,
				`{"success":true,"data":{"id":"score-1"}}`,
			)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/platform/v1/organizations/org-1/projects/proj-1/traces":
			body, _ := io.ReadAll(r.Body)
			capturedDeleteBody = strings.TrimSpace(string(body))
			_, _ = io.WriteString(w, `{"success":true,"message":"Deleted 2 traces."}`)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client, err := NewAPIClient(server.URL, 5*time.Second, "", "api-key", nil)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	score, _, err := client.CreateScore(context.Background(), "org-1", "proj-1", ScoreCreateBody{
		Name:    "quality",
		TraceID: "trace-1",
		Value:   1,
	})
	if err != nil {
		t.Fatalf("CreateScore() error = %v", err)
	}
	if score.ID != "score-1" || score.Name != "quality" || score.TraceID != "trace-1" {
		t.Fatalf("score = %#v", score)
	}
	if capturedCreateBody.TraceID != "trace-1" || capturedCreateBody.Name != "quality" {
		t.Fatalf("captured create body = %#v", capturedCreateBody)
	}

	message, err := client.DeleteTraces(
		context.Background(),
		"org-1",
		"proj-1",
		BulkTraceDeleteBody{
			TraceIDs: []string{"trace-1", "trace-2"},
		},
	)
	if err != nil {
		t.Fatalf("DeleteTraces() error = %v", err)
	}
	if message != "Deleted 2 traces." {
		t.Fatalf("message = %q", message)
	}
	if want := `{"trace_ids":["trace-1","trace-2"]}`; capturedDeleteBody != want {
		t.Fatalf("delete body = %s, want %s", capturedDeleteBody, want)
	}
}

func TestAPIClientGetSession(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/platform/v1/organizations/org-1/projects/proj-1/sessions/sess-1" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("fields") != "core,traces" {
			t.Fatalf("fields = %q", r.URL.Query().Get("fields"))
		}
		_, _ = io.WriteString(
			w,
			`{"success":true,"data":{"session":{"id":"sess-1","created_at":"2025-01-01T00:00:00Z","traces":[{"id":"trace-1","name":"t1"}]}}}`,
		)
	}))
	defer server.Close()

	client, err := NewAPIClient(
		server.URL,
		5*time.Second,
		"",
		"",
		[]*http.Cookie{{Name: "session", Value: "abc"}},
	)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	session, _, err := client.GetSession(
		context.Background(),
		"org-1",
		"proj-1",
		"sess-1",
		"core,traces",
	)
	if err != nil {
		t.Fatalf("GetSession() error = %v", err)
	}
	if session.ID != "sess-1" {
		t.Fatalf("session ID = %q", session.ID)
	}
	if len(session.Traces) != 1 || session.Traces[0].ID != "trace-1" {
		t.Fatalf("unexpected traces: %#v", session.Traces)
	}
}

func TestAPIClientDeleteScore(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/validate-api-key":
			w.Header().Set("x-org-id", "org-1")
			w.Header().Set("x-org-name", "Org 1")
			w.Header().Set("x-project-id", "proj-1")
			w.Header().Set("x-project-name", "Project 1")
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/platform/v1/organizations/org-1/projects/proj-1/scores/score-1":
			_, _ = io.WriteString(w, `{"success":true,"message":"Score deleted."}`)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client, err := NewAPIClient(server.URL, 5*time.Second, "", "api-key", nil)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	message, err := client.DeleteScore(context.Background(), "org-1", "proj-1", "score-1")
	if err != nil {
		t.Fatalf("DeleteScore() error = %v", err)
	}
	if message != "Score deleted." {
		t.Fatalf("message = %q", message)
	}
}

func TestAPIClientDeleteTrace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/validate-api-key":
			w.Header().Set("x-org-id", "org-1")
			w.Header().Set("x-org-name", "Org 1")
			w.Header().Set("x-project-id", "proj-1")
			w.Header().Set("x-project-name", "Project 1")
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/platform/v1/organizations/org-1/projects/proj-1/traces/trace-1":
			_, _ = io.WriteString(w, `{"success":true,"message":"Trace deleted."}`)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client, err := NewAPIClient(server.URL, 5*time.Second, "", "api-key", nil)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	message, err := client.DeleteTrace(context.Background(), "org-1", "proj-1", "trace-1")
	if err != nil {
		t.Fatalf("DeleteTrace() error = %v", err)
	}
	if message != "Trace deleted." {
		t.Fatalf("message = %q", message)
	}
}

func TestAPIClientListMetricsDailySuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/platform/v1/organizations/org-1/projects/proj-1/metrics/daily" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		query := r.URL.Query()
		if query.Get("from_timestamp") != "2025-01-01T00:00:00Z" {
			t.Fatalf("from_timestamp = %q", query.Get("from_timestamp"))
		}
		if query.Get("trace_name") != "my-trace" {
			t.Fatalf("trace_name = %q", query.Get("trace_name"))
		}
		_, _ = io.WriteString(
			w,
			`{"success":true,"data":{"metrics":[{"date":"2025-01-01","count_traces":10,"count_observations":50,"total_cost":1.5}],"meta":{"page":1,"limit":50,"total_items":1,"total_pages":1}}}`,
		)
	}))
	defer server.Close()

	client, err := NewAPIClient(
		server.URL,
		5*time.Second,
		"",
		"",
		[]*http.Cookie{{Name: "session", Value: "abc"}},
	)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	metrics, meta, _, err := client.ListMetricsDaily(
		context.Background(),
		"org-1",
		"proj-1",
		MetricsDailyOptions{
			FromTimestamp: "2025-01-01T00:00:00Z",
			TraceName:     "my-trace",
		},
	)
	if err != nil {
		t.Fatalf("ListMetricsDaily() error = %v", err)
	}
	if len(metrics) != 1 || metrics[0].Date != "2025-01-01" {
		t.Fatalf("unexpected metrics: %#v", metrics)
	}
	if meta.Page != 1 || meta.TotalItems != 1 {
		t.Fatalf("unexpected meta: %#v", meta)
	}
}

func TestAPIClientListMetricsDailyReturnsServerMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"success":false,"error":{"message":"bad filter"}}`)
	}))
	defer server.Close()

	client, err := NewAPIClient(
		server.URL,
		5*time.Second,
		"",
		"",
		[]*http.Cookie{{Name: "session", Value: "abc"}},
	)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	_, _, _, err = client.ListMetricsDaily(
		context.Background(),
		"org-1",
		"proj-1",
		MetricsDailyOptions{},
	)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "bad filter") {
		t.Fatalf("error = %v, want extracted server message", err)
	}
}

func TestAPIClientListPromptVersions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want GET", r.Method)
		}
		if r.URL.EscapedPath() != "/api/platform/v1/projects/proj-1/prompts/routines/by-name/my%2Froutine/versions" {
			t.Fatalf("path = %s", r.URL.EscapedPath())
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(
			w,
			`{"success":true,"data":{"promptVersions":[`+
				`{"version":2,"commitMessage":"add identity check","createdAt":"2026-09-03T14:06:49.772Z",`+
				`"createdBy":"cmqf92wgu0115su07j8p600o8","creator":"Daniel Loefgren"},`+
				`{"version":1,"commitMessage":null,"createdAt":"2026-08-27T09:41:00.000Z",`+
				`"createdBy":"cmmjdzmai00uozn079s95gbnf"}`+
				`],"totalCount":2}}`,
		)
	}))
	defer server.Close()

	client, err := NewAPIClient(
		server.URL,
		5*time.Second,
		"",
		"",
		[]*http.Cookie{{Name: "session", Value: "abc"}},
	)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	versions, err := client.ListPromptVersions(
		context.Background(), "proj-1", "routines", "my/routine",
	)
	if err != nil {
		t.Fatalf("ListPromptVersions() error = %v", err)
	}
	if len(versions) != 2 {
		t.Fatalf("got %d versions, want 2", len(versions))
	}
	if versions[0].CommitMessage != "add identity check" {
		t.Fatalf("commit message = %q", versions[0].CommitMessage)
	}
	if versions[0].Creator != "Daniel Loefgren" || versions[0].CreatedAt == "" {
		t.Fatalf("unexpected metadata: %#v", versions[0])
	}
	if versions[1].CommitMessage != "" || versions[1].Creator != "" {
		t.Fatalf("expected empty metadata on version 1: %#v", versions[1])
	}
}

func TestAPIClientListPromptVersionsAPIKeyMode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/validate-api-key":
			w.Header().Set("x-org-id", "org-1")
			w.Header().Set("x-org-name", "Org 1")
			w.Header().Set("x-project-id", "proj-1")
			w.Header().Set("x-project-name", "Project 1")
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/api/platform/v1/projects/proj-1/prompts/routines":
			_, _ = io.WriteString(
				w,
				`{"success":true,"data":{"prompts":[`+
					`{"name":"other","versions":[9]},`+
					`{"name":"my-routine","versions":[1,2]}`+
					`],"totalCount":2}}`,
			)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client, err := NewAPIClient(server.URL, 5*time.Second, "", "api-key", nil)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	versions, err := client.ListPromptVersions(
		context.Background(), "proj-1", "routines", "my-routine",
	)
	if err != nil {
		t.Fatalf("ListPromptVersions() error = %v", err)
	}
	want := []PromptVersionMeta{{Version: 1}, {Version: 2}}
	if !reflect.DeepEqual(versions, want) {
		t.Fatalf("versions = %#v, want %#v", versions, want)
	}
}

func TestAPIClientListPromptsGenericSendsFolder(t *testing.T) {
	var gotInput map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.Unmarshal([]byte(r.URL.Query().Get("input")), &gotInput); err != nil {
			t.Fatalf("decoding input param: %v", err)
		}
		_, _ = io.WriteString(w, `{"success":true,"data":{"prompts":[],"totalCount":0}}`)
	}))
	defer server.Close()

	client, err := NewAPIClient(
		server.URL,
		5*time.Second,
		"",
		"",
		[]*http.Cookie{{Name: "session", Value: "abc"}},
	)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	if _, err := client.ListPrompts(
		context.Background(), "proj-1", "", PromptListOptions{Subfolder: "my-folder"},
	); err != nil {
		t.Fatalf("ListPrompts() error = %v", err)
	}

	if gotInput["folder"] != "prompts" {
		t.Fatalf("folder = %v, want \"prompts\"", gotInput["folder"])
	}
	if gotInput["subfolder"] != "my-folder" {
		t.Fatalf("subfolder = %v, want \"my-folder\"", gotInput["subfolder"])
	}
}

func TestAPIClientListPromptVersionsEmptyHistory(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"success":true,"data":{"promptVersions":[],"totalCount":0}}`)
	}))
	defer server.Close()

	client, err := NewAPIClient(
		server.URL,
		5*time.Second,
		"",
		"",
		[]*http.Cookie{{Name: "session", Value: "abc"}},
	)
	if err != nil {
		t.Fatalf("NewAPIClient() error = %v", err)
	}

	versions, err := client.ListPromptVersions(
		context.Background(), "proj-1", "routines", "missing",
	)
	if err != nil {
		t.Fatalf("ListPromptVersions() error = %v", err)
	}
	if len(versions) != 0 {
		t.Fatalf("got %d versions, want 0", len(versions))
	}
}

func TestAPIClientCreatePromptSendsCommitMessage(t *testing.T) {
	tests := []struct {
		name          string
		commitMessage string
		wantPresent   bool
		wantValue     string
	}{
		{
			name:          "message is sent when set",
			commitMessage: "add identity check",
			wantPresent:   true,
			wantValue:     "add identity check",
		},
		{
			name:          "key is omitted when empty",
			commitMessage: "",
			wantPresent:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Decoded loosely: a typed decode cannot tell an absent key from an empty string.
			var gotBody map[string]any
			server := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost {
						t.Fatalf("method = %s, want POST", r.Method)
					}
					if r.URL.Path != "/api/platform/v1/projects/proj-1/prompts/routines" {
						t.Fatalf("path = %s", r.URL.Path)
					}
					body, err := io.ReadAll(r.Body)
					if err != nil {
						t.Fatalf("reading body: %v", err)
					}
					if err := json.Unmarshal(body, &gotBody); err != nil {
						t.Fatalf("decoding body: %v", err)
					}
					_, _ = io.WriteString(
						w,
						`{"success":true,"data":{"id":"p-1","name":"routines/my-routine","version":2}}`,
					)
				}),
			)
			defer server.Close()

			client, err := NewAPIClient(
				server.URL,
				5*time.Second,
				"",
				"",
				[]*http.Cookie{{Name: "session", Value: "abc"}},
			)
			if err != nil {
				t.Fatalf("NewAPIClient() error = %v", err)
			}

			prompt, err := client.CreatePrompt(
				context.Background(), "proj-1", "routines", CreatePromptBody{
					Name:          "my-routine",
					Prompt:        "do the thing",
					CommitMessage: tt.commitMessage,
				},
			)
			if err != nil {
				t.Fatalf("CreatePrompt() error = %v", err)
			}
			if prompt.Version != 2 {
				t.Fatalf("version = %d, want 2", prompt.Version)
			}

			got, present := gotBody["commitMessage"]
			if present != tt.wantPresent {
				t.Fatalf("commitMessage present = %v, want %v", present, tt.wantPresent)
			}
			if tt.wantPresent && got != tt.wantValue {
				t.Fatalf("commitMessage = %v, want %q", got, tt.wantValue)
			}
		})
	}
}

func TestAPIClientListPromptVersionsAPIKeyModeScanCap(t *testing.T) {
	tests := []struct {
		name      string
		promptQty int
		wantErr   string
	}{
		{name: "under the cap reports not found", promptQty: 3},
		{
			name:      "at the cap says the search was capped",
			promptQty: promptScanLimit,
			wantErr:   "could not search this project's prompts under API-key authentication",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/api/v1/validate-api-key" {
						w.Header().Set("x-org-id", "org-1")
						w.Header().Set("x-org-name", "Org 1")
						w.Header().Set("x-project-id", "proj-1")
						w.Header().Set("x-project-name", "Project 1")
						w.WriteHeader(http.StatusOK)
						return
					}
					rows := make([]string, tt.promptQty)
					for i := range rows {
						rows[i] = fmt.Sprintf(`{"name":"other-%d","versions":[1]}`, i)
					}
					_, _ = io.WriteString(
						w,
						`{"success":true,"data":{"prompts":[`+strings.Join(rows, ",")+
							`],"totalCount":`+strconv.Itoa(tt.promptQty)+`}}`,
					)
				}),
			)
			defer server.Close()

			client, err := NewAPIClient(server.URL, 5*time.Second, "", "api-key", nil)
			if err != nil {
				t.Fatalf("NewAPIClient() error = %v", err)
			}

			versions, err := client.ListPromptVersions(
				context.Background(), "proj-1", "routines", "absent",
			)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ListPromptVersions() error = %v, want nil", err)
				}
				if len(versions) != 0 {
					t.Fatalf("got %d versions, want 0", len(versions))
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestDeletePromptRequest(t *testing.T) {
	zero, three, empty, prod := 0, 3, "", "prod"
	const base = "/api/platform/v1/projects/proj-1/prompts/routines/by-name/"
	tests := []struct {
		name    string
		prompt  string
		version *int
		label   *string
		want    string
	}{
		{"whole prompt", "x", nil, nil, base + "x?"},
		{"version", "x", &three, nil, base + "x?version=3"},
		{"label", "x", nil, &prod, base + "x?label=prod"},
		{"version 0 is sent", "x", &zero, nil, base + "x?version=0"},
		{"empty label is sent", "x", nil, &empty, base + "x?label="},
		{
			"slashed name stays one segment",
			"folders/x",
			&three,
			nil,
			base + "folders%2Fx?version=3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path, query := deletePromptRequest(
				"proj-1",
				"routines",
				tt.prompt,
				tt.version,
				tt.label,
			)
			if got := path + "?" + query.Encode(); got != tt.want {
				t.Errorf("request = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAgentListQuery(t *testing.T) {
	tests := []struct {
		opts any
		want string
	}{
		{TraceListOptions{Agent: "support bot", UserID: "u-1"}, "agent=support+bot&user_id=u-1"},
		{ObservationSearchOptions{Agent: "support-bot", Model: "m"}, "agent=support-bot&model=m"},
		{SessionListOptions{Agent: "support-bot", Page: 2}, "agent=support-bot&page=2"},
		{AnnotationQueueListOptions{Agent: "bot", SortBy: "name"}, "agent=bot&sort_by=name"},
		{QueueItemListOptions{Agent: "bot", Status: "PENDING"}, "agent=bot&status=PENDING"},
		{DatasetListOptions{Agent: "bot", Page: 2}, "agent=bot&page=2"},
		{ScoreListOptions{Agent: "bot", TraceTags: []string{"t"}}, "agent=bot&trace_tag=t"},
		{MetricsDailyOptions{Agent: "bot", Environment: "e"}, "agent=bot&environment=e"},
		{SessionListOptions{}, ""},
	}
	for _, tt := range tests {
		q, err := query.Values(tt.opts)
		if got := q.Encode(); err != nil || got != tt.want {
			t.Errorf("query.Values(%+v) = %q, %v; want %q", tt.opts, got, err, tt.want)
		}
	}
}

func TestPromptListQuery(t *testing.T) {
	const filter = `[{"column":"Agents","operator":"any of","type":"arrayOptions","value":["bot"]}]`
	const input = `{"filter":[],"folder":"prompts","orderBy":{}}`
	tests := []struct {
		segment string
		agent   string
		want    url.Values
	}{
		{"policies", "bot", url.Values{"filter": {filter}}},
		{"routines", "bot", url.Values{"filter": {filter}}},
		{"glossaries", "bot", url.Values{"filter": {filter}}},
		{"policies", "", url.Values{}},
		{"macros", "bot", url.Values{"agent": {"bot"}}},
		{"macros", "", url.Values{}},
		{"", "bot", url.Values{"input": {input}, "agent": {"bot"}}},
		{"", "", url.Values{"input": {input}}},
	}
	for _, tt := range tests {
		t.Run(tt.segment+" agent="+tt.agent, func(t *testing.T) {
			got, err := promptListQuery(tt.segment, PromptListOptions{Agent: tt.agent})
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("query (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnnotationFromScore(t *testing.T) {
	half := 0.5
	tests := []struct {
		name  string
		value any
		want  AnnotationBody
	}{
		{"numeric is the value", 0.5, AnnotationBody{Value: &half}},
		{"boolean 1 is the True label", 1, AnnotationBody{StringValue: "True"}},
		{"boolean 0 is the False label", 0, AnnotationBody{StringValue: "False"}},
		{"categorical is the label", "good", AnnotationBody{StringValue: "good"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AnnotationFromScore(ScoreCreateBody{Value: tt.value})
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AnnotationFromScore() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestAnnotationUpdateBodyKeepsOmittedFields(t *testing.T) {
	empty, note := "", "note"
	tests := []struct {
		name string
		body AnnotationUpdateBody
		want string
	}{
		{
			"omitted comment and queue",
			AnnotationUpdateBody{StringValue: "good"},
			`{"value":null,"string_value":"good"}`,
		},
		{
			"empty comment clears it",
			AnnotationUpdateBody{StringValue: "good", Comment: &empty},
			`{"value":null,"string_value":"good","comment":""}`,
		},
		{
			"comment set",
			AnnotationUpdateBody{StringValue: "good", Comment: &note},
			`{"value":null,"string_value":"good","comment":"note"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.body)
			if err != nil || string(got) != tt.want {
				t.Fatalf("Marshal() = %s, %v; want %s", got, err, tt.want)
			}
		})
	}
}

func TestProjectWriteError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			"lost answer says the write may have happened",
			&lostAnswerError{errors.New("EOF")},
			"the project may still have been renamed; check 'iai projects list' before trying again: EOF",
		},
		{
			"platform failure says the write may have happened",
			platformRefusal("rename project")(500, []byte(`{"detail": "Internal error"}`)),
			"the project may still have been renamed; check 'iai projects list' before trying again: Internal error",
		},
		{
			"refusal is kept as is",
			platformRefusal("rename project")(409, []byte(`{"detail": "name taken"}`)),
			"name taken",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := projectWriteError(tt.err, "renamed").Error(); got != tt.want {
				t.Errorf("projectWriteError() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestProjectDeleteError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			"platform failure says the project may be partly deleted",
			projectDeleteRefusal(500, []byte(
				`{"detail": {"error": "Project deletion failed", "note": "Router keys may have been deleted before this failure"}}`,
			)),
			"the project may be partly or fully deleted; if 'iai projects list' still shows it, run the command again: Project deletion failed",
		},
		{
			"late refusal says the project may be partly deleted",
			projectDeleteRefusal(409, []byte(
				`{"detail": {"error": "A service is still running", "error_type": "project_infrastructure_deletion_failed"}}`,
			)),
			"the project may be partly or fully deleted; if 'iai projects list' still shows it, run the command again: A service is still running",
		},
		{
			"lost answer says the project may be partly deleted",
			&lostAnswerError{errors.New("EOF")},
			"the project may be partly or fully deleted; if 'iai projects list' still shows it, run the command again: EOF",
		},
		{
			"refusal is kept as is",
			projectDeleteRefusal(409, []byte(
				`{"detail": {"error": "Cannot delete: live deployed resources exist", "error_type": "deployed_resources_present"}}`,
			)),
			"Cannot delete: live deployed resources exist",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := projectDeleteError(tt.err).Error(); got != tt.want {
				t.Errorf("projectDeleteError() = %q, want %q", got, tt.want)
			}
		})
	}
}
