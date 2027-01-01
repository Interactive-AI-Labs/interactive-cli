## iai snapshots list

List a project's snapshots

```
iai snapshots list [flags]
```

### Examples

```
  iai snapshots list
  iai snapshots list --folder Finance --json
```

### Options

```
      --agent string      Filter by agent name; defaults to the selected agent
      --columns strings   Columns to display for table output only (comma-separated). Cannot be used with --json or --yaml. Available: id, name, description, folder, agents, template, schedule, timezone, formats, next_run_at, last_file, last_status, updated_at, created_at
      --folder string     Only snapshots in this folder; none for no folder
  -h, --help              help for list
      --json              Output raw API response as JSON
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

