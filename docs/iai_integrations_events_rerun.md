## iai integrations events rerun

Run the routine again for the event behind a run

```
iai integrations events rerun <name> <run_id> [flags]
```

### Examples

```
  iai integrations events rerun orders run-42
  iai integrations events rerun orders run-42 --allow-second-run
```

### Options

```
      --allow-second-run   Run it even when an earlier run may have started, which can repeat its effects
  -h, --help               help for rerun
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

