package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/files"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/session"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/sync"
	"github.com/spf13/cobra"
)

var (
	serviceProject         string
	serviceOrganization    string
	servicePort            int
	serviceImageType       string
	serviceImageRepository string
	serviceImageName       string
	serviceImageTag        string
	serviceReplicas        int
	serviceMemory          string
	serviceCPU             string

	serviceAutoscalingMin    int
	serviceAutoscalingMax    int
	serviceAutoscalingCPU    int
	serviceAutoscalingMemory int

	serviceEndpoint   bool
	serviceEnvVars    []string
	serviceSecretRefs []string

	serviceHealthcheckPath         string
	serviceHealthcheckInitialDelay int

	serviceListJSON      bool
	serviceListYAML      bool
	serviceListWatch     bool
	serviceDescribeJSON  bool
	serviceDescribeYAML  bool
	serviceDescribeWatch bool
)

var (
	serviceScheduleUptime   string
	serviceScheduleDowntime string
	serviceScheduleTimezone string

	serviceClearHealthcheck bool
	serviceClearSchedule    bool
	serviceClearEnv         bool
	serviceClearSecret      bool
	serviceClearStackId     bool

	serviceStackId string

	serviceExpectRevision int
	serviceForce          bool
)

var servicesCmd = &cobra.Command{
	Use:     "services",
	Aliases: []string{"service"},
	Short:   "Deploy and manage HTTP services",
	GroupID: groupInfra,
	Long:    `Manage deployment of services to InteractiveAI projects.`,
}

var servCCmd = &cobra.Command{
	Use:   "create <service_name>",
	Short: "Create a service in a project",
	Long:  `Create a service in a specific project using the deployment service.`,
	Example: `  iai services create my-svc --image-type external --image-repository docker.io --image-name nginx --image-tag latest --port 80 --memory 512M --cpu 0.5
  iai services create my-svc --image-type internal --image-name my-app --image-tag v1 --port 8080 --memory 1G --cpu 1 --replicas 3 --endpoint
  iai services create my-svc --image-type internal --image-name my-app --image-tag v1 --memory 512M --cpu 0.5 --env LOG_LEVEL=debug --secret DB_PASSWORD --healthcheck-path /health
  iai services create my-svc --image-type internal --image-name my-app --image-tag v1 --memory 512M --cpu 0.5 --schedule-uptime "Mon-Fri 08:00-18:00" --schedule-timezone Europe/Berlin`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		serviceName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(),
			serviceOrganization,
			serviceProject,
		)
		if err != nil {
			return err
		}

		reqBody, err := inputs.BuildServiceRequestBody(inputs.ServiceInput{
			Port:                    servicePort,
			ImageType:               serviceImageType,
			ImageRepository:         serviceImageRepository,
			ImageName:               serviceImageName,
			ImageTag:                serviceImageTag,
			Memory:                  serviceMemory,
			CPU:                     serviceCPU,
			Endpoint:                serviceEndpoint,
			Replicas:                serviceReplicas,
			AutoscalingMin:          serviceAutoscalingMin,
			AutoscalingMax:          serviceAutoscalingMax,
			AutoscalingCPU:          serviceAutoscalingCPU,
			AutoscalingMemory:       serviceAutoscalingMemory,
			EnvVars:                 serviceEnvVars,
			SecretRefs:              serviceSecretRefs,
			HealthcheckPath:         serviceHealthcheckPath,
			HealthcheckInitialDelay: serviceHealthcheckInitialDelay,
			ScheduleUptime:          serviceScheduleUptime,
			ScheduleDowntime:        serviceScheduleDowntime,
			ScheduleTimezone:        serviceScheduleTimezone,
			StackId:                 serviceStackId,
		})
		if err != nil {
			return err
		}

		fmt.Fprintln(out)
		fmt.Fprintln(out, "Submitting service creation request...")

		serverMessage, err := deployClient.CreateService(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			serviceName,
			reqBody,
		)
		if err != nil {
			return err
		}

		if serverMessage != "" {
			fmt.Fprintln(out, serverMessage)
		}

		return nil
	},
}

var servUCmd = &cobra.Command{
	Use:   "update <service_name>",
	Short: "Update a service in a project",
	Long: `Update a service in a specific project.

Only the flags you pass are applied; everything else is left at its current
value.

Lists (--env, --secret) replace the entire current list when provided — pass
every value you want to keep.

Replicas and autoscaling are mutually exclusive: passing --replicas disables
autoscaling, and passing any --autoscaling-* flag switches back to autoscaling.

For schedules, passing --schedule-uptime auto-clears any existing downtime,
and --schedule-downtime auto-clears any existing uptime. Pass --schedule-timezone
alongside either to change the timezone.

Use --clear-env, --clear-secret, --clear-healthcheck, --clear-schedule, or
--clear-stack-id to remove those configurations entirely.

Before applying, the CLI prints deploy-awareness output to stderr: the live
revision this update replaces, and the names of any env vars or secret refs
that --env/--secret would drop from the live service (the flags replace the
entire list). The update is refused when it would drop live env vars or
secret refs via --env/--secret; pass --force to apply anyway. --clear-env
and --clear-secret never trigger the gate: clearing is explicit intent. The
checks fail open when live state cannot be fetched; use --expect-revision
to fail instead when the live revision differs from what you expect.`,
	Example: `  iai services update my-svc --image-tag v2
  iai services update my-svc --image-tag v2 --expect-revision 47
  iai services update my-svc --memory 1G --cpu 0.5
  iai services update my-svc --replicas 3
  iai services update my-svc --autoscaling-max-replicas 8
  iai services update my-svc --schedule-downtime "Sat-Sun 00:00-24:00"
  iai services update my-svc --clear-healthcheck
  iai services update my-svc --stack-id my-stack
  iai services update my-svc --clear-stack-id`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		serviceName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(),
			serviceOrganization,
			serviceProject,
		)
		if err != nil {
			return err
		}

		patch, err := inputs.BuildServiceUpdatePatch(inputs.ServiceInput{
			Port:                    servicePort,
			ImageType:               serviceImageType,
			ImageRepository:         serviceImageRepository,
			ImageName:               serviceImageName,
			ImageTag:                serviceImageTag,
			Memory:                  serviceMemory,
			CPU:                     serviceCPU,
			Endpoint:                serviceEndpoint,
			Replicas:                serviceReplicas,
			AutoscalingMin:          serviceAutoscalingMin,
			AutoscalingMax:          serviceAutoscalingMax,
			AutoscalingCPU:          serviceAutoscalingCPU,
			AutoscalingMemory:       serviceAutoscalingMemory,
			EnvVars:                 serviceEnvVars,
			SecretRefs:              serviceSecretRefs,
			HealthcheckPath:         serviceHealthcheckPath,
			HealthcheckInitialDelay: serviceHealthcheckInitialDelay,
			ScheduleUptime:          serviceScheduleUptime,
			ScheduleDowntime:        serviceScheduleDowntime,
			ScheduleTimezone:        serviceScheduleTimezone,
			StackId:                 serviceStackId,
		}, serviceClearEnv, serviceClearSecret, serviceClearHealthcheck, serviceClearSchedule, serviceClearStackId, cmd.Flags().Changed)
		if err != nil {
			return err
		}
		if len(patch) == 0 {
			return fmt.Errorf("no fields to update; pass at least one flag")
		}

		live, liveErr := deployClient.DescribeService(
			cmd.Context(), pCtx.orgId, pCtx.projectId, serviceName,
		)
		var liveRevision int
		var liveUpdated string
		if liveErr == nil {
			liveRevision, liveUpdated = live.Revision, live.Updated
		}
		if err := runUpdatePreflight(
			cmd.ErrOrStderr(), liveRevision, liveUpdated, liveErr,
			cmd.Flags().Changed("expect-revision"), serviceExpectRevision,
		); err != nil {
			return err
		}
		droppedEntries := false
		if liveErr == nil {
			droppedEntries = printDroppedEnvSecretWarnings(
				cmd.ErrOrStderr(),
				cmd.Flags().Changed("env"), cmd.Flags().Changed("secret"),
				live.Env, live.SecretRefs,
				serviceEnvVars, serviceSecretRefs,
			)
		}
		if err := checkUpdateGates(serviceForce, false, droppedEntries); err != nil {
			return err
		}

		fmt.Fprintln(out)
		fmt.Fprintln(out, "Submitting service update request...")

		serverMessage, err := deployClient.PatchService(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			serviceName,
			patch,
		)
		if err != nil {
			return err
		}

		if serverMessage != "" {
			fmt.Fprintln(out, serverMessage)
		}

		return nil
	},
}

type ServiceReplica struct {
	Name      string `json:"name"`
	Phase     string `json:"phase"`
	Status    string `json:"status"`
	Ready     bool   `json:"ready"`
	StartTime string `json:"startTime,omitempty"`
	CPU       string `json:"cpu,omitempty"`
	Memory    string `json:"memory,omitempty"`
}

type ListServiceReplicasResponse struct {
	ServiceName string           `json:"serviceName"`
	ProjectId   string           `json:"projectId"`
	Replicas    []ServiceReplica `json:"replicas"`
}

var servListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List services in a project",
	Long:    `List services in a specific project using the deployment service.`,
	Example: `  iai services list
  iai services list --project my-project
  iai services list --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(),
			serviceOrganization,
			serviceProject,
		)
		if err != nil {
			return err
		}

		render := func(ctx context.Context, w io.Writer) error {
			services, err := deployClient.ListServices(ctx, pCtx.orgId, pCtx.projectId, "")
			if err != nil {
				return err
			}
			if serviceListJSON {
				return output.PrintStructuredJSON(w, services)
			}
			if serviceListYAML {
				return output.PrintStructuredYAML(w, services)
			}
			return output.PrintServiceList(w, services)
		}

		if serviceListWatch {
			return runWatch(cmd, render)
		}
		return render(cmd.Context(), out)
	},
}

var serviceDescribeRevision int

var servDescribeCmd = &cobra.Command{
	Use:     "describe <service_name>",
	Aliases: []string{"desc"},
	Short:   "Describe a service in detail",
	Long: `Show detailed information about a specific service including its configuration.

Endpoint shows Private (name:port), reachable only within the project, and
Public, the externally accessible hostname, shown when the service was created or
updated with --endpoint.

Secret-backed environment variables show <secret: name/key>, not the secret value.

Use --revision to view a specific past revision instead of the current state.
Past revision output includes server-recorded actor and source attribution when available.`,
	Example: `  iai services describe my-service
  iai services describe my-service --revision 3
  iai services describe my-service --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		serviceName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(),
			serviceOrganization,
			serviceProject,
		)
		if err != nil {
			return err
		}

		if serviceDescribeRevision > 0 {
			rev, err := deployClient.DescribeServiceRevision(
				cmd.Context(),
				pCtx.orgId,
				pCtx.projectId,
				serviceName,
				serviceDescribeRevision,
			)
			if err != nil {
				return err
			}
			if serviceDescribeJSON {
				return output.PrintStructuredJSON(out, rev)
			}
			if serviceDescribeYAML {
				return output.PrintStructuredYAML(out, rev)
			}
			return output.PrintServiceRevision(out, rev)
		}

		render := func(ctx context.Context, w io.Writer) error {
			service, err := deployClient.DescribeService(
				ctx,
				pCtx.orgId,
				pCtx.projectId,
				serviceName,
			)
			if err != nil {
				return err
			}
			if serviceDescribeJSON {
				return output.PrintStructuredJSON(w, service)
			}
			if serviceDescribeYAML {
				return output.PrintStructuredYAML(w, service)
			}
			return output.PrintServiceDescribe(w, service)
		}

		if serviceDescribeWatch {
			return runWatch(cmd, render)
		}
		return render(cmd.Context(), out)
	},
}

var servDCmd = &cobra.Command{
	Use:   "delete <service_name>",
	Short: "Delete a service from a project",
	Long:  `Delete a service from a specific project using the deployment service.`,
	Example: `  iai services delete my-svc
  iai services delete my-svc --project my-project`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		serviceName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(),
			serviceOrganization,
			serviceProject,
		)
		if err != nil {
			return err
		}

		fmt.Fprintln(out)
		fmt.Fprintln(out, "Submitting service deletion request...")

		serverMessage, err := deployClient.DeleteService(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			serviceName,
		)
		if err != nil {
			return err
		}

		if serverMessage != "" {
			fmt.Fprintln(out, serverMessage)
		}

		return nil
	},
}

var servRestartCmd = &cobra.Command{
	Use:   "restart <service_name>",
	Short: "Restart a service in a project",
	Long:  `Restart a service in a specific project using the deployment service.`,
	Example: `  iai services restart my-svc
  iai services restart my-svc --project my-project`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		serviceName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(),
			serviceOrganization,
			serviceProject,
		)
		if err != nil {
			return err
		}

		fmt.Fprintln(out)
		fmt.Fprintln(out, "Submitting service restart request...")

		serverMessage, err := deployClient.RestartService(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			serviceName,
		)
		if err != nil {
			return err
		}

		if serverMessage != "" {
			fmt.Fprintln(out, serverMessage)
		}

		return nil
	},
}

var servDeactivateCmd = &cobra.Command{
	Use:   "deactivate <service_name>",
	Short: "Deactivate a service in a project",
	Long: `Deactivate a service, stopping all running instances. The current configuration
is preserved and will be restored when the service is activated again.`,
	Example: `  iai services deactivate my-svc
  iai services deactivate my-svc --project my-project`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		serviceName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(),
			serviceOrganization,
			serviceProject,
		)
		if err != nil {
			return err
		}

		fmt.Fprintln(out)
		fmt.Fprintln(out, "Submitting service deactivate request...")

		serverMessage, err := deployClient.DeactivateService(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			serviceName,
		)
		if err != nil {
			return err
		}

		if serverMessage != "" {
			fmt.Fprintln(out, serverMessage)
		}

		return nil
	},
}

var servActivateCmd = &cobra.Command{
	Use:   "activate <service_name>",
	Short: "Activate a deactivated service in a project",
	Long:  `Activate a deactivated service, restoring it to its previous configuration.`,
	Example: `  iai services activate my-svc
  iai services activate my-svc --project my-project`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		serviceName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(),
			serviceOrganization,
			serviceProject,
		)
		if err != nil {
			return err
		}

		fmt.Fprintln(out)
		fmt.Fprintln(out, "Submitting service activate request...")

		serverMessage, err := deployClient.ActivateService(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			serviceName,
		)
		if err != nil {
			return err
		}

		if serverMessage != "" {
			fmt.Fprintln(out, serverMessage)
		}

		return nil
	},
}

var (
	servLogsOptions    deployment.LogsOptions
	servLogsRaw        bool
	servLogsDecode     bool
	servLogsFields     []string
	servLogsAllFields  bool
	servLogsTimestamps bool
)

var servLogsCmd = &cobra.Command{
	Use:   "logs <service_name>",
	Short: "Show logs for a service",
	Long: `Show logs for all replicas of a service in a project.

Returns up to 1000 log entries in chronological order by default; use
--limit to request up to 5000.

Structured (JSON) logs are automatically formatted: the level and message
fields are extracted and displayed as "LEVEL message". Use --fields or
--all-fields to include additional top-level fields after the message. Use
--raw for exact server JSON, or --decode to decode embedded JSON strings into
nested JSON values.`,
	Example: `  iai services logs my-svc
  iai services logs my-svc --message error
  iai services logs my-svc --follow
  iai services logs my-svc --since 3h
  iai services logs my-svc --timestamps
  iai services logs my-svc --fields logger,pid`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		serviceName := strings.TrimSpace(args[0])
		if serviceName == "" {
			return fmt.Errorf("service name is required")
		}

		ctx := cmd.Context()
		if servLogsOptions.Follow {
			var stop func()
			ctx, stop = signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()
		}

		timeout := 1 * time.Minute
		if servLogsOptions.Follow {
			timeout = 0
		}

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(), serviceOrganization, serviceProject,
			resolveOpts{deployTimeout: timeout},
		)
		if err != nil {
			return err
		}

		logsResp, err := deployClient.GetServiceLogs(
			ctx,
			pCtx.orgId,
			pCtx.projectId,
			serviceName,
			servLogsOptions,
		)
		if err != nil {
			return err
		}
		defer logsResp.Body.Close()

		meta := output.LogsMeta{
			Start:     logsResp.Start,
			End:       logsResp.End,
			Truncated: logsResp.Truncated,
			Empty:     logsResp.Empty,
			Limit:     logsResp.Limit,
		}
		fmtOpts := output.LogFormatOptions{
			Raw:        servLogsRaw || servLogsDecode,
			Decode:     servLogsDecode,
			Fields:     servLogsFields,
			AllFields:  servLogsAllFields,
			Timestamps: servLogsTimestamps,
		}
		err = output.PrintLogStream(out, logsResp.Body, true, meta, fmtOpts)
		if servLogsOptions.Follow && ctx.Err() != nil {
			return nil
		}
		return err
	},
}

var servLogFieldsSince string

var servLogFieldsCmd = &cobra.Command{
	Use:   "log-fields <service_name>",
	Short: "List available fields in structured logs",
	Long: `Scan recent logs and list the extra top-level fields present in structured (JSON) log entries.

Use the reported field names with 'iai services logs --fields' to include them in output.`,
	Example: `  iai services log-fields my-service
  iai services log-fields my-service --since 1h`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		serviceName := strings.TrimSpace(args[0])

		since := servLogFieldsSince

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(), serviceOrganization, serviceProject,
		)
		if err != nil {
			return err
		}

		opts := deployment.LogsOptions{Since: since}
		logsResp, err := deployClient.GetServiceLogs(
			cmd.Context(), pCtx.orgId, pCtx.projectId, serviceName, opts,
		)
		if err != nil {
			return err
		}
		defer logsResp.Body.Close()

		if logsResp.Empty {
			output.PrintNoLogsFound(cmd.ErrOrStderr(), logsResp.Start, logsResp.End)
			return nil
		}

		fields, err := output.DiscoverLogFields(logsResp.Body)
		if err != nil {
			return err
		}
		if err := output.PrintLogFields(out, fields); err != nil {
			return err
		}
		if logsResp.Truncated {
			output.PrintLogFieldDiscoveryTruncationWarning(cmd.ErrOrStderr(), logsResp.Limit)
		}
		return nil
	},
}

var (
	syncProject      string
	syncOrganization string
	syncAllowDelete  []string
)

var servRevisionsCmd = &cobra.Command{
	Use:     "revisions <service_name>",
	Aliases: []string{"revs"},
	Short:   "List revisions of a service",
	Long: `Show past revisions of a service, sorted newest-first.
Up to 50 revisions are retained per service. Server-recorded actor and source
metadata is shown when available.`,
	Example: `  iai services revisions my-service`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		serviceName := strings.TrimSpace(args[0])

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(),
			serviceOrganization,
			serviceProject,
		)
		if err != nil {
			return err
		}

		revisions, err := deployClient.ListServiceRevisions(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			serviceName,
		)
		if err != nil {
			return err
		}

		return output.PrintRevisions(out, revisions)
	},
}

var servDiffCmd = &cobra.Command{
	Use:     "diff <service_name> <revision_a> <revision_b>",
	Short:   "Compare two revisions of a service",
	Long:    `Show the differences between two revisions of a service.`,
	Example: `  iai services diff my-service 1 3`,
	Args:    cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		serviceName := strings.TrimSpace(args[0])

		revA, err := inputs.ParseRevisionArg(args[1])
		if err != nil {
			return err
		}
		revB, err := inputs.ParseRevisionArg(args[2])
		if err != nil {
			return err
		}

		pCtx, _, deployClient, err := resolveProject(
			cmd.Context(),
			serviceOrganization,
			serviceProject,
		)
		if err != nil {
			return err
		}

		a, err := deployClient.DescribeServiceRevision(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			serviceName,
			revA,
		)
		if err != nil {
			return err
		}

		b, err := deployClient.DescribeServiceRevision(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			serviceName,
			revB,
		)
		if err != nil {
			return err
		}

		return output.PrintRevisionDiff(out, args[1], a, args[2], b)
	},
}

var (
	servPFPort      int
	servPFLocalPort int
)

var servPortForwardCmd = &cobra.Command{
	Use:   "port-forward <service_name>",
	Short: "Forward a local port to a service",
	Long: `Open a local TCP listener and tunnel traffic to a service running in
the platform.

The remote port defaults to the service's configured port. Use --port to
override. Use --local-port to choose the local listening port (defaults to
--port when set, or an available OS-assigned port otherwise).`,
	Example: `  iai services port-forward my-svc
  iai services port-forward my-svc --port 8080
  iai services port-forward my-svc --port 8080 --local-port 9090`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serviceName := strings.TrimSpace(args[0])
		localPort := servPFLocalPort
		if localPort == 0 {
			localPort = servPFPort
		}
		return runPortForward(cmd.Context(), portForwardOpts{
			resourceType: "services",
			resourceName: serviceName,
			remotePort:   servPFPort,
			localPort:    localPort,
			org:          serviceOrganization,
			project:      serviceProject,
		})
	},
}

var servicesSyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync services in a project from a stack config file",
	Long: `Sync services in a specific project from a stack configuration file.

The sync command will:
- Create services that exist in the config but not in the project
- Update services that exist in both the config and the project
- Delete services that exist in the project but not in the config, only
  with --allow-delete=services; otherwise those deletions are refused and
  reported on stderr while creates and updates still apply

Updates replace the whole live spec of each service. For every service
updated, the live revision being replaced is printed to stderr so a sync
from a stale config file is visible before it lands. With
--allow-delete=services, deletes run after service creates/updates.

The project is selected with --project or via 'iai projects select', and the config file with --cfg-file.`,
	Example: `  iai services sync --cfg-file stack.yaml
  iai services sync --cfg-file stack.yaml --project my-project
  iai services sync --cfg-file stack.yaml --allow-delete services`,
	Args:       cobra.NoArgs,
	Deprecated: "use 'iai stack sync' instead",
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		if cfgFilePath == "" {
			return fmt.Errorf("config file is required; please provide --cfg-file")
		}

		cfg, err := files.LoadStackConfig(cfgFilePath)
		if err != nil {
			return fmt.Errorf("failed to load stack config: %w", err)
		}

		if cfg.StackId == "" {
			return fmt.Errorf("stack-id is required for sync command")
		}

		cookies, err := files.LoadSessionCookies(cfgDirName, sessionFileName)
		if err != nil {
			return fmt.Errorf("failed to load session: %w", err)
		}

		apiClient, err := platform.NewAPIClient(
			hostname,
			defaultHTTPTimeout,
			token,
			apiKey,
			cookies,
		)
		if err != nil {
			return err
		}

		deployClient, err := deployment.NewDeploymentClient(
			deploymentHostname,
			defaultHTTPTimeout,
			token,
			apiKey,
			cookies,
		)
		if err != nil {
			return err
		}

		sess := session.NewSession(cfgDirName)

		orgName, err := sess.ResolveOrganization(cfg.Organization, syncOrganization)
		if err != nil {
			return err
		}

		projectName, err := sess.ResolveProject(cfg.Project, syncProject)
		if err != nil {
			return err
		}

		orgId, projectId, err := apiClient.GetProjectId(cmd.Context(), orgName, projectName)
		if err != nil {
			return err
		}

		svcBodies := make(map[string]deployment.CreateServiceBody)
		for name, svcCfg := range cfg.Services {
			svcBodies[name] = svcCfg.ToCreateRequest(cfg.StackId)
		}

		hasServices := false
		if len(svcBodies) == 0 {
			hasServices, err = sync.HasServices(
				cmd.Context(),
				deployClient,
				orgId,
				projectId,
				cfg.StackId,
			)
			if err != nil {
				return err
			}
		}
		if len(svcBodies) == 0 && !hasServices {
			fmt.Fprintf(out, "No services to sync for stack %q.\n", cfg.StackId)
			return nil
		}

		fmt.Fprintln(out)
		fmt.Fprint(out, "Syncing services")
		stop := output.PrintLoadingDots(out)

		result, err := sync.Services(
			cmd.Context(),
			cmd.ErrOrStderr(),
			deployClient,
			orgId,
			projectId,
			cfg.StackId,
			svcBodies,
			sync.Options{
				AllowDelete: sync.AllowDeleteResource(syncAllowDelete, "services"),
			},
		)
		stop()
		fmt.Fprintln(out)

		return sync.PrintResult(out, "services", result, err)
	},
}

func init() {
	// Flags for "services create"
	servCCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name to create the service in")
	servCCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name that owns the project")
	servCCmd.Flags().IntVar(&servicePort, "port", 0, "Service port to expose")
	addChoiceFlag(
		servCCmd, &serviceImageType, "image-type", "",
		"Image type; internal is the project's private registry, external any public registry",
		imageTypes,
	)
	servCCmd.Flags().
		StringVar(&serviceImageRepository, "image-repository", "", "Container image repository (external images only)")
	servCCmd.Flags().StringVar(&serviceImageName, "image-name", "", "Container image name")
	servCCmd.Flags().StringVar(&serviceImageTag, "image-tag", "", "Container image tag")

	servCCmd.Flags().
		IntVar(&serviceReplicas, "replicas", 0, "Number of replicas for the service (mutually exclusive with autoscaling)")
	servCCmd.Flags().
		StringVar(&serviceMemory, "memory", "", "Memory in megabytes (M) or gigabytes (G) (e.g. 128M, 512M, 1G, 1.5G)")
	servCCmd.Flags().
		StringVar(&serviceCPU, "cpu", "", "CPU cores or millicores (e.g. 0.5, 1, 2, 500m, 1000m)")
	_ = servCCmd.MarkFlagRequired("memory")
	_ = servCCmd.MarkFlagRequired("cpu")
	_ = servCCmd.MarkFlagRequired("image-type")
	_ = servCCmd.MarkFlagRequired("image-name")
	_ = servCCmd.MarkFlagRequired("image-tag")

	servCCmd.Flags().
		IntVar(&serviceAutoscalingMin, "autoscaling-min-replicas", 0, "Minimum number of replicas for autoscaling")
	servCCmd.Flags().
		IntVar(&serviceAutoscalingMax, "autoscaling-max-replicas", 0, "Maximum number of replicas for autoscaling")
	servCCmd.Flags().
		IntVar(&serviceAutoscalingCPU, "autoscaling-cpu-percentage", 0, "CPU percentage threshold for autoscaling")
	servCCmd.Flags().
		IntVar(&serviceAutoscalingMemory, "autoscaling-memory-percentage", 0, "Memory percentage threshold for autoscaling")

	servCCmd.Flags().
		StringArrayVar(&serviceEnvVars, "env", nil, "Environment variable (NAME=VALUE); can be repeated")
	servCCmd.Flags().
		StringArrayVar(&serviceSecretRefs, "secret", nil, "Secrets to be loaded as env vars; can be repeated")
	servCCmd.Flags().
		BoolVar(&serviceEndpoint, "endpoint", false, "Expose the service publicly at <service-name>-<project-hash>.interactive.ai")

	servCCmd.Flags().
		StringVar(&serviceHealthcheckPath, "healthcheck-path", "", "HTTP path for healthcheck endpoint (e.g. /health)")
	servCCmd.Flags().
		IntVar(&serviceHealthcheckInitialDelay, "healthcheck-initial-delay", 0, "Initial delay in seconds before starting healthchecks")

	servCCmd.Flags().
		StringVar(&serviceScheduleUptime, "schedule-uptime", "", "When the service should be running (mutually exclusive with --schedule-downtime). Format: comma-separated entries of DAY_FROM-DAY_TO HH:MM-HH:MM. Weekdays: Mon, Tue, Wed, Thu, Fri, Sat, Sun (case-insensitive). Times in 24h format; start: 00:00-23:59, end: 00:00-24:00 (24:00 = end of day). Example: 'Mon-Fri 07:30-20:30' or 'Mon-Fri 08:00-18:00, Sat 10:00-14:00'")
	servCCmd.Flags().
		StringVar(&serviceScheduleDowntime, "schedule-downtime", "", "When the service should be scaled down (mutually exclusive with --schedule-uptime). Format: comma-separated entries of DAY_FROM-DAY_TO HH:MM-HH:MM. Weekdays: Mon, Tue, Wed, Thu, Fri, Sat, Sun (case-insensitive). Times in 24h format; start: 00:00-23:59, end: 00:00-24:00 (24:00 = end of day). Example: 'Sat-Sun 00:00-24:00'")
	servCCmd.Flags().
		StringVar(&serviceScheduleTimezone, "schedule-timezone", "", "IANA timezone for the schedule (e.g. Europe/Berlin, US/Eastern, UTC); required with --schedule-uptime or --schedule-downtime")
	servCCmd.Flags().
		StringVar(&serviceStackId, "stack-id", "", "Stack ID to assign the service to")

	// Flags for "services update"
	servUCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name to update the service in")
	servUCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name that owns the project")
	servUCmd.Flags().IntVar(&servicePort, "port", 0, "Service port to expose")
	addChoiceFlag(
		servUCmd, &serviceImageType, "image-type", "",
		"Image type; internal is the project's private registry, external any public registry",
		imageTypes,
	)
	servUCmd.Flags().
		StringVar(&serviceImageRepository, "image-repository", "", "Container image repository (external images only)")
	servUCmd.Flags().StringVar(&serviceImageName, "image-name", "", "Container image name")
	servUCmd.Flags().StringVar(&serviceImageTag, "image-tag", "", "Container image tag")

	servUCmd.Flags().
		IntVar(&serviceReplicas, "replicas", 0, "Number of replicas for the service (mutually exclusive with autoscaling)")
	servUCmd.Flags().
		StringVar(&serviceMemory, "memory", "", "Memory in megabytes (M) or gigabytes (G) (e.g. 128M, 512M, 1G, 1.5G)")
	servUCmd.Flags().
		StringVar(&serviceCPU, "cpu", "", "CPU cores or millicores (e.g. 0.5, 1, 2, 500m, 1000m)")

	servUCmd.Flags().
		IntVar(&serviceAutoscalingMin, "autoscaling-min-replicas", 0, "Minimum number of replicas for autoscaling")
	servUCmd.Flags().
		IntVar(&serviceAutoscalingMax, "autoscaling-max-replicas", 0, "Maximum number of replicas for autoscaling")
	servUCmd.Flags().
		IntVar(&serviceAutoscalingCPU, "autoscaling-cpu-percentage", 0, "CPU percentage threshold for autoscaling")
	servUCmd.Flags().
		IntVar(&serviceAutoscalingMemory, "autoscaling-memory-percentage", 0, "Memory percentage threshold for autoscaling")

	servUCmd.Flags().
		StringArrayVar(&serviceEnvVars, "env", nil, "Replaces the environment variables (NAME=VALUE); repeat for every entry to keep; dropping entries requires --force")
	servUCmd.Flags().
		StringArrayVar(&serviceSecretRefs, "secret", nil, "Replaces the secret references; repeat for every entry to keep; dropping entries requires --force")
	servUCmd.Flags().
		BoolVar(&serviceEndpoint, "endpoint", false, "Expose the service publicly at <service-name>-<project-hash>.interactive.ai")

	servUCmd.Flags().
		StringVar(&serviceHealthcheckPath, "healthcheck-path", "", "HTTP path for healthcheck endpoint (e.g. /health)")
	servUCmd.Flags().
		IntVar(&serviceHealthcheckInitialDelay, "healthcheck-initial-delay", 0, "Initial delay in seconds before starting healthchecks")

	servUCmd.Flags().
		StringVar(&serviceScheduleUptime, "schedule-uptime", "", "When the service should be running (mutually exclusive with --schedule-downtime). Format: comma-separated entries of DAY_FROM-DAY_TO HH:MM-HH:MM. Weekdays: Mon, Tue, Wed, Thu, Fri, Sat, Sun (case-insensitive). Times in 24h format; start: 00:00-23:59, end: 00:00-24:00 (24:00 = end of day). Example: 'Mon-Fri 07:30-20:30' or 'Mon-Fri 08:00-18:00, Sat 10:00-14:00'")
	servUCmd.Flags().
		StringVar(&serviceScheduleDowntime, "schedule-downtime", "", "When the service should be scaled down (mutually exclusive with --schedule-uptime). Format: comma-separated entries of DAY_FROM-DAY_TO HH:MM-HH:MM. Weekdays: Mon, Tue, Wed, Thu, Fri, Sat, Sun (case-insensitive). Times in 24h format; start: 00:00-23:59, end: 00:00-24:00 (24:00 = end of day). Example: 'Sat-Sun 00:00-24:00'")
	servUCmd.Flags().
		StringVar(&serviceScheduleTimezone, "schedule-timezone", "", "IANA timezone for the schedule (e.g. Europe/Berlin, US/Eastern, UTC); required with --schedule-uptime or --schedule-downtime")
	servUCmd.Flags().
		BoolVar(&serviceClearEnv, "clear-env", false, "Remove all environment variables from the service")
	servUCmd.Flags().
		BoolVar(&serviceClearSecret, "clear-secret", false, "Remove all secret references from the service")
	servUCmd.Flags().
		BoolVar(&serviceClearHealthcheck, "clear-healthcheck", false, "Remove the healthcheck configuration from the service")
	servUCmd.Flags().
		BoolVar(&serviceClearSchedule, "clear-schedule", false, "Remove the schedule configuration from the service")
	servUCmd.Flags().
		StringVar(&serviceStackId, "stack-id", "", "Stack ID to assign the service to")
	servUCmd.Flags().
		BoolVar(&serviceClearStackId, "clear-stack-id", false, "Remove the service from its stack")
	servUCmd.Flags().
		IntVar(&serviceExpectRevision, "expect-revision", 0, "Fail without applying unless the live revision equals this value; 0 is valid and matches a never-updated service (opt-in staleness guard)")
	servUCmd.Flags().
		BoolVar(&serviceForce, "force", false, "Apply even when the update would drop live env vars or secret refs")
	indexFlag(servUCmd, "env", "replaces")
	indexFlag(servUCmd, "secret", "replaces")

	// Flags for "services list"
	servListCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name to list services from")
	servListCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name that owns the project")
	servListCmd.Flags().BoolVar(&serviceListJSON, "json", false, "Output raw API response as JSON")
	servListCmd.Flags().BoolVar(&serviceListYAML, "yaml", false, "Output raw API response as YAML")
	servListCmd.Flags().
		BoolVarP(&serviceListWatch, "watch", "w", false, "Poll and refresh the list every 2s until interrupted")
	servListCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	servListCmd.MarkFlagsMutuallyExclusive("watch", "json")
	servListCmd.MarkFlagsMutuallyExclusive("watch", "yaml")

	// Flags for "services describe"
	servDescribeCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name")
	servDescribeCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name")
	servDescribeCmd.Flags().
		IntVar(&serviceDescribeRevision, "revision", 0, "Show a specific past revision instead of the current state")
	servDescribeCmd.Flags().
		BoolVar(&serviceDescribeJSON, "json", false, "Output raw API response as JSON")
	servDescribeCmd.Flags().
		BoolVar(&serviceDescribeYAML, "yaml", false, "Output raw API response as YAML")
	servDescribeCmd.Flags().
		BoolVarP(&serviceDescribeWatch, "watch", "w", false, "Poll and refresh every 2s until interrupted")
	servDescribeCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	servDescribeCmd.MarkFlagsMutuallyExclusive("watch", "json")
	servDescribeCmd.MarkFlagsMutuallyExclusive("watch", "yaml")
	servDescribeCmd.MarkFlagsMutuallyExclusive("watch", "revision")

	// Flags for "services delete"
	servDCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name to delete the service from")
	servDCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name that owns the project")

	// Flags for "services restart"
	servRestartCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name to restart the service in")
	servRestartCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name that owns the project")

	// Flags for "services deactivate"
	servDeactivateCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name")
	servDeactivateCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name")

	// Flags for "services activate"
	servActivateCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name")
	servActivateCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name")

	// Flags for "services logs"
	servLogsCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name that owns the service")
	servLogsCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name that owns the project")
	servLogsCmd.Flags().
		BoolVarP(&servLogsOptions.Follow, "follow", "f", false, "Stream new log entries as they arrive; mutually exclusive with --end-time")
	servLogsCmd.Flags().
		StringVar(&servLogsOptions.Since, "since", "", logsSinceUsage)
	servLogsCmd.Flags().
		StringVar(&servLogsOptions.StartTime, "start-time", "", logsStartTimeUsage)
	servLogsCmd.Flags().
		StringVar(&servLogsOptions.EndTime, "end-time", "", "Absolute RFC3339 end timestamp (e.g. 2026-02-24T12:00:00Z); requires --start-time; mutually exclusive with --since and --follow")
	servLogsCmd.Flags().
		BoolVar(&servLogsRaw, "raw", false, "Output exact server JSON lines without formatting")
	servLogsCmd.Flags().
		BoolVar(&servLogsDecode, "decode", false, "Decode embedded JSON strings into nested JSON values; outputs raw JSON")
	servLogsCmd.Flags().
		StringSliceVar(&servLogsFields, "fields", nil, "Additional fields to show after the message for structured (JSON) logs (e.g. --fields logger,pid); ignored for plain-text logs; use --raw for exact server JSON")
	servLogsCmd.Flags().
		BoolVar(&servLogsAllFields, "all-fields", false, "Show all extra top-level fields from structured (JSON) logs after the message")
	servLogsCmd.Flags().
		BoolVar(&servLogsTimestamps, "timestamps", false, "Include platform log timestamps")
	servLogsCmd.Flags().
		IntVar(&servLogsOptions.Limit, "limit", 0, logsLimitUsage)
	indexLogsLimits(servLogsCmd)
	servLogsCmd.Flags().
		StringVar(&servLogsOptions.Message, "message", "", "Case-insensitive RE2 regular expression matched against the log line")
	addChoiceFlag(
		servLogsCmd, &servLogsOptions.Level, "level", "", "JSON log severity", mcpLogLevels,
	)
	indexFlag(servLogsCmd, "message", "regular expression")
	servLogsCmd.MarkFlagsMutuallyExclusive("raw", "fields")
	servLogsCmd.MarkFlagsMutuallyExclusive("raw", "all-fields")
	servLogsCmd.MarkFlagsMutuallyExclusive("decode", "fields")
	servLogsCmd.MarkFlagsMutuallyExclusive("decode", "all-fields")
	servLogsCmd.MarkFlagsMutuallyExclusive("fields", "all-fields")

	// Flags for "services log-fields"
	servLogFieldsCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name")
	servLogFieldsCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name")
	servLogFieldsCmd.Flags().
		StringVar(&servLogFieldsSince, "since", "1h", "Relative duration to scan (e.g. 5m, 1h)")

	// Flags for "services revisions"
	servRevisionsCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name")
	servRevisionsCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name")

	// Flags for "services diff"
	servDiffCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name")
	servDiffCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name")

	// Flags for "services port-forward"
	servPortForwardCmd.Flags().
		StringVarP(&serviceProject, "project", "p", "", "Project name")
	servPortForwardCmd.Flags().
		StringVarP(&serviceOrganization, "organization", "o", "", "Organization name")
	servPortForwardCmd.Flags().
		IntVar(&servPFPort, "port", 0, "Remote port on the service (defaults to the service's configured port)")
	servPortForwardCmd.Flags().
		IntVar(&servPFLocalPort, "local-port", 0, "Local port to listen on (defaults to the remote port)")

	// Flags for "services sync"
	servicesSyncCmd.Flags().
		StringVarP(&syncProject, "project", "p", "", "Project name to sync services in")
	servicesSyncCmd.Flags().
		StringVarP(&syncOrganization, "organization", "o", "", "Organization name that owns the project")
	servicesSyncCmd.Flags().
		StringSliceVar(&syncAllowDelete, "allow-delete", nil, "Resource types the sync may delete when the config omits them (services); deletions are refused otherwise")

	// Register commands
	rootCmd.AddCommand(servicesCmd)
	servicesCmd.AddCommand(servCCmd)
	servicesCmd.AddCommand(servUCmd)
	servicesCmd.AddCommand(servListCmd)
	servicesCmd.AddCommand(servDescribeCmd)
	servicesCmd.AddCommand(servDCmd)
	servicesCmd.AddCommand(servRestartCmd)
	servicesCmd.AddCommand(servDeactivateCmd)
	servicesCmd.AddCommand(servActivateCmd)
	servicesCmd.AddCommand(servLogsCmd)
	servicesCmd.AddCommand(servRevisionsCmd)
	servicesCmd.AddCommand(servDiffCmd)
	servicesCmd.AddCommand(servPortForwardCmd)
	servicesCmd.AddCommand(servicesSyncCmd)
	servicesCmd.AddCommand(servLogFieldsCmd)
}

var imageTypes = []string{"internal", "external"}
