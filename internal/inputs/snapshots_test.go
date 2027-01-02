package inputs

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

func TestSnapshotBody(t *testing.T) {
	folders := []platform.ReportFolder{{ID: "f-1", Name: "Finance"}, {ID: "f-2", Name: "Ops"}}
	const own = "name: A\ntemplate: null\nscript: print(1)\npyproject: x\n"
	const plain = `{"name":"A","description":"","folder_id":null,"agent_ids":[],"template":null,` +
		`"schedule":null,"schedule_on":false,"formats":[],"recipients":[],"script":"print(1)","pyproject":"x"}`
	const cost = `{"name":"C","description":"","folder_id":null,"agent_ids":[],"template":"cost",` +
		`"timezone":"UTC","schedule":"0 8 * * 1","schedule_on":true,"formats":["pdf"],"recipients":[]}`
	tests := []struct {
		name, in, script, pyproject string
		folders                     []platform.ReportFolder
		want                        string
	}{
		{name: "yaml", in: own, want: plain},
		{
			name: "json",
			in:   `{"name": "A", "template": null, "script": "print(1)", "pyproject": "x"}`,
			want: plain,
		},
		{
			name: "read-only fields are ignored",
			in: own + "id: s-1\nnext_run_at: null\nlast_file: {id: x}\ncreated_at: t\n" +
				"updated_at: t\nupdated_by: u\n",
			want: plain,
		},
		{
			name: "a template's script, pyproject and covers are ignored",
			in: "name: C\ntemplate: cost\ncovers: [Cost by agent]\nscript: s\npyproject: p\n" +
				"timezone: UTC\nschedule: 0 8 * * 1\nschedule_on: true\nformats: [pdf]\n",
			want: cost,
		},
		{
			name:    "the folder is named, ignoring case",
			in:      own + "folder: finance\n",
			folders: folders,
			want: `{"name":"A","description":"","folder_id":"f-1","agent_ids":[],"template":null,` +
				`"schedule":null,"schedule_on":false,"formats":[],"recipients":[],"script":"print(1)","pyproject":"x"}`,
		},
		{name: "null folder", in: own + "folder: null\n", folders: folders, want: plain},
		{
			name:    "an unknown folder lists the folders",
			in:      own + "folder: Sales\n",
			folders: folders,
			want:    `folder "Sales" not found; the folders are "Finance", "Ops", or null for none`,
		},
		{
			name: "an unknown folder in a project without folders",
			in:   own + "folder: Sales\n",
			want: `folder "Sales" not found; the project has no folders, so use folder: null`,
		},
		{
			name: "a blank folder",
			in:   own + "folder: ' '\n",
			want: "folder must be a folder name, or null for no folder",
		},
		{
			name: "an unknown field",
			in:   own + "folder_id: f-1\n",
			want: `failed to parse snapshot document: json: unknown field "folder_id"`,
		},
		{
			name: "agents and recipients",
			in: "name: A\nagent_ids: [bot]\nrecipients: [{channel_id: email, to: [Owners, ana@acme.com]}]\n" +
				"formats: [pdf, csv]\n",
			want: `{"name":"A","description":"","folder_id":null,"agent_ids":["bot"],"template":null,` +
				`"schedule":null,"schedule_on":false,"formats":["pdf","csv"],` +
				`"recipients":[{"channel_id":"email","to":["Owners","ana@acme.com"]}]}`,
		},
		{
			name:      "--script and --pyproject replace the document's",
			in:        own,
			script:    "print(2)",
			pyproject: "y",
			want: `{"name":"A","description":"","folder_id":null,"agent_ids":[],"template":null,` +
				`"schedule":null,"schedule_on":false,"formats":[],"recipients":[],"script":"print(2)","pyproject":"y"}`,
		},
		{
			name:   "--script on a template",
			in:     "name: C\ntemplate: cost\n",
			script: "print(2)",
			want:   `--script and --pyproject are only for a snapshot without a template; template "cost" sets them`,
		},
		{name: "empty", in: " ", want: "the snapshot document is empty"},
		{
			name: "two documents",
			in:   "name: A\n---\nname: B\n",
			want: "--file must hold a single JSON or YAML snapshot document object",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			doc, err := ParseSnapshotDocument([]byte(tt.in))
			if err == nil {
				doc, err = WithSnapshotFiles(doc, tt.script, tt.pyproject)
			}
			var body platform.SnapshotBody
			if err == nil {
				body, err = SnapshotBodyOf(doc, tt.folders)
			}
			if err != nil {
				got = err.Error()
			} else {
				data, _ := json.Marshal(body)
				got = string(data)
			}
			if got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestSnapshotDocumentSavesBack(t *testing.T) {
	folders := []platform.ReportFolder{{ID: "f-1", Name: "Finance"}}
	tests := []struct {
		name, raw, folder, want string
	}{
		{
			name: "a template snapshot in a folder",
			raw: `{"id":"s-1","name":"C","description":"d","folder_id":"f-1","agent_ids":[],` +
				`"template":"cost","covers":["Cost by source"],"timezone":"UTC","schedule":"0 8 * * 1",` +
				`"schedule_on":false,"formats":["pdf"],"recipients":[],"script":"s","pyproject":"p",` +
				`"next_run_at":null,"last_file":null,"created_at":"t","updated_at":"t","updated_by":null}`,
			folder: "Finance",
			want: `{"name":"C","description":"d","folder_id":"f-1","agent_ids":[],"template":"cost",` +
				`"timezone":"UTC","schedule":"0 8 * * 1","schedule_on":false,"formats":["pdf"],"recipients":[]}`,
		},
		{
			name: "an own script in no folder",
			raw: `{"id":"s-2","name":"A","folder_id":null,"template":null,"script":"s","pyproject":"p",` +
				`"last_file":{"id":"x","status":"ready"}}`,
			want: `{"name":"A","description":"","folder_id":null,"agent_ids":[],"template":null,` +
				`"schedule":null,"schedule_on":false,"formats":[],"recipients":[],"script":"s","pyproject":"p"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			doc, err := SnapshotDocumentOf(json.RawMessage(tt.raw), tt.folder)
			var parsed SnapshotDocument
			if err == nil {
				parsed, err = ParseSnapshotDocument(doc)
			}
			var body platform.SnapshotBody
			if err == nil {
				body, err = SnapshotBodyOf(parsed, folders)
			}
			if err != nil {
				got = err.Error()
			} else {
				data, _ := json.Marshal(body)
				got = string(data)
			}
			if got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestResolveSnapshot(t *testing.T) {
	snapshots := []platform.Snapshot{
		{ID: "s-1", Name: "Cost Summary"},
		{ID: "s-2", Name: "Traffic"},
		{ID: "Traffic", Name: "Odd"},
	}
	tests := []struct {
		ref, want string
	}{
		{"Cost Summary", "s-1"},
		{"cost summary", "s-1"},
		{" Cost Summary ", "s-1"},
		{"s-2", "s-2"},
		{"Odd", "Traffic"},
		{
			"Traffic",
			`"Traffic" is the name of snapshot s-2 and the id of snapshot "Odd"; use the id`,
		},
		{"Business", `snapshot "Business" not found; run 'iai snapshots list'`},
	}
	for _, tt := range tests {
		found, err := ResolveSnapshot(snapshots, tt.ref)
		got := found.ID
		if err != nil {
			got = err.Error()
		}
		if got != tt.want {
			t.Errorf("ResolveSnapshot(%q) = %s, want %s", tt.ref, got, tt.want)
		}
	}
}

func TestGenerateSnapshotBody(t *testing.T) {
	now := time.Date(2026, 1, 19, 10, 30, 0, 0, time.FixedZone("CET", 3600))
	tests := []struct {
		from, to string
		send     bool
		want     string
	}{
		{want: `{"from":"2026-01-12T09:30:00Z","to":"2026-01-19T09:30:00Z","send":false}`},
		{
			send: true,
			want: `{"from":"2026-01-12T09:30:00Z","to":"2026-01-19T09:30:00Z","send":true}`,
		},
		{
			from: "2026-01-01T00:00:00Z",
			want: `{"from":"2026-01-01T00:00:00Z","to":"2026-01-19T09:30:00Z","send":false}`,
		},
		{
			to:   "2026-01-05T00:00:00+01:00",
			want: `{"from":"2025-12-29T00:00:00+01:00","to":"2026-01-05T00:00:00+01:00","send":false}`,
		},
		{
			from: "2025-10-01T00:00:00Z",
			to:   "2025-12-30T00:00:00Z",
			want: `{"from":"2025-10-01T00:00:00Z","to":"2025-12-30T00:00:00Z","send":false}`,
		},
		{
			from: "2025-10-01T00:00:00Z",
			to:   "2025-12-30T00:00:01Z",
			want: "the period is longer than 90 days; shorten it",
		},
		{from: "2025-01-01T00:00:00Z", want: "the period is longer than 90 days; shorten it"},
		{
			from: "2026-01-19T00:00:00Z",
			to:   "2026-01-19T00:00:00Z",
			want: "--from-timestamp must be before --to-timestamp",
		},
		{from: "2026-01-19T09:30:00Z", want: "--from-timestamp must be in the past"},
		{from: "2026-02-01T00:00:00Z", want: "--from-timestamp must be in the past"},
		{
			from: "2026-01-01",
			want: `invalid from-timestamp "2026-01-01": must be ISO 8601 format (e.g. 2025-01-01T00:00:00Z)`,
		},
		{
			to:   "yesterday",
			want: `invalid to-timestamp "yesterday": must be ISO 8601 format (e.g. 2025-01-01T00:00:00Z)`,
		},
	}
	for _, tt := range tests {
		got := ""
		body, err := GenerateSnapshotBodyOf(tt.from, tt.to, tt.send, now)
		if err != nil {
			got = err.Error()
		} else {
			data, _ := json.Marshal(body)
			got = string(data)
		}
		if got != tt.want {
			t.Errorf("(%q, %q): got  %s\nwant %s", tt.from, tt.to, got, tt.want)
		}
	}
}

func TestSnapshotFileFormat(t *testing.T) {
	both := map[string]string{"pdf": "st-pdf", "csv": "st-csv"}
	tests := []struct {
		formats map[string]string
		want    string
		result  string
	}{
		{map[string]string{"pdf": "st-pdf"}, "", "pdf st-pdf"},
		{both, "csv", "csv st-csv"},
		{both, " PDF ", "pdf st-pdf"},
		{both, "", "the file has several formats (csv, pdf); pick one with --format"},
		{both, "docx", "the file has no docx; its formats are csv, pdf"},
		{map[string]string{}, "", "the file has no stored formats"},
	}
	for _, tt := range tests {
		format, id, err := SnapshotFileFormat(tt.formats, tt.want)
		got := format + " " + id
		if err != nil {
			got = err.Error()
		}
		if got != tt.result {
			t.Errorf(
				"SnapshotFileFormat(%v, %q) = %s, want %s",
				tt.formats,
				tt.want,
				got,
				tt.result,
			)
		}
	}
}

func TestPickSnapshotFile(t *testing.T) {
	reason := "the script failed"
	files := []platform.SnapshotFile{
		{ID: "f-4", Name: "W4", Status: "generating"},
		{ID: "f-3", Name: "W3", Status: "failed", Reason: &reason},
		{ID: "f-2", Name: "W2", Status: "ready"},
		{ID: "f-1", Name: "W1", Status: "ready"},
		{ID: "f-0", Name: "W0", Status: "failed"},
	}
	tests := []struct {
		files  []platform.SnapshotFile
		fileID string
		want   string
	}{
		{files, "", "f-2 true"},
		{files, "f-1", "f-1 true"},
		{files, " f-1 ", "f-1 true"},
		{files, "f-3", `file "W3" failed: the script failed`},
		{files, "f-0", `file "W0" failed`},
		{files, "f-4", `file "W4" is generating, not ready`},
		{files, "f-9", " false"},
		{files[:2], "", " false"},
		{nil, "", " false"},
	}
	for _, tt := range tests {
		file, ok, err := PickSnapshotFile(tt.files, tt.fileID)
		got := fmt.Sprintf("%s %t", file.ID, ok)
		if err != nil {
			got = err.Error()
		}
		if got != tt.want {
			t.Errorf(
				"PickSnapshotFile(%d files, %q) = %s, want %s",
				len(tt.files),
				tt.fileID,
				got,
				tt.want,
			)
		}
	}
}

func TestValidateSnapshotFilePage(t *testing.T) {
	tests := []struct {
		page, limit int
		want        string
	}{
		{1, 0, "<nil>"},
		{2, 100, "<nil>"},
		{1, 101, "limit must be at most 100, got 101"},
		{0, 10, "page must be >= 1, got 0"},
		{1, -1, "limit must be non-negative, got -1"},
	}
	for _, tt := range tests {
		if got := fmt.Sprint(ValidateSnapshotFilePage(tt.page, tt.limit)); got != tt.want {
			t.Errorf(
				"ValidateSnapshotFilePage(%d, %d) = %s, want %s",
				tt.page,
				tt.limit,
				got,
				tt.want,
			)
		}
	}
}
