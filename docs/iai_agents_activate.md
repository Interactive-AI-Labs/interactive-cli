## iai agents activate

Activate a deactivated agent in a project

### Synopsis

Activate a deactivated agent, restoring it to its previous configuration.

```
iai agents activate <agent_name> [flags]
```

### Examples

```
  iai agents activate my-agent
```

### Options

```
  -h, --help                  help for activate
  -o, --organization string   Organization name
  -p, --project string        Project name
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
```

### SEE ALSO

* [iai agents](iai_agents.md)	 - Deploy AI agents with policies, routines, and connectors

