package platform

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"testing"
)

func TestRunMcpToolError(t *testing.T) {
	post := func(err error) error {
		return fmt.Errorf(
			"failed to run mcp tool: %w",
			&url.Error{Op: "Post", URL: "/run", Err: err},
		)
	}
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "no answer in time",
			err:  post(context.DeadlineExceeded),
			want: `tool "import" on mcp "crm" is still running; check whether it took effect before running it again`,
		},
		{
			name: "answer cut off part way",
			err: fmt.Errorf(
				"failed to read response (HTTP 200): %w", context.DeadlineExceeded,
			),
			want: `tool "import" on mcp "crm" is still running; check whether it took effect before running it again`,
		},
		{
			name: "platform never reached",
			err:  post(&net.OpError{Op: "dial", Err: context.DeadlineExceeded}),
			want: `failed to run mcp tool: Post "/run": dial: context deadline exceeded`,
		},
		{
			name: "cancelled by the user",
			err:  post(context.Canceled),
			want: `failed to run mcp tool: Post "/run": context canceled`,
		},
		{
			name: "platform's own message",
			err:  errors.New(`MCP "crm" is unreachable`),
			want: `MCP "crm" is unreachable`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runMcpToolError("crm", "import", tt.err).Error(); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}
