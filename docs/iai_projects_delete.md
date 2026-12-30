## iai projects delete

Delete a project and everything in it

### Synopsis

Delete a project with its context, files, traces, secrets, API keys and router keys. This cannot be undone. Requires iai login or JWT authentication. API key authentication is not supported.

Delete the project's agents, services, databases, jobs and self-hosted MCP servers first: a project that still has any is not deleted. Remote MCP servers are deleted with the project, along with their stored credentials and members' keys. Asks for confirmation unless -f is given.

```
iai projects delete <project_name> [flags]
```

### Examples

```
  iai projects delete my-project
  iai projects delete my-project --organization my-org -f
```

### Options

```
  -f, --force                 Skip the confirmation prompt
  -h, --help                  help for delete
  -o, --organization string   Organization name that owns the project
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
```

### SEE ALSO

* [iai projects](iai_projects.md)	 - Create, rename, delete, switch or list projects

