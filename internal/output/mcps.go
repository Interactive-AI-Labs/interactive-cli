package output

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/utils"
)

func PrintMcpList(out io.Writer, mcps []platform.McpSchema) error {
	if len(mcps) == 0 {
		fmt.Fprintln(out, "No mcps found.")
		return nil
	}
	headers := []string{
		"NAME", "TYPE", "STATUS", "VERIFY", "TOOLS", "ACCOUNT", "CREDENTIAL", "STACK",
	}
	rows := make([][]string, len(mcps))
	for i, m := range mcps {
		status := "-"
		if m.Status != nil {
			status = *m.Status
		}
		verify := "-"
		if m.VerifyStatus != nil {
			verify = *m.VerifyStatus
		}
		if NeedsSignIn(m) {
			verify = "needs sign-in"
		}
		credential := "none"
		if m.HasCredential {
			credential = "set"
			if m.Personal() {
				credential = "yours"
			}
		}
		stack := "-"
		if m.StackId != nil && *m.StackId != "" {
			stack = *m.StackId
		}
		rows[i] = []string{
			m.Name,
			deployment.McpTypeName(string(m.Backend)),
			status,
			verify,
			formatInt(m.ToolCount),
			mcpAccount(m),
			credential,
			stack,
		}
	}
	return PrintTable(out, headers, rows)
}

// PrintMcpCatalog lists self-hosted images and remote entries in one table.
func PrintMcpCatalog(
	out io.Writer,
	images []platform.McpCatalogImage,
	entries []platform.McpCatalogEntry,
) error {
	if len(images) == 0 && len(entries) == 0 {
		fmt.Fprintln(out, "No catalog entries found.")
		return nil
	}
	headers := []string{"ID", "TYPE", "NAME", "CATEGORY", "SIGN-IN", "PERMISSIONS"}
	rows := make([][]string, 0, len(images)+len(entries))
	for _, image := range images {
		rows = append(rows, []string{image.ID, "self-hosted", "—", "—", "—", "—"})
	}
	for _, e := range entries {
		rows = append(rows, []string{
			e.ID, e.Type, e.Name, e.Category, mcpSignIn(e), mcpPermissions(e),
		})
	}
	return PrintTable(out, headers, rows)
}

func mcpSignIn(e platform.McpCatalogEntry) string {
	if len(e.AuthMethods) == 0 {
		return "not available"
	}
	if len(e.GrantsAllowed) == 0 || !slices.Contains(e.AuthMethods, "oauth") {
		return TruncateList(e.AuthMethods, 3)
	}
	options := []string{"oauth"}
	for _, m := range e.AuthMethods {
		if m != "oauth" {
			options = append(options, m)
		}
	}
	signIn := strings.Join(options, ", ")
	if selfRegisters, known := e.SelfRegisters[e.GrantsAllowed[0]]; known && !selfRegisters {
		signIn += " · needs admin setup"
	}
	return signIn
}

func mcpPermissions(e platform.McpCatalogEntry) string {
	if len(e.ScopesSupported) == 0 {
		return "—"
	}
	listed := TruncateList(e.ScopesSupported, 3)
	if e.ScopesSelectable != nil && !*e.ScopesSelectable {
		return listed + " (all required)"
	}
	return listed
}

func PrintMcpDetail(out io.Writer, m *platform.McpSchema) error {
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "Name:\t%s\n", m.Name)
	fmt.Fprintf(w, "Type:\t%s\n", deployment.McpTypeName(string(m.Backend)))
	if m.StackId != nil && *m.StackId != "" {
		fmt.Fprintf(w, "Stack:\t%s\n", *m.StackId)
	}
	if m.Description != nil {
		fmt.Fprintf(w, "Description:\t%s\n", *m.Description)
	}
	if m.EndpointURL != nil {
		fmt.Fprintf(w, "Endpoint URL:\t%s\n", *m.EndpointURL)
	}
	if m.Endpoint != nil && *m.Endpoint != "" {
		fmt.Fprintf(w, "Endpoint:\t%s\n", *m.Endpoint)
	}
	if m.Transport != nil {
		fmt.Fprintf(w, "Transport:\t%s\n", *m.Transport)
	}
	if m.AuthType != nil {
		fmt.Fprintf(w, "Auth Type:\t%s\n", *m.AuthType)
	}
	if m.AuthHeaderName != nil {
		fmt.Fprintf(w, "Auth Header:\t%s\n", *m.AuthHeaderName)
	}
	if m.AuthHeaderPrefix != nil {
		fmt.Fprintf(w, "Auth Header Prefix:\t%q\n", *m.AuthHeaderPrefix)
	}
	if m.CatalogID != nil {
		fmt.Fprintf(w, "Catalog ID:\t%s\n", *m.CatalogID)
	}
	if m.Status != nil {
		fmt.Fprintf(w, "Status:\t%s\n", *m.Status)
	}
	if m.StatusMessage != nil {
		fmt.Fprintf(w, "Message:\t%s\n", *m.StatusMessage)
	}
	if m.Image != nil {
		fmt.Fprintln(w, "Image:")
		fmt.Fprintf(w, "  Type:\t%s\n", m.Image.Type)
		fmt.Fprintf(w, "  Name:\t%s\n", m.Image.Name)
		fmt.Fprintf(w, "  Tag:\t%s\n", m.Image.Tag)
		if m.Image.Repository != "" {
			fmt.Fprintf(w, "  Repository:\t%s\n", m.Image.Repository)
		}
	}
	if m.Replicas != nil {
		fmt.Fprintf(w, "Replicas:\t%d\n", *m.Replicas)
	}
	if m.VerifyStatus != nil {
		fmt.Fprintf(w, "Verify Status:\t%s\n", *m.VerifyStatus)
	}
	if account := mcpAccount(*m); account != "-" {
		if m.Personal() {
			account += " (each member connects their own account)"
		}
		fmt.Fprintf(w, "Account:\t%s\n", account)
	}
	if m.Personal() {
		connection := "not connected"
		if m.HasCredential {
			connection = "connected"
		}
		fmt.Fprintf(w, "Your Connection:\t%s\n", connection)
	} else {
		fmt.Fprintf(w, "Credential Set:\t%t\n", m.HasCredential)
	}
	if NeedsSignIn(*m) {
		fmt.Fprintf(
			w,
			"Tools:\t%s (needs a sign-in first — run 'iai mcps connect %s')\n",
			formatInt(m.ToolCount),
			m.Name,
		)
	} else {
		fmt.Fprintf(w, "Tools:\t%s (see 'iai mcps tools %s')\n", formatInt(m.ToolCount), m.Name)
	}
	if len(m.AttachedAgents) > 0 {
		fmt.Fprintf(w, "Attached Agents:\t%s\n", strings.Join(m.AttachedAgents, ", "))
	}
	if as := m.Autoscaling; as != nil {
		printAutoscaling(w, deployment.Autoscaling{
			MinReplicas:      utils.OrZero(as.MinReplicas),
			MaxReplicas:      utils.OrZero(as.MaxReplicas),
			CPUPercentage:    as.CPUPercentage,
			MemoryPercentage: as.MemoryPercentage,
		})
	}
	if hc := m.Healthcheck; hc != nil {
		printHealthcheck(w, deployment.Healthcheck{
			Path:                utils.OrZero(hc.Path),
			InitialDelaySeconds: hc.InitialDelaySeconds,
		})
	}
	if len(m.Env) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Environment:")
		for _, e := range m.Env {
			fmt.Fprintf(w, "  %s=%s\n", e.Name, e.Value)
		}
	}
	if len(m.SecretRefs) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "Secrets:\t%s\n", strings.Join(m.SecretRefs, ", "))
	}
	if m.Schedule != nil {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Schedule:")
		if m.Schedule.Uptime != "" {
			fmt.Fprintf(w, "  Uptime:\t%s\n", m.Schedule.Uptime)
		}
		if m.Schedule.Downtime != "" {
			fmt.Fprintf(w, "  Downtime:\t%s\n", m.Schedule.Downtime)
		}
		if m.Schedule.Timezone != "" {
			fmt.Fprintf(w, "  Timezone:\t%s\n", m.Schedule.Timezone)
		}
	}
	return w.Flush()
}

func PrintMcpConnections(out io.Writer, data *platform.McpConnectionsData) error {
	if len(data.Connections) == 0 {
		fmt.Fprintf(out, "No one has connected their account to %s.\n", data.Name)
		return nil
	}
	headers := []string{"EMAIL", "NAME", "CONNECTED", "EXPIRES", "USER ID"}
	rows := make([][]string, len(data.Connections))
	for i, c := range data.Connections {
		rows[i] = mcpConnectionRow(c)
	}
	return PrintTable(out, headers, rows)
}

// mcpConnectionRow keeps the user id, the only handle left when a member's email can't be read.
func mcpConnectionRow(c platform.McpMemberConnection) []string {
	text := func(s *string) string {
		if s == nil || *s == "" {
			return "-"
		}
		return Printable(*s)
	}
	when := func(s *string) string {
		if s == nil || *s == "" {
			return "-"
		}
		return LocalTime(*s)
	}
	expires := when(c.ExpiresAt)
	if c.Expired != nil && *c.Expired {
		expires += " (expired, renews on next use)"
	}
	return []string{
		text(c.Email), text(c.Name), when(c.ConnectedAt), expires, Printable(c.UserID),
	}
}

// mcpAccount is "personal" or "shared" for a remote mcp, "-" for a self-hosted one.
func mcpAccount(m platform.McpSchema) string {
	switch {
	case m.Backend == platform.McpBackendInternal || m.CredentialScope == nil:
		return "-"
	case m.Personal():
		return "personal"
	}
	return Printable(*m.CredentialScope)
}

// NeedsSignIn reports whether an MCP needs account sign-in.
func NeedsSignIn(m platform.McpSchema) bool {
	if m.AuthType == nil || m.HasCredential {
		return false
	}
	switch *m.AuthType {
	case "oauth", "oauth2", "oauth_delegate":
		return true
	}
	return false
}

func PrintMcpTools(
	out io.Writer,
	backend platform.McpBackend,
	tools []platform.McpToolSchema,
) error {
	if len(tools) == 0 {
		if backend == platform.McpBackendInternal {
			fmt.Fprintln(
				out,
				"No tools cached yet - wait for the mcp to be ready, or run 'iai mcps verify'.",
			)
		} else {
			fmt.Fprintln(out, "No tools cached - run 'iai mcps verify' first.")
		}
		return nil
	}
	fmt.Fprintf(out, "Tools (%d):\n", len(tools))
	for _, t := range tools {
		desc := ""
		if t.Description != nil {
			desc = *t.Description
		}
		if desc != "" {
			fmt.Fprintf(out, "  %s - %s\n", t.Name, desc)
		} else {
			fmt.Fprintf(out, "  %s\n", t.Name)
		}
	}
	return nil
}

func PrintMcpCatalogVersions(out io.Writer, imageId string, versions []string) error {
	if len(versions) == 0 {
		fmt.Fprintf(out, "No versions found for MCP image %q.\n", imageId)
		return nil
	}

	headers := []string{"VERSION"}
	rows := make([][]string, len(versions))
	for i, v := range versions {
		rows[i] = []string{v}
	}

	return PrintTable(out, headers, rows)
}

// McpToolFailure is run-tool's error. The tool's own text follows the class, which alone is
// often just "unknown"; that text comes from the MCP server, so it is made safe to print.
func McpToolFailure(mcpName, tool string, res platform.McpToolCallData) error {
	reason := res.Status
	if res.ErrorClass != nil {
		reason = *res.ErrorClass
	}
	msg := fmt.Sprintf("mcp %q tool %q returned an error: %s", mcpName, tool, reason)
	if text := toolResultText(res.Result); text != "" {
		msg += ": " + text
	}
	return errors.New(msg)
}

// toolResultText keeps the lines of a CallToolResult's text blocks and no other control characters.
func toolResultText(result json.RawMessage) string {
	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if json.Unmarshal(result, &parsed) != nil {
		return ""
	}
	var lines []string
	for _, block := range parsed.Content {
		if block.Type != "text" {
			continue
		}
		for _, line := range strings.Split(block.Text, "\n") {
			line = Printable(strings.ReplaceAll(strings.TrimSpace(line), "\t", " "))
			if line != "" {
				lines = append(lines, line)
			}
		}
	}
	return strings.Join(lines, "\n")
}
