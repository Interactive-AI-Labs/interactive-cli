## iai integrations events list

List an integration's events

### Synopsis

List an integration's events, newest first. Use --json to see each event's runs.

```
iai integrations events list <name> [flags]
```

### Examples

```
  iai integrations events list orders
  iai integrations events list orders --state failed --json
```

### Options

```
      --cursor string   ID of the last event on the previous page
  -h, --help            help for list
      --json            Output raw API response as JSON
      --limit int       Events per page (default 50)
      --state string    Only events in this state
      --yaml            Output raw API response as YAML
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

