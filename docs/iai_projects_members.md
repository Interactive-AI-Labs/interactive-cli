## iai projects members

List a project's members

### Synopsis

List everyone in the project's organization with their user ids, names, emails and roles.

To name a score's annotator, match author_user_id from 'iai scores list --json' to a member's user_id.
A trace's user id can be the customer whose interaction was annotated, so it may not be a member.

PROJECT ROLE is empty for members whose access comes from their org role, and for people
whose only role is in another project (their ORG ROLE is NONE).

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

* [iai projects](iai_projects.md)	 - Create, rename, delete, switch or list projects

