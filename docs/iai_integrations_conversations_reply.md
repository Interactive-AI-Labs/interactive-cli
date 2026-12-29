## iai integrations conversations reply

Send a reply to the customer

### Synopsis

Send a reply to the customer as a person. Some providers have people answer in their
own inbox instead; 'iai integrations catalog <id>' says which.

```
iai integrations conversations reply <conversation_id> [flags]
```

### Examples

```
  iai integrations conversations reply 5f0c1a2e --text "Your refund is on its way."
  iai integrations conversations reply 5f0c1a2e --text-stdin < reply.txt
```

### Options

```
  -h, --help                     help for reply
      --idempotency-key string   Any unique value; sending the same one again does not repeat the reply
      --text string              Reply text
      --text-stdin               Read the reply text from stdin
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

