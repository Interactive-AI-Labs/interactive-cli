package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

func PrintProjectList(out io.Writer, projects []platform.Project, selectedProject string) error {
	fmt.Fprintln(out)

	headers := []string{"NAME", "ROLE"}
	rows := make([][]string, len(projects))
	for i, proj := range projects {
		displayName := proj.Name
		if selectedProject != "" && strings.EqualFold(proj.Name, selectedProject) {
			displayName = displayName + " *"
		}
		rows[i] = []string{displayName, proj.Role}
	}

	return PrintTable(out, headers, rows)
}

func PrintProjectMembers(out io.Writer, members []platform.ProjectMember) error {
	fmt.Fprintln(out)

	headers := []string{"USER ID", "NAME", "EMAIL", "PROJECT ROLE", "ORG ROLE"}
	rows := make([][]string, len(members))
	for i, m := range members {
		rows[i] = []string{m.UserID, m.Name, m.Email, m.ProjectRole, m.OrgRole}
	}

	return PrintTable(out, headers, rows)
}
