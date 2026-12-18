## iai mcps connections list

List the members connected to a personal mcp

```
iai mcps connections list <mcp_name> [flags]
```

### Examples

```
  iai mcps connections list gmail
  iai mcps connections list gmail --json
```

### Options

```
  -h, --help   help for list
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
  -p, --project string               Project name that owns the mcps
```

### SEE ALSO

* [iai mcps connections](iai_mcps_connections.md)	 - See and revoke members' connections to a personal mcp

