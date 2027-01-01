## iai snapshots download

Download a snapshot's newest ready file

```
iai snapshots download <name|id> [flags]
```

### Examples

```
  iai snapshots download "Cost Summary"
  iai snapshots download "Cost Summary" --format csv --output - > cost.csv
```

### Options

```
      --file-id string   Download this file instead of the newest ready one
  -f, --force            Overwrite an existing local file
      --format string    Format to download, such as pdf or csv; needed when the file has several
  -h, --help             help for download
      --output string    Local path to write to (default: the stored name); - for stdout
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

