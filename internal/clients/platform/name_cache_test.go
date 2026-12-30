package platform

import (
	"net/http"
	"testing"
	"time"
)

func TestNameCache(t *testing.T) {
	tests := []struct {
		name   string
		age    time.Duration // age of the stored entry
		wantId string
	}{
		{"fresh entry hits", time.Minute, "org-1"},
		{"expired entry misses", nameCacheTTL + time.Second, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &APIClient{hostname: "http://platform.test", token: "token"}
			c.UseNameCache(t.TempDir())
			c.writeNameCache(map[string]nameCacheEntry{
				"org:acme": {Id: "org-1", At: time.Now().Add(-tt.age).Unix()},
			})
			id, _ := c.cachedId("org:acme")
			if id != tt.wantId {
				t.Fatalf("cachedId = %q, want %q", id, tt.wantId)
			}
		})
	}
}

func TestForgetId(t *testing.T) {
	tests := []struct {
		name, forget, wantId string
	}{
		{"a deleted project's name is looked up again", "project-1", ""},
		{"other names stay", "project-2", "project-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &APIClient{hostname: "http://platform.test", token: "token"}
			c.UseNameCache(t.TempDir())
			c.storeId("project:org-1:shop", "project-1")
			c.forgetId(tt.forget)
			if id, _ := c.cachedId("project:org-1:shop"); id != tt.wantId {
				t.Fatalf("cachedId = %q, want %q", id, tt.wantId)
			}
		})
	}
}

func TestShouldRetry(t *testing.T) {
	tests := []struct {
		status, attempt int
		replayable      bool
		want            bool
	}{
		{http.StatusTooManyRequests, 0, true, true},
		{http.StatusTooManyRequests, maxRetries - 1, true, true},
		{http.StatusTooManyRequests, maxRetries, true, false},
		{http.StatusTooManyRequests, 0, false, false},
		{http.StatusInternalServerError, 0, true, false},
		{http.StatusOK, 0, true, false},
	}
	for _, tt := range tests {
		if got := shouldRetry(tt.status, tt.attempt, tt.replayable); got != tt.want {
			t.Errorf("shouldRetry(%d, %d, %v) = %v, want %v",
				tt.status, tt.attempt, tt.replayable, got, tt.want)
		}
	}
}

func TestRetryDelay(t *testing.T) {
	tests := []struct {
		retryAfter string
		attempt    int
		min, max   time.Duration
	}{
		{"3", 0, 3 * time.Second, 3 * time.Second},
		{"600", 0, 30 * time.Second, 30 * time.Second},
		{"9223372036854775807", 0, 30 * time.Second, 30 * time.Second},
		{"", 0, time.Second, 1500 * time.Millisecond},
		{"", 2, 4 * time.Second, 6 * time.Second},
		{"Wed, 21 Oct 2015 07:28:00 GMT", 1, 2 * time.Second, 3 * time.Second},
	}
	for _, tt := range tests {
		if d := retryDelay(tt.retryAfter, tt.attempt); d < tt.min || d > tt.max {
			t.Errorf("retryDelay(%q, %d) = %v, want [%v, %v]",
				tt.retryAfter, tt.attempt, d, tt.min, tt.max)
		}
	}
}
