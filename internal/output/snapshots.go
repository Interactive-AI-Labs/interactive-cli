package output

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
)

var snapshotColumnMap = map[string]struct {
	Header string
	Value  func(s *platform.Snapshot, folders map[string]string) string
}{
	"id": {"ID", func(s *platform.Snapshot, _ map[string]string) string { return s.ID }},
	"name": {
		"NAME",
		func(s *platform.Snapshot, _ map[string]string) string { return Printable(s.Name) },
	},
	"description": {
		"DESCRIPTION",
		func(s *platform.Snapshot, _ map[string]string) string { return Printable(s.Description) },
	},
	"folder": {
		"FOLDER",
		func(s *platform.Snapshot, folders map[string]string) string {
			return Printable(inputs.ReportFolderName(s.FolderID, folders))
		},
	},
	"agents": {
		"AGENTS",
		func(s *platform.Snapshot, _ map[string]string) string { return snapshotScope(s) },
	},
	"template": {
		"TEMPLATE",
		func(s *platform.Snapshot, _ map[string]string) string { return snapshotTemplate(s) },
	},
	"schedule": {
		"SCHEDULE",
		func(s *platform.Snapshot, _ map[string]string) string { return snapshotSchedule(s) },
	},
	"timezone": {
		"TIMEZONE",
		func(s *platform.Snapshot, _ map[string]string) string { return Printable(s.Timezone) },
	},
	"formats": {
		"FORMATS",
		func(s *platform.Snapshot, _ map[string]string) string {
			return Printable(strings.Join(s.Formats, ","))
		},
	},
	"next_run_at": {
		"NEXT RUN AT",
		func(s *platform.Snapshot, _ map[string]string) string { return LocalTime(deref(s.NextRunAt)) },
	},
	"last_file": {
		"LAST FILE",
		func(s *platform.Snapshot, _ map[string]string) string {
			if s.LastFile == nil {
				return ""
			}
			return Printable(s.LastFile.Name)
		},
	},
	"last_status": {
		"STATUS",
		func(s *platform.Snapshot, _ map[string]string) string {
			if s.LastFile == nil {
				return ""
			}
			return s.LastFile.Status
		},
	},
	"updated_at": {
		"UPDATED AT",
		func(s *platform.Snapshot, _ map[string]string) string { return LocalTime(s.UpdatedAt) },
	},
	"created_at": {
		"CREATED AT",
		func(s *platform.Snapshot, _ map[string]string) string { return LocalTime(s.CreatedAt) },
	},
}

var snapshotFileColumnMap = map[string]struct {
	Header string
	Value  func(f *platform.SnapshotFile) string
}{
	"id": {"ID", func(f *platform.SnapshotFile) string { return f.ID }},
	"snapshot": {
		"SNAPSHOT",
		func(f *platform.SnapshotFile) string { return Printable(f.SnapshotName) },
	},
	"name":    {"NAME", func(f *platform.SnapshotFile) string { return Printable(f.Name) }},
	"trigger": {"TRIGGER", func(f *platform.SnapshotFile) string { return f.Trigger }},
	"period":  {"PERIOD", snapshotPeriod},
	"timezone": {
		"TIMEZONE",
		func(f *platform.SnapshotFile) string { return Printable(f.Timezone) },
	},
	"status":  {"STATUS", func(f *platform.SnapshotFile) string { return f.Status }},
	"formats": {"FORMATS", snapshotFormats},
	"reason": {"REASON", func(f *platform.SnapshotFile) string {
		if f.Status != platform.SnapshotFileFailed {
			return ""
		}
		return Printable(deref(f.Reason))
	}},
	"created_at": {
		"CREATED AT",
		func(f *platform.SnapshotFile) string { return LocalTime(f.CreatedAt) },
	},
	"finished_at": {"FINISHED AT", func(f *platform.SnapshotFile) string {
		return LocalTime(deref(f.FinishedAt))
	}},
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func snapshotScope(s *platform.Snapshot) string {
	if len(s.AgentIDs) == 0 {
		return "project"
	}
	return Printable(TruncateList(s.AgentIDs, 3))
}

func snapshotTemplate(s *platform.Snapshot) string {
	if s.Template == nil {
		return "own script"
	}
	return Printable(*s.Template)
}

// snapshotSchedule is the cron, marked off while the schedule does not run.
func snapshotSchedule(s *platform.Snapshot) string {
	cron := Printable(deref(s.Schedule))
	switch {
	case s.ScheduleOn:
		return cron
	case cron == "":
		return "off"
	}
	return cron + " (off)"
}

// snapshotPeriod is the file's period in the snapshot's timezone; the end is not included.
func snapshotPeriod(f *platform.SnapshotFile) string {
	at := func(s string) string {
		if t, ok := parseTimestamp(s); ok {
			return t.Format("2006-01-02 15:04")
		}
		return Printable(s)
	}
	return at(f.From) + " to " + at(f.To)
}

func snapshotFormats(f *platform.SnapshotFile) string {
	names := make([]string, 0, len(f.Formats))
	for name := range f.Formats {
		names = append(names, Printable(name))
	}
	slices.Sort(names)
	return strings.Join(names, ",")
}

func PrintSnapshotList(
	out io.Writer,
	snapshots []platform.Snapshot,
	folders map[string]string,
	columns []string,
) error {
	if len(snapshots) == 0 {
		fmt.Fprintln(out, "No snapshots found.")
		return nil
	}
	headers := make([]string, len(columns))
	for i, col := range columns {
		headers[i] = snapshotColumnMap[col].Header
	}
	rows := make([][]string, len(snapshots))
	for i := range snapshots {
		row := make([]string, len(columns))
		for j, col := range columns {
			row[j] = snapshotColumnMap[col].Value(&snapshots[i], folders)
		}
		rows[i] = row
	}
	return PrintTable(out, headers, rows)
}

func PrintSnapshotFiles(out io.Writer, page platform.SnapshotFilePage, columns []string) error {
	if len(page.Files) == 0 {
		fmt.Fprintln(out, "No snapshot files found.")
		return nil
	}
	headers := make([]string, len(columns))
	for i, col := range columns {
		headers[i] = snapshotFileColumnMap[col].Header
	}
	rows := make([][]string, len(page.Files))
	for i := range page.Files {
		row := make([]string, len(columns))
		for j, col := range columns {
			row[j] = snapshotFileColumnMap[col].Value(&page.Files[i])
		}
		rows[i] = row
	}
	if err := PrintTable(out, headers, rows); err != nil {
		return err
	}
	PrintPageMeta(out, page.Meta.Page, page.Meta.TotalPages, page.Meta.TotalItems)
	return nil
}

func PrintSnapshotSummary(out io.Writer, s platform.Snapshot, folder string) error {
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "ID:\t%s\n", s.ID)
	fmt.Fprintf(w, "Name:\t%s\n", Printable(s.Name))
	if s.Description != "" {
		fmt.Fprintf(w, "Description:\t%s\n", Printable(s.Description))
	}
	if folder != "" {
		fmt.Fprintf(w, "Folder:\t%s\n", Printable(folder))
	}
	fmt.Fprintf(w, "Scope:\t%s\n", snapshotScope(&s))
	fmt.Fprintf(w, "Template:\t%s\n", snapshotTemplate(&s))
	if len(s.Covers) > 0 {
		fmt.Fprintf(w, "Covers:\t%s\n", Printable(strings.Join(s.Covers, "; ")))
	}
	fmt.Fprintf(w, "Timezone:\t%s\n", Printable(s.Timezone))
	fmt.Fprintf(w, "Schedule:\t%s\n", snapshotSchedule(&s))
	if s.NextRunAt != nil {
		fmt.Fprintf(w, "Next Run At:\t%s\n", LocalTime(*s.NextRunAt))
	}
	fmt.Fprintf(w, "Formats:\t%s\n", Printable(strings.Join(s.Formats, ", ")))
	for _, r := range s.Recipients {
		to := "owners and admins"
		if len(r.To) > 0 {
			to = strings.Join(r.To, ", ")
		}
		fmt.Fprintf(w, "Send To:\t%s: %s\n", Printable(r.ChannelID), Printable(to))
	}
	if f := s.LastFile; f != nil {
		fmt.Fprintf(w, "Last File:\t%s (%s, id %s)\n", Printable(f.Name), f.Status, f.ID)
	}
	fmt.Fprintf(w, "Created At:\t%s\n", LocalTime(s.CreatedAt))
	fmt.Fprintf(w, "Updated At:\t%s\n", LocalTime(s.UpdatedAt))
	if s.UpdatedBy != nil {
		fmt.Fprintf(w, "Updated By:\t%s\n", Printable(*s.UpdatedBy))
	}
	return w.Flush()
}

// PrintSnapshotSaved prints the snapshot a create or update saved and where to open it.
func PrintSnapshotSaved(out io.Writer, s platform.Snapshot, path string) {
	fmt.Fprintf(out, "Saved snapshot %q (id %s).\nPath: %s\n", Printable(s.Name), s.ID, path)
}

// PrintSnapshotGenerating prints the file a generate started.
func PrintSnapshotGenerating(out io.Writer, f platform.SnapshotFile, ref string) {
	fmt.Fprintf(
		out,
		"Generating file %q (id %s). Follow it with 'iai snapshots files %q'.\n",
		Printable(f.Name), f.ID, ref,
	)
}
