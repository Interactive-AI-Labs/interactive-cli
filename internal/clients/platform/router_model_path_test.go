package platform

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestRouterModelPath(t *testing.T) {
	for _, tt := range []struct {
		name, id, want string
	}{
		{"uuid", "73de5649-b0cf-58eb-9ac6-ab6792398697", "/api/v1/models/73de5649-b0cf-58eb-9ac6-ab6792398697"},
		{"escaped", "a/b c", "/api/v1/models/a%2Fb%20c"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if diff := cmp.Diff(tt.want, routerModelPath(tt.id)); diff != "" {
				t.Fatal(diff)
			}
		})
	}
}
