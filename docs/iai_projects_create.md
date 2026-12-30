## iai projects create

Create a project in an organization

### Synopsis

Create a project in an organization. You become its owner. Requires iai login or JWT authentication. API key authentication is not supported.

The new project is not selected: run 'iai projects select <project_name>' to use it in other commands. If it is in another organization, run 'iai organizations select <organization_name>' first.

```
iai projects create <project_name> [flags]
```

### Examples

```
  iai projects create my-project
  iai projects create my-project --organization my-org
```

### Options

```
  -h, --help                  help for create
      --json                  Output as JSON
  -o, --organization string   Organization name to create the project in
      --yaml                  Output as YAML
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

