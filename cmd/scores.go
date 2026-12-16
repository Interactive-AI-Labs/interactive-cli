package cmd

import (
	"strings"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	scoresFromTimestamp string
	scoresToTimestamp   string
	scoresCursor        string
	scoresLimit         int
	scoresFields        string
	scoresName          string
	scoresTraceID       string
	scoresObservationID string
	scoresSessionID     string
	scoresSource        string
	scoresDataType      string
	scoresEnvironment   string
	scoresConfigID      string
	scoresMinValue      float64
	scoresMaxValue      float64
	scoresScoreIDs      []string
	scoresUserID        string
	scoresTraceTags     []string
	scoresAgent         string
	scoresValue         string
	scoresOperator      string
	scoresColumns       []string
	scoresListJSON      bool
	scoresListYAML      bool
	scoresListOrg       string
	scoresListProject   string

	scoreCreateID           string
	scoreCreateName         string
	scoreCreateTraceID      string
	scoreCreateObservation  string
	scoreCreateSessionID    string
	scoreCreateValue        string
	scoreCreateDataType     string
	scoreCreateComment      string
	scoreCreateMetadataJSON string
	scoreCreateEnvironment  string
	scoreCreateConfigID     string
	scoreCreateQueueID      string
	scoreCreateJSON         bool
	scoreCreateYAML         bool
	scoreCreateOrg          string
	scoreCreateProject      string

	scoreUpdateValue    string
	scoreUpdateComment  string
	scoreUpdateDataType string
	scoreUpdateQueueID  string
	scoreUpdateJSON     bool
	scoreUpdateYAML     bool
	scoreUpdateOrg      string
	scoreUpdateProject  string

	scoreDeleteOrg     string
	scoreDeleteProject string
)

var scoresCmd = &cobra.Command{
	Use:              "scores",
	Aliases:          []string{"score"},
	Short:            "Read and write evaluation scores",
	GroupID:          groupImprovement,
	Long:             `Manage observability scores. Signed in, create and update write annotations by you; delete needs an API key.`,
	PersistentPreRun: chainRootPersistentPreRun,
}

var scoresListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List scores",
	Long: `List scores with optional filters.

Uses the platform API with dual authentication (API key or session).
If --from-timestamp is not provided, defaults to 7 days ago.`,
	Example: `  iai scores list
  iai scores list --agent my-agent
  iai scores list --name accuracy --data-type NUMERIC
  iai scores list --from-timestamp 2026-01-01T00:00:00Z --to-timestamp 2026-02-01T00:00:00Z --limit 50
  iai scores list --trace-id trace-abc123 --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		columns := scoresColumns
		if len(columns) == 0 {
			columns = inputs.DefaultScoreColumns
		}
		if err := validateTableOnlyColumns(cmd, scoresListJSON, scoresListYAML); err != nil {
			return err
		}
		if !scoresListJSON && !scoresListYAML {
			if err := inputs.ValidateColumns(columns, inputs.AllScoreColumns); err != nil {
				return err
			}
		}

		fromTS := scoresFromTimestamp
		if fromTS == "" {
			fromTS = time.Now().UTC().Add(-7 * 24 * time.Hour).Format(time.RFC3339)
		}

		agent := ""
		var err error
		if cmd.Flags().Changed("agent") || scoresTraceID == "" && scoresObservationID == "" &&
			scoresSessionID == "" && len(scoresScoreIDs) == 0 {
			if agent, err = agentFlag(
				cmd,
				scoresAgent,
				scoresListOrg,
				scoresListProject,
			); err != nil {
				return err
			}
		}

		opts := platform.ScoreListOptions{
			FromTimestamp: fromTS,
			ToTimestamp:   scoresToTimestamp,
			Cursor:        scoresCursor,
			Limit:         scoresLimit,
			Fields:        scoresFields,
			Name:          scoresName,
			TraceID:       scoresTraceID,
			ObservationID: scoresObservationID,
			SessionID:     scoresSessionID,
			Source:        scoresSource,
			DataType:      scoresDataType,
			Environment:   scoresEnvironment,
			ConfigID:      scoresConfigID,
			ScoreIDs:      scoresScoreIDs,
			UserID:        scoresUserID,
			TraceTags:     scoresTraceTags,
			Agent:         agent,
			Value:         scoresValue,
			Operator:      scoresOperator,
		}
		if cmd.Flags().Changed("min-value") {
			opts.MinValue = &scoresMinValue
		}
		if cmd.Flags().Changed("max-value") {
			opts.MaxValue = &scoresMaxValue
		}

		opts, err = inputs.PrepareScoreListOptions(opts)
		if err != nil {
			return err
		}

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), scoresListOrg, scoresListProject)
		if err != nil {
			return err
		}

		scores, meta, rawJSON, err := apiClient.ListScores(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			opts,
		)
		if err != nil {
			return err
		}

		if scoresListJSON {
			return output.PrintRawJSON(out, rawJSON)
		}

		if scoresListYAML {
			return output.PrintRawYAML(out, rawJSON)
		}

		return output.PrintScoreList(out, scores, meta, columns)
	},
}

var scoresCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a score",
	Long: `Create a score on a trace, an observation (with its trace) or a session.

Signed in, the score is an annotation by you: --config-id is required and the data type comes from the config.
With an API key, it is an API score.`,
	Example: `  iai scores create --name accuracy --value 0.95 --trace-id trace-abc123
  iai scores create --name relevance --value 1 --data-type NUMERIC --trace-id trace-abc123 --observation-id obs-xyz789 --comment "looks good"
  iai scores create --name sentiment --value positive --data-type CATEGORICAL --session-id sess-456 --json
  iai scores create --name correct --value true --config-id config-123 --trace-id trace-abc123`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), scoreCreateOrg, scoreCreateProject)
		if err != nil {
			return err
		}

		// Signed in, the score is an annotation, so its data type is the config's.
		dataType := scoreCreateDataType
		if !apiClient.UsesAPIKey() {
			if err := inputs.CheckAnnotationCreate(scoreCreateID, scoreCreateConfigID); err != nil {
				return err
			}
		}
		if !apiClient.UsesAPIKey() && !cmd.Flags().Changed("data-type") {
			config, _, err := apiClient.GetScoreConfig(
				cmd.Context(), pCtx.orgId, pCtx.projectId, scoreCreateConfigID,
			)
			if err != nil {
				return err
			}
			dataType = config.DataType
		}

		body, err := inputs.BuildScoreCreateBody(inputs.ScoreCreateInput{
			ID:            scoreCreateID,
			Name:          scoreCreateName,
			TraceID:       scoreCreateTraceID,
			ObservationID: scoreCreateObservation,
			SessionID:     scoreCreateSessionID,
			DataType:      dataType,
			Value:         scoreCreateValue,
			Comment:       scoreCreateComment,
			MetadataJSON:  scoreCreateMetadataJSON,
			Environment:   scoreCreateEnvironment,
			ConfigID:      scoreCreateConfigID,
			QueueID:       scoreCreateQueueID,
		})
		if err != nil {
			return err
		}

		score, rawJSON, err := apiClient.CreateScore(
			cmd.Context(), pCtx.orgId, pCtx.projectId, body,
		)
		if err != nil {
			return err
		}

		if scoreCreateJSON {
			return output.PrintRawJSON(out, rawJSON)
		}

		if scoreCreateYAML {
			return output.PrintRawYAML(out, rawJSON)
		}

		return output.PrintScoreResult(out, "Created", score)
	},
}

var scoresUpdateCmd = &cobra.Command{
	Use:   "update <score-id>",
	Short: "Update an annotation",
	Long: `Change the value or comment of an annotation, whoever wrote it.

Signed in only.`,
	Example: `  iai scores update score-abc123 --value 0.8
  iai scores update score-abc123 --value no --data-type BOOLEAN --comment "missed the refund policy"
  iai scores update score-abc123 --value 1 --data-type CATEGORICAL`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), scoreUpdateOrg, scoreUpdateProject)
		if err != nil {
			return err
		}

		var comment, queueID *string
		if cmd.Flags().Changed("comment") {
			comment = &scoreUpdateComment
		}
		if q := strings.TrimSpace(scoreUpdateQueueID); q != "" {
			queueID = &q
		}
		body, err := inputs.BuildAnnotationUpdateBody(
			scoreUpdateValue, scoreUpdateDataType, comment, queueID,
		)
		if err != nil {
			return err
		}

		score, rawJSON, err := apiClient.UpdateAnnotation(
			cmd.Context(), pCtx.orgId, pCtx.projectId, strings.TrimSpace(args[0]), body,
		)
		if err != nil {
			return err
		}

		if scoreUpdateJSON {
			return output.PrintRawJSON(out, rawJSON)
		}

		if scoreUpdateYAML {
			return output.PrintRawYAML(out, rawJSON)
		}

		return output.PrintScoreResult(out, "Updated", score)
	},
}

var scoresDeleteCmd = &cobra.Command{
	Use:     "delete <score-id>",
	Aliases: []string{"rm"},
	Short:   "Delete a score",
	Long: `Delete a score by ID.

API key only; a session login or token is refused.`,
	Example: `  iai scores delete score-abc123
  iai scores delete score-abc123 -o my-org -p my-project`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		scoreID := strings.TrimSpace(args[0])

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), scoreDeleteOrg, scoreDeleteProject)
		if err != nil {
			return err
		}

		message, err := apiClient.DeleteScore(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			scoreID,
		)
		if err != nil {
			return err
		}

		return output.PrintDeleteSuccess(out, scoreID, "score", message)
	},
}

func init() {
	indexJSONShape(scoresCmd, "env")
	indexCommand(scoresUpdateCmd, "signed in only")
	indexCommand(scoresDeleteCmd, "API key only")
	scoresListCmd.Flags().StringVar(
		&scoresFromTimestamp,
		"from-timestamp",
		"",
		"Filter scores from this timestamp (ISO 8601, default: 7 days ago)",
	)
	indexFlag(scoresListCmd, "from-timestamp", "default: 7 days ago")
	scoresListCmd.Flags().
		StringVar(&scoresToTimestamp, "to-timestamp", "", "Filter scores to this timestamp (ISO 8601)")
	scoresListCmd.Flags().StringVar(&scoresCursor, "cursor", "", "Cursor for pagination")
	scoresListCmd.Flags().IntVar(&scoresLimit, "limit", 0, "Items per page (max 100)")
	indexFlag(scoresListCmd, "limit", "max 100")
	scoresListCmd.Flags().
		StringVar(&scoresFields, "fields", "", "Field groups to include (comma-separated)")
	scoresListCmd.Flags().StringVar(&scoresName, "name", "", "Filter by score name")
	scoresListCmd.Flags().StringVar(&scoresTraceID, "trace-id", "", "Filter by trace ID")
	scoresListCmd.Flags().
		StringVar(&scoresObservationID, "observation-id", "", "Filter by observation ID")
	scoresListCmd.Flags().
		StringVar(&scoresSessionID, "session-id", "", "Filter by session ID")
	scoresListCmd.Flags().StringVar(&scoresSource, "source", "", "Filter by source")
	addChoiceFlag(
		scoresListCmd, &scoresDataType, "data-type", "", "Filter by data type", scoreDataTypes,
	)
	scoresListCmd.Flags().
		StringVar(&scoresEnvironment, "environment", "", "Filter by environment")
	scoresListCmd.Flags().StringVar(&scoresConfigID, "config-id", "", "Filter by config ID")
	scoresListCmd.Flags().Float64Var(&scoresMinValue, "min-value", 0, "Minimum score value")
	scoresListCmd.Flags().Float64Var(&scoresMaxValue, "max-value", 0, "Maximum score value")
	scoresListCmd.Flags().
		StringArrayVar(&scoresScoreIDs, "score-id", nil, "Filter by score ID (repeatable)")
	scoresListCmd.Flags().StringVar(&scoresUserID, "user-id", "", "Filter by user ID")
	scoresListCmd.Flags().
		StringArrayVar(&scoresTraceTags, "trace-tag", nil, "Filter by trace tag (repeatable)")
	scoresListCmd.Flags().
		StringVar(&scoresAgent, "agent", "", "Filter by agent name or id; defaults to the selected agent unless an ID filter is set")
	scoresListCmd.Flags().StringVar(&scoresValue, "value", "", "Exact value filter")
	scoresListCmd.Flags().StringVar(&scoresOperator, "operator", "", "Operator for --value")
	scoresListCmd.Flags().
		StringSliceVar(&scoresColumns, "columns", nil, "Columns to display for table output only (comma-separated, default: id,name,data_type,value,source,timestamp,trace_id). Cannot be used with --json or --yaml.\nAvailable: id,name,data_type,value,source,timestamp,trace_id,observation_id,session_id,environment,config_id,user_id,comment")
	scoresListCmd.Flags().
		BoolVar(&scoresListJSON, "json", false, "Output raw API response as JSON")
	scoresListCmd.Flags().
		BoolVar(&scoresListYAML, "yaml", false, "Output raw API response as YAML")
	scoresListCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	scoresListCmd.Flags().
		StringVarP(&scoresListOrg, "organization", "o", "", "Organization name that owns the project")
	scoresListCmd.Flags().
		StringVarP(&scoresListProject, "project", "p", "", "Project name")

	scoresCreateCmd.Flags().StringVar(&scoreCreateID, "id", "", "Explicit score ID")
	scoresCreateCmd.Flags().StringVar(&scoreCreateName, "name", "", "Score name")
	scoresCreateCmd.Flags().StringVar(&scoreCreateTraceID, "trace-id", "", "Target trace ID")
	scoresCreateCmd.Flags().
		StringVar(&scoreCreateObservation, "observation-id", "", "Target observation ID")
	scoresCreateCmd.Flags().
		StringVar(&scoreCreateSessionID, "session-id", "", "Target session ID")
	scoresCreateCmd.Flags().StringVar(&scoreCreateValue, "value", "", "Score value")
	addChoiceFlag(
		scoresCreateCmd, &scoreCreateDataType, "data-type", "NUMERIC", "Score data type",
		scoreDataTypes,
	)
	scoresCreateCmd.Flags().StringVar(&scoreCreateComment, "comment", "", "Score comment")
	scoresCreateCmd.Flags().
		StringVar(&scoreCreateMetadataJSON, "metadata-json", "", "Metadata as JSON object")
	scoresCreateCmd.Flags().
		StringVar(&scoreCreateEnvironment, "environment", "", "Target environment")
	scoresCreateCmd.Flags().StringVar(&scoreCreateConfigID, "config-id", "", "Related config ID")
	scoresCreateCmd.Flags().StringVar(&scoreCreateQueueID, "queue-id", "", "Related queue ID")
	scoresCreateCmd.Flags().
		BoolVar(&scoreCreateJSON, "json", false, "Output raw API response as JSON")
	scoresCreateCmd.Flags().
		BoolVar(&scoreCreateYAML, "yaml", false, "Output raw API response as YAML")
	scoresCreateCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	scoresCreateCmd.Flags().
		StringVarP(&scoreCreateOrg, "organization", "o", "", "Organization name that owns the project")
	scoresCreateCmd.Flags().
		StringVarP(&scoreCreateProject, "project", "p", "", "Project name")
	_ = scoresCreateCmd.MarkFlagRequired("name")
	_ = scoresCreateCmd.MarkFlagRequired("value")

	scoresUpdateCmd.Flags().StringVar(&scoreUpdateValue, "value", "", "New score value")
	scoresUpdateCmd.Flags().
		StringVar(&scoreUpdateComment, "comment", "", `New comment; omitted keeps it, "" clears it`)
	addChoiceFlag(
		scoresUpdateCmd, &scoreUpdateDataType, "data-type", "",
		"How to read --value; omitted, a number is the value and anything else a label",
		scoreDataTypes,
	)
	scoresUpdateCmd.Flags().
		StringVar(&scoreUpdateQueueID, "queue-id", "", "Queue the edit comes from; omitted keeps the stored one")
	scoresUpdateCmd.Flags().
		BoolVar(&scoreUpdateJSON, "json", false, "Output raw API response as JSON")
	scoresUpdateCmd.Flags().
		BoolVar(&scoreUpdateYAML, "yaml", false, "Output raw API response as YAML")
	scoresUpdateCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	scoresUpdateCmd.Flags().
		StringVarP(&scoreUpdateOrg, "organization", "o", "", "Organization name that owns the project")
	scoresUpdateCmd.Flags().
		StringVarP(&scoreUpdateProject, "project", "p", "", "Project name")
	_ = scoresUpdateCmd.MarkFlagRequired("value")

	scoresDeleteCmd.Flags().
		StringVarP(&scoreDeleteOrg, "organization", "o", "", "Organization name that owns the project")
	scoresDeleteCmd.Flags().
		StringVarP(&scoreDeleteProject, "project", "p", "", "Project name")

	scoresCmd.AddCommand(scoresListCmd, scoresCreateCmd, scoresUpdateCmd, scoresDeleteCmd)
	rootCmd.AddCommand(scoresCmd)
}

var scoreDataTypes = []string{"NUMERIC", "CATEGORICAL", "BOOLEAN", "CORRECTION", "TEXT"}
