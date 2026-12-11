package output

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

func PrintMcpList(out io.Writer, mcps []platform.McpSchema) error {
	if len(mcps) == 0 {
		fmt.Fprintln(out, "No mcps found.")
		return nil
	}
	headers := []string{"NAME", "TYPE", "STATUS", "VERIFY", "TOOLS", "CREDENTIAL", "STACK"}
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
			strconv.Itoa(m.ToolCount),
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
	if !slices.Contains(e.AuthMethods, "oauth") {
		return TruncateList(e.AuthMethods, 3)
	}
	options := []string{"oauth"}
	for _, m := range e.AuthMethods {
		if m != "oauth" {
			options = append(options, m)
		}
	}
	signIn := strings.Join(options, ", ")
	switch {
	case e.PlatformAppAvailable:
		return signIn + " · InteractiveAI app"
	case needsOwnApp(e.SelfRegisters):
		return signIn + " · needs your own app"
	}
	return signIn + " · registered automatically"
}

// needsOwnApp mirrors the platform: pkce is a legacy key for authorization_code, and unknown self-registers.
func needsOwnApp(selfRegisters map[string]bool) bool {
	for _, grant := range []string{"authorization_code", "pkce"} {
		if registers, known := selfRegisters[grant]; known {
			return !registers
		}
	}
	return false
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
	if app := McpSignInApp(*m); app != "" {
		fmt.Fprintf(w, "Sign-in app:\t%s\n", app)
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
	if m.Image != nil {
		fmt.Fprintln(w, "Image:")
		fmt.Fprintf(w, "  Type:\t%s\n", m.Image.Type)
		fmt.Fprintf(w, "  Name:\t%s\n", m.Image.Name)
		fmt.Fprintf(w, "  Tag:\t%s\n", m.Image.Tag)
		if m.Image.Repository != "" {
			fmt.Fprintf(w, "  Repository:\t%s\n", m.Image.Repository)
		}
	}
	if m.VerifyStatus != nil {
		fmt.Fprintf(w, "Verify Status:\t%s\n", *m.VerifyStatus)
	}
	fmt.Fprintf(w, "Credential Set:\t%t\n", m.HasCredential)
	switch {
	case NeedsSignIn(*m) && m.OAuthClient != nil &&
		*m.OAuthClient == platform.McpOAuthClientCatalogWithdrawn:
		fmt.Fprintf(w, "Tools:\t%d (can't be signed in to again)\n", m.ToolCount)
	case NeedsSignIn(*m):
		fmt.Fprintf(
			w,
			"Tools:\t%d (needs a sign-in first — run 'iai mcps connect %s')\n",
			m.ToolCount,
			m.Name,
		)
	default:
		fmt.Fprintf(w, "Tools:\t%d (see 'iai mcps tools %s')\n", m.ToolCount, m.Name)
	}
	if len(m.AttachedAgents) > 0 {
		fmt.Fprintf(w, "Attached Agents:\t%s\n", strings.Join(m.AttachedAgents, ", "))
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
	return w.Flush()
}

// McpSignInApp names the app a remote OAuth MCP signs in with, or "" when it has no sign-in.
func McpSignInApp(m platform.McpSchema) string {
	if m.Backend != platform.McpBackendExternal || !isOAuth(m) {
		return ""
	}
	if m.OAuthClient == nil {
		return "Needs your own app (add it with '" + ownAppCommand("iai mcps update "+m.Name) + "')"
	}
	switch *m.OAuthClient {
	case platform.McpOAuthClientPlatformApp:
		return "InteractiveAI app (no setup needed)"
	case platform.McpOAuthClientCustomerSupplied:
		return "Your own app"
	case platform.McpOAuthClientPlatformRegistered:
		return "Registered automatically"
	case platform.McpOAuthClientCatalogWithdrawn:
		return "Unavailable: this provider was withdrawn from the catalog"
	}
	return *m.OAuthClient
}

// McpOAuthAppHint follows a refusal for lack of a sign-in app with the command that adds the customer's own.
func McpOAuthAppHint(err error, command string) error {
	var apiErr *platform.APIError
	if command == "" || !errors.As(err, &apiErr) ||
		apiErr.Code != platform.McpOAuthAppRequiredCode {
		return err
	}
	return fmt.Errorf(
		"%s:\n  %s", strings.TrimRight(apiErr.Message, ". "), ownAppCommand(command),
	)
}

func ownAppCommand(command string) string {
	return command + ` --oauth-app own --client-id "$CLIENT_ID" --client-secret-stdin < secret.txt`
}

// McpUpdated reports an update, and the new sign-in a change of OAuth app requires.
func McpUpdated(name, typeName, oauthApp string, previousClient *string) string {
	done := fmt.Sprintf("Updated %s — %s", name, typeName)
	previous := ""
	if previousClient != nil {
		previous = *previousClient
	}
	var now string
	switch {
	case oauthApp == platform.McpOAuthAppInteractive &&
		previous == platform.McpOAuthClientPlatformApp:
		return done + "; it already signs in with the InteractiveAI app.\n"
	case oauthApp == platform.McpOAuthAppInteractive &&
		previous == platform.McpOAuthClientCustomerSupplied:
		now = "the InteractiveAI app, and your own app's client is removed"
	case oauthApp == platform.McpOAuthAppInteractive:
		now = "the InteractiveAI app"
	case oauthApp == platform.McpOAuthAppOwn:
		now = "your own app"
	default:
		return done + "\n"
	}
	return fmt.Sprintf(
		"%s; it now signs in with %s.\nSign in again before it can be used:\n  iai mcps connect %s\n",
		done,
		now,
		name,
	)
}

// NeedsSignIn reports whether an MCP needs account sign-in.
func NeedsSignIn(m platform.McpSchema) bool {
	return isOAuth(m) && !m.HasCredential
}

func isOAuth(m platform.McpSchema) bool {
	return m.AuthType != nil &&
		slices.Contains([]string{"oauth", "oauth2", "oauth_delegate"}, *m.AuthType)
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
