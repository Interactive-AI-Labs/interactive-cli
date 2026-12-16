package platform

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestNeedsComplete(t *testing.T) {
	tests := []struct {
		name string
		item *QueueItemInfo
		err  error
		want bool
	}{
		{"pending item", &QueueItemInfo{Status: "PENDING"}, nil, true},
		{"already completed", &QueueItemInfo{Status: "COMPLETED"}, nil, false},
		{"not in this queue", nil, errors.New("not found"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := needsComplete(tt.item, tt.err); got != tt.want {
				t.Fatalf("needsComplete() = %v, want %v", got, tt.want)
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
