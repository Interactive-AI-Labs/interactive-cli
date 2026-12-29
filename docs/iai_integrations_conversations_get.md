## iai integrations conversations get

Show a conversation with its messages

```
iai integrations conversations get <conversation_id> [flags]
```

### Examples

```
  iai integrations conversations get 5f0c1a2e
  iai integrations conversations get 5f0c1a2e --json
```

### Options

```
  -h, --help   help for get
      --json   Output raw API response as JSON
      --yaml   Output raw API response as YAML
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

