## iai channels update

Change a channel

### Synopsis

Change a channel. Flags left out keep the channel's current value.

```
iai channels update <id> [flags]
```

### Examples

```
  iai channels update 7d2e4b10 --name ops-alerts
  iai channels update 7d2e4b10 --url https://hooks.slack.com/services/...
```

### Options

```
  -h, --help            help for update
      --kind string     Channel kind (slack|teams|webhook)
      --name string     Channel name
      --secret string   Secret for a webhook channel; required for a webhook and when its url changes. Prefer --secret-stdin
      --secret-stdin    Read the webhook secret from stdin, keeping it out of shell history and the process list
      --url string      Incoming webhook URL the channel posts to; required when --kind changes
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

