## iai integrations get

Show an integration

### Synopsis

Show an integration's settings, status and health, and the webhook URL or website
snippet it needs. Credentials are never shown.

```
iai integrations get <name> [flags]
```

### Examples

```
  iai integrations get support-telegram
  iai integrations get support-telegram --json
```

### Options

```
  -h, --help   help for get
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

