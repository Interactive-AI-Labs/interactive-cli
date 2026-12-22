## iai mcps update

Update an mcp in a project

### Synopsis

Update an mcp in a specific project.

Only the flags you pass are applied; everything else is left at its current
value.

Lists (--env, --secret) replace the entire current list when provided — pass
every value you want to keep. --env can't set MCP_API_KEY while the mcp has a
credential.

For schedules, passing --schedule-uptime auto-clears any existing downtime,
and --schedule-downtime auto-clears any existing uptime. Pass --schedule-timezone
alongside either to change the timezone.

Replicas and autoscaling are mutually exclusive: passing --replicas disables
autoscaling, and passing any --autoscaling-* flag switches back to autoscaling.
Any replica can get any request, so keep one replica if the server holds
sessions in memory.

Use --clear-env, --clear-secret, --clear-healthcheck, --clear-schedule, or
--clear-stack-id to remove those configurations entirely.

The type (self-hosted/remote) and, for remote mcps, the URL/catalog cannot
change — delete and recreate instead. Self-hosted workload flags can be updated
independently. Self-hosted auth fields can be updated independently; remote
credential changes require --auth-type, and so does adding a credential to a
self-hosted mcp created without one (e.g. --auth-type bearer). Changing the
credential restarts the mcp and every agent attached to it, so a self-hosted
mcp's server reads the new value from MCP_API_KEY.

```
iai mcps update <mcp_name> [flags]
```

### Examples

```
  iai mcps update my-tool --image-tag v2
  iai mcps update my-tool --image-type platform --image-name gdrive --image-tag 1.0.0
  iai mcps update my-tool --memory 1G --cpu 500m
  iai mcps update my-tool --endpoint
  iai mcps update my-tool --endpoint=false
  iai mcps update my-tool --env ENV=dev --env SILENT_MODE=true --secret platform-dev --secret services-dev
  iai mcps update my-tool --clear-env
  iai mcps update my-tool --clear-stack-id
  iai mcps update my-tool --schedule-uptime "Mon-Fri 07:30-20:30" --schedule-timezone Europe/Berlin
  iai mcps update my-tool --clear-schedule
  iai mcps update my-tool --replicas 3 --healthcheck-path /health
  iai mcps update my-tool --autoscaling-min-replicas 1 --autoscaling-max-replicas 3 --autoscaling-cpu-percentage 70
  iai mcps update my-tool --clear-healthcheck
  iai mcps update my-tool --credential-stdin < token.txt
  iai mcps update acme --auth-type bearer --credential "$NEW_TOKEN"
  iai mcps update acme --auth-type custom --credential "$NEW_TOKEN" --auth-header X-Token --auth-header-prefix "Token "
  iai mcps update gh --auth-type oauth --client-id "$NEW_CLIENT_ID" --client-secret-stdin < secret.txt
  iai mcps update acme --description "notes for the team"
```

### Options

```
      --auth-header string                  Header used for custom authentication
      --auth-header-prefix string           Optional credential prefix for custom authentication (e.g. "Token ")
      --auth-type string                    Authentication type, inferred on create; bearer sends Authorization: Bearer, api_key sends X-API-Key (bearer|api_key|custom|none|oauth|client_credentials)
      --autoscaling-cpu-percentage int      CPU percentage threshold for autoscaling; turning autoscaling on needs min, max, and a CPU or memory target (self-hosted)
      --autoscaling-max-replicas int        Maximum number of replicas for autoscaling; turning autoscaling on needs min, max, and a CPU or memory target (self-hosted)
      --autoscaling-memory-percentage int   Memory percentage threshold for autoscaling; turning autoscaling on needs min, max, and a CPU or memory target (self-hosted)
      --autoscaling-min-replicas int        Minimum number of replicas for autoscaling; turning autoscaling on needs min, max, and a CPU or memory target (self-hosted)
      --clear-env                           Remove all environment variables from the mcp (self-hosted)
      --clear-healthcheck                   Remove the healthcheck configuration from the mcp (self-hosted)
      --clear-schedule                      Remove the schedule configuration from the mcp (self-hosted)
      --clear-secret                        Remove all secret references from the mcp (self-hosted)
      --clear-stack-id                      Remove the mcp from its stack (self-hosted)
      --client-id string                    Client ID of an app you registered at the provider; requires --catalog-id (oauth or client_credentials)
      --client-secret string                Client secret of that app; write-only. Rotatable on oauth via update, delete-and-recreate on client_credentials. Prefer --client-secret-stdin
      --client-secret-stdin                 Read the client secret from stdin, keeping it out of shell history and the process list
      --cpu string                          CPU cores or millicores (e.g. 0.5, 1, 2, 500m, 1000m) (self-hosted, default 100m)
      --credential string                   Credential the mcp server requires; a self-hosted mcp's server reads it from MCP_API_KEY
      --credential-stdin                    Read the credential from stdin instead of --credential
      --description string                  Human-readable description of the mcp
      --endpoint                            Expose the mcp publicly at <mcp-name>-<project-hash>.interactive.ai (self-hosted)
      --env stringArray                     Replaces the environment variables (NAME=VALUE); repeat for every entry to keep (self-hosted)
      --healthcheck-initial-delay int       Initial delay in seconds before starting healthchecks (self-hosted)
      --healthcheck-path string             HTTP path for healthcheck endpoint (e.g. /health), called without the mcp's credential; without it, an open port is enough (self-hosted)
  -h, --help                                help for update
      --image-name string                   Container image name; a catalog id for --image-type platform (self-hosted)
      --image-tag string                    Container image tag (self-hosted)
      --image-type string                   Self-hosted image type, internal by default on create; internal is the project's registry, platform is an image from 'iai mcps catalog' (internal|platform)
      --memory string                       Memory in megabytes (M) or gigabytes (G) (e.g. 128M, 512M, 1G, 1.5G) (self-hosted, default 128M)
      --path string                         Endpoint path the mcp's own server exposes (self-hosted, default "/mcp")
      --port int                            Port the mcp's own server listens on (self-hosted, default 3000)
      --replicas int                        Number of replicas (mutually exclusive with autoscaling); keep 1 if the server holds sessions in memory (self-hosted, default 1)
      --schedule-downtime string            When the mcp should be scaled down (mutually exclusive with --schedule-uptime). Format: comma-separated entries of DAY_FROM-DAY_TO HH:MM-HH:MM. Example: 'Sat-Sun 00:00-24:00' (self-hosted)
      --schedule-timezone string            IANA timezone for the schedule (e.g. Europe/Berlin, US/Eastern, UTC); required with --schedule-uptime or --schedule-downtime (self-hosted)
      --schedule-uptime string              When the mcp should be running (mutually exclusive with --schedule-downtime). Format: comma-separated entries of DAY_FROM-DAY_TO HH:MM-HH:MM. Example: 'Mon-Fri 07:30-20:30' (self-hosted)
      --secret stringArray                  Replaces the secret references; repeat for every entry to keep (self-hosted)
      --stack-id string                     Stack ID to assign the mcp to (self-hosted)
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
  -o, --organization string          Organization name that owns the project
  -p, --project string               Project name that owns the mcps
```

### SEE ALSO

* [iai mcps](iai_mcps.md)	 - Deploy and manage MCP servers

