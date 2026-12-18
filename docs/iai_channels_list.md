## iai channels list

List an organization's channels

### Synopsis

List an organization's channels. URLs and secrets are masked.

```
iai channels list [flags]
```

### Examples

```
  iai channels list
  iai channels list --json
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
  -o, --organization string          Organization name that owns the channels
```

### SEE ALSO

* [iai channels](iai_channels.md)	 - Manage an organization's Slack, Teams, webhook, in-app and email channels

