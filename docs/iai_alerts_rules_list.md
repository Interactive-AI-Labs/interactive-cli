## iai alerts rules list

List an organization's alert rules

```
iai alerts rules list [flags]
```

### Examples

```
  iai alerts rules list
  iai alerts rules list --json
```

### Options

```
  -h, --help   help for list
      --json   Output raw API response as JSON
      --yaml   Output raw API response as YAML
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
  -o, --organization string          Organization name that owns the alerts
```

### SEE ALSO

* [iai alerts rules](iai_alerts_rules.md)	 - Manage alert rules

