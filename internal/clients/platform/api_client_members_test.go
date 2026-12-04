package platform

import (
	"reflect"
	"strings"
	"testing"
)

func TestDecodeProjectMembers(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    []ProjectMember
		wantErr bool
	}{
		{
			name: "member with every field",
			body: `{"members":[{"row_type":"member","user_id":"u1","email":"ana@x.io","org_role":"OWNER","project_role":"ADMIN","user":{"name":"Ana"}}]}`,
			want: []ProjectMember{
				{
					UserID:      "u1",
					Name:        "Ana",
					Email:       "ana@x.io",
					ProjectRole: "ADMIN",
					OrgRole:     "OWNER",
				},
			},
		},
		{
			name: "invitation dropped",
			body: `{"members":[{"row_type":"invite","user_id":null,"email":"new@x.io","org_role":"MEMBER","project_role":"VIEWER","user":null}]}`,
			want: []ProjectMember{},
		},
		{
			name: "org owner inherits access without a project role",
			body: `{"members":[{"row_type":"member","user_id":"u3","email":"own@x.io","org_role":"OWNER","project_role":null,"user":{"name":"Own"}}]}`,
			want: []ProjectMember{{UserID: "u3", Name: "Own", Email: "own@x.io", OrgRole: "OWNER"}},
		},
		{
			name: "member whose only role is in another project",
			body: `{"members":[{"row_type":"member","user_id":"u4","email":"oth@x.io","org_role":"NONE","project_role":null,"user":{"name":"Oth"}}]}`,
			want: []ProjectMember{
				{UserID: "u4", Name: "Oth", Email: "oth@x.io", OrgRole: "NONE"},
			},
		},
		{
			name: "org member inherits access; nulls become empty",
			body: `{"members":[{"row_type":"member","user_id":"u2","email":null,"org_role":"MEMBER","project_role":null,"user":{"name":null}}]}`,
			want: []ProjectMember{{UserID: "u2", OrgRole: "MEMBER"}},
		},
		{
			name: "no members",
			body: `{"total_count":0,"members":[]}`,
			want: []ProjectMember{},
		},
		{
			name:    "invalid json",
			body:    `not json`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeProjectMembers(strings.NewReader(tt.body))
			if (err != nil) != tt.wantErr || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %#v, %v; want %#v, wantErr %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
