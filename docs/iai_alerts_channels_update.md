## iai alerts channels update

Change an alert channel

### Synopsis

Change an alert channel. Flags left out keep the channel's current value.

```
iai alerts channels update <id> [flags]
```

### Examples

```
  iai alerts channels update 7d2e4b10 --name ops-alerts
  iai alerts channels update 7d2e4b10 --url https://hooks.slack.com/services/...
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
  -o, --organization string          Organization name that owns the alerts
```

### SEE ALSO

* [iai alerts channels](iai_alerts_channels.md)	 - Manage the channels alert rules notify

