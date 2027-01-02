package output

import (
	"bytes"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
)

func TestPrintSnapshotList(t *testing.T) {
	folder, cron, template := "f-1", "0 8 * * 1", "cost"
	snapshots := []platform.Snapshot{
		{
			ID:         "s-1",
			Name:       "Cost Summary",
			FolderID:   &folder,
			Template:   &template,
			Timezone:   "UTC",
			Schedule:   &cron,
			ScheduleOn: true,
			LastFile: &platform.SnapshotFile{
				Name:   "Cost Summary 2026-01-12 to 2026-01-18",
				Status: "ready",
			},
		},
		{
			ID:       "s-2",
			Name:     "Mine",
			Timezone: "Europe/Madrid",
			Schedule: &cron,
			AgentIDs: []string{"bot"},
		},
		{ID: "s-3", Name: "Never", Timezone: "UTC"},
	}
	tests := []struct {
		name      string
		snapshots []platform.Snapshot
		columns   []string
		want      string
	}{
		{name: "empty", columns: inputs.DefaultSnapshotColumns, want: "No snapshots found.\n"},
		{
			name:      "default columns",
			snapshots: snapshots,
			columns:   inputs.DefaultSnapshotColumns,
			want: "NAME           FOLDER    SCHEDULE          TIMEZONE        LAST FILE                               STATUS\n" +
				"Cost Summary   Finance   0 8 * * 1         UTC             Cost Summary 2026-01-12 to 2026-01-18   ready\n" +
				"Mine                     0 8 * * 1 (off)   Europe/Madrid                                           \n" +
				"Never                    off               UTC                                                     \n",
		},
		{
			name:      "scope and template",
			snapshots: snapshots,
			columns:   []string{"id", "agents", "template"},
			want: "ID    AGENTS    TEMPLATE\n" +
				"s-1   project   cost\n" +
				"s-2   bot       own script\n" +
				"s-3   project   own script\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := PrintSnapshotList(
				&out,
				tt.snapshots,
				map[string]string{"f-1": "Finance"},
				tt.columns,
			)
			if err != nil || out.String() != tt.want {
				t.Errorf("got %v\n%s\nwant\n%s", err, out.String(), tt.want)
			}
		})
	}
}

func TestPrintSnapshotFiles(t *testing.T) {
	reason, cron := "the script failed", "0 8 * * 1"
	page := platform.SnapshotFilePage{
		Files: []platform.SnapshotFile{
			{
				ID:           "f-2",
				SnapshotName: "Cost",
				Name:         "Cost 2026-01-12 to 2026-01-18",
				Trigger:      "scheduled",
				Schedule:     &cron,
				Status:       "ready",
				From:         "2026-01-11T23:00:00Z",
				To:           "2026-01-18T23:00:00Z",
				Timezone:     "Europe/Madrid",
				Formats:      map[string]string{"pdf": "a", "csv": "b"},
			},
			{
				ID:           "f-1",
				SnapshotName: "Cost",
				Name:         "Cost 2026-01-01 to 2026-01-01",
				Trigger:      "on_demand",
				Status:       "failed",
				Reason:       &reason,
				From:         "2026-01-01T00:00:00Z",
				To:           "2026-01-02T00:00:00Z",
			},
			{
				ID: "f-0", Name: "Cost old", Trigger: "on_demand", Status: "ready", Reason: &reason,
				From: "x", To: "y",
			},
		},
		Meta: platform.PageMeta{Page: 1, Limit: 50, TotalItems: 3, TotalPages: 1},
	}
	tests := []struct {
		name    string
		page    platform.SnapshotFilePage
		columns []string
		want    string
	}{
		{
			name:    "empty",
			columns: inputs.DefaultSnapshotFileColumns,
			want:    "No snapshot files found.\n",
		},
		{
			name:    "default columns: the reason only of a failed file",
			page:    page,
			columns: inputs.DefaultSnapshotFileColumns,
			want: "NAME                            TRIGGER     PERIOD                                 STATUS   FORMATS   REASON\n" +
				"Cost 2026-01-12 to 2026-01-18   scheduled   2026-01-12 00:00 to 2026-01-19 00:00   ready    csv,pdf   \n" +
				"Cost 2026-01-01 to 2026-01-01   on_demand   2026-01-01 00:00 to 2026-01-02 00:00   failed             the script failed\n" +
				"Cost old                        on_demand   x to y                                 ready              \n" +
				"\nPage 1 of 1 (3 total items)\n",
		},
		{
			name: "id and snapshot",
			page: platform.SnapshotFilePage{
				Files: page.Files[:1],
				Meta:  platform.PageMeta{Page: 2, TotalPages: 3, TotalItems: 101},
			},
			columns: []string{"id", "snapshot"},
			want:    "ID    SNAPSHOT\nf-2   Cost\n\nPage 2 of 3 (101 total items)\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := PrintSnapshotFiles(&out, tt.page, tt.columns)
			if err != nil || out.String() != tt.want {
				t.Errorf("got %v\n%s\nwant\n%s", err, out.String(), tt.want)
			}
		})
	}
}

func TestSnapshotPeriod(t *testing.T) {
	tests := []struct {
		name, from, to, timezone, want string
	}{
		{
			"utc as the platform sends it, in Madrid",
			"2026-01-11T23:00:00Z",
			"2026-01-18T23:00:00Z",
			"Europe/Madrid",
			"2026-01-12 00:00 to 2026-01-19 00:00",
		},
		{
			"summer time in Madrid",
			"2026-06-30T22:00:00Z",
			"2026-07-01T22:00:00Z",
			"Europe/Madrid",
			"2026-07-01 00:00 to 2026-07-02 00:00",
		},
		{
			"west of utc",
			"2026-01-12T05:00:00Z",
			"2026-01-19T05:00:00Z",
			"America/New_York",
			"2026-01-12 00:00 to 2026-01-19 00:00",
		},
		{
			"utc",
			"2026-01-12T00:00:00Z",
			"2026-01-19T00:00:00Z",
			"UTC",
			"2026-01-12 00:00 to 2026-01-19 00:00",
		},
		{
			"no timezone is utc",
			"2026-01-11T23:00:00Z",
			"2026-01-18T23:00:00Z",
			"",
			"2026-01-11 23:00 to 2026-01-18 23:00",
		},
		{
			"an offset is converted too",
			"2026-01-12T00:00:00+01:00",
			"2026-01-19T00:00:00+01:00",
			"UTC",
			"2026-01-11 23:00 to 2026-01-18 23:00",
		},
		{
			"unknown timezone keeps the offset sent",
			"2026-01-12T00:00:00+01:00",
			"2026-01-19T00:00:00+01:00",
			"Mars/Olympus",
			"2026-01-12 00:00 to 2026-01-19 00:00",
		},
		{
			"naive timestamps are utc",
			"2026-01-11T23:00:00",
			"2026-01-18T23:00:00",
			"Europe/Madrid",
			"2026-01-12 00:00 to 2026-01-19 00:00",
		},
		{"unparsable kept as sent", "x", "y", "Europe/Madrid", "x to y"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := platform.SnapshotFile{From: tt.from, To: tt.to, Timezone: tt.timezone}
			if got := snapshotPeriod(&f); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPrintSnapshotSavedAndGenerating(t *testing.T) {
	tests := []struct {
		name  string
		print func(*bytes.Buffer)
		want  string
	}{
		{
			name: "saved",
			print: func(b *bytes.Buffer) {
				PrintSnapshotSaved(b, platform.Snapshot{ID: "s-1", Name: "Cost"})
			},
			want: "Saved snapshot \"Cost\" (id s-1).\n",
		},
		{
			name: "generating",
			print: func(b *bytes.Buffer) {
				PrintSnapshotGenerating(
					b,
					platform.SnapshotFile{ID: "f-1", Name: "Cost 2026-01-12 to 2026-01-18"},
				)
			},
			want: "Generating file \"Cost 2026-01-12 to 2026-01-18\" (id f-1).\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			tt.print(&out)
			if out.String() != tt.want {
				t.Errorf("got %q, want %q", out.String(), tt.want)
			}
		})
	}
}
