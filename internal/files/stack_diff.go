package files

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"sort"
	"strings"
)

// StackPlan holds server predictions and agent plans deferred by changing MCPs.
type StackPlan struct {
	StackId      string
	Services     ResourcePlan[ServiceConfig]
	Agents       ResourcePlan[AgentConfig]
	Databases    ResourcePlan[DatabaseConfig]
	Mcps         ResourcePlan[McpConfig]
	Jobs         ResourcePlan[JobConfig]
	Integrations ResourcePlan[IntegrationConfig]
}

// ResourcePlan holds planned configurations, changed names, and dependencies that defer a plan.
type ResourcePlan[T any] struct {
	Desired  map[string]T
	Changed  map[string]bool
	Deferred map[string][]string // Deferred resources keep their local config, not a server prediction.
}

// StackDiff holds the result of comparing two StackConfig values.
type StackDiff struct {
	StackID      string           `json:"stackId"`
	Services     ResourceTypeDiff `json:"services"`
	Agents       ResourceTypeDiff `json:"agents"`
	Databases    ResourceTypeDiff `json:"databases"`
	Mcps         ResourceTypeDiff `json:"mcps"`
	Jobs         ResourceTypeDiff `json:"jobs"`
	Integrations ResourceTypeDiff `json:"integrations"`
}

// ResourceTypeDiff lists predicted creates, updates, deletes, and plans awaiting their dependencies.
type ResourceTypeDiff struct {
	Created  []string            `json:"created"`
	Updated  []ResourceChange    `json:"updated"`
	Deleted  []string            `json:"deleted"`
	Deferred map[string][]string `json:"deferred,omitempty"` // Resource names and changing MCP dependencies; validation and update decisions are deferred.
}

// ResourceChange describes a resource that differs between local and live.
type ResourceChange struct {
	Name    string               `json:"name"`
	Changes map[string]FieldDiff `json:"changes,omitempty"`
}

// FieldDiff describes a single field-level change.
type FieldDiff struct {
	Old string `json:"old,omitempty"`
	New string `json:"new,omitempty"`
}

type fieldChange struct {
	path string
	old  string
	new  string
}

// DiffStackConfigs lists planned changes and deferred resources, with field changes for each update.
func DiffStackConfigs(plan *StackPlan, live *StackConfig) *StackDiff {
	d := &StackDiff{StackID: plan.StackId}
	d.Services = diffResourceMap(plan.Services, live.Services,
		func(a, b ServiceConfig) []fieldChange { return diffFields(a, b) })
	d.Agents = diffResourceMap(plan.Agents, live.Agents,
		func(a, b AgentConfig) []fieldChange { return diffFields(a, b) })
	d.Databases = diffResourceMap(plan.Databases, live.Databases,
		func(a, b DatabaseConfig) []fieldChange { return diffFields(a, b) })
	d.Mcps = diffResourceMap(plan.Mcps, live.Mcps,
		func(a, b McpConfig) []fieldChange { return diffFields(a, b) })
	d.Jobs = diffResourceMap(plan.Jobs, live.Jobs,
		func(a, b JobConfig) []fieldChange { return diffFields(jobDiffView(a), jobDiffView(b)) })
	d.Integrations = diffResourceMap(plan.Integrations, live.Integrations,
		func(a, b IntegrationConfig) []fieldChange { return diffFields(a, b) })
	return d
}

// jobDiffView hashes file contents for display; updated jobs come from server responses without file paths.
func jobDiffView(job JobConfig) any {
	view := struct {
		JobConfig
		Script    string `json:"script,omitempty"`
		Pyproject string `json:"pyproject,omitempty"`
	}{JobConfig: job}
	if job.Type == "script" {
		view.Script, view.Pyproject = contentDigest(job.Script), contentDigest(job.Pyproject)
	}
	return view
}

func contentDigest(contents string) string {
	sum := sha256.Sum256([]byte(contents))
	return fmt.Sprintf("sha256:%x (%d B)", sum[:6], len(contents))
}

func (d *StackDiff) HasChanges() bool {
	return len(d.Services.Created)+len(d.Services.Updated)+len(d.Services.Deleted)+
		len(d.Agents.Created)+len(d.Agents.Updated)+len(d.Agents.Deleted)+len(d.Agents.Deferred)+
		len(d.Databases.Created)+len(d.Databases.Updated)+len(d.Databases.Deleted)+
		len(d.Mcps.Created)+len(d.Mcps.Updated)+len(d.Mcps.Deleted)+
		len(d.Jobs.Created)+len(d.Jobs.Updated)+len(d.Jobs.Deleted)+
		len(d.Integrations.Created)+len(d.Integrations.Updated)+len(d.Integrations.Deleted) > 0
}

func diffResourceMap[T any](
	plan ResourcePlan[T],
	live map[string]T,
	fieldDiffs func(a, b T) []fieldChange,
) ResourceTypeDiff {
	d := ResourceTypeDiff{Deferred: plan.Deferred}

	for name := range plan.Desired {
		if _, ok := live[name]; !ok {
			d.Created = append(d.Created, name)
		}
	}
	sort.Strings(d.Created)

	for name := range live {
		if _, ok := plan.Desired[name]; !ok {
			d.Deleted = append(d.Deleted, name)
		}
	}
	sort.Strings(d.Deleted)

	for name := range plan.Changed {
		rc := ResourceChange{Name: name, Changes: make(map[string]FieldDiff)}
		for _, ch := range fieldDiffs(live[name], plan.Desired[name]) {
			rc.Changes[ch.path] = FieldDiff{Old: ch.old, New: ch.new}
		}
		d.Updated = append(d.Updated, rc)
	}
	sort.Slice(d.Updated, func(i, j int) bool {
		return d.Updated[i].Name < d.Updated[j].Name
	})

	return d
}

func PrintStackDiffDetailed(
	out io.Writer,
	d *StackDiff,
) error {
	if !d.HasChanges() {
		fmt.Fprintln(out, "No differences found.")
		return nil
	}

	fmt.Fprintf(out, "Stack: %s\n", d.StackID)

	printSection(out, "service", d.Services)
	printSection(out, "agent", d.Agents)
	printSection(out, "database", d.Databases)
	printSection(out, "mcp", d.Mcps)
	printSection(out, "job", d.Jobs)
	printSection(out, "integration", d.Integrations)

	return nil
}

func printSection(
	out io.Writer,
	kind string,
	d ResourceTypeDiff,
) {
	for _, name := range d.Created {
		fmt.Fprintf(out, "\n  + %s %s (create)\n", kind, name)
	}
	for _, rc := range d.Updated {
		fmt.Fprintf(out, "\n  ~ %s %s (update)\n", kind, rc.Name)
		for _, path := range slices.Sorted(maps.Keys(rc.Changes)) {
			change := rc.Changes[path]
			switch {
			case change.Old == "":
				fmt.Fprintf(out, "    + %s: %s\n", path, change.New)
			case change.New == "":
				fmt.Fprintf(out, "    - %s\n", path)
			default:
				fmt.Fprintf(out, "    %s: %s → %s\n", path, change.Old, change.New)
			}
		}
	}
	for _, name := range d.Deleted {
		fmt.Fprintf(out, "\n  - %s %s (delete)\n", kind, name)
	}

	var deferred []string
	for name := range d.Deferred {
		deferred = append(deferred, name)
	}
	sort.Strings(deferred)
	for _, name := range deferred {
		fmt.Fprintf(out, "\n  ? %s %s (plan deferred; changing mcps: %s)\n",
			kind, name, strings.Join(d.Deferred[name], ", "))
	}
}

// diffFields returns a sorted list of field-level changes between two config
// values (live → local). An empty string for old means the field is new; an
// empty string for new means the field was removed.
func diffFields(live, local any) []fieldChange {
	liveMap := toFlatMap(live)
	localMap := toFlatMap(local)

	var changes []fieldChange

	for k, v := range localMap {
		oldV, exists := liveMap[k]
		if !exists {
			changes = append(changes, fieldChange{path: k, new: v})
		} else if oldV != v {
			changes = append(changes, fieldChange{path: k, old: oldV, new: v})
		}
	}
	for k := range liveMap {
		if _, exists := localMap[k]; !exists {
			changes = append(changes, fieldChange{path: k, old: liveMap[k]})
		}
	}

	sort.Slice(changes, func(i, j int) bool {
		return changes[i].path < changes[j].path
	})
	return changes
}

// toFlatMap marshals a value to JSON, then flattens it to a key→value map
// where keys are dot-separated paths (e.g. "image.tag", "resources.cpu").
func toFlatMap(v any) map[string]string {
	data, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}

	result := make(map[string]string)
	flatten(result, "", raw)
	return result
}

func flatten(out map[string]string, prefix string, v any) {
	switch val := v.(type) {
	case map[string]any:
		if prefix != "" && len(val) == 0 {
			out[prefix] = "{}"
		}
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			childPrefix := k
			if prefix != "" {
				childPrefix = prefix + "." + k
			}
			flatten(out, childPrefix, val[k])
		}
	case []any:
		if prefix != "" && len(val) == 0 {
			out[prefix] = "[]"
		}
		for i, item := range val {
			childPrefix := fmt.Sprintf("%s[%d]", prefix, i)
			flatten(out, childPrefix, item)
		}
	case bool:
		if val {
			out[prefix] = "true"
		} else {
			out[prefix] = "false"
		}
	case nil:
		out[prefix] = "null"
	default:
		out[prefix] = fmt.Sprintf("%v", val)
	}
}
