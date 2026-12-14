## iai alerts channels list

List an organization's alert channels

### Synopsis

List an organization's alert channels. URLs and secrets are masked.

```
iai alerts channels list [flags]
```

### Examples

```
  iai alerts channels list
  iai alerts channels list --json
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

* [iai alerts channels](iai_alerts_channels.md)	 - Manage the channels alert rules notify

