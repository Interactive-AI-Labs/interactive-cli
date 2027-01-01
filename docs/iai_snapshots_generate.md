## iai snapshots generate

Start a file of a snapshot

### Synopsis

Start a file of a snapshot and return without waiting for it.

```
iai snapshots generate <name|id> [flags]
```

### Examples

```
  iai snapshots generate "Cost Summary"
  iai snapshots generate "Cost Summary" --from-timestamp 2026-12-01T00:00:00Z --send
```

### Options

```
      --from-timestamp string   Start of the period, included (ISO 8601, default: 7 days before its end)
  -h, --help                    help for generate
      --send                    Send the file to the snapshot's recipients
      --to-timestamp string     End of the period, not included (ISO 8601, default: now); at most 90 days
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

