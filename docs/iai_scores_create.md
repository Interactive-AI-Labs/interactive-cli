## iai scores create

Create a score

### Synopsis

Create a score on a trace, an observation (with its trace) or a session.

Signed in, the score is an annotation by you: --config-id is required and the data type comes from the config.
With an API key, it is an API score.

```
iai scores create [flags]
```

### Examples

```
  iai scores create --name accuracy --value 0.95 --trace-id trace-abc123
  iai scores create --name relevance --value 1 --data-type NUMERIC --trace-id trace-abc123 --observation-id obs-xyz789 --comment "looks good"
  iai scores create --name sentiment --value positive --data-type CATEGORICAL --session-id sess-456 --json
  iai scores create --name correct --value true --config-id config-123 --trace-id trace-abc123
```

### Options

```
      --comment string          Score comment
      --config-id string        Related config ID
      --data-type string        Score data type (NUMERIC|CATEGORICAL|BOOLEAN|CORRECTION|TEXT) (default "NUMERIC")
      --environment string      Target environment
  -h, --help                    help for create
      --id string               Explicit score ID
      --json                    Output raw API response as JSON
      --metadata-json string    Metadata as JSON object
      --name string             Score name
      --observation-id string   Target observation ID
  -o, --organization string     Organization name that owns the project
  -p, --project string          Project name
      --queue-id string         Related queue ID
      --session-id string       Target session ID
      --trace-id string         Target trace ID
      --value string            Score value
      --yaml                    Output raw API response as YAML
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

