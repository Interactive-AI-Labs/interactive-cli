## iai alerts rules get

Show an alert rule

### Synopsis

Show an alert rule. --json prints the whole rule, which 'iai alerts rules update --file'
reads back.

```
iai alerts rules get <id> [flags]
```

### Examples

```
  iai alerts rules get 3f9c1a2b
  iai alerts rules get 3f9c1a2b --json > rule.json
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
  -o, --organization string          Organization name that owns the alerts
```

### SEE ALSO

* [iai alerts rules](iai_alerts_rules.md)	 - Manage alert rules

