## iai integrations events retry

Retry failed events

### Synopsis

Retry one event, or every failed event when no event is given.

```
iai integrations events retry <name> [event_id] [flags]
```

### Examples

```
  iai integrations events retry orders
  iai integrations events retry orders 5f0c1a2e --allow-second-run
```

### Options

```
      --allow-second-run   Run it even when an earlier run may have started, which can repeat its effects
  -h, --help               help for retry
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
  -o, --organization string          Organization name that owns the project
  -p, --project string               Project name that owns the integrations
```

### SEE ALSO

* [iai integrations events](iai_integrations_events.md)	 - See and retry the events an automation integration received

