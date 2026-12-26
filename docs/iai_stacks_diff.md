## iai stacks diff

Show differences between local config and live stack

### Synopsis

Compare a local stack configuration file against the live state of a
stack and show creates, updates, deletes, and field-level changes.

Use --file or --cfg-file for the local configuration. --stack-id overrides
the stack ID in that file.

Existing resources are validated as replacements; rejected replacements
fail the diff. Agent plans depending on changing MCPs are deferred until
those changes are applied. Supplied remote MCP credentials count as updates
but are never displayed. Integrations are compared only when the file has an
integrations key.

Use --json for machine-readable output in CI pipelines.

```
iai stacks diff [flags]
```

### Examples

```
  iai stacks diff --file stack.yaml --stack-id my-stack
  iai stacks diff --file stack.yaml --stack-id my-stack --json
  iai stacks diff --file stack.yaml --stack-id my-stack -o my-org -p my-project
```

### Options

```
  -f, --file string           Path to local stack configuration file
  -h, --help                  help for diff
      --json                  Output diff as JSON; agents.deferred maps unplanned agents to their changing mcp dependencies
  -o, --organization string   Organization name
  -p, --project string        Project name
      --stack-id string       Stack ID to compare against live
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
```

### SEE ALSO

* [iai stacks](iai_stacks.md)	 - Declarative resource sync from config files

