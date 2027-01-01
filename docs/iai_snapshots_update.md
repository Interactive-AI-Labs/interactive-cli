## iai snapshots update

Replace a snapshot with a document

```
iai snapshots update <name|id> [flags]
```

### Examples

```
  iai snapshots update "Cost Summary" --file snapshot.yaml
```

### Options

```
      --file string        Path to the YAML or JSON snapshot document; - reads stdin
  -h, --help               help for update
      --pyproject string   Local pyproject.toml to save with the script
      --script string      Local Python file to save as the snapshot's script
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

