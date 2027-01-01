package cmd

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	snapshotsOrganization string
	snapshotsProject      string

	snapshotsListFolder  string
	snapshotsListAgent   string
	snapshotsListColumns []string
	snapshotsListJSON    bool
	snapshotsListYAML    bool

	snapshotsGetJSON      bool
	snapshotsGetYAML      bool
	snapshotsGetScript    bool
	snapshotsGetPyproject bool

	snapshotsSaveFile      string
	snapshotsSaveScript    string
	snapshotsSavePyproject string

	snapshotsDeleteForce bool

	snapshotsGenerateFrom string
	snapshotsGenerateTo   string
	snapshotsGenerateSend bool

	snapshotsFilesFolder  string
	snapshotsFilesAgent   string
	snapshotsFilesPage    int
	snapshotsFilesLimit   int
	snapshotsFilesColumns []string
	snapshotsFilesJSON    bool
	snapshotsFilesYAML    bool

	snapshotsDownloadFileID string
	snapshotsDownloadFormat string
	snapshotsDownloadOutput string
	snapshotsDownloadForce  bool
)

func snapshotPath(projectID, snapshotID string) string {
	return fmt.Sprintf("/project/%s/dashboards/snapshots/%s", projectID, snapshotID)
}

// findSnapshot finds the snapshot named ref, ignoring case, or with id ref, as listed.
func findSnapshot(
	ctx context.Context,
	client *platform.APIClient,
	projectID, ref string,
) (platform.Snapshot, error) {
	snapshots, _, err := client.ListSnapshots(ctx, projectID, platform.SnapshotListOptions{})
	if err != nil {
		return platform.Snapshot{}, err
	}
	return inputs.ResolveSnapshot(snapshots, ref)
}

// snapshotAgentID is the --agent filter as an agent id: its name in lower case.
func snapshotAgentID(cmd *cobra.Command, agent string) (string, error) {
	name, err := agentFlag(cmd, agent, snapshotsOrganization, snapshotsProject)
	return strings.ToLower(name), err
}

var snapshotsCmd = &cobra.Command{
	Use:     "snapshots",
	Aliases: []string{"snapshot"},
	Short:   "Set up report snapshots and get their files",
	GroupID: groupGovernance,
	Long: `Read and change a project's snapshots. A snapshot is a report set up once; a file is one
generated report.

A snapshot is saved whole, as one document: print it with 'iai snapshots get <name> --yaml',
edit it, and save it with 'iai snapshots update <name> --file', or 'iai snapshots create --file'
for a new one. Changing a snapshot or generating a file requires iai login or JWT authentication.`,
	PersistentPreRun: chainRootPersistentPreRun,
}

var snapshotsListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List a project's snapshots",
	Example: `  iai snapshots list
  iai snapshots list --folder Finance --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		columns := snapshotsListColumns
		if len(columns) == 0 {
			columns = inputs.DefaultSnapshotColumns
		}
		if err := validateTableOnlyColumns(cmd, snapshotsListJSON, snapshotsListYAML); err != nil {
			return err
		}
		if err := inputs.ValidateColumns(columns, inputs.AllSnapshotColumns); err != nil {
			return err
		}
		pCtx, client, _, err := resolveProject(
			cmd.Context(), snapshotsOrganization, snapshotsProject,
		)
		if err != nil {
			return err
		}
		agent, err := snapshotAgentID(cmd, snapshotsListAgent)
		if err != nil {
			return err
		}
		var folders []platform.ReportFolder
		if snapshotsListFolder != "" || !snapshotsListJSON && !snapshotsListYAML {
			if folders, err = client.ListReportFolders(cmd.Context(), pCtx.projectId); err != nil {
				return err
			}
		}
		folderID := ""
		if snapshotsListFolder != "" {
			if folderID, err = inputs.ResolveReportFolder(
				folders,
				snapshotsListFolder,
			); err != nil {
				return err
			}
		}
		snapshots, body, err := client.ListSnapshots(
			cmd.Context(), pCtx.projectId,
			platform.SnapshotListOptions{FolderID: folderID, AgentID: agent},
		)
		if err != nil {
			return err
		}
		if snapshotsListJSON {
			return output.PrintRawJSON(out, body)
		}
		if snapshotsListYAML {
			return output.PrintRawYAML(out, body)
		}
		return output.PrintSnapshotList(out, snapshots, inputs.ReportFolderNames(folders), columns)
	},
}

var snapshotsGetCmd = &cobra.Command{
	Use:     "get <name|id>",
	Aliases: []string{"describe", "desc"},
	Short:   "Show a snapshot, or print it as a document to save",
	Example: `  iai snapshots get "Cost Summary"
  iai snapshots get "Cost Summary" --yaml > snapshot.yaml`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		pCtx, client, _, err := resolveProject(
			cmd.Context(), snapshotsOrganization, snapshotsProject,
		)
		if err != nil {
			return err
		}
		found, err := findSnapshot(cmd.Context(), client, pCtx.projectId, args[0])
		if err != nil {
			return err
		}
		snapshot, raw, err := client.GetSnapshot(cmd.Context(), pCtx.projectId, found.ID)
		if err != nil {
			return err
		}
		if snapshotsGetScript || snapshotsGetPyproject {
			file := snapshot.Script
			if snapshotsGetPyproject {
				file = snapshot.Pyproject
			}
			if file == "" {
				return fmt.Errorf("the platform sent no such file for snapshot %q", snapshot.Name)
			}
			_, err := io.WriteString(out, file)
			return err
		}
		folder, err := reportFolder(cmd.Context(), client, pCtx.projectId, snapshot.FolderID)
		if err != nil {
			return err
		}
		if snapshotsGetJSON || snapshotsGetYAML {
			doc, err := inputs.SnapshotDocumentOf(raw, folder)
			if err != nil {
				return err
			}
			if snapshotsGetJSON {
				return output.PrintRawJSON(out, doc)
			}
			return output.PrintRawYAML(out, doc)
		}
		return output.PrintSnapshotSummary(out, snapshot, folder)
	},
}

var snapshotsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a snapshot from a document",
	Long: `Create a snapshot from a YAML or JSON document, as 'iai snapshots get --yaml' prints it.
Fields only the platform sets are ignored.`,
	Example: `  iai snapshots create --file snapshot.yaml --script main.py --pyproject pyproject.toml`,
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return saveSnapshot(cmd, "")
	},
}

var snapshotsUpdateCmd = &cobra.Command{
	Use:     "update <name|id>",
	Short:   "Replace a snapshot with a document",
	Example: `  iai snapshots update "Cost Summary" --file snapshot.yaml`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return saveSnapshot(cmd, args[0])
	},
}

// saveSnapshot creates the document as a new snapshot (ref empty) or replaces the one ref names.
func saveSnapshot(cmd *cobra.Command, ref string) error {
	if err := requireLoginAuth(reportWrites); err != nil {
		return err
	}
	doc, err := inputs.ReadSnapshotDocument(snapshotsSaveFile, cmd.InOrStdin())
	if err != nil {
		return err
	}
	script, err := inputs.ReadJobFile(snapshotsSaveScript)
	if err != nil {
		return err
	}
	pyproject, err := inputs.ReadJobFile(snapshotsSavePyproject)
	if err != nil {
		return err
	}
	if doc, err = inputs.WithSnapshotFiles(doc, script, pyproject); err != nil {
		return err
	}
	ctx := cmd.Context()
	pCtx, client, _, err := resolveProject(ctx, snapshotsOrganization, snapshotsProject)
	if err != nil {
		return err
	}
	var folders []platform.ReportFolder
	if doc.Folder != nil {
		if folders, err = client.ListReportFolders(ctx, pCtx.projectId); err != nil {
			return err
		}
	}
	body, err := inputs.SnapshotBodyOf(doc, folders)
	if err != nil {
		return err
	}
	id := ""
	if ref != "" {
		found, err := findSnapshot(ctx, client, pCtx.projectId, ref)
		if err != nil {
			return err
		}
		id = found.ID
	}
	saved, err := client.SaveSnapshot(ctx, pCtx.projectId, id, body)
	if err != nil {
		return err
	}
	output.PrintSnapshotSaved(cmd.OutOrStdout(), saved, snapshotPath(pCtx.projectId, saved.ID))
	return nil
}

var snapshotsDeleteCmd = &cobra.Command{
	Use:     "delete <name|id>",
	Aliases: []string{"rm"},
	Short:   "Delete a snapshot",
	Long:    "Delete a snapshot. Files already made stay in the file store.",
	Example: `  iai snapshots delete "Cost Summary" -f`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireLoginAuth(reportWrites); err != nil {
			return err
		}
		pCtx, client, _, err := resolveProject(
			cmd.Context(), snapshotsOrganization, snapshotsProject,
		)
		if err != nil {
			return err
		}
		found, err := findSnapshot(cmd.Context(), client, pCtx.projectId, args[0])
		if err != nil {
			return err
		}
		if !snapshotsDeleteForce {
			fmt.Fprintln(cmd.ErrOrStderr(), "Files already made stay in the file store.")
			confirmed, err := confirmDeletion(
				cmd.InOrStdin(), cmd.ErrOrStderr(),
				fmt.Sprintf("snapshot %q", output.Printable(found.Name)),
			)
			if err != nil {
				return err
			}
			if !confirmed {
				fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
				return nil
			}
		}
		if err := client.DeleteSnapshot(cmd.Context(), pCtx.projectId, found.ID); err != nil {
			return err
		}
		fmt.Fprintf(
			cmd.OutOrStdout(),
			"Deleted snapshot %q (id %s). Its files stay in the file store.\n",
			output.Printable(found.Name), found.ID,
		)
		return nil
	},
}

var snapshotsGenerateCmd = &cobra.Command{
	Use:   "generate <name|id>",
	Short: "Start a file of a snapshot",
	Long:  "Start a file of a snapshot and return without waiting for it.",
	Example: `  iai snapshots generate "Cost Summary"
  iai snapshots generate "Cost Summary" --from-timestamp 2026-12-01T00:00:00Z --send`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireLoginAuth(reportWrites); err != nil {
			return err
		}
		body, err := inputs.GenerateSnapshotBodyOf(
			snapshotsGenerateFrom, snapshotsGenerateTo, snapshotsGenerateSend, time.Now(),
		)
		if err != nil {
			return err
		}
		pCtx, client, _, err := resolveProject(
			cmd.Context(), snapshotsOrganization, snapshotsProject,
		)
		if err != nil {
			return err
		}
		found, err := findSnapshot(cmd.Context(), client, pCtx.projectId, args[0])
		if err != nil {
			return err
		}
		file, err := client.GenerateSnapshot(cmd.Context(), pCtx.projectId, found.ID, body)
		if err != nil {
			return err
		}
		output.PrintSnapshotGenerating(cmd.OutOrStdout(), file, found.Name)
		return nil
	},
}

var snapshotsFilesCmd = &cobra.Command{
	Use:   "files [name|id]",
	Short: "List snapshot files, newest first",
	Example: `  iai snapshots files
  iai snapshots files "Cost Summary" --limit 10`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		columns := snapshotsFilesColumns
		if len(columns) == 0 {
			columns = inputs.DefaultSnapshotFileColumns
		}
		if err := validateTableOnlyColumns(
			cmd,
			snapshotsFilesJSON,
			snapshotsFilesYAML,
		); err != nil {
			return err
		}
		if err := inputs.ValidateColumns(columns, inputs.AllSnapshotFileColumns); err != nil {
			return err
		}
		if err := inputs.ValidateSnapshotFilePage(
			snapshotsFilesPage,
			snapshotsFilesLimit,
		); err != nil {
			return err
		}
		pCtx, client, _, err := resolveProject(
			cmd.Context(), snapshotsOrganization, snapshotsProject,
		)
		if err != nil {
			return err
		}
		opts := platform.SnapshotFileListOptions{
			Page:  snapshotsFilesPage,
			Limit: snapshotsFilesLimit,
		}
		// A named snapshot is not narrowed to the selected agent, only to an --agent given.
		if len(args) == 0 || cmd.Flags().Changed("agent") {
			if opts.AgentID, err = snapshotAgentID(cmd, snapshotsFilesAgent); err != nil {
				return err
			}
		}
		if snapshotsFilesFolder != "" {
			folders, err := client.ListReportFolders(cmd.Context(), pCtx.projectId)
			if err != nil {
				return err
			}
			if opts.FolderID, err = inputs.ResolveReportFolder(
				folders,
				snapshotsFilesFolder,
			); err != nil {
				return err
			}
		}
		if len(args) == 1 {
			found, err := findSnapshot(cmd.Context(), client, pCtx.projectId, args[0])
			if err != nil {
				return err
			}
			opts.SnapshotID = found.ID
		}
		page, body, err := client.ListSnapshotFiles(cmd.Context(), pCtx.projectId, opts)
		if err != nil {
			return err
		}
		if snapshotsFilesJSON {
			return output.PrintRawJSON(out, body)
		}
		if snapshotsFilesYAML {
			return output.PrintRawYAML(out, body)
		}
		return output.PrintSnapshotFiles(out, page, columns)
	},
}

var snapshotsDownloadCmd = &cobra.Command{
	Use:   "download <name|id>",
	Short: "Download a snapshot's newest ready file",
	Example: `  iai snapshots download "Cost Summary"
  iai snapshots download "Cost Summary" --format csv --output - > cost.csv`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if snapshotsDownloadOutput != "" && snapshotsDownloadOutput != "-" {
			if err := refuseExistingTarget(
				snapshotsDownloadOutput,
				snapshotsDownloadForce,
			); err != nil {
				return err
			}
		}
		ctx := cmd.Context()
		pCtx, client, _, err := resolveProject(
			ctx, snapshotsOrganization, snapshotsProject,
			resolveOpts{deployTimeout: defaultHTTPTimeout, apiTimeout: defaultFilesTimeout},
		)
		if err != nil {
			return err
		}
		found, err := findSnapshot(ctx, client, pCtx.projectId, args[0])
		if err != nil {
			return err
		}
		file, err := findSnapshotFile(ctx, client, pCtx.projectId, found, snapshotsDownloadFileID)
		if err != nil {
			return err
		}
		format, storeID, err := inputs.SnapshotFileFormat(file.Formats, snapshotsDownloadFormat)
		if err != nil {
			return err
		}
		bar := output.NewProgressBar(
			cmd.ErrOrStderr(), 0, fmt.Sprintf("Downloading %s", output.Printable(file.Name)),
		)
		download := func(dest io.Writer) (string, error) {
			defer bar.Finish()
			name, _, err := client.DownloadFile(
				ctx, pCtx.orgId, pCtx.projectId, storeID, dest, bar.Add, bar.SetTotal,
			)
			return name, err
		}
		return saveDownload(
			cmd, snapshotsDownloadOutput, file.Name+"."+format, snapshotsDownloadForce, download,
		)
	},
}

// findSnapshotFile looks through the snapshot's files, page by page, for the one to download.
func findSnapshotFile(
	ctx context.Context,
	client *platform.APIClient,
	projectID string,
	snapshot platform.Snapshot,
	fileID string,
) (platform.SnapshotFile, error) {
	opts := platform.SnapshotFileListOptions{SnapshotID: snapshot.ID, Limit: 100}
	for opts.Page = 1; ; opts.Page++ {
		page, _, err := client.ListSnapshotFiles(ctx, projectID, opts)
		if err != nil {
			return platform.SnapshotFile{}, err
		}
		file, ok, err := inputs.PickSnapshotFile(page.Files, fileID)
		if ok || err != nil {
			return file, err
		}
		if opts.Page >= page.Meta.TotalPages {
			break
		}
	}
	if fileID != "" {
		return platform.SnapshotFile{}, fmt.Errorf(
			"snapshot %q has no file %s; run 'iai snapshots files %q'",
			snapshot.Name, fileID, snapshot.Name,
		)
	}
	return platform.SnapshotFile{}, fmt.Errorf(
		"snapshot %q has no ready file; make one with 'iai snapshots generate %q'",
		snapshot.Name, snapshot.Name,
	)
}

func init() {
	snapshotsCmd.PersistentFlags().
		StringVarP(&snapshotsOrganization, "organization", "o", "", "Organization name that owns the project")
	snapshotsCmd.PersistentFlags().
		StringVarP(&snapshotsProject, "project", "p", "", "Project name that owns the snapshots")

	snapshotsListCmd.Flags().
		StringVar(&snapshotsListFolder, "folder", "", "Only snapshots in this folder; none for no folder")
	snapshotsListCmd.Flags().
		StringVar(&snapshotsListAgent, "agent", "", "Filter by agent name; defaults to the selected agent")
	snapshotsListCmd.Flags().
		StringSliceVar(&snapshotsListColumns, "columns", nil, fmt.Sprintf(
			"Columns to display for table output only (comma-separated). Cannot be used with --json or --yaml. Available: %s",
			strings.Join(inputs.AllSnapshotColumns, ", "),
		))
	snapshotsListCmd.Flags().
		BoolVar(&snapshotsListJSON, "json", false, "Output raw API response as JSON")
	snapshotsListCmd.Flags().
		BoolVar(&snapshotsListYAML, "yaml", false, "Output raw API response as YAML")
	snapshotsListCmd.MarkFlagsMutuallyExclusive("json", "yaml")

	snapshotsGetCmd.Flags().
		BoolVar(&snapshotsGetJSON, "json", false, "Output the snapshot as a JSON document that create and update read back")
	snapshotsGetCmd.Flags().
		BoolVar(&snapshotsGetYAML, "yaml", false, "Output the snapshot as a YAML document that create and update read back")
	snapshotsGetCmd.Flags().
		BoolVar(&snapshotsGetScript, "script", false, "Print only the snapshot's script")
	snapshotsGetCmd.Flags().
		BoolVar(&snapshotsGetPyproject, "pyproject", false, "Print only the snapshot's pyproject.toml")
	snapshotsGetCmd.MarkFlagsMutuallyExclusive("json", "yaml", "script", "pyproject")

	for _, c := range []*cobra.Command{snapshotsCreateCmd, snapshotsUpdateCmd} {
		c.Flags().
			StringVar(&snapshotsSaveFile, "file", "", "Path to the YAML or JSON snapshot document; - reads stdin")
		c.Flags().
			StringVar(&snapshotsSaveScript, "script", "", "Local Python file to save as the snapshot's script")
		c.Flags().
			StringVar(&snapshotsSavePyproject, "pyproject", "", "Local pyproject.toml to save with the script")
		_ = c.MarkFlagRequired("file")
		indexFlag(c, "file", "- reads stdin")
	}

	snapshotsDeleteCmd.Flags().
		BoolVarP(&snapshotsDeleteForce, "force", "f", false, "Skip the confirmation prompt")

	snapshotsGenerateCmd.Flags().
		StringVar(&snapshotsGenerateFrom, "from-timestamp", "", "Start of the period, included (ISO 8601, default: 7 days before its end)")
	snapshotsGenerateCmd.Flags().
		StringVar(&snapshotsGenerateTo, "to-timestamp", "", "End of the period, not included (ISO 8601, default: now); at most 90 days")
	snapshotsGenerateCmd.Flags().
		BoolVar(&snapshotsGenerateSend, "send", false, "Send the file to the snapshot's recipients")

	snapshotsFilesCmd.Flags().
		StringVar(&snapshotsFilesFolder, "folder", "", "Only files of snapshots in this folder; none for no folder")
	snapshotsFilesCmd.Flags().
		StringVar(&snapshotsFilesAgent, "agent", "", "Filter by agent name; defaults to the selected agent")
	snapshotsFilesCmd.Flags().
		IntVar(&snapshotsFilesPage, "page", 1, "Page number")
	snapshotsFilesCmd.Flags().
		IntVar(&snapshotsFilesLimit, "limit", 0, "Files per page (server default: 50, max 100)")
	snapshotsFilesCmd.Flags().
		StringSliceVar(&snapshotsFilesColumns, "columns", nil, fmt.Sprintf(
			"Columns to display for table output only (comma-separated). Cannot be used with --json or --yaml. Available: %s",
			strings.Join(inputs.AllSnapshotFileColumns, ", "),
		))
	snapshotsFilesCmd.Flags().
		BoolVar(&snapshotsFilesJSON, "json", false, "Output raw API response as JSON")
	snapshotsFilesCmd.Flags().
		BoolVar(&snapshotsFilesYAML, "yaml", false, "Output raw API response as YAML")
	snapshotsFilesCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	indexFlag(snapshotsFilesCmd, "limit", "max 100")

	snapshotsDownloadCmd.Flags().
		StringVar(&snapshotsDownloadFileID, "file-id", "", "Download this file instead of the newest ready one")
	snapshotsDownloadCmd.Flags().
		StringVar(&snapshotsDownloadFormat, "format", "", "Format to download, such as pdf or csv; needed when the file has several")
	snapshotsDownloadCmd.Flags().
		StringVar(&snapshotsDownloadOutput, "output", "", "Local path to write to (default: the stored name); - for stdout")
	snapshotsDownloadCmd.Flags().
		BoolVarP(&snapshotsDownloadForce, "force", "f", false, "Overwrite an existing local file")

	snapshotsCmd.AddCommand(snapshotsListCmd)
	snapshotsCmd.AddCommand(snapshotsGetCmd)
	snapshotsCmd.AddCommand(snapshotsCreateCmd)
	snapshotsCmd.AddCommand(snapshotsUpdateCmd)
	snapshotsCmd.AddCommand(snapshotsDeleteCmd)
	snapshotsCmd.AddCommand(snapshotsGenerateCmd)
	snapshotsCmd.AddCommand(snapshotsFilesCmd)
	snapshotsCmd.AddCommand(snapshotsDownloadCmd)
	rootCmd.AddCommand(snapshotsCmd)
}
