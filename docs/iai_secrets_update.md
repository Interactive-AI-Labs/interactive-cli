## iai secrets update

Update keys in a secret

### Synopsis

Update one or more keys in an existing secret.

By default, only the specified keys are updated (merge/upsert). Existing keys
not included in the update are preserved.

With --replace, ALL secret data is replaced. Any keys not included in the new
data will be permanently deleted.

With --remove, the specified keys are deleted from the secret. Cannot be
combined with --data, --from-env-file, --replace, or --expires-at.

Secret data can be provided via:
  --data KEY=VALUE         (can be repeated)
  --from-env-file FILE     (KEY=VALUE pairs, one per line)

When both are provided, --data values take precedence.

Keys starting with IAI_MCP_ are reserved.

```
iai secrets update <secret_name> [flags]
```

### Examples

```
  # Update a single key (other keys preserved)
  iai secrets update my-secret -d API_KEY=new-value

  # Update multiple keys (other keys preserved)
  iai secrets update my-secret -d API_KEY=val1 -d DB_PASS=val2

  # Set or change when a key expires, keeping its value
  iai secrets update my-secret --expires-at API_KEY=2027-01-31T00:00:00Z

  # Remove a key's expiry
  iai secrets update my-secret --expires-at API_KEY=

  # Replace all keys (keys not provided will be deleted)
  iai secrets update my-secret -d API_KEY=val1 --replace

  # Remove specific keys from a secret
  iai secrets update my-secret --remove API_KEY

  # Remove multiple keys
  iai secrets update my-secret --remove KEY1 --remove KEY2
```

### Options

```
  -d, --data stringArray         Secret data in KEY=VALUE form (repeatable)
      --expires-at stringArray   When a key expires, in KEY=TIME form (repeatable); TIME is RFC 3339 or YYYY-MM-DD (midnight UTC), empty removes it. A key without a value keeps its stored value, read just before the write, so a change made in between is overwritten (merge only); with --replace every --expires-at key must be in the data; keys left out keep their stored expiry
      --from-env-file string     Path to env file with KEY=VALUE pairs (one per line)
  -h, --help                     help for update
  -o, --organization string      Organization name that owns the project
  -p, --project string           Project name that owns the secrets
      --remove stringArray       Key name to remove from the secret (repeatable)
      --replace                  Replace all secret data (keys not provided will be deleted)
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
```

### SEE ALSO

* [iai secrets](iai_secrets.md)	 - Encrypted key-value pairs for services, agents, jobs, and MCPs

