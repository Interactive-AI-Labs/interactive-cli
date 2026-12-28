# Agents guidelines for `interactive-cli`

This repo is a **Go CLI** using **Cobra**. It is a **thin client** for the Interactive AI platform:

- Authenticates the user.
- Collects flags / args / env.
- Calls HTTP APIs.
- Prints results (tables, text, errors).

The platform is the source of truth. The CLI should not implement “agent brains” or complex business logic.

---

## 1. Where things live

- `cmd/`  
  - Cobra commands and CLI wiring only.  
  - Responsibilities:
    - Command usage/flags.
    - Parsing args/env.
    - User-facing messages.
    - Delegating to `internal/`.

- `internal/`  
  - Shared helpers for HTTP, storage, output formatting, config, lookups, etc.  
  - Responsibilities:
    - Build URLs and requests.
    - Handle responses and errors.
    - Render tables / text.
    - Load/store session and config.

**Rule:** Keep `RunE` bodies small. Put real work in `internal/` functions and call them from `cmd/`.

---

## 2. How to work in this repo

1. **Locate existing code**
   - Find the closest command in `cmd/`.
   - Look for reusable helpers in `internal/` and `cmd/` before writing a new
     one, and extend an existing one if needed.
   - Prefer extending existing patterns over new ones.

2. **Plan a small change**
   - One feature or bugfix per change.
   - Avoid broad refactors unless explicitly requested.
   - Preserve public behavior unless the task says otherwise.

3. **Implement**
   - New CLI behavior → new/updated command in `cmd/`.
   - HTTP / formatting / config logic → helpers in `internal/`.
   - Keep functions short and focused; avoid deep abstraction layers.

4. **Validate**
   - Ensure it compiles.
   - Conceptually run:
     - `go test ./...` or at least affected packages.
   - Keep logic simple and predictable.

---

## 3. Coding rules (concise)

### Structure and logic

- **No complex logic in `Run`/`RunE`.**
  - Do argument/flag handling and basic validation there.
  - Call small helpers in `internal/` for the rest.

- **Keep related code together.**
  - HTTP client + types in the same package/file when practical.
  - A command should either call `internal` directly or via a small local helper.

- **Inline single-use helpers within a package.** A helper called once from the
  same package belongs inline unless it is table-tested on its own. This does not
  apply to `internal/` helpers called by a command: those keep `RunE` small.

### Comments and dead code

- **No commented-out code.** Delete unused code; rely on git history.
- **Comments only when needed.**
  - Explain *why*, not *what*; delete comments that restate the code.
  - Document tricky behavior or external API quirks.
  - New or changed comments and docstrings are one line at most.
- Remove unused functions, types, and imports. No `_ = someName` hacks.

### Dependencies and init

- Use versions pinned in `go.mod`.
- Add new dependencies only when the stdlib + existing deps are insufficient.
- Keep `init()` light:
  - No goroutines, network calls, or heavy work at import time.
  - Prefer explicit wiring from commands.

### Environment and config

- Read env/config in a small number of central places (e.g., near `rootCmd` or dedicated helpers).
- Pass configuration explicitly (structs/params) instead of calling `os.Getenv` deep in call chains.
- Use `internal` helpers for session and config files (e.g., cookies, YAML config).

### Error handling and UX

- Commands should use `RunE` and return `error`.
- Wrap errors with context:
  - `fmt.Errorf("failed to <action>: %w", err)`.
- No panics in normal flow.
- Error messages should be direct and helpful (e.g., hint to run `interactiveai login` or `organizations select` when needed).
- When the server returns JSON with a `message` field, surface that string
  directly to the user, unless it reveals platform internals (next rule).
- **Never reveal platform internals to the user.** Help text, errors, and output
  must not name the infrastructure behind the platform (cloud provider, clusters,
  namespaces, internal services, databases, operators). When a server message
  does, replace it with a neutral message that says what failed and what to do.

### Testing and formatting

- Code must compile; add or update tests when behavior changes.
- Assume `go test ./...` should conceptually pass.
- All code must be `gofmt`-style; imports should follow Go conventions.
- **New unit tests are table-driven, pure input/output tables.** No fake HTTP servers: a test that
  asserts against a response we invented proves the client agrees with us, not
  with the platform. Extract the decision (status → error type, payload → rows)
  and table-test that.
- **Known gap: this repo has no platform integration coverage.** `docker-compose`
  here only brings up deployment-operator, so nothing in CI exercises a real
  platform response. Anything that depends on the platform contract has to be
  verified by hand against dev, and the PR should say so.

---

## 4. PR / change expectations

- Scope: one focused change (feature, bugfix, or small refactor).
- Description:
  - Mention commands and packages touched.
  - Summarize behavior changes.
  - Note any new flags, env vars, or config fields.
- Quality:
  - No unused code/imports.
  - Follows existing `cmd/` + `internal/` patterns.
  - Clear, minimal comments where truly necessary.
- Bot reviews: address every bot review comment (fix it or push back), reply to
  it, and resolve its thread.
- Commits: as few as possible, grouped by logical change. Use fixup commits
  while bot review is in flight, and squash them before asking for human review.

---

## 5. CLI verb and flag conventions

### Verbs

Use a consistent, minimal set of verbs across all resource commands:

| Verb | Alias | Purpose |
|------|-------|---------|
| `list` | `ls` | List/search/filter resources. **Never add a `search` verb** — filtering belongs on `list` via flags. |
| `get` | `describe`, `desc` | Retrieve a single resource by ID or name |
| `create` | — | Create a new resource |
| `update` | — | Update an existing resource |
| `delete` | `rm` | Delete a resource |
| `restore` | — | Bring back an earlier version of a resource (`files restore`, `databases restore`, `reports restore`) |
| `query` | — | Read the data a definition passed in a file describes, saving nothing (`reports query`) |
| `schema` | — | Display JSON schema (for agents, routines, policies, etc.) |

Do **not** introduce new verbs (e.g. `search`, `daily`, `inspect`, `show`) unless there is no way to express the functionality through the existing verb set with flags.

### Parent command aliases

Every parent command should have a singular alias:

```go
Use:     "observations",
Aliases: []string{"obs", "observation"},
```

### Flags

**Naming:**
- Hyphen-separated: `--trace-id`, `--user-id`, `--from-timestamp`
- Range filters: `--min-cost`, `--max-cost`, `--min-latency`, `--max-latency`
- Repeatable flags: plural form (`--tags`), use `StringArrayVar`
- Single-value filters: singular form (`--name`, `--model`, `--level`)

**Standard flags present on most commands:**
- `-o, --organization` — Organization name
- `-p, --project` — Project name
- `--json` — Output raw API response as JSON
- `--yaml` — Output raw API response as YAML
- `--columns` — Customize displayed table columns (`StringSliceVar`)

`--json` and `--yaml` are mutually exclusive with `--columns`; render the raw
payload with `output.PrintRawJSON` / `output.PrintRawYAML` and guard table-only
flags with `validateTableOnlyColumns`.

**Command index:** `iai gen-index` prints the index the copilot puts in its
prompt. It lists every command, its args and flags. A note in the index must be
text the help already says: `indexFlag(cmd, name, "max 100")` quotes the flag's
help, `indexCommand(cmd, note)` quotes the command's Long or Short, and
generation fails when the text isn't there. Fix the help first, then quote it.
The exception is `indexJSONShape(group, shape)` for a group's `--json` payload:
`"env"` or `"prompts"`, plus any bare commands (`"env; --summary is bare"`). A
new `--json` group needs one or a `bareJSONGroups` entry, confirmed against a
real `--json` call.

`iai gen-index --kinds` prints each command's kind (read, write or local) for
the copilot's approval gate. A command named by a new word fails generation
until the word is in `indexKinds`.

**Pagination (pick one per command, never both):**
- Page-based: `--page` (default 1), `--limit`
- Cursor-based: `--cursor`, `--limit`

**Timestamps:**
- List filters: `--from-timestamp` and `--to-timestamp` (ISO 8601 / RFC3339)
- Log windows: `--start-time` and `--end-time`, matching `services logs`

### Behavioral flags over new verbs

When a command has multiple modes or granularities, use a flag instead of a new subcommand:

```bash
# Good: flag controls granularity
iai metrics list --daily

# Bad: new verb for each granularity
iai metrics daily
iai metrics monthly
```

```bash
# Good: --trace-id scopes behavior on list
iai observations list --trace-id abc123
iai observations list --type GENERATION

# Bad: separate search command
iai observations search --type GENERATION
```

### Documentation

- Document bottom-up: put option details in the option's help text. Keep command descriptions concise and focused on the operation; do not repeat defaults, limits, units, or option-specific behavior.
- Docs in `docs/` are markdown files named `iai_<resource>_<verb>.md`.
- When adding or renaming commands, update the parent doc's SEE ALSO section and create/rename the command doc accordingly.

---

## 6. Summary for agents

- Treat `interactive-cli` as a **thin, reliable client**:
  - Parse input → call backend → print response.
- Keep command code minimal; move real work to `internal/`.
- Follow the compact rules:
  - No commented-out code or unused imports.
  - Minimal, meaningful comments.
  - Light `init()`, fixed dependencies.
  - Clean error messages, no panics.
- Keep every change small, readable, and consistent with the existing style.