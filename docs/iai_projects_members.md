## iai projects members

List a project's members

### Synopsis

List the members of a project with their user ids, names, emails and roles. The user ids are the ones on scores and traces.

```
iai projects members [flags]
```

### Examples

```
  iai projects members
  iai projects members -o my-org -p my-project
  iai projects members --json
```

### Options

```
  -h, --help                  help for members
      --json                  Output as JSON
  -o, --organization string   Organization name that owns the project
  -p, --project string        Project name to list members of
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

* [iai projects](iai_projects.md)	 - Switch or list projects

