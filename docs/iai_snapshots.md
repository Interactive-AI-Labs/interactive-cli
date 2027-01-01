## iai snapshots

Set up report snapshots and get their files

### Synopsis

Read and change a project's snapshots. A snapshot is a report set up once; a file is one
generated report.

A snapshot is saved whole, as one document: print it with 'iai snapshots get <name> --yaml',
edit it, and save it with 'iai snapshots update <name> --file', or 'iai snapshots create --file'
for a new one. Changing a snapshot or generating a file requires iai login or JWT authentication.

### Options

```
  -h, --help                  help for snapshots
  -o, --organization string   Organization name that owns the project
  -p, --project string        Project name that owns the snapshots
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
```

### SEE ALSO

* [iai](iai.md)	 - InteractiveAI's CLI
* [iai snapshots create](iai_snapshots_create.md)	 - Create a snapshot from a document
* [iai snapshots delete](iai_snapshots_delete.md)	 - Delete a snapshot
* [iai snapshots download](iai_snapshots_download.md)	 - Download a snapshot's newest ready file
* [iai snapshots files](iai_snapshots_files.md)	 - List snapshot files, newest first
* [iai snapshots generate](iai_snapshots_generate.md)	 - Start a file of a snapshot
* [iai snapshots get](iai_snapshots_get.md)	 - Show a snapshot, or print it as a document to save
* [iai snapshots list](iai_snapshots_list.md)	 - List a project's snapshots
* [iai snapshots update](iai_snapshots_update.md)	 - Replace a snapshot with a document

