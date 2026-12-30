package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/files"
)

func TestProjectsDelete_ForgetsTheProject(t *testing.T) {
	tests := []struct {
		name, selected, wantSelected string
	}{
		{"the deleted project was selected", "alunafi", ""},
		{"another project was selected", "shop", "shop"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deleted := false
			server := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if writeFilesTestSessionResponse(w, r) {
						return
					}
					if r.Method != http.MethodDelete || r.URL.Path != "/api/v1/projects/proj-1" {
						t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					}
					deleted = true
					fmt.Fprint(w, `{}`)
				}),
			)
			t.Cleanup(server.Close)
			setupFilesCommandTest(t, server, projectsDeleteCmd)
			t.Cleanup(
				func() { projectsOrganization, projectsDeleteForce, cacheNames = "", false, false },
			)
			projectsOrganization, projectsDeleteForce = "acme", true
			if err := files.SaveConfig(
				cfgDirName,
				&files.Config{SelectedOrg: "acme", SelectedProject: tt.selected},
			); err != nil {
				t.Fatal(err)
			}

			// A read command caches the project's id.
			cacheNames = true
			if _, _, _, err := resolveProject(t.Context(), "acme", "alunafi"); err != nil {
				t.Fatal(err)
			}
			cacheNames = false

			if err := projectsDeleteCmd.RunE(
				projectsDeleteCmd,
				[]string{" alunafi "},
			); err != nil ||
				!deleted {
				t.Fatalf("RunE() error = %v, deleted = %v", err, deleted)
			}

			if got, _ := files.GetSelectedProject(cfgDirName); got != tt.wantSelected {
				t.Errorf("selected project = %q, want %q", got, tt.wantSelected)
			}
			home, _ := os.UserHomeDir()
			caches, _ := filepath.Glob(filepath.Join(home, cfgDirName, "name-cache", "*.json"))
			if len(caches) != 1 {
				t.Fatalf("name caches = %v, want one", caches)
			}
			if data, _ := os.ReadFile(caches[0]); strings.Contains(string(data), "proj-1") {
				t.Errorf("the deleted project's id is still cached: %s", data)
			}
		})
	}
}
