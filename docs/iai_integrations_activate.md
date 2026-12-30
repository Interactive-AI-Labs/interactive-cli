## iai integrations activate

Turn an integration on

### Synopsis

Turn a connected integration on, so its agent starts answering or its routine starts
running. It is checked first and stays off when the check fails.

```
iai integrations activate <name> [flags]
```

### Examples

```
  iai integrations activate support-telegram
```

### Options

```
  -h, --help   help for activate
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

