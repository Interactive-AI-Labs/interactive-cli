## iai snapshots create

Create a snapshot from a document

### Synopsis

Create a snapshot from a YAML or JSON document, as 'iai snapshots get --yaml' prints it.
Fields only the platform sets are ignored.

```
iai snapshots create [flags]
```

### Examples

```
  iai snapshots create --file snapshot.yaml --script main.py --pyproject pyproject.toml
```

### Options

```
      --file string        Path to the YAML or JSON snapshot document; - reads stdin
  -h, --help               help for create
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

