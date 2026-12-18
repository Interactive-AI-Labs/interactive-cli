## iai channels send

Send a message to a channel

```
iai channels send <id> [flags]
```

### Examples

```
  iai channels send 7d2e4b10 --title "Deploy done" --message "v1.2.3 is live"
```

### Options

```
  -h, --help             help for send
      --message string   Message text (required)
      --title string     Message title (required)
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

* [iai channels](iai_channels.md)	 - Manage an organization's Slack, Teams and webhook channels

