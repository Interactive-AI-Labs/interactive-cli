## iai integrations deactivate

Turn an integration off

### Synopsis

Turn an integration off. It stays connected and can be turned on again.

```
iai integrations deactivate <name> [flags]
```

### Examples

```
  iai integrations deactivate support-telegram
```

### Options

```
  -h, --help   help for deactivate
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

