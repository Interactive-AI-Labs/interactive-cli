## iai alerts

Manage an organization's alert rules and notification channels

### Synopsis

Manage an organization's alert rules, which watch a metric and notify when it
crosses a threshold, and the Slack, Teams or webhook channels they notify.

Reading requires organization membership; changing them or testing a channel requires an
organization owner or admin.
Requires iai login or JWT authentication.

### Options

```
  -h, --help                  help for alerts
  -o, --organization string   Organization name that owns the alerts
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
```

### SEE ALSO

* [iai](iai.md)	 - InteractiveAI's CLI
* [iai alerts channels](iai_alerts_channels.md)	 - Manage the channels alert rules notify
* [iai alerts rules](iai_alerts_rules.md)	 - Manage alert rules

