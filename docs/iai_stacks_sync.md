## iai stacks sync

Sync services, agents, databases, mcps, jobs, and integrations from a stack config file

### Synopsis

Sync services, agents, databases, mcps, jobs, and integrations in a project from a stack
configuration file.

Services, agents, databases, mcps, jobs, and integrations are created and updated to match
the config file. Resources the config file no longer mentions are NOT deleted by
default: a config that omits a resource looks identical to a stale one, so
the sync refuses each deletion, reports it on stderr, and continues with the
creates and updates. Pass --allow-delete with the resource types you intend
to decommission (services, agents, databases, mcps, jobs,
integrations, or all) to delete them;
within each resource type, deletes run after that type's creates and updates.

Resource types sync in order: services, databases, mcps, then agents once
the self-hosted mcps are ready, jobs, and finally integrations. Remote mcps are registered
on the platform.

The sync stops if it would break agents attached to a self-hosted mcp:
  - changing its path, headers or auth settings (other than the credential)
    while any agent is attached
  - changing its port while an agent reaches it on the private endpoint
  - turning off its public endpoint while an agent uses it
Detach the mcp from those agents with
'iai agents update <agent> --detach-mcp <mcp_name>', then sync again. The sync
attaches it again to agents whose config file entry lists it; for the others, run
'iai agents update <agent> --mcp <mcp_name>'.

Updates replace the whole live spec of each resource. For every service, agent,
mcp, or job that changes, the live revision being replaced is printed to stderr
so a sync from a stale config file is visible. Changing or deleting a job
requires all its runs to finish.

Script jobs reference their files with scriptFile and pyprojectFile, resolved
relative to the config file.

An integration belongs to the stack of its agent, which must be in the same file.
Its credentials never go in the file: the sync creates it, names the
'iai integrations connect' commands still to run, and turns on those already
connected that say active: true. Settings the file leaves out keep their live
values; 'iai integrations update' restores a default. A file without an integrations
key leaves live integrations alone; one with it treats those it omits like any other
resource.

Use --dry-run to preview changes without applying anything.

The organization and project are read from the config file, flags, or resolved via 'iai organizations select' / 'iai projects select'.

```
iai stacks sync [flags]
```

### Examples

```
  iai stacks sync --file stack.yaml
  iai stacks sync --file stack.yaml --project my-project --organization my-org
  iai stacks sync --file stack.yaml --dry-run
  iai stacks sync --file stack.yaml --wait-timeout 10m
  iai stacks sync --file stack.yaml --allow-delete services,agents
```

### Example config file

```yaml
organization: my-org
project: my-project
stack-id: my-stack-v1

services:
  my-service:
    servicePort: 8080
    image:
      type: external
      repository: kennethreitz
      name: httpbin
      tag: latest
    resources:
      memory: "512M"
      cpu: "1"
    env:
      - name: DATABASE_URL
        value: "postgres://db:5432/mydb"
      - name: LOG_LEVEL
        value: "info"
    secretRefs:
      - secretName: my-secret
    endpoint: true
    replicas: 2
    healthcheck:
      path: /health
      initialDelaySeconds: 10
    schedule:
      uptime: "Mon-Fri 07:30-20:30"
      timezone: "Europe/Berlin"
```

> **Note:** `image.type` is `internal` (the project's registry) or `external` (`repository` required) for services and jobs; self-hosted mcps also accept `platform`, a self-hosted image from `iai mcps catalog` with no `repository`.

> **Note:** `replicas` and `autoscaling` are mutually exclusive for services and self-hosted mcps. A self-hosted mcp with neither runs one replica; keep it at one if the server holds sessions in memory. To use autoscaling instead:

```yaml
    autoscaling:
      minReplicas: 2
      maxReplicas: 10
      cpuPercentage: 80
      memoryPercentage: 85
```

> **Note:** a remote mcp takes exactly one of `catalogId` or `endpointUrl`, an `auth.type` of none, bearer, api_key or custom, and none of the self-hosted keys; a catalog entry supplies its own endpoint and auth headers. Create oauth and client_credentials mcps with `iai mcps create`; a stack never manages them.

```yaml
mcps:
  tools:
    type: self-hosted
    port: 8080
    image:
      type: internal
      name: my-mcp
      tag: v1
    resources:
      memory: "128M"
      cpu: "250m"
    auth:
      type: none
    replicas: 2
    healthcheck:
      path: /health
    schedule:
      downtime: "Sat-Sun 00:00-24:00"
      timezone: "Europe/Berlin"
  docs:
    type: remote
    catalogId: awsknowledge
    auth:
      type: none
```

> **Note:** an integration names an agent of the same file and never holds credentials; run `iai integrations connect` for each new one. `kind`, `settings`, `routineId`, `runMetadata`, `runsPerHour`, `passFiles` and `active` are optional. Without the `integrations` key a sync leaves live integrations alone; `integrations: {}` treats every one of the stack's as omitted.

```yaml
integrations:
  support-telegram:
    agent: support
    catalogId: telegram
    settings:
      allowed_chats: [-1001234567890]
    active: true
  orders:
    agent: ops
    catalogId: webhook
    kind: automation
    routineId: new-order
    runMetadata:
      env: dev
    runsPerHour: 60
    active: false
```

### Options

```
      --allow-delete strings    Resource types the sync may delete when the config omits them (services, agents, databases, mcps, jobs, integrations, or all); deletions are refused otherwise
      --dry-run                 Preview creates, updates, deletes, and refused deletions without applying; agent validation and update decisions are deferred when referenced mcps are changing
  -f, --file string             Path to stack configuration file
  -h, --help                    help for sync
      --no-wait                 Skip checking every self-hosted mcp is ready; this check also runs for unchanged mcps and stacks without agents
  -o, --organization string     Organization name that owns the project
  -p, --project string          Project name to sync resources in
      --wait-timeout duration   How long to wait for every self-hosted mcp in the config to be ready (tools verified), even without agents; a timeout stops the remaining sync phases (default 5m0s)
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

