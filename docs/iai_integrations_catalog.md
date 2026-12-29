## iai integrations catalog

Browse the channels and tools an agent can be connected to

### Synopsis

List the integrations available to create. With an id, show that entry's settings
and credentials.

```
iai integrations catalog [id] [flags]
```

### Examples

```
  iai integrations catalog
  iai integrations catalog telegram
  iai integrations catalog telegram --json
```

### Options

```
  -h, --help   help for catalog
      --json   Output raw API response as JSON
      --yaml   Output raw API response as YAML
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
  -o, --organization string          Organization name that owns the project
  -p, --project string               Project name that owns the integrations
```

### SEE ALSO

* [iai integrations](iai_integrations.md)	 - Connect agents to outside channels and tools

