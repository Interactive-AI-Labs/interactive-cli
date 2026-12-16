package platform

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompleteQueueItemSignedIn(t *testing.T) {
	tests := []struct {
		name string
		get  string // item the queue answers; "" means not in this queue
		want string // requests sent, then whether it failed
	}{
		{"pending item is completed", "PENDING", "GET,POST ok"},
		{"completed item is returned as is", "COMPLETED", "GET ok"},
		{"item in another queue", "", "GET failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sent []string
			server := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					sent = append(sent, r.Method)
					switch {
					case r.Method == http.MethodGet && tt.get == "":
						w.WriteHeader(http.StatusNotFound)
						_, _ = io.WriteString(w, `{"success":false,"message":"not found"}`)
					case r.Method == http.MethodGet:
						_, _ = fmt.Fprintf(
							w,
							`{"success":true,"data":{"item":{"id":"i","status":%q}}}`,
							tt.get,
						)
					default:
						_, _ = io.WriteString(
							w,
							`{"success":true,"data":{"item":{"id":"i","status":"COMPLETED"}}}`,
						)
					}
				}),
			)
			defer server.Close()

			_, _, err := newEvalTestClient(t, server.URL).UpdateQueueItem(
				context.Background(), "o", "p", "q", "i", QueueItemUpdateBody{Status: "COMPLETED"},
			)
			got := strings.Join(
				sent,
				",",
			) + map[bool]string{true: " failed", false: " ok"}[err != nil]
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUpdateAnnotationRefusesAPIKey(t *testing.T) {
	client := &APIClient{isApiKeyMode: true}
	_, _, err := client.UpdateAnnotation(
		context.Background(),
		"o",
		"p",
		"s",
		AnnotationUpdateBody{},
	)
	want := "this command requires iai login or JWT authentication; API key authentication is not supported for updating scores"
	if fmt.Sprint(err) != want {
		t.Fatalf("got %v", err)
	}
}
