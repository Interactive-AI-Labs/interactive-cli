package inputs

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"gopkg.in/yaml.v3"
)

// Values of updated_via the CLI sends.
const (
	ReportsViaCLI     = "cli"
	ReportsViaCopilot = "copilot"
)

var DefaultReportColumns = []string{
	"id",
	"name",
	"folder",
	"agents",
	"updated_at",
	"updated_via",
}

var AllReportColumns = []string{
	"id",
	"name",
	"description",
	"folder",
	"agents",
	"default_range",
	"updated_at",
	"updated_by",
	"updated_via",
	"created_at",
}

// ReportsUpdatedVia is the origin a write records: copilot inside the Copilot sandbox, else cli.
func ReportsUpdatedVia(clientOrigin string) string {
	if clientOrigin == ReportsViaCopilot {
		return ReportsViaCopilot
	}
	return ReportsViaCLI
}

// ReportsReadDraft says whether 'iai reports get' reads the caller's open draft: in the Copilot.
func ReportsReadDraft(clientOrigin string) bool {
	return ReportsUpdatedVia(clientOrigin) == ReportsViaCopilot
}

// reportReadOnlyFields are the report keys the API returns that create and update do not send.
var reportReadOnlyFields = []string{
	"id",
	"project_id",
	"can_undo",
	"created_at",
	"created_by",
	"updated_by",
	"updated_via",
	"draft_revision",
}

// ReportDocument is a report as 'iai reports create' and 'update' read it and
// 'iai reports get --yaml' prints it.
type ReportDocument struct {
	UpdatedAt   string `json:"updated_at,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Folder is a folder name, null for no folder, or absent to keep the report's folder.
	Folder       json.RawMessage   `json:"folder,omitempty"`
	AgentIDs     []string          `json:"agent_ids"`
	Terms        map[string]string `json:"terms"`
	DefaultRange string            `json:"default_range"`
	Filters      []any             `json:"filters"`
	Definition   map[string]any    `json:"definition"`
	// AllAgents and ShowTerms absent keep the report's setting.
	AllAgents *bool `json:"all_agents,omitempty"`
	ShowTerms *bool `json:"show_terms,omitempty"`
	// DraftRevision is the document's draft_revision, as 'iai reports get' prints a draft.
	DraftRevision *int64 `json:"-"`
}

// ReadReportDocument reads a report document from path, or from stdin when path is "-".
func ReadReportDocument(path string, stdin io.Reader) (ReportDocument, error) {
	data, err := readFileOrStdin(path, stdin)
	if err != nil {
		return ReportDocument{}, err
	}
	return ParseReportDocument(data)
}

func ReadReportWidget(path string, stdin io.Reader) (map[string]any, error) {
	data, err := readFileOrStdin(path, stdin)
	if err != nil {
		return nil, err
	}
	return ParseReportWidget(data)
}

func readFileOrStdin(path string, stdin io.Reader) ([]byte, error) {
	var (
		data []byte
		err  error
	)
	if path == "-" {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", path, err)
	}
	return data, nil
}

// ParseReportDocument reads a YAML or JSON report document, as 'iai reports get' prints
// it or written by hand. Read-only fields are dropped; any other unknown field is an error.
func ParseReportDocument(data []byte) (ReportDocument, error) {
	var doc ReportDocument
	fields, err := parseReportFields(data, "report document")
	if err != nil {
		return doc, err
	}
	revision, err := reportDraftRevision(fields["draft_revision"])
	if err != nil {
		return doc, err
	}
	for _, key := range reportReadOnlyFields {
		delete(fields, key)
	}
	normalized, err := json.Marshal(fields)
	if err != nil {
		return doc, fmt.Errorf("failed to parse report document: %s", oneLine(err))
	}
	dec := json.NewDecoder(bytes.NewReader(normalized))
	dec.UseNumber()
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return doc, fmt.Errorf("failed to parse report document: %s", oneLine(err))
	}
	doc.DraftRevision = revision
	if len(doc.Folder) > 0 && string(doc.Folder) != "null" {
		var name string
		if json.Unmarshal(doc.Folder, &name) != nil || strings.TrimSpace(name) == "" {
			return doc, fmt.Errorf("folder must be a folder name, or null for no folder")
		}
	}
	return doc, nil
}

func ParseReportWidget(data []byte) (map[string]any, error) {
	widget, err := parseReportFields(data, "widget")
	if err != nil {
		return nil, err
	}
	if widget["view"] == nil {
		return nil, fmt.Errorf(
			"the widget has no view; pass one widget, not a whole report, " +
				"as 'iai reports get <name> --yaml' lists it under a section's widgets",
		)
	}
	return widget, nil
}

// parseReportFields decodes one YAML or JSON object; what names it in errors.
func parseReportFields(data []byte, what string) (map[string]any, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("the %s is empty", what)
	}
	var fields map[string]any
	// JSON keeps big numbers exact; a YAML flow mapping also starts with '{', so it falls back.
	if trimmed[0] == '{' {
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.UseNumber()
		if dec.Decode(&fields) == nil && dec.Decode(new(any)) == io.EOF {
			return fields, nil
		}
	}
	var doc any
	dec := yaml.NewDecoder(bytes.NewReader(trimmed))
	if err := dec.Decode(&doc); err != nil && err != io.EOF {
		return nil, fmt.Errorf("failed to parse %s: %s", what, oneLine(err))
	}
	fields, ok := stringifyKeys(doc).(map[string]any)
	if !ok || dec.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("--file must hold a single JSON or YAML %s object", what)
	}
	return fields, nil
}

// ReportWidgetQueryOf is the request for a widget's data over a range; no agents means the project.
func ReportWidgetQueryOf(
	widget map[string]any,
	from, to string,
	agents []string,
) (platform.QueryReportWidgetBody, error) {
	if err := validateTimestamp(from, "from-timestamp"); err != nil {
		return platform.QueryReportWidgetBody{}, err
	}
	if err := validateTimestamp(to, "to-timestamp"); err != nil {
		return platform.QueryReportWidgetBody{}, err
	}
	return platform.QueryReportWidgetBody{
		Widget:        widget,
		FromTimestamp: from,
		ToTimestamp:   to,
		Scope:         platform.ReportScope{Agents: append([]string{}, agents...)},
	}, nil
}

// ScopeToReport gives body the report's filters, and its agents unless body names some already.
func ScopeToReport(
	body *platform.QueryReportWidgetBody,
	report *platform.Report,
	projectAgents []string,
) error {
	body.Filters = report.Filters
	if len(body.Scope.Agents) > 0 {
		return nil
	}
	agents := report.AgentIDs
	if report.AllAgents {
		agents = projectAgents
	}
	// An empty scope would read the whole project.
	if report.AllAgents && len(agents) == 0 {
		return errors.New("the report covers all agents, and the project has none")
	}
	body.Scope.Agents = append([]string{}, agents...)
	return nil
}

// reportDraftRevision is a document's draft_revision, nil when absent.
func reportDraftRevision(v any) (*int64, error) {
	if v == nil {
		return nil, nil
	}
	data, _ := json.Marshal(v)
	var n int64
	if json.Unmarshal(data, &n) != nil {
		return nil, fmt.Errorf(
			"draft_revision must be a whole number; keep it as 'iai reports get --yaml' prints it",
		)
	}
	return &n, nil
}

func oneLine(err error) string {
	return strings.Join(strings.Fields(err.Error()), " ")
}

// ReportFolderChange is what saving doc does to the report's folder: keep it, or move it
// to name ("" for no folder).
func ReportFolderChange(doc ReportDocument) (name string, keep bool) {
	if len(doc.Folder) == 0 {
		return "", true
	}
	_ = json.Unmarshal(doc.Folder, &name)
	return name, false
}

// ReportFolderName is the name of a report's folder, its id when the folder is not listed,
// and empty for no folder.
func ReportFolderName(folderID *string, names map[string]string) string {
	if folderID == nil {
		return ""
	}
	if name, ok := names[*folderID]; ok {
		return name
	}
	return *folderID
}

// ReportBodyOf is the save request for doc: a new report without id, else a replacement of
// report id guarded by the document's updated_at unless force; with the document's
// draft_revision, the replacement goes into the caller's open draft instead, guarded by that
// revision alone.
func ReportBodyOf(
	doc ReportDocument,
	id string,
	force bool,
	updatedVia string,
) platform.ApplyReportBody {
	body := platform.ApplyReportBody{
		UpdatedVia:   updatedVia,
		Name:         doc.Name,
		Description:  doc.Description,
		AgentIDs:     doc.AgentIDs,
		Terms:        doc.Terms,
		DefaultRange: doc.DefaultRange,
		Definition:   doc.Definition,
		Filters:      doc.Filters,
		AllAgents:    doc.AllAgents,
		ShowTerms:    doc.ShowTerms,
	}
	switch {
	case id == "":
	case doc.DraftRevision != nil:
		body.ID, body.DraftRevision = id, doc.DraftRevision
	default:
		body.ID, body.ExpectedUpdatedAt, body.Force = id, doc.UpdatedAt, force
	}
	switch name, keep := ReportFolderChange(doc); {
	case keep:
	case name == "":
		body.FolderID = json.RawMessage("null")
	default:
		body.Folder = name
	}
	return body
}

// ReportDocumentOf is a report the API answered as a document: its folder by name (null for
// none) instead of folder_id, without id, and without updated_at unless withUpdatedAt.
func ReportDocumentOf(
	raw json.RawMessage,
	folder string,
	withUpdatedAt bool,
) (json.RawMessage, error) {
	var fields map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&fields); err != nil {
		return nil, fmt.Errorf("failed to decode report: %w", err)
	}
	delete(fields, "folder_id")
	fields["folder"] = nil
	if folder != "" {
		fields["folder"] = folder
	}
	delete(fields, "id")
	if !withUpdatedAt {
		delete(fields, "updated_at")
	}
	return json.Marshal(fields)
}

// RestoreReportBodyOf is the restore request: guarded by expected when given, else by current.
func RestoreReportBodyOf(
	current string,
	expected *string,
	updatedVia string,
) (platform.RestoreReportBody, error) {
	body := platform.RestoreReportBody{ExpectedUpdatedAt: current, UpdatedVia: updatedVia}
	if expected != nil {
		body.ExpectedUpdatedAt = strings.TrimSpace(*expected)
		if body.ExpectedUpdatedAt == "" {
			return body, fmt.Errorf(
				"--expected-updated-at is empty; leave it out to use the report's current updated_at",
			)
		}
	}
	return body, nil
}

// ResolveReport finds the report whose name, ignoring case, is ref, or with byID whose id is;
// a ref that names one report and is another's id is refused.
func ResolveReport(reports []platform.Report, ref string, byID bool) (platform.Report, error) {
	var named, withID *platform.Report
	for i, r := range reports {
		if named == nil && strings.EqualFold(r.Name, ref) {
			named = &reports[i]
		}
		if byID && withID == nil && r.ID == ref {
			withID = &reports[i]
		}
	}
	switch {
	case named != nil && withID != nil && named.ID != withID.ID:
		return platform.Report{}, fmt.Errorf(
			"%q is the name of report %s and the id of report %q; "+
				"use the id %s for the report named %q, or the name %q for report %s",
			ref, named.ID, withID.Name, named.ID, named.Name, withID.Name, withID.ID,
		)
	case named != nil:
		return *named, nil
	case withID != nil:
		return *withID, nil
	}
	return platform.Report{}, fmt.Errorf("report %q not found; run 'iai reports list'", ref)
}

// ResolveReportFolder finds the folder whose name, ignoring case, is ref; "none" names no
// folder unless a folder is called that.
func ResolveReportFolder(folders []platform.ReportFolder, ref string) (string, error) {
	for _, f := range folders {
		if strings.EqualFold(f.Name, ref) {
			return f.ID, nil
		}
	}
	if strings.EqualFold(strings.TrimSpace(ref), "none") {
		return "none", nil
	}
	return "", fmt.Errorf("report folder %q not found; run 'iai reports list'", ref)
}

func ReportFolderNames(folders []platform.ReportFolder) map[string]string {
	names := make(map[string]string, len(folders))
	for _, f := range folders {
		names[f.ID] = f.Name
	}
	return names
}
