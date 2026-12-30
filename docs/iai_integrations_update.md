## iai integrations update

Update an integration

### Synopsis

Update an integration. Only the flags you pass are applied; settings you leave out
keep their values. The kind and the catalog entry cannot change.

```
iai integrations update <name> [flags]
```

### Examples

```
  iai integrations update site --set 'greeting=Hello!'
  iai integrations update orders --routine new-order-v2 --runs-per-hour 120
  iai integrations update orders --clear-runs-per-hour
```

### Options

```
      --agent string               Name of the agent to connect; only while it is a draft
      --clear-run-metadata         Remove all run metadata
      --clear-runs-per-hour        Go back to the default limit
  -h, --help                       help for update
      --pass-files                 Pass the files customers send on to the agent
      --routine string             ID of the routine each event starts (automation)
      --run-metadata stringArray   Replaces the metadata added to every run (key=value); repeat for every entry to keep (automation)
      --runs-per-hour int          Most runs started in an hour (automation)
      --set stringArray            Setting as key=value, repeatable; lists and objects as JSON. Applied on top of --settings-file
      --settings-file string       Path to a JSON or YAML file with the settings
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

* [iai integrations](iai_integrations.md)	 - Connect agents to outside channels and tools

