## iai

InteractiveAI's CLI

### Synopsis

InteractiveAI's CLI to interact with its platform.

Use the subcommands below to manage your organizations, projects, agents, services, secrets, prompts, routines, policies, variables, glossaries, macros, and other components.

## Install

The CLI is distributed through Go's package manager, so it must first be installed. Click on [this](https://go.dev/doc/install) link and follow the instructions to do so.

To validate the installation run:

```bash
go version
```

Once Go is installed, ensure Go binaries are in your PATH:

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

Add this line to your shell profile (~/.bashrc, ~/.zshrc, etc.) to make it permanent.

Now install InteractiveAI's CLI with the following command:

```bash
go install github.com/Interactive-AI-Labs/interactive-cli/cmd/iai@latest
```

Verify the installation by running:

```bash
iai --help
```

---


## Structured output

Many commands support `--json` and `--yaml` for automation. Human-readable table/detail output is the default.

For API-backed commands such as `traces`, `observations`, `datasets`, `queues`, `scores`, and `sessions`, structured output preserves the API envelope:

```json
{
  "success": true,
  "data": {
    "traces": []
  }
}
```

Use the resource under `data` as the stable payload, for example:

```bash
iai traces list --json | jq '.data.traces[]'
iai traces get <trace-id> --yaml
```

Prompt resources (`prompts`, `routines`, `policies`, `variables`, `glossaries`, `macros`, `skills`) expose structured output on `list` and `describe/get`. List output is wrapped as:

```json
{
  "prompts": [],
  "totalCount": 0
}
```


### Options

```
      --api-key string               API key for authentication
      --cfg-file string              Path to YAML config file with organization, project, and optional service definitions
      --deployment-hostname string   Hostname for the deployment API (default "https://deployment.interactive.ai")
  -h, --help                         help for iai
      --hostname string              Hostname for the API (default "https://app.interactive.ai")
```

### SEE ALSO

* [iai agents](iai_agents.md)	 - Deploy AI agents with policies, routines, and connectors
* [iai alerts](iai_alerts.md)	 - Manage an organization's alert rules
* [iai api-keys](iai_api-keys.md)	 - Project API keys
* [iai billing](iai_billing.md)	 - Show an organization's plan and credits
* [iai channels](iai_channels.md)	 - Manage an organization's Slack, Teams, webhook, in-app and email channels
* [iai collections](iai_collections.md)	 - Knowledge bases (searchable tables of chunks) inside a pgvector database
* [iai comments](iai_comments.md)	 - Annotate traces, observations, and sessions
* [iai completion](iai_completion.md)	 - Generate the autocompletion script for the specified shell
* [iai databases](iai_databases.md)	 - PostgreSQL instances with extension support, including pgvector
* [iai dataset-items](iai_dataset-items.md)	 - Manage items in evaluation datasets
* [iai dataset-runs](iai_dataset-runs.md)	 - Run evaluations against datasets (experiments)
* [iai datasets](iai_datasets.md)	 - Create, list and delete evaluation datasets
* [iai files](iai_files.md)	 - Manage documents stored in a project
* [iai glossaries](iai_glossaries.md)	 - Domain vocabularies for consistent term interpretation
* [iai images](iai_images.md)	 - Manage container images
* [iai jobs](iai_jobs.md)	 - Manage saved jobs and executions
* [iai login](iai_login.md)	 - Authenticate with InteractiveAI
* [iai logout](iai_logout.md)	 - Clear local session
* [iai macros](iai_macros.md)	 - Pre-approved response templates used in routines
* [iai mcps](iai_mcps.md)	 - Deploy and manage MCP servers
* [iai metrics](iai_metrics.md)	 - Query aggregated observability metrics
* [iai observations](iai_observations.md)	 - Inspect spans within traces
* [iai organizations](iai_organizations.md)	 - Switch or list organizations
* [iai policies](iai_policies.md)	 - Single-step behavioral rules for agents
* [iai projects](iai_projects.md)	 - Create, rename, delete, switch or list projects
* [iai prompts](iai_prompts.md)	 - Versioned prompts for agents, evaluators, and guardrails
* [iai queue-items](iai_queue-items.md)	 - Manage items in annotation queues
* [iai queues](iai_queues.md)	 - Annotation queues for human review workflows
* [iai replicas](iai_replicas.md)	 - Inspect service or MCP replicas
* [iai reports](iai_reports.md)	 - Build and change project reports
* [iai router](iai_router.md)	 - Inspect the inference router, keys, and models
* [iai routines](iai_routines.md)	 - Multi-step behavioral processes for agents
* [iai run-items](iai_run-items.md)	 - Inspect results of evaluation runs
* [iai score-configs](iai_score-configs.md)	 - Define scoring schemas for evaluation
* [iai scores](iai_scores.md)	 - Read and write evaluation scores
* [iai secrets](iai_secrets.md)	 - Encrypted key-value pairs for services, agents, jobs, and MCPs
* [iai services](iai_services.md)	 - Deploy and manage HTTP services
* [iai sessions](iai_sessions.md)	 - Browse trace-derived conversation sessions
* [iai skills](iai_skills.md)	 - Manage Interactive Copilot skills
* [iai stacks](iai_stacks.md)	 - Declarative resource sync from config files
* [iai traces](iai_traces.md)	 - Browse agent decision traces with full attribution
* [iai update](iai_update.md)	 - Update iai to the latest version
* [iai usage](iai_usage.md)	 - Show an organization's cost for a billing cycle
* [iai variables](iai_variables.md)	 - Contextual attributes referenced in policies and routines

