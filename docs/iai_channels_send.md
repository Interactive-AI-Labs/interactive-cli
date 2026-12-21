## iai channels send

Send a message to a channel

```
iai channels send <id> [flags]
```

### Examples

```
  iai channels send 7d2e4b10 --title "Deploy done" --message "v1.2.3 is live"
  iai channels send in-app --title "Deploy done" --message "v1.2.3 is live" --to Members
  iai channels send email --title "Deploy done" --message "v1.2.3 is live" --to ana@example.com
  iai channels send in-app --title "Build ready" --message "Review it" --to me
```

### Options

```
  -h, --help             help for send
      --message string   Message text (required)
      --title string     Message title (required)
      --to stringArray   In-app and email only: a role (Owners, Admins, Members, "Everyone with access"), a member email, or "me" (the signed-in user); repeat for more. Default: Owners and Admins
```

### Options inherited from parent commands

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
  -o, --organization string          Organization name that owns the channels
```

### SEE ALSO

* [iai channels](iai_channels.md)	 - Manage an organization's Slack, Teams, webhook, in-app and email channels

