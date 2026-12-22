package platform

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRunMcpToolError(t *testing.T) {
	const mayStillRun = `tool "import" on mcp "crm" may still be running; check whether it took effect before running it again`

	tests := []struct {
		name   string
		answer func(srv *httptest.Server, w http.ResponseWriter, r *http.Request)
		want   string
	}{
		{
			name: "no answer in time",
			answer: func(_ *httptest.Server, _ http.ResponseWriter, r *http.Request) {
				<-r.Context().Done()
			},
			want: mayStillRun,
		},
		{
			name: "connection dropped before the answer",
			answer: func(*httptest.Server, http.ResponseWriter, *http.Request) {
				panic(http.ErrAbortHandler)
			},
			want: mayStillRun,
		},
		{
			name: "answer cut off part way",
			answer: func(_ *httptest.Server, w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Length", "100")
				_, _ = io.WriteString(w, `{"success":`)
			},
			want: mayStillRun,
		},
		{
			name: "platform gone when a rate-limited run is retried",
			answer: func(srv *httptest.Server, w http.ResponseWriter, _ *http.Request) {
				srv.Listener.Close()
				w.Header().Set("Connection", "close")
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusTooManyRequests)
			},
			want: "failed to run mcp tool: ",
		},
		{
			name:   "platform dropped behind the gateway",
			answer: gatewayReset("connection termination"),
			want:   mayStillRun + ": failed to run mcp tool: the connection to the platform dropped",
		},
		{
			name:   "platform reset the call behind the gateway",
			answer: gatewayReset("remote reset"),
			want:   mayStillRun,
		},
		{
			name:   "gateway could not reach the platform",
			answer: gatewayReset("remote connection failure"),
			want:   "upstream connect error",
		},
		{
			name: "platform's own message",
			answer: func(_ *httptest.Server, w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadGateway)
				_, _ = io.WriteString(w, `{"error":{"message":"MCP \"crm\" is unreachable"}}`)
			},
			want: `MCP "crm" is unreachable`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var srv *httptest.Server
			srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				tt.answer(srv, w, r)
			}))
			defer srv.Close()
			checkRunMcpToolError(t, srv.URL, tt.want)
		})
	}

	t.Run("platform never reached", func(t *testing.T) {
		// Accepts connections but never answers the TLS handshake.
		silent, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer silent.Close()
		checkRunMcpToolError(
			t, "https://"+silent.Addr().String(), "failed to run mcp tool: ",
		)
	})
}

func gatewayReset(reason string) func(*httptest.Server, http.ResponseWriter, *http.Request) {
	return func(_ *httptest.Server, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(
			w,
			"upstream connect error or disconnect/reset before headers. reset reason: "+reason,
		)
	}
}

func checkRunMcpToolError(t *testing.T, hostname, want string) {
	t.Helper()
	client, err := NewAPIClient(hostname, time.Minute, "token", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = client.WithTimeout(300*time.Millisecond).
		RunMcpTool(context.Background(), "org", "project", "crm", "import", nil)
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("RunMcpTool() error = %v, want prefix %q", err, want)
	}
}
