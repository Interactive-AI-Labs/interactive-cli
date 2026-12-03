## iai alerts channels delete

Delete an alert channel

### Synopsis

Delete an alert channel. Alert rules stop notifying it.

```
iai alerts channels delete <id> [flags]
```

### Examples

```
  iai alerts channels delete 7d2e4b10
  iai alerts channels delete 7d2e4b10 -f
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

* [iai alerts channels](iai_alerts_channels.md)	 - Manage the channels alert rules notify

