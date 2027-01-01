package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/spf13/cobra"
)

const defaultFilesTimeout = 15 * time.Minute

// Filesystem seams let tests verify rename placement and no-overwrite publication.
var (
	renameDownload = os.Rename
	linkDownload   = os.Link
)

var (
	filesUploadName    string
	filesUploadTimeout time.Duration
	filesUploadOrg     string
	filesUploadProject string

	filesListLimit    int
	filesListCursor   string
	filesListColumns  []string
	filesListVersions bool
	filesListJSON     bool
	filesListYAML     bool
	filesListOrg      string
	filesListProject  string

	filesDownloadVersion string
	filesDownloadOutput  string
	filesDownloadForce   bool
	filesDownloadTimeout time.Duration
	filesDownloadOrg     string
	filesDownloadProject string

	filesGetJSON    bool
	filesGetYAML    bool
	filesGetOrg     string
	filesGetProject string

	filesUpdateName    string
	filesUpdateTimeout time.Duration
	filesUpdateOrg     string
	filesUpdateProject string

	filesDeleteVersion string
	filesDeleteForce   bool
	filesDeleteOrg     string
	filesDeleteProject string

	filesRestoreTimeout time.Duration
	filesRestoreOrg     string
	filesRestoreProject string
)

var filesCmd = &cobra.Command{
	Use:              "files",
	Aliases:          []string{"file"},
	Short:            "Manage documents stored in a project",
	GroupID:          groupInfra,
	Long:             `Put documents into a project, list what it holds, and fetch them back. Works with API key (--api-key or INTERACTIVE_API_KEY) or session from 'iai login'.`,
	PersistentPreRun: chainRootPersistentPreRun,
}

var filesUploadCmd = &cobra.Command{
	Use:   "upload <local-file>",
	Short: "Upload a document into a project",
	Long: `Upload a local file into a project as a new document.

The stored name defaults to the local file's base name; use --name to store
it under a different name.`,
	Example: `  iai files upload ./report.pdf
  iai files upload ./report.pdf --name "Q3 Report.pdf"
  iai files upload ./big.bin --timeout 30m`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		localPath := args[0]

		info, err := regularFileInfo(localPath)
		if err != nil {
			return err
		}

		pCtx, apiClient, _, err := resolveProject(
			cmd.Context(), filesUploadOrg, filesUploadProject,
			resolveOpts{deployTimeout: defaultHTTPTimeout, apiTimeout: filesUploadTimeout},
		)
		if err != nil {
			return err
		}

		label := fmt.Sprintf("Uploading %s", filepath.Base(localPath))
		bar := output.NewProgressBar(cmd.ErrOrStderr(), info.Size(), label)
		result, err := apiClient.CreateFile(
			cmd.Context(), pCtx.orgId, pCtx.projectId, localPath, filesUploadName,
			bar.Add,
		)
		bar.Finish()
		if err != nil {
			return err
		}

		printFileResult(out, "Uploaded", result)

		return nil
	},
}

var filesListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List the files a project holds",
	Long:    `List a project's files, one entry per document at its current version.`,
	Example: `  iai files list
  iai files list --limit 20
  iai files list --cursor <cursor>
  iai files list --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		columns := filesListColumns
		if len(columns) == 0 {
			columns = inputs.DefaultFileColumns
		}
		if err := validateTableOnlyColumns(cmd, filesListJSON, filesListYAML); err != nil {
			return err
		}
		if !filesListJSON && !filesListYAML {
			if err := inputs.ValidateColumns(columns, inputs.AllFileColumns); err != nil {
				return err
			}
		}

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), filesListOrg, filesListProject)
		if err != nil {
			return err
		}

		opts := platform.FileListOptions{
			Cursor:          filesListCursor,
			IncludeVersions: filesListVersions,
		}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &filesListLimit
		}
		files, meta, rawJSON, err := apiClient.ListFiles(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			opts,
		)
		if err != nil {
			return err
		}

		if filesListJSON {
			return output.PrintRawJSON(out, rawJSON)
		}
		if filesListYAML {
			return output.PrintRawYAML(out, rawJSON)
		}
		return output.PrintFileList(out, files, meta, columns, filesListVersions)
	},
}

var filesGetCmd = &cobra.Command{
	Use:     "get <id|name>",
	Aliases: []string{"describe", "desc"},
	Short:   "Read a file's metadata and version history",
	Long:    `Read a file's current version and every version it holds, without transferring any bytes.`,
	Example: `  iai files get <id|name>
  iai files get <id|name> --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileRef := args[0]
		out := cmd.OutOrStdout()

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), filesGetOrg, filesGetProject)
		if err != nil {
			return err
		}

		meta, rawJSON, err := apiClient.GetFileMetadata(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			fileRef,
		)
		if err != nil {
			return reportFileRefAmbiguous(cmd, err)
		}

		if filesGetJSON {
			return output.PrintRawJSON(out, rawJSON)
		}
		if filesGetYAML {
			return output.PrintRawYAML(out, rawJSON)
		}
		return output.PrintFileDetail(out, meta)
	},
}

var filesUpdateCmd = &cobra.Command{
	Use:   "update <id|name> [local-file]",
	Short: "Update a file's contents or name",
	Long: `Upload local-file as a new version of an existing document, or omit
local-file and use --name to rename the file without creating a version.

When uploading a version, the file keeps its stored name unless --name is given.`,
	Example: `  iai files update <id|name> ./report.pdf
  iai files update <id|name> ./report.pdf --name "Q3 Report.pdf"
  iai files update <id|name> --name "Q3 Report Final.pdf"`,
	Args: func(cmd *cobra.Command, args []string) error {
		if err := cobra.RangeArgs(1, 2)(cmd, args); err != nil {
			return err
		}
		if len(args) == 1 && !cmd.Flags().Changed("name") {
			return errors.New("--name is required when local-file is omitted")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 1 {
			return runFilesRename(cmd, args[0], filesUpdateName)
		}
		return runFilesVersionUpdate(cmd, args[0], args[1])
	},
}

var filesDeleteCmd = &cobra.Command{
	Use:     "delete <id|name>",
	Aliases: []string{"rm"},
	Short:   "Delete a file, or one of its versions",
	Long: `Delete a file and all its versions, or one superseded version with --version.

Deleting a whole file asks for confirmation unless -f is given. Deleting a
single version never asks, since the target is already specific.`,
	Example: `  iai files delete <id|name>
  iai files delete <id|name> -f
  iai files delete <id|name> --version <version-id>`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		fileRef := args[0]

		if filesDeleteVersion == "" && !filesDeleteForce {
			confirmed, err := confirmDeletion(cmd.InOrStdin(), out, fmt.Sprintf("file %q", fileRef))
			if err != nil {
				return err
			}
			if !confirmed {
				fmt.Fprintln(out, "Aborted.")
				return nil
			}
		}

		pCtx, apiClient, _, err := resolveProject(cmd.Context(), filesDeleteOrg, filesDeleteProject)
		if err != nil {
			return err
		}

		if filesDeleteVersion != "" {
			id, err := apiClient.DeleteFileVersion(
				cmd.Context(), pCtx.orgId, pCtx.projectId, fileRef, filesDeleteVersion,
			)
			if err != nil {
				return reportFileRefAmbiguous(cmd, err)
			}
			fmt.Fprintf(out, "Deleted version %s of file %s\n", filesDeleteVersion, id)
			return nil
		}

		id, err := apiClient.DeleteFile(cmd.Context(), pCtx.orgId, pCtx.projectId, fileRef)
		if err != nil {
			return reportFileRefAmbiguous(cmd, err)
		}
		fmt.Fprintf(out, "Deleted file %s\n", id)
		return nil
	},
}

var filesRestoreCmd = &cobra.Command{
	Use:     "restore <id|name> <version-id>",
	Short:   "Make an earlier version of a file current again",
	Long:    `Restore an earlier version's contents as a new current version. The source version remains available under its original ID, and the file's name is unchanged.`,
	Example: `  iai files restore <id|name> <version-id>`,
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		fileRef := args[0]
		versionID := args[1]

		pCtx, apiClient, _, err := resolveProject(
			cmd.Context(), filesRestoreOrg, filesRestoreProject,
			resolveOpts{deployTimeout: defaultHTTPTimeout, apiTimeout: filesRestoreTimeout},
		)
		if err != nil {
			return err
		}

		result, err := apiClient.RestoreVersion(
			cmd.Context(),
			pCtx.orgId,
			pCtx.projectId,
			fileRef,
			versionID,
		)
		if err != nil {
			return reportFileRefAmbiguous(cmd, err)
		}

		printFileResult(out, "Restored", result)

		return nil
	},
}

var filesDownloadCmd = &cobra.Command{
	Use:   "download <id|name>",
	Short: "Download a file's bytes",
	Long: `Download a file's current version, or an older one with --version.

Without --output, the file is written under the name the server reports,
reduced to a safe local filename; --output - streams to stdout instead.`,
	Example: `  iai files download <id|name>
  iai files download <id|name> --version <version-id>
  iai files download <id|name> --output report.pdf
  iai files download <id|name> --output - > report.pdf`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileRef := args[0]

		// Refuse a known target before transferring; the post-transfer check still covers server-named ones.
		if filesDownloadOutput != "" && filesDownloadOutput != "-" {
			if err := refuseExistingTarget(filesDownloadOutput, filesDownloadForce); err != nil {
				return err
			}
		}

		pCtx, apiClient, _, err := resolveProject(
			cmd.Context(), filesDownloadOrg, filesDownloadProject,
			resolveOpts{deployTimeout: defaultHTTPTimeout, apiTimeout: filesDownloadTimeout},
		)
		if err != nil {
			return err
		}

		bar := output.NewProgressBar(cmd.ErrOrStderr(), 0, fmt.Sprintf("Downloading %s", fileRef))
		download := func(dest io.Writer) (string, error) {
			defer bar.Finish()
			if filesDownloadVersion != "" {
				name, _, err := apiClient.DownloadFileVersion(
					cmd.Context(),
					pCtx.orgId,
					pCtx.projectId,
					fileRef,
					filesDownloadVersion,
					dest,
					bar.Add,
					bar.SetTotal,
				)
				return name, err
			}
			name, _, err := apiClient.DownloadFile(
				cmd.Context(), pCtx.orgId, pCtx.projectId, fileRef, dest, bar.Add, bar.SetTotal,
			)
			return name, err
		}
		return reportFileRefAmbiguous(
			cmd,
			saveDownload(cmd, filesDownloadOutput, fileRef, filesDownloadForce, download),
		)
	},
}

// saveDownload writes to target: "-" is stdout, "" the server's name or else fallback.
func saveDownload(
	cmd *cobra.Command,
	target, fallback string,
	force bool,
	download func(dest io.Writer) (string, error),
) error {
	if target == "-" {
		_, err := download(cmd.OutOrStdout())
		return err
	}

	// Staging beside the target keeps the rename on one filesystem; Dir("") is "." when --output is unset.
	tmp, err := os.CreateTemp(filepath.Dir(target), ".iai-files-download-*")
	if err != nil {
		// Unwrap so the staging name, which the user never typed, stays out of the message.
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			err = pathErr.Err
		}
		return fmt.Errorf("failed to write %s: %w", target, err)
	}
	tmpPath := tmp.Name()
	rawName, err := download(tmp)
	closeErr := tmp.Close()
	if err != nil {
		os.Remove(tmpPath)
		return err
	}
	if closeErr != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to write download to disk: %w", closeErr)
	}

	if target == "" {
		target, err = safeDownloadFilename(rawName, fallback)
		if err != nil {
			os.Remove(tmpPath)
			return err
		}
	}
	if err := refuseExistingTarget(target, force); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := publishDownload(tmpPath, target, force); err != nil {
		os.Remove(tmpPath)
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "%s\n", target)
	return nil
}

func init() {
	indexJSONShape(filesCmd, "env")
	filesUploadCmd.Flags().
		StringVar(&filesUploadName, "name", "", "Name to store the file under (default: the local file's name)")
	filesUploadCmd.Flags().
		DurationVar(&filesUploadTimeout, "timeout", defaultFilesTimeout, "HTTP timeout for the upload")
	filesUploadCmd.Flags().
		StringVarP(&filesUploadOrg, "organization", "o", "", "Organization name that owns the project")
	filesUploadCmd.Flags().StringVarP(&filesUploadProject, "project", "p", "", "Project name")

	filesListCmd.Flags().
		IntVar(&filesListLimit, "limit", 0, "Results per page (server default: 50)")
	filesListCmd.Flags().
		StringVar(&filesListCursor, "cursor", "", "Cursor from a previous page's next-page footer")
	filesListCmd.Flags().StringSliceVar(&filesListColumns, "columns", nil, "Columns to display")
	filesListCmd.Flags().
		BoolVar(&filesListVersions, "versions", false, "Show every version of each listed file")
	filesListCmd.Flags().BoolVar(&filesListJSON, "json", false, "Output raw API response as JSON")
	filesListCmd.Flags().BoolVar(&filesListYAML, "yaml", false, "Output raw API response as YAML")
	filesListCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	filesListCmd.Flags().
		StringVarP(&filesListOrg, "organization", "o", "", "Organization name that owns the project")
	filesListCmd.Flags().StringVarP(&filesListProject, "project", "p", "", "Project name")

	filesDownloadCmd.Flags().
		StringVar(&filesDownloadVersion, "version", "", "Download this specific version instead of the current one")
	filesDownloadCmd.Flags().
		StringVar(&filesDownloadOutput, "output", "", "Local path to write to (default: the stored name); - for stdout")
	filesDownloadCmd.Flags().
		BoolVarP(&filesDownloadForce, "force", "f", false, "Overwrite an existing local file")
	filesDownloadCmd.Flags().
		DurationVar(&filesDownloadTimeout, "timeout", defaultFilesTimeout, "HTTP timeout for the download")
	filesDownloadCmd.Flags().
		StringVarP(&filesDownloadOrg, "organization", "o", "", "Organization name that owns the project")
	filesDownloadCmd.Flags().StringVarP(&filesDownloadProject, "project", "p", "", "Project name")

	filesGetCmd.Flags().BoolVar(&filesGetJSON, "json", false, "Output raw API response as JSON")
	filesGetCmd.Flags().BoolVar(&filesGetYAML, "yaml", false, "Output raw API response as YAML")
	filesGetCmd.MarkFlagsMutuallyExclusive("json", "yaml")
	filesGetCmd.Flags().
		StringVarP(&filesGetOrg, "organization", "o", "", "Organization name that owns the project")
	filesGetCmd.Flags().StringVarP(&filesGetProject, "project", "p", "", "Project name")

	filesUpdateCmd.Flags().
		StringVar(&filesUpdateName, "name", "", "New stored name (default when uploading: keep the current name)")
	filesUpdateCmd.Flags().
		DurationVar(&filesUpdateTimeout, "timeout", defaultFilesTimeout, "HTTP timeout for the update")
	filesUpdateCmd.Flags().
		StringVarP(&filesUpdateOrg, "organization", "o", "", "Organization name that owns the project")
	filesUpdateCmd.Flags().StringVarP(&filesUpdateProject, "project", "p", "", "Project name")

	filesDeleteCmd.Flags().
		StringVar(&filesDeleteVersion, "version", "", "Delete this specific version instead of the whole file")
	filesDeleteCmd.Flags().
		BoolVarP(&filesDeleteForce, "force", "f", false, "Skip the confirmation prompt")
	filesDeleteCmd.Flags().
		StringVarP(&filesDeleteOrg, "organization", "o", "", "Organization name that owns the project")
	filesDeleteCmd.Flags().StringVarP(&filesDeleteProject, "project", "p", "", "Project name")

	filesRestoreCmd.Flags().
		DurationVar(&filesRestoreTimeout, "timeout", defaultFilesTimeout, "HTTP timeout for the restore")
	filesRestoreCmd.Flags().
		StringVarP(&filesRestoreOrg, "organization", "o", "", "Organization name that owns the project")
	filesRestoreCmd.Flags().StringVarP(&filesRestoreProject, "project", "p", "", "Project name")

	filesCmd.AddCommand(filesUploadCmd)
	filesCmd.AddCommand(filesListCmd)
	filesCmd.AddCommand(filesDownloadCmd)
	filesCmd.AddCommand(filesGetCmd)
	filesCmd.AddCommand(filesUpdateCmd)
	filesCmd.AddCommand(filesDeleteCmd)
	filesCmd.AddCommand(filesRestoreCmd)
	rootCmd.AddCommand(filesCmd)
}

func runFilesVersionUpdate(cmd *cobra.Command, fileRef, localPath string) error {
	info, err := regularFileInfo(localPath)
	if err != nil {
		return err
	}

	pCtx, apiClient, _, err := resolveProject(
		cmd.Context(), filesUpdateOrg, filesUpdateProject,
		resolveOpts{deployTimeout: defaultHTTPTimeout, apiTimeout: filesUpdateTimeout},
	)
	if err != nil {
		return err
	}

	bar := output.NewProgressBar(
		cmd.ErrOrStderr(),
		info.Size(),
		fmt.Sprintf("Updating %s", fileRef),
	)
	result, err := apiClient.AddFileVersion(
		cmd.Context(), pCtx.orgId, pCtx.projectId, fileRef, localPath, filesUpdateName,
		bar.Add,
	)
	bar.Finish()
	if err != nil {
		return reportFileRefAmbiguous(cmd, err)
	}

	out := cmd.OutOrStdout()
	printFileResult(out, "Updated", result)
	return nil
}

func regularFileInfo(path string) (os.FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", path)
	}
	return info, nil
}

func printFileResult(out io.Writer, action string, result *platform.FileMetadata) {
	fmt.Fprintf(out, "%s %s\n", action, output.Printable(result.Name))
	fmt.Fprintf(out, "  id:      %s\n", result.ID)
	fmt.Fprintf(out, "  version: %s\n", result.Current.VersionID)
	fmt.Fprintf(out, "  size:    %s\n", output.HumanBytes(result.Current.Size))
}

func runFilesRename(cmd *cobra.Command, fileRef, newName string) error {
	pCtx, apiClient, _, err := resolveProject(
		cmd.Context(), filesUpdateOrg, filesUpdateProject,
		resolveOpts{deployTimeout: defaultHTTPTimeout, apiTimeout: filesUpdateTimeout},
	)
	if err != nil {
		return err
	}

	result, err := apiClient.RenameFile(
		cmd.Context(), pCtx.orgId, pCtx.projectId, fileRef, newName,
	)
	if err != nil {
		return reportFileRefAmbiguous(cmd, err)
	}

	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "Renamed to %s\n", output.Printable(result.Name))
	fmt.Fprintf(out, "  id: %s\n", result.ID)
	return nil
}

func refuseExistingTarget(target string, force bool) error {
	info, err := os.Lstat(target)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("failed to inspect %s: %w", target, err)
	}
	if info.IsDir() {
		return fmt.Errorf("%s is a directory", target)
	}
	if !force {
		return fmt.Errorf("%s already exists; use --force to overwrite", target)
	}
	return nil
}

func publishDownload(staged, target string, force bool) error {
	if force {
		if err := renameDownload(staged, target); err != nil {
			return fmt.Errorf("failed to write %s: %w", target, err)
		}
		return nil
	}

	if err := linkDownload(staged, target); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%s already exists; use --force to overwrite", target)
		}
		return fmt.Errorf("failed to write %s: %w", target, err)
	}
	if err := os.Remove(staged); err != nil {
		return fmt.Errorf("failed to finalize %s: %w", target, err)
	}
	return nil
}

// safeBase reduces a name to a local filename, or "" when nothing usable remains.
func safeBase(name string) string {
	if !utf8.ValidString(name) ||
		strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return ""
	}
	base := filepath.Base(name)
	if base == "" || base == "." || base == ".." || base == string(filepath.Separator) {
		return ""
	}
	return base
}

func safeDownloadFilename(raw, fileID string) (string, error) {
	if base := safeBase(raw); base != "" {
		return base, nil
	}
	if base := safeBase(fileID); base != "" {
		return base, nil
	}
	return "", fmt.Errorf("cannot derive a local filename; pass --output")
}

func reportFileRefAmbiguous(cmd *cobra.Command, err error) error {
	var ambiguous *platform.FileRefAmbiguousError
	if errors.As(err, &ambiguous) {
		if renderErr := output.PrintFileRefCandidates(
			cmd.ErrOrStderr(), ambiguous.Ref, ambiguous.Candidates,
		); renderErr != nil {
			return errors.Join(err, fmt.Errorf("failed to print matching files: %w", renderErr))
		}
	}
	return err
}
