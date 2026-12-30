## iai integrations conversations list

List conversations

### Synopsis

List conversations, the most recently active first.

```
iai integrations conversations list [flags]
```

### Examples

```
  iai integrations conversations list --waiting
  iai integrations conversations list --integration support-telegram --limit 20
  iai integrations conversations list --json
```

### Options

```
      --cursor string        ID of the last conversation on the previous page
  -h, --help                 help for list
      --integration string   Only conversations of this integration
      --json                 Output raw API response as JSON
      --limit int            Conversations per page (default 50)
      --waiting              Only conversations people have taken over, the longest wait first
      --yaml                 Output raw API response as YAML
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

* [iai integrations conversations](iai_integrations_conversations.md)	 - Read and answer the conversations an integration carries

