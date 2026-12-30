## iai usage get

Show the cost of a billing cycle or another period

### Synopsis

Show the total cost of a period: the platform fee, the seats and the usage, with the usage split into tokens and infrastructure.

Reading requires an organization owner, admin or billing user.
Requires iai login or JWT authentication.

```
iai usage get [flags]
```

### Examples

```
  iai usage get
  iai usage get --start-date 2026-11-01 --end-date 2026-11-30
  iai usage get --json
```

### Options

```
      --end-date string     Last day of the period (YYYY-MM-DD, default: the current billing cycle); requires --start-date
  -h, --help                help for get
      --json                Output raw API response as JSON
      --start-date string   First day of the period (YYYY-MM-DD, default: the current billing cycle); requires --end-date
      --yaml                Output raw API response as YAML
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
  -o, --organization string          Organization name
```

### SEE ALSO

* [iai usage](iai_usage.md)	 - Show an organization's cost for a billing cycle

