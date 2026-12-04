package platform

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestListProjectMembers(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/members/project/proj-1" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"total_count":3,"members":[
			{"row_type":"member","id":"u1","user_id":"u1","email":"ana@x.io","org_role":"OWNER","project_role":"ADMIN","user":{"id":"u1","name":"Ana","email":"ana@x.io"}},
			{"row_type":"invite","id":"inv-1","user_id":null,"email":"new@x.io","org_role":"MEMBER","project_role":"VIEWER","user":null},
			{"row_type":"member","id":"u2","user_id":"u2","email":null,"org_role":"MEMBER","project_role":null,"user":{"id":"u2","name":null,"email":null}}
		]}`)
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
	got, err := client.ListProjectMembers(context.Background(), "proj-1")
	if err != nil {
		t.Fatalf("ListProjectMembers() error = %v", err)
	}
	want := []ProjectMember{
		{UserID: "u1", Name: "Ana", Email: "ana@x.io", ProjectRole: "ADMIN", OrgRole: "OWNER"},
		{UserID: "u2", OrgRole: "MEMBER"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("members = %#v, want %#v", got, want)
	}
}
