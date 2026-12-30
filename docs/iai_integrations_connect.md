## iai integrations connect

Connect an integration to the provider's account

### Synopsis

Give the provider's credentials, or sign in, so the integration can be used. In a
terminal, required credentials you leave out are asked for without showing them.

When the provider signs you in, the command prints the address to open.
Connecting may generate secrets, such as the one a webhook signs with. They are
shown once.

```
iai integrations connect <name> [flags]
```

### Examples

```
  iai integrations connect support-telegram
  iai integrations connect support-telegram --credential-stdin < token.txt
  iai integrations connect helpdesk --credential api_token=@token.txt --credential signing_key=@key.txt
  iai integrations connect team-slack --wait
```

### Options

```
      --credential stringArray   Credential read from a file, as name=@file; repeatable
      --credential-stdin         Read the one credential from stdin, keeping it out of shell history and the process list
  -h, --help                     help for connect
      --json                     Output raw API response as JSON
      --wait                     Wait until you have signed in at the provider
      --yaml                     Output raw API response as YAML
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

