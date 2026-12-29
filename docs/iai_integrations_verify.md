## iai integrations verify

Check an integration's connection to its provider and its agent

### Synopsis

Check that the provider still accepts the credentials and that the agent answers.
Exits non-zero when the health is failing.

```
iai integrations verify <name> [flags]
```

### Examples

```
  iai integrations verify support-telegram
  iai integrations verify support-telegram --json
```

### Options

```
  -h, --help   help for verify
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

