## iai projects update

Rename a project

### Synopsis

Rename a project with --name. Requires iai login or JWT authentication. API key authentication is not supported.

If the project is selected, it stays selected under its new name. Update any config file or script that uses the old name.

```
iai projects update <project_name> [flags]
```

### Examples

```
  iai projects update my-project --name new-name
  iai projects update my-project --name new-name --organization my-org
```

### Options

```
  -h, --help                  help for update
      --name string           New project name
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

