package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/buildinfo"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/versioncheck"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const (
	version            = buildinfo.Version
	cfgDirName         = ".interactiveai"
	sessionFileName    = "session_cookies.json"
	defaultHTTPTimeout = 30 * time.Second

	groupAuth        = "auth"
	groupAgents      = "agents"
	groupContext     = "context"
	groupConnectors  = "connectors"
	groupInfra       = "infra"
	groupGovernance  = "governance"
	groupImprovement = "improvement"
)

var (
	hostname           string = "https://app.interactive.ai"
	deploymentHostname string = "https://deployment.interactive.ai"
	token              string
	apiKey             string
	clientOrigin       string
	cfgFilePath        string
	rootCmd            = &cobra.Command{
		Use:     "iai",
		Short:   "InteractiveAI's CLI",
		Version: version,
		Long: `InteractiveAI's CLI to interact with its platform.

Use the subcommands below to manage your organizations, projects, agents, services, secrets, prompts, routines, policies, variables, glossaries, macros, and other components.`,
		SilenceUsage: true,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			normalizeHostnames()
			cacheNames = readVerbs[cmd.Name()]
			if apiKey != "" && token != "" {
				fmt.Fprintln(
					cmd.ErrOrStderr(),
					"Warning: the API key (--api-key or INTERACTIVE_API_KEY) is ignored because INTERACTIVE_TOKEN is set; unset INTERACTIVE_TOKEN to use it.",
				)
			}

			// RefreshCache is intentionally gated too: no point keeping the
			// cache warm when the notice can't be shown anyway.
			if cmd.Name() != "update" && updateNoticeAllowed() {
				notifyUpdate()
				go versioncheck.RefreshCache(cfgDirName)
			}
		},
	}
)

// updateNoticeAllowed reports whether the upgrade nudge may be shown: never
// in CI, in scripts (stderr not a terminal), or when the user opted out.
func updateNoticeAllowed() bool {
	if os.Getenv("CI") != "" || os.Getenv("INTERACTIVE_NO_UPDATE_NOTIFIER") != "" {
		return false
	}
	return term.IsTerminal(int(os.Stderr.Fd()))
}

// notifyUpdate queues the upgrade nudge from the on-disk version cache, so a
// new release is announced one run after RefreshCache first stores it.
func notifyUpdate() {
	latest, ok := versioncheck.PendingNotification(cfgDirName, version)
	if !ok {
		return
	}
	updateMessage <- fmt.Sprintf(
		"\nA new version of iai is available: v%s → v%s\nRun \"iai update\" to upgrade.",
		version, latest,
	)
}

func normalizeHostnames() {
	hostname, deploymentHostname = withScheme(hostname), withScheme(deploymentHostname)
}

func withScheme(host string) string {
	if strings.HasPrefix(host, "http://") || strings.HasPrefix(host, "https://") {
		return host
	}
	return "https://" + host
}

// cacheNames lets read-only commands reuse cached name → id lookups; writes resolve live,
// so a delete by an old name can't hit a project renamed in the last few minutes.
var cacheNames bool

var readVerbs = map[string]bool{
	"list": true, "get": true, "describe": true, "logs": true, "log-fields": true,
	"diff": true, "schema": true, "revisions": true, "versions": true,
}

// chainRootPersistentPreRun calls the root command's PersistentPreRun manually.
// Cobra doesn't chain PersistentPreRun hooks, so subcommands that define their
// own must call this to preserve URL normalization.
var chainRootPersistentPreRun = func(cmd *cobra.Command, args []string) {
	if root := cmd.Root(); root != nil && root.PersistentPreRun != nil {
		root.PersistentPreRun(cmd, args)
	}
}

var updateMessage = make(chan string, 1)

func Execute() {
	refuseBlankArgs(rootCmd)
	// Cobra adds it at Execute; adding it first sorts it with the rest.
	rootCmd.InitDefaultCompletionCmd()
	orderCommands(rootCmd, rootHelpOrder)
	orderCommands(agentsCmd, agentHelpOrder)
	rootCmd.Annotations = map[string]string{}
	rootCmd.SetHelpFunc(liveHelp(rootCmd.HelpFunc()))
	err := rootCmd.Execute()

	select {
	case msg := <-updateMessage:
		fmt.Fprintln(os.Stderr, msg)
	default:
	}

	if err != nil {
		os.Exit(1)
	}
}

// refuseBlankArgs stops a blank name, such as `agents delete " "`, from reaching the API.
func refuseBlankArgs(c *cobra.Command) {
	validate := c.Args
	if validate == nil && !c.HasSubCommands() {
		validate = cobra.ArbitraryArgs
	}
	if validate != nil {
		c.Args = func(cmd *cobra.Command, args []string) error {
			for _, arg := range args {
				if strings.TrimSpace(arg) == "" {
					return fmt.Errorf("arguments cannot be blank")
				}
			}
			return validate(cmd, args)
		}
	}
	for _, sub := range c.Commands() {
		refuseBlankArgs(sub)
	}
}

func init() {
	envHostname := os.Getenv("INTERACTIVE_HOSTNAME")
	if envHostname != "" {
		hostname = envHostname
	}

	envDeploymentHostname := os.Getenv("INTERACTIVE_DEPLOYMENT_HOSTNAME")
	if envDeploymentHostname != "" {
		deploymentHostname = envDeploymentHostname
	}

	envToken := os.Getenv("INTERACTIVE_TOKEN")
	if envToken != "" {
		token = envToken
	}

	envApiKey := os.Getenv("INTERACTIVE_API_KEY")
	if envApiKey != "" {
		apiKey = envApiKey
	}

	// The Copilot sandbox sets INTERACTIVE_CLIENT_ORIGIN=copilot, so report writes record where they came from.
	clientOrigin = os.Getenv("INTERACTIVE_CLIENT_ORIGIN")

	cobra.EnableCommandSorting = false
	rootCmd.SetUsageTemplate(usageTemplate)
	rootCmd.AddGroup(
		&cobra.Group{ID: groupAuth, Title: "Auth:"},
		&cobra.Group{ID: groupAgents, Title: "Agents:"},
		&cobra.Group{ID: groupContext, Title: "Context:"},
		&cobra.Group{ID: groupConnectors, Title: "Connectors:"},
		&cobra.Group{ID: groupInfra, Title: "Infrastructure:"},
		&cobra.Group{ID: groupGovernance, Title: "Governance:"},
		&cobra.Group{ID: groupImprovement, Title: "Improvement:"},
	)

	rootCmd.PersistentFlags().StringVar(&hostname, "hostname", hostname, "Hostname for the API")
	rootCmd.PersistentFlags().
		StringVar(&deploymentHostname, "deployment-hostname", deploymentHostname, "Hostname for the deployment API")
	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", apiKey, "API key for authentication")
	rootCmd.PersistentFlags().
		StringVar(&cfgFilePath, "cfg-file", "", "Path to YAML config file with organization, project, and optional service definitions")
}

// usageTemplate is Cobra's, plus live help (help_live.go).
const usageTemplate = `Usage:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Examples:
{{.Example}}{{end}}{{with index .Annotations "help_agent_pages"}}

{{.}}{{else}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

Available Commands:{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{.Title}}{{if eq $group.ID "agents"}}{{index $.Annotations "help_agents"}}{{end}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

Additional Commands:{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Global Flags:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`

// rootHelpOrder follows the platform's project sidebar.
var rootHelpOrder = []string{
	"login",
	"logout",
	"organizations",
	"projects",
	"api-keys",
	"agents",
	"skills",
	"policies",
	"routines",
	"macros",
	"prompts",
	"glossaries",
	"collections",
	"variables",
	"router",
	"mcps",
	"integrations",
	"secrets",
	"services",
	"databases",
	"jobs",
	"files",
	"images",
	"replicas",
	"stacks",
	"sessions",
	"traces",
	"observations",
	"comments",
	"metrics",
	"reports",
	"queues",
	"queue-items",
	"datasets",
	"dataset-items",
	"dataset-runs",
	"run-items",
	"scores",
	"score-configs",
}

// orderCommands puts first's commands first, in that order, and the rest A–Z, recursively.
func orderCommands(c *cobra.Command, first []string) {
	rank := map[string]int{}
	for i, name := range first {
		rank[name] = i - len(first)
	}
	cmds := c.Commands()
	sort.SliceStable(cmds, func(i, j int) bool {
		a, b := cmds[i], cmds[j]
		if rank[a.Name()] != rank[b.Name()] {
			return rank[a.Name()] < rank[b.Name()]
		}
		return a.Name() < b.Name()
	})
	for _, sub := range cmds {
		orderCommands(sub, nil)
	}
}
