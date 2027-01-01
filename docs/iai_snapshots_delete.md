## iai snapshots delete

Delete a snapshot

### Synopsis

Delete a snapshot. Files already made stay in the file store.

```
iai snapshots delete <name|id> [flags]
```

### Examples

```
  iai snapshots delete "Cost Summary" -f
```

### Options

```
  -f, --force   Skip the confirmation prompt
  -h, --help    help for delete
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

