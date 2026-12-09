## iai alerts rules update

Replace an alert rule with a file

### Synopsis

Replace an alert rule with a file holding every field.

The rule is a YAML or JSON object, as 'iai alerts rules get --yaml' or '--json' prints it,
for example:

  {
    "name": "Database disk at 80%",
    "metric": "databaseDisk",
    "enabled": true,
    "breakdown": "organisation",
    "targets": [],
    "thresholds": [80],
    "window": "",
    "remind": true,
    "recover": true,
    "inApp": {"on": true, "roles": ["Owners", "Admins"], "people": []},
    "email": {"on": false, "roles": [], "addresses": []},
    "channelIds": null
  }

metric is resourceStatus or databaseDisk. breakdown is organisation, project, agent or
database; targets names the projects, agents or databases it watches (empty for all).
channelIds null notifies every channel, including ones added later; [] notifies none.

```
iai alerts rules update <id> [flags]
```

### Examples

```
  iai alerts rules get 3f9c1a2b --json > rule.json
  iai alerts rules update 3f9c1a2b --file rule.json
```

### Options

```
      --file string   Path to the YAML or JSON alert rule; - reads stdin
  -h, --help          help for update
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

* [iai alerts rules](iai_alerts_rules.md)	 - Manage alert rules

