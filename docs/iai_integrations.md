## iai integrations

Connect agents to outside channels and tools

### Synopsis

Manage a project's integrations. An integration joins an outside channel or tool,
such as Telegram, Slack or a website chat, to one agent.

Create one, connect it to the provider's account, then turn it on with
'iai integrations activate'. A chat integration carries conversations; an automation
integration starts a routine for each event it receives.

An mcp is different: it is a tool the agent calls. See 'iai mcps'.

### Options

```
  -h, --help                  help for integrations
  -o, --organization string   Organization name that owns the project
  -p, --project string        Project name that owns the integrations
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
```

### SEE ALSO

* [iai](iai.md)	 - InteractiveAI's CLI
* [iai integrations activate](iai_integrations_activate.md)	 - Turn an integration on
* [iai integrations catalog](iai_integrations_catalog.md)	 - Browse the channels and tools an agent can be connected to
* [iai integrations connect](iai_integrations_connect.md)	 - Connect an integration to the provider's account
* [iai integrations conversations](iai_integrations_conversations.md)	 - Read and answer the conversations an integration carries
* [iai integrations create](iai_integrations_create.md)	 - Create an integration for an agent
* [iai integrations deactivate](iai_integrations_deactivate.md)	 - Turn an integration off
* [iai integrations delete](iai_integrations_delete.md)	 - Delete an integration
* [iai integrations events](iai_integrations_events.md)	 - See and retry the events an automation integration received
* [iai integrations get](iai_integrations_get.md)	 - Show an integration
* [iai integrations list](iai_integrations_list.md)	 - List integrations in a project
* [iai integrations update](iai_integrations_update.md)	 - Update an integration
* [iai integrations verify](iai_integrations_verify.md)	 - Check an integration's connection to its provider and its agent

