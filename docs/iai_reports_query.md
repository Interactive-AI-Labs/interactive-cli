## iai reports query

Read the data a widget shows over a time range

### Synopsis

Read the data one widget shows over a time range: a widget of a saved report, copied from
'iai reports get --yaml', or one written for the question. Nothing is saved.

A widget reads the whole project unless --report names the report whose agents and filters
apply, as on its page. 'iai reports schema' lists the legal widgets, and with --json the unit
of each metric.

```
iai reports query [flags]
```

### Examples

```
  iai reports query --file widget.yaml
  iai reports query --file widget.yaml --report "Traffic summary"
  iai reports query --file widget.yaml --agents my-agent --json
  iai reports query --file widget.yaml --from-timestamp 2026-12-01T00:00:00Z

  # widget.yaml
  view: llms
  metrics: [{measure: totalTokens, aggregation: sum}]
  dimensions: [{field: origin}]
  filters: [{column: model, operator: "=", value: my-model}]
  chartType: TABLE
```

### Options

```
      --agents stringArray      Only this agent's data (repeatable); defaults to the report's agents, or the whole project. A name that 'iai agents list' does not show matches nothing
      --file string             Path to the YAML or JSON widget; - reads stdin
      --from-timestamp string   Start of the range (ISO 8601, default: 7 days ago)
  -h, --help                    help for query
      --json                    Output raw API response as JSON
      --report string           Apply this report's agents and filters (name or id)
      --to-timestamp string     End of the range (ISO 8601, default: now)
      --yaml                    Output raw API response as YAML
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
  -o, --organization string          Organization name that owns the project
  -p, --project string               Project name that owns the reports
```

### SEE ALSO

* [iai reports](iai_reports.md)	 - Build and change project reports

