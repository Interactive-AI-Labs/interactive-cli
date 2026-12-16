## iai scores update

Update an annotation

### Synopsis

Change the value or comment of an annotation, whoever wrote it.

Signed in only. Pass --data-type to read --value as that type; without it, a number is the value and anything else a category label.
Omitted --comment and --queue-id keep the stored ones; --comment "" clears the comment.

```
iai scores update <score-id> [flags]
```

### Examples

```
  iai scores update score-abc123 --value 0.8
  iai scores update score-abc123 --value no --data-type BOOLEAN --comment "missed the refund policy"
  iai scores update score-abc123 --value 1 --data-type CATEGORICAL
```

### Options

```
      --comment string        New comment
      --data-type string      How to read --value (NUMERIC|CATEGORICAL|BOOLEAN|CORRECTION)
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

