## iai alerts rules delete

Delete an alert rule

```
iai alerts rules delete <id> [flags]
```

### Examples

```
  iai alerts rules delete 3f9c1a2b
  iai alerts rules delete 3f9c1a2b -f
```

### Options

```
  -f, --force   Skip the confirmation prompt
  -h, --help    help for delete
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

