## iai billing get

Show the plan, credit balance and credit consumption

### Synopsis

Show the plan, the credit balance and the credit consumption of this billing cycle.

Reading requires an organization owner, admin or billing user.
Requires iai login or JWT authentication.

```
iai billing get [flags]
```

### Examples

```
  iai billing get
  iai billing get --json
```

### Options

```
  -h, --help   help for get
      --json   Output raw API response as JSON
      --yaml   Output raw API response as YAML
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

* [iai billing](iai_billing.md)	 - Show an organization's plan and credits

