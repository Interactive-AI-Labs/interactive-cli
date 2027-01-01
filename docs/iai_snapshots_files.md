## iai snapshots files

List snapshot files, newest first

```
iai snapshots files [name|id] [flags]
```

### Examples

```
  iai snapshots files
  iai snapshots files "Cost Summary" --limit 10
```

### Options

```
      --agent string      Filter by agent name; defaults to the selected agent
      --columns strings   Columns to display for table output only (comma-separated). Cannot be used with --json or --yaml. Available: id, snapshot, name, trigger, period, timezone, status, formats, reason, created_at, finished_at
      --folder string     Only files of snapshots in this folder; none for no folder
  -h, --help              help for files
      --json              Output raw API response as JSON
      --limit int         Files per page (server default: 50, max 100)
      --page int          Page number (default 1)
      --yaml              Output raw API response as YAML
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
  -o, --organization string          Organization name that owns the project
  -p, --project string               Project name that owns the snapshots
```

### SEE ALSO

* [iai snapshots](iai_snapshots.md)	 - Set up report snapshots and get their files

