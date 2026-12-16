## iai scores update

Update an annotation

### Synopsis

Change the value or comment of an annotation, whoever wrote it.

Signed in only. --value is a number for NUMERIC, a category label for CATEGORICAL, True or False for BOOLEAN.

```
iai scores update <score-id> [flags]
```

### Examples

```
  iai scores update score-abc123 --value 0.8
  iai scores update score-abc123 --value False --comment "missed the refund policy"
```

### Options

```
      --comment string        New comment
  -h, --help                  help for update
      --json                  Output raw API response as JSON
  -o, --organization string   Organization name that owns the project
  -p, --project string        Project name
      --queue-id string       Queue the edit comes from
      --value string          New score value
      --yaml                  Output raw API response as YAML
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
```

### SEE ALSO

* [iai scores](iai_scores.md)	 - Read and write evaluation scores

