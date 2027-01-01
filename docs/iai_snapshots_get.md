## iai snapshots get

Show a snapshot, or print it as a document to save

```
iai snapshots get <name|id> [flags]
```

### Examples

```
  iai snapshots get "Cost Summary"
  iai snapshots get "Cost Summary" --yaml > snapshot.yaml
```

### Options

```
  -h, --help        help for get
      --json        Output the snapshot as a JSON document that create and update read back
      --pyproject   Print only the snapshot's pyproject.toml
      --script      Print only the snapshot's script
      --yaml        Output the snapshot as a YAML document that create and update read back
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

