## iai mcps connections delete

Revoke a member's connection to a personal mcp

### Synopsis

Revoke a member's connection to a personal mcp. Their calls to it fail until
they connect again with 'iai mcps connect'.

```
iai mcps connections delete <mcp_name> <member> [flags]
```

### Examples

```
  iai mcps connections delete gmail ana@example.com
  iai mcps connections delete gmail 312345678901234567 -f
```

### Options

```
  -f, --force   Skip confirmation prompt
  -h, --help    help for delete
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

