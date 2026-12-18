## iai channels delete

Delete a channel

### Synopsis

Delete a channel. Alert rules stop notifying it.

```
iai channels delete <id> [flags]
```

### Examples

```
  iai channels delete 7d2e4b10
  iai channels delete 7d2e4b10 -f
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
  -o, --organization string          Organization name that owns the channels
```

### SEE ALSO

* [iai channels](iai_channels.md)	 - Manage an organization's Slack, Teams, webhook, in-app and email channels

