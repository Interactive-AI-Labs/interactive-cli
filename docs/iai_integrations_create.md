## iai integrations create

Create an integration for an agent

### Synopsis

Create an integration as a draft, without contacting the provider. Pass a credential
flag to connect it in the same command, or run 'iai integrations connect' afterwards.

See 'iai integrations catalog <id>' for an entry's settings and credentials.

```
iai integrations create <name> [flags]
```

### Examples

```
  iai integrations create support-telegram --catalog-id telegram --agent support --credential-stdin < token.txt
  iai integrations create site --catalog-id widget --agent support --set 'allowed_domains=["shop.example"]'
  iai integrations create orders --catalog-id webhook --agent ops --kind automation --routine new-order --runs-per-hour 60
```

### Options

```
      --agent string               Name of the agent to connect
      --catalog-id string          Catalog entry id (see 'iai integrations catalog')
      --credential stringArray     Credential read from a file, as name=@file; repeatable
      --credential-stdin           Read the one credential from stdin, keeping it out of shell history and the process list
  -h, --help                       help for create
      --kind string                What it does with what it receives; needed when the catalog entry offers both (chat|automation)
      --pass-files                 Pass the files customers send on to the agent
      --routine string             ID of the routine each event starts (automation)
      --run-metadata stringArray   Metadata added to every run, as key=value; repeatable (automation)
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

