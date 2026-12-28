package inputs

import (
	"encoding/json"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

func TestReportBody(t *testing.T) {
	const def = "definition: {version: 1, sections: []}\n"
	const notOneObject = "--file must hold a single JSON or YAML report document object"
	const plain = `{"updated_via":"cli","name":"A","description":"","definition":{"sections":[],"version":1}}`
	const replace = "updated_at: 2026-11-10T09:30:00.123456Z\nname: A\n" + def
	tests := []struct {
		name, in, id string
		force        bool
		want         string
	}{
		{name: "yaml", in: "name: A\n" + def, want: plain},
		{
			name: "json",
			in:   `{"name": "A", "definition": {"version": 1, "sections": []}}`,
			want: plain,
		},
		{
			name: "yaml flow mapping",
			in:   "{name: A, definition: {version: 1, sections: []}}",
			want: plain,
		},
		{name: "create ignores --force", in: "name: A\n" + def, force: true, want: plain},
		{
			name: "replace is guarded by updated_at",
			in:   replace,
			id:   "r-1",
			want: `{"id":"r-1","expected_updated_at":"2026-11-10T09:30:00.123456Z",` +
				`"updated_via":"cli","name":"A","description":"","definition":{"sections":[],"version":1}}`,
		},
		{
			name:  "replace with --force",
			in:    replace,
			id:    "r-1",
			force: true,
			want: `{"id":"r-1","expected_updated_at":"2026-11-10T09:30:00.123456Z","force":true,` +
				`"updated_via":"cli","name":"A","description":"","definition":{"sections":[],"version":1}}`,
		},
		{
			name: "read-only fields are dropped",
			in: "project_id: p\ncan_undo: true\ncreated_at: x\ncreated_by: u\nupdated_by: u\n" +
				"updated_via: ui\nid: r-1\nname: A\n" + def,
			want: plain,
		},
		{
			name: "a replace with draft_revision goes into the draft, guarded by it alone",
			in:   "draft_revision: 3\n" + replace,
			id:   "r-1",
			want: `{"id":"r-1","updated_via":"cli","draft_revision":3,"name":"A","description":"",` +
				`"definition":{"sections":[],"version":1}}`,
		},
		{
			name:  "a draft write never forces",
			in:    "draft_revision: 3\n" + replace,
			id:    "r-1",
			force: true,
			want: `{"id":"r-1","updated_via":"cli","draft_revision":3,"name":"A","description":"",` +
				`"definition":{"sections":[],"version":1}}`,
		},
		{
			name: "draft_revision in json",
			in:   `{"draft_revision": 12, "name": "A", "definition": {"version": 1, "sections": []}}`,
			id:   "r-1",
			want: `{"id":"r-1","updated_via":"cli","draft_revision":12,"name":"A","description":"",` +
				`"definition":{"sections":[],"version":1}}`,
		},
		{
			name: "a create drops draft_revision",
			in:   "draft_revision: 3\nname: A\n" + def,
			want: plain,
		},
		{
			name: "draft_revision null is a plain replace",
			in:   "draft_revision: null\n" + replace,
			id:   "r-1",
			want: `{"id":"r-1","expected_updated_at":"2026-11-10T09:30:00.123456Z",` +
				`"updated_via":"cli","name":"A","description":"","definition":{"sections":[],"version":1}}`,
		},
		{
			name: "draft_revision that is not a whole number",
			in:   "draft_revision: '3'\n" + replace,
			id:   "r-1",
			want: "draft_revision must be a whole number; keep it as 'iai reports get --yaml' prints it",
		},
		{
			name: "a folder name moves it",
			in:   "name: A\nfolder: Ops\n" + def,
			want: `{"updated_via":"cli","folder":"Ops","name":"A","description":"",` +
				`"definition":{"sections":[],"version":1}}`,
		},
		{
			name: "folder null unfiles",
			in:   "name: A\nfolder: null\n" + def,
			want: `{"updated_via":"cli","folder_id":null,"name":"A","description":"",` +
				`"definition":{"sections":[],"version":1}}`,
		},
		{name: "no folder keeps it", in: "name: A\n" + def, want: plain},
		{
			name: "a document get --yaml printed",
			in: "agent_ids:\n    - support-bot\ncan_undo: true\ncreated_at: \"2026-11-01T10:00:00Z\"\n" +
				"default_range: last7Days\ndefinition:\n    sections: []\n    threshold: 12345678901234567\n" +
				"    version: 1\ndescription: Requests\nfolder: Ops\nid: r-1\nname: Traffic\n" +
				"project_id: proj-1\nupdated_at: \"2026-11-10T09:30:00.123456Z\"\nupdated_by: u-2\nupdated_via: ui\n",
			id: "r-1",
			want: `{"id":"r-1","expected_updated_at":"2026-11-10T09:30:00.123456Z","updated_via":"cli",` +
				`"folder":"Ops","name":"Traffic","description":"Requests","agent_ids":["support-bot"],` +
				`"default_range":"last7Days","definition":{"sections":[],"threshold":12345678901234567,"version":1}}`,
		},
		{
			name: "all_agents and show_terms",
			in:   "name: A\nall_agents: true\nshow_terms: false\n" + def,
			want: `{"updated_via":"cli","name":"A","description":"","all_agents":true,` +
				`"show_terms":false,"definition":{"sections":[],"version":1}}`,
		},
		{
			name: "an empty folder name",
			in:   "name: A\nfolder: ' '\n" + def,
			want: "folder must be a folder name, or null for no folder",
		},
		{
			name: "a folder that is not a name",
			in:   "name: A\nfolder: [Ops]\n" + def,
			want: "folder must be a folder name, or null for no folder",
		},
		{
			name: "yaml keys that are not strings",
			in:   "name: A\nterms: {2024: Year}\n" + def,
			want: `{"updated_via":"cli","name":"A","description":"","terms":{"2024":"Year"},` +
				`"definition":{"sections":[],"version":1}}`,
		},
		{
			name: "folder_id is no longer read",
			in:   "name: A\nfolder_id: f-1\n" + def,
			want: `failed to parse report document: json: unknown field "folder_id"`,
		},
		{
			name: "unknown json field",
			in:   `{"name": "A", "widgets": [], "definition": {}}`,
			want: `failed to parse report document: json: unknown field "widgets"`,
		},
		{
			name: "wrong type",
			in:   "name: [A]\n" + def,
			want: "failed to parse report document: json: cannot unmarshal array into " +
				"Go struct field ReportDocument.name of type string",
		},
		{name: "not a mapping", in: "- a\n", want: notOneObject},
		{name: "two documents", in: "name: A\n" + def + "---\nname: B\n", want: notOneObject},
		{name: "empty", in: " \n", want: "the report document is empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			doc, err := ParseReportDocument([]byte(tt.in))
			if err != nil {
				got = err.Error()
			} else {
				data, _ := json.Marshal(ReportBodyOf(doc, tt.id, tt.force, "cli"))
				got = string(data)
			}
			if got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestReportFolderChange(t *testing.T) {
	tests := []struct {
		in, want string
		keep     bool
	}{
		{"folder: Sales", "Sales", false},
		{"folder: null", "", false},
		{"folder:", "", false},
		{"description: x", "", true},
	}
	for _, tt := range tests {
		doc, err := ParseReportDocument([]byte("name: A\ndefinition: {}\n" + tt.in + "\n"))
		if err != nil {
			t.Fatalf("%s: %v", tt.in, err)
		}
		if got, keep := ReportFolderChange(doc); got != tt.want || keep != tt.keep {
			t.Errorf(
				"ReportFolderChange(%s) = %q, %v; want %q, %v",
				tt.in,
				got,
				keep,
				tt.want,
				tt.keep,
			)
		}
	}
}

func TestReportDocumentOf(t *testing.T) {
	const raw = `{"id":"r-1","updated_at":"t","name":"A","folder_id":"f-1","n":12345678901234567}`
	tests := []struct {
		name, folder  string
		withUpdatedAt bool
		want          string
	}{
		{
			"get names the folder",
			"Ops",
			true,
			`{"folder":"Ops","n":12345678901234567,"name":"A","updated_at":"t"}`,
		},
		{
			"no folder is null",
			"",
			true,
			`{"folder":null,"n":12345678901234567,"name":"A","updated_at":"t"}`,
		},
		{
			"delete drops updated_at",
			"Ops",
			false,
			`{"folder":"Ops","n":12345678901234567,"name":"A"}`,
		},
	}
	for _, tt := range tests {
		got, err := ReportDocumentOf(json.RawMessage(raw), tt.folder, tt.withUpdatedAt)
		if string(got) != tt.want || err != nil {
			t.Errorf("%s: got %s, %v; want %s", tt.name, got, err, tt.want)
		}
	}
}

func TestRestoreReportBodyOf(t *testing.T) {
	ptr := func(s string) *string { return &s }
	tests := []struct {
		name     string
		expected *string
		want     string
	}{
		{
			"default is the current updated_at",
			nil,
			`{"expected_updated_at":"2026-11-10T09:30:00Z","updated_via":"cli"}`,
		},
		{
			"as typed",
			ptr("2026-11-09T09:00:00+01:00"),
			`{"expected_updated_at":"2026-11-09T09:00:00+01:00","updated_via":"cli"}`,
		},
		{
			"empty",
			ptr(""),
			"--expected-updated-at is empty; leave it out to use the report's current updated_at",
		},
		{
			"blank",
			ptr("  "),
			"--expected-updated-at is empty; leave it out to use the report's current updated_at",
		},
	}
	for _, tt := range tests {
		got := ""
		body, err := RestoreReportBodyOf("2026-11-10T09:30:00Z", tt.expected, "cli")
		if err != nil {
			got = err.Error()
		} else {
			data, _ := json.Marshal(body)
			got = string(data)
		}
		if got != tt.want {
			t.Errorf("%s: got %s, want %s", tt.name, got, tt.want)
		}
	}
}

func TestResolveReport(t *testing.T) {
	plain := []platform.Report{{ID: "r-1", Name: "Traffic"}, {ID: "r-2", Name: "Cost"}}
	// One report is named after the other's id.
	clash := []platform.Report{{ID: "r-1", Name: "Traffic"}, {ID: "r-2", Name: "r-1"}}
	reversed := []platform.Report{clash[1], clash[0]}
	ambiguous := `"r-1" is the name of report r-2 and the id of report "Traffic"; ` +
		`use the id r-2 for the report named "r-1", or the name "Traffic" for report r-1`
	tests := []struct {
		name    string
		reports []platform.Report
		ref     string
		byID    bool
		want    string
	}{
		{"a name, ignoring case", plain, "traffic", true, "r-1"},
		{"another name", plain, "COST", false, "r-2"},
		{"an id", plain, "r-1", true, "r-1"},
		{
			"an id where only names count",
			plain,
			"r-1",
			false,
			`report "r-1" not found; run 'iai reports list'`,
		},
		{"neither", plain, "Latency", true, `report "Latency" not found; run 'iai reports list'`},
		{"a name that is another's id", clash, "r-1", true, ambiguous},
		{"a name that is another's id, listed first", reversed, "r-1", true, ambiguous},
		{"only names count: the name wins", clash, "r-1", false, "r-2"},
		{"only names count, listed first", reversed, "r-1", false, "r-2"},
	}
	for _, tt := range tests {
		got, err := ResolveReport(tt.reports, tt.ref, tt.byID)
		if err != nil {
			got.ID = err.Error()
		}
		if got.ID != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got.ID, tt.want)
		}
	}
}

func TestResolveReportFolder(t *testing.T) {
	folders := []platform.ReportFolder{{ID: "f-1", Name: "Ops"}}
	tests := []struct {
		ref, want string
	}{
		{"ops", "f-1"},
		{"f-1", `report folder "f-1" not found; run 'iai reports list'`},
		{"none", "none"},
		{"None", "none"},
		{"Sales", `report folder "Sales" not found; run 'iai reports list'`},
	}
	for _, tt := range tests {
		got, err := ResolveReportFolder(folders, tt.ref)
		if err != nil {
			got = err.Error()
		}
		if got != tt.want {
			t.Errorf("ResolveReportFolder(%q) = %q, want %q", tt.ref, got, tt.want)
		}
	}
}

func TestReportsUpdatedVia(t *testing.T) {
	for origin, want := range map[string]string{"": "cli", "copilot": "copilot", "ui": "cli"} {
		if got := ReportsUpdatedVia(origin); got != want {
			t.Errorf("ReportsUpdatedVia(%q) = %q, want %q", origin, got, want)
		}
	}
}

func TestReportsReadDraft(t *testing.T) {
	for origin, want := range map[string]bool{"": false, "copilot": true, "ui": false} {
		if got := ReportsReadDraft(origin); got != want {
			t.Errorf("ReportsReadDraft(%q) = %v, want %v", origin, got, want)
		}
	}
}

func TestReportColumns(t *testing.T) {
	tests := []struct {
		columns []string
		want    string
	}{
		{DefaultReportColumns, ""},
		{AllReportColumns, ""},
		{
			[]string{"name", "owner"},
			`unknown column "owner" (available: id, name, description, folder, agents, ` +
				`default_range, updated_at, updated_by, updated_via, created_at)`,
		},
	}
	for _, tt := range tests {
		got := ""
		if err := ValidateColumns(tt.columns, AllReportColumns); err != nil {
			got = err.Error()
		}
		if got != tt.want {
			t.Errorf("ValidateColumns(%v) = %q, want %q", tt.columns, got, tt.want)
		}
	}
}

func TestReportWidgetQuery(t *testing.T) {
	const from, to = "2026-12-01T00:00:00Z", "2026-12-08T00:00:00+02:00"
	const noView = "the widget has no view; pass one widget, not a whole report, " +
		"as 'iai reports get <name> --yaml' lists it under a section's widgets"
	const notOneWidget = "--file must hold a single JSON or YAML widget object"
	tests := []struct {
		name, widget, from string
		agents             []string
		want               string
	}{
		{
			name:   "yaml for the whole project",
			widget: "view: llms\nlimit: 5\ndimensions: [{field: origin}]",
			from:   from,
			want: `{"widget":{"dimensions":[{"field":"origin"}],"limit":5,"view":"llms"},` +
				`"fromTimestamp":"2026-12-01T00:00:00Z","toTimestamp":"2026-12-08T00:00:00+02:00",` +
				`"scope":{"agents":[]}}`,
		},
		{
			name:   "json for two agents, numbers exact",
			widget: `{"view":"llms","threshold":12345678901234567}`,
			from:   from,
			agents: []string{"a", "b"},
			want: `{"widget":{"threshold":12345678901234567,"view":"llms"},` +
				`"fromTimestamp":"2026-12-01T00:00:00Z","toTimestamp":"2026-12-08T00:00:00+02:00",` +
				`"scope":{"agents":["a","b"]}}`,
		},
		{
			name: "yaml flow mapping", widget: `{view: llms}`, from: from,
			want: `{"widget":{"view":"llms"},"fromTimestamp":"2026-12-01T00:00:00Z",` +
				`"toTimestamp":"2026-12-08T00:00:00+02:00","scope":{"agents":[]}}`,
		},
		{name: "a whole report", widget: `{"name":"Traffic","definition":{}}`, want: noView},
		{name: "yaml null", widget: "null", want: notOneWidget},
		{name: "a scalar", widget: "llms", want: notOneWidget},
		{name: "a json list", widget: `[{"view":"llms"}]`, want: notOneWidget},
		{name: "only a comment", widget: "# view: llms", want: notOneWidget},
		{name: "two json objects", widget: `{"view":"llms"} {"view":"llms"}`, want: notOneWidget},
		{name: "text after the json", widget: `{"view":"llms"} x`, want: notOneWidget},
		{name: "two yaml documents", widget: "view: llms\n---\nview: llms", want: notOneWidget},
		{
			name:   "broken yaml",
			widget: "view: [llms",
			want:   "failed to parse widget: yaml: line 1: did not find expected ',' or ']'",
		},
		{name: "empty", widget: " \n", want: "the widget is empty"},
		{
			name:   "a list",
			widget: "- view: llms",
			want:   notOneWidget,
		},
		{
			name:   "a date without a time",
			widget: "view: llms",
			from:   "2026-12-01",
			want:   `invalid from-timestamp "2026-12-01": must be ISO 8601 format (e.g. 2025-01-01T00:00:00Z)`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			widget, err := ParseReportWidget([]byte(tt.widget))
			if err == nil {
				var body platform.QueryReportWidgetBody
				body, err = ReportWidgetQueryOf(widget, tt.from, to, tt.agents)
				data, _ := json.Marshal(body)
				got = string(data)
			}
			if err != nil {
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestScopeToReport(t *testing.T) {
	filters := []any{map[string]any{"column": "environment", "operator": "=", "value": "prod"}}
	tests := []struct {
		name          string
		report        platform.Report
		agents        []string
		projectAgents []string
		want          string
	}{
		{name: "whole project", want: `{"agents":[]} null`},
		{
			name:   "filters",
			report: platform.Report{Filters: filters},
			want:   `{"agents":[]} [{"column":"environment","operator":"=","value":"prod"}]`,
		},
		{
			name:   "its agents",
			report: platform.Report{AgentIDs: []string{"a", "b"}},
			want:   `{"agents":["a","b"]} null`,
		},
		{
			name:          "all agents",
			report:        platform.Report{AllAgents: true},
			projectAgents: []string{"a", "c"},
			want:          `{"agents":["a","c"]} null`,
		},
		{
			name:   "all agents of a project with none",
			report: platform.Report{AllAgents: true},
			want:   "the report covers all agents, and the project has none",
		},
		{
			name:   "named agents keep the filters",
			report: platform.Report{AgentIDs: []string{"a", "b"}, Filters: filters},
			agents: []string{"b"},
			want:   `{"agents":["b"]} [{"column":"environment","operator":"=","value":"prod"}]`,
		},
		{
			name:   "named agents of an all-agents report",
			report: platform.Report{AllAgents: true},
			agents: []string{"a"},
			want:   `{"agents":["a"]} null`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := platform.QueryReportWidgetBody{Scope: platform.ReportScope{Agents: tt.agents}}
			err := ScopeToReport(&body, &tt.report, tt.projectAgents)
			scope, _ := json.Marshal(body.Scope)
			filters, _ := json.Marshal(body.Filters)
			got := string(scope) + " " + string(filters)
			if err != nil {
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
