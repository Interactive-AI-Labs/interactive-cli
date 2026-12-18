## iai channels

Manage an organization's Slack, Teams, webhook, in-app and email channels

### Synopsis

Manage an organization's Slack, Teams and webhook channels. Alert rules notify them,
and send posts a message to one. Every organization also has the built-in in-app and
email channels, which only send uses.

Reading requires organization membership; changing, testing or sending to a channel
requires an organization owner or admin.
Requires iai login or JWT authentication.

### Options

```
  -h, --help                  help for channels
  -o, --organization string   Organization name that owns the channels
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
```

### SEE ALSO

* [iai](iai.md)	 - InteractiveAI's CLI
* [iai channels create](iai_channels_create.md)	 - Create a channel
* [iai channels delete](iai_channels_delete.md)	 - Delete a channel
* [iai channels get](iai_channels_get.md)	 - Show a channel
* [iai channels list](iai_channels_list.md)	 - List an organization's channels
* [iai channels send](iai_channels_send.md)	 - Send a message to a channel
* [iai channels test](iai_channels_test.md)	 - Send a test message to a channel
* [iai channels update](iai_channels_update.md)	 - Change a channel

