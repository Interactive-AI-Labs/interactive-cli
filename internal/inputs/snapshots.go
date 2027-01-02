package inputs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

var DefaultSnapshotColumns = []string{
	"name",
	"folder",
	"schedule",
	"timezone",
	"last_file",
	"last_status",
}

var AllSnapshotColumns = []string{
	"id",
	"name",
	"description",
	"folder",
	"agents",
	"template",
	"schedule",
	"timezone",
	"formats",
	"next_run_at",
	"last_file",
	"last_status",
	"updated_at",
	"created_at",
}

var DefaultSnapshotFileColumns = []string{
	"name",
	"trigger",
	"period",
	"status",
	"formats",
	"reason",
}

var AllSnapshotFileColumns = []string{
	"id",
	"snapshot",
	"name",
	"trigger",
	"period",
	"timezone",
	"status",
	"formats",
	"reason",
	"created_at",
	"finished_at",
}

const maxSnapshotPeriod = 90 * 24 * time.Hour

const maxSnapshotFileLimit = 100

// snapshotReadOnlyFields are the snapshot keys the API returns that create and update do not send.
var snapshotReadOnlyFields = []string{
	"id",
	"next_run_at",
	"last_file",
	"created_at",
	"updated_at",
	"updated_by",
}

// snapshotTemplateFields come from the template when a snapshot has one.
var snapshotTemplateFields = []string{"script", "pyproject", "covers"}

// SnapshotDocument is a snapshot as create and update read it and get --yaml prints it.
type SnapshotDocument struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Folder is a folder name, or null for no folder.
	Folder     *string                      `json:"folder"`
	AgentIDs   []string                     `json:"agent_ids"`
	Template   *string                      `json:"template"`
	Covers     []string                     `json:"covers"`
	Timezone   string                       `json:"timezone"`
	Schedule   *string                      `json:"schedule"`
	ScheduleOn bool                         `json:"schedule_on"`
	Formats    []string                     `json:"formats"`
	Recipients []platform.SnapshotRecipient `json:"recipients"`
	Script     string                       `json:"script"`
	Pyproject  string                       `json:"pyproject"`
}

// ReadSnapshotDocument reads a snapshot document from path, or from stdin when path is "-".
func ReadSnapshotDocument(path string, stdin io.Reader) (SnapshotDocument, error) {
	data, err := readFileOrStdin(path, stdin)
	if err != nil {
		return SnapshotDocument{}, err
	}
	return ParseSnapshotDocument(data)
}

// ParseSnapshotDocument drops read-only fields and a template's fields; other unknown fields fail.
func ParseSnapshotDocument(data []byte) (SnapshotDocument, error) {
	var doc SnapshotDocument
	fields, err := parseReportFields(data, "snapshot document")
	if err != nil {
		return doc, err
	}
	for _, key := range snapshotReadOnlyFields {
		delete(fields, key)
	}
	if fields["template"] != nil {
		for _, key := range snapshotTemplateFields {
			delete(fields, key)
		}
	}
	normalized, err := json.Marshal(fields)
	if err != nil {
		return doc, fmt.Errorf("failed to parse snapshot document: %s", oneLine(err))
	}
	dec := json.NewDecoder(bytes.NewReader(normalized))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return doc, fmt.Errorf("failed to parse snapshot document: %s", oneLine(err))
	}
	if doc.Folder != nil && strings.TrimSpace(*doc.Folder) == "" {
		return doc, fmt.Errorf("folder must be a folder name, or null for no folder")
	}
	return doc, nil
}

// WithSnapshotFiles puts the script and pyproject read from local files into doc.
func WithSnapshotFiles(doc SnapshotDocument, script, pyproject string) (SnapshotDocument, error) {
	if script == "" && pyproject == "" {
		return doc, nil
	}
	if doc.Template != nil {
		return doc, fmt.Errorf(
			"--script and --pyproject are only for a snapshot without a template; "+
				"template %q sets them", *doc.Template,
		)
	}
	if script != "" {
		doc.Script = script
	}
	if pyproject != "" {
		doc.Pyproject = pyproject
	}
	return doc, nil
}

// SnapshotBodyOf is the save request for doc; an unknown folder is refused with the folders there are.
func SnapshotBodyOf(
	doc SnapshotDocument,
	folders []platform.ReportFolder,
) (platform.SnapshotBody, error) {
	body := platform.SnapshotBody{
		Name:        doc.Name,
		Description: doc.Description,
		AgentIDs:    orEmpty(doc.AgentIDs),
		Template:    doc.Template,
		Covers:      doc.Covers,
		Timezone:    doc.Timezone,
		Schedule:    doc.Schedule,
		ScheduleOn:  doc.ScheduleOn,
		Formats:     orEmpty(doc.Formats),
		Recipients:  orEmpty(doc.Recipients),
		Script:      doc.Script,
		Pyproject:   doc.Pyproject,
	}
	if doc.Folder == nil {
		return body, nil
	}
	for _, f := range folders {
		if strings.EqualFold(f.Name, strings.TrimSpace(*doc.Folder)) {
			body.FolderID = &f.ID
			return body, nil
		}
	}
	names := make([]string, len(folders))
	for i, f := range folders {
		names[i] = fmt.Sprintf("%q", f.Name)
	}
	if len(names) == 0 {
		return body, fmt.Errorf(
			"folder %q not found; the project has no folders, so use folder: null", *doc.Folder,
		)
	}
	return body, fmt.Errorf(
		"folder %q not found; the folders are %s, or null for none",
		*doc.Folder, strings.Join(names, ", "),
	)
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// SnapshotDocumentOf names the snapshot's folder (null for none) in place of folder_id, and drops id.
func SnapshotDocumentOf(raw json.RawMessage, folder string) (json.RawMessage, error) {
	var fields map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&fields); err != nil {
		return nil, fmt.Errorf("failed to decode snapshot: %w", err)
	}
	delete(fields, "folder_id")
	delete(fields, "id")
	fields["folder"] = nil
	if folder != "" {
		fields["folder"] = folder
	}
	return json.Marshal(fields)
}

// ResolveSnapshot finds the snapshot named ref, ignoring case, or with id ref; an ambiguous ref fails.
func ResolveSnapshot(snapshots []platform.Snapshot, ref string) (platform.Snapshot, error) {
	ref = strings.TrimSpace(ref)
	var named, withID *platform.Snapshot
	for i, s := range snapshots {
		if named == nil && strings.EqualFold(s.Name, ref) {
			named = &snapshots[i]
		}
		if withID == nil && s.ID == ref {
			withID = &snapshots[i]
		}
	}
	switch {
	case named != nil && withID != nil && named.ID != withID.ID:
		return platform.Snapshot{}, fmt.Errorf(
			"%q is the name of snapshot %s and the id of snapshot %q; use the id",
			ref, named.ID, withID.Name,
		)
	case named != nil:
		return *named, nil
	case withID != nil:
		return *withID, nil
	}
	return platform.Snapshot{}, fmt.Errorf("snapshot %q not found; run 'iai snapshots list'", ref)
}

// GenerateSnapshotBodyOf defaults to the 7 days before now and refuses a period over 90 days.
func GenerateSnapshotBodyOf(
	from, to string,
	send bool,
	now time.Time,
) (platform.GenerateSnapshotBody, error) {
	body := platform.GenerateSnapshotBody{Send: send}
	end := now.UTC()
	if to != "" {
		t, err := time.Parse(time.RFC3339, to)
		if err != nil {
			return body, validateTimestamp(to, "to-timestamp")
		}
		end = t
	}
	start := end.Add(-7 * 24 * time.Hour)
	if from != "" {
		t, err := time.Parse(time.RFC3339, from)
		if err != nil {
			return body, validateTimestamp(from, "from-timestamp")
		}
		start = t
	}
	switch {
	case !start.Before(end) && to == "":
		return body, fmt.Errorf("--from-timestamp must be in the past")
	case !start.Before(end):
		return body, fmt.Errorf("--from-timestamp must be before --to-timestamp")
	case end.Sub(start) > maxSnapshotPeriod:
		return body, fmt.Errorf("the period is longer than 90 days; shorten it")
	}
	body.From, body.To = start.Format(time.RFC3339), end.Format(time.RFC3339)
	return body, nil
}

// ValidateSnapshotFilePage checks --page and --limit of 'iai snapshots files'.
func ValidateSnapshotFilePage(page, limit int) error {
	if err := ValidatePagination(page, limit); err != nil {
		return err
	}
	if limit > maxSnapshotFileLimit {
		return fmt.Errorf("limit must be at most %d, got %d", maxSnapshotFileLimit, limit)
	}
	return nil
}

// PickSnapshotFile finds file fileID, or else the newest ready one; ok is false when files hold neither.
func PickSnapshotFile(
	files []platform.SnapshotFile,
	fileID string,
) (file platform.SnapshotFile, ok bool, err error) {
	for _, f := range files {
		switch {
		case fileID == "" && f.Status == platform.SnapshotFileReady:
			return f, true, nil
		case fileID == "" || f.ID != strings.TrimSpace(fileID):
			continue
		case f.Status == platform.SnapshotFileReady:
			return f, true, nil
		case f.Status == platform.SnapshotFileFailed && f.Reason != nil:
			return f, true, fmt.Errorf("file %q failed: %s", f.Name, *f.Reason)
		case f.Status == platform.SnapshotFileFailed:
			return f, true, fmt.Errorf("file %q failed", f.Name)
		default:
			return f, true, fmt.Errorf("file %q is %s, not ready", f.Name, f.Status)
		}
	}
	return platform.SnapshotFile{}, false, nil
}

// SnapshotFileFormat answers want, or the file's only format, with its file store id.
func SnapshotFileFormat(formats map[string]string, want string) (string, string, error) {
	names := make([]string, 0, len(formats))
	for name := range formats {
		names = append(names, name)
	}
	slices.Sort(names)
	want = strings.ToLower(strings.TrimSpace(want))
	switch {
	case want != "":
		if id, ok := formats[want]; ok {
			return want, id, nil
		}
		return "", "", fmt.Errorf(
			"the file has no %s; its formats are %s", want, strings.Join(names, ", "),
		)
	case len(names) == 1:
		return names[0], formats[names[0]], nil
	case len(names) == 0:
		return "", "", fmt.Errorf("the file has no stored formats")
	}
	return "", "", fmt.Errorf(
		"the file has several formats (%s); pick one with --format", strings.Join(names, ", "),
	)
}
