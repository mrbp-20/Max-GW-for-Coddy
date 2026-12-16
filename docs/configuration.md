# Configuration

Everything about the channel is set in two places:

- **`config.yaml`** — where the package comes from (`extensions.packages`) and who is allowed what
  (`extensions.channels`); the Coddy home is `~/.coddy` by default, another one is chosen with
  `-home <dir>` or `CODDY_HOME`.
- **the token** — in `<CODDY_HOME>/.env` as `MAX_BOT_TOKEN=…` (not in `config.yaml`).
- **the package's own `manifest.json`** — reply texts, limits, declared features. They travel inside
  `max.zip`; to change a text, edit `max/manifest.json` and run `build.sh` again.

## Connecting the package

```yaml
extensions:
  packages:
    - path: packages/max.zip          # relative to config.yaml, or absolute
    - path: /opt/coddy-packets/max.zip
```

| Key | Type | Meaning |
|---|---|---|
| `path` | string | Path to the ZIP: relative to the directory of `config.yaml` or absolute |
| `enabled` | boolean | omitted = `true`; set `enabled: false` to install the package disabled |

Packages are approved by digest. Replacing the file at the same path with different bytes does not
replace an installed package — the startup warns about a different digest and keeps the old one;
remove the catalog entry (`<CODDY_HOME>/extensions/max-messenger.json`, or Settings → Extensions)
first. A package list change is read at startup.

The settings page **Settings → Extensions** shows the same list beside the installed catalog.

## Channel policy

The channel's key is **`max-messenger/main`** (extension id / channel id).

```yaml
extensions:
  channels:
    max-messenger/main:
      admins: ["123456789"]
      default_access: deny
      require_workspace: false
      resume_all: ["123456789"]
      chats:
        "-1000000000001":
          access: admins
          users: ["123456789", "987654321"]
          workspace: /srv/data
          resume_all: ["123456789"]
          presentation:
            steps: false
            cards: false
            narrative: false
            reasoning: false
```

| Key | Type | Meaning |
|---|---|---|
| `admins` | list of strings | Numeric MAX user ids of the bot's administrators. Admin-only commands (`/clear`, `/resume`, `/history`, `/model`, `/mcp`), mode changes and permission cards are theirs. |
| `default_access` | `allow` \| `deny` \| `admins` | Fallback for a conversation without a matching entry. Empty means `allow`. |
| `require_workspace` | boolean | When true, a group must resolve a workspace directory (see below); a group without one is refused. |
| `resume_all` | list of admin ids | Administrators who may list and switch to **any** session of the server; each id must already be in `admins`. |
| `chats` | map: chat id → policy | Per-group overrides (see the table below). The chat id is negative and written as a quoted string. |

### How `access` is decided

**Direct chat.** With `default_access` `deny` or `admins`, a non-admin is refused; with `allow` or
empty, anyone can write to the bot.

**Group.** The `access` of `chats[<chat id>]` wins; without an entry the `default_access` applies:

| `access` | Who is let in |
|---|---|
| `deny` | nobody; the group gets `chat_denied_text` |
| `admins` | only `admins` plus the ids in that group's `users` |
| `allow` (or empty) | everyone — unless the group's `users` list is not empty, then only `admins` plus that list |

Non-administrators are admitted to read files inside the workspace and to ask; a tool that needs a
permission prompt is not confirmed for them (`NonAdminTurn`).

### Per-group keys (`chats.<chat id>`)

| Key | Type | Meaning |
|---|---|---|
| `access` | `allow` \| `deny` \| `admins` | Who may write in this group (above) |
| `users` | list of strings | User ids allowed beside the administrators |
| `workspace` | string | **Absolute** path of the group's working directory; must exist. A group's sessions are created with it, and a resumed session whose directory differs is refused with both paths named |
| `resume_all` | list of strings | Admin ids of this group who may switch to any server session |
| `presentation` | object | What the group is shown (below) |

### `presentation` — what a chat is shown

The technical capabilities stay as declared by the extension; `presentation` only narrows what a
chat sees. Absent fields keep the current behaviour.

| Key | Meaning |
|---|---|
| `steps` | Tool step cards (in a group `false` keeps commands and output out of the chat) |
| `cards` | Permission cards and structured question cards |
| `narrative` | Intermediate assistant text, streamed between tool calls |
| `reasoning` | Model reasoning chunks |

A group usually gets `steps: false` and `cards: false`. Even then the group is not left without a
word: the first failed tool in a turn produces one plain line (`tool_failure_text`), and a permission
request sent to the administrators for approval is announced with `approval_requested_text`.

## The command set

The bot publishes its command menu to MAX at start (`PATCH /me/commands`, 11 commands) — the menu the
MAX client shows on `/`:

`/start` · `/help` · `/model` · `/stop` · `/agent` · `/plan` · `/ask` · `/context` · `/goal` ·
`/resume` · `/clear`

| Command | Who | What it does |
|---|---|---|
| `/help`, `/start` | everyone | answered by the host without calling the model |
| `/context` | everyone | session title, model, context window and token usage |
| `/goal <text>` | everyone | starts a turn with a goal (empty `/goal` asks for the text) |
| `/stop` | everyone | stops the running turn |
| `/model [id]` | admins | shows models as buttons, switches the session model |
| `/resume [id or part of title]` | admins | lists sessions as buttons and switches the chat to one |
| `/history <session id> [page]` | admins | transcript pages, newest first, 15 lines a page |
| `/clear` | admins | starts a new session, the old one stays on disk |
| `/mcp <name> on\|off` | admins | switches an MCP server |
| `/agent`, `/plan`, `/ask` | admins | switches the session permission mode |

A command a person may not run simply answers that it is for the administrators.

## Texts, limits and features (manifest)

All reply texts live in `settings` of `max/manifest.json` and are in Russian by default. A blank
value falls back to the host's English text. The main keys:

| Keys | Used for |
|---|---|
| `help_text`, `start_text` | `/help` and `/start` |
| `context_*` | `/context` rows and heading (`context_header_template` with `{title}`) |
| `resume_*` | `/resume` list, labels and refusal messages |
| `model_*` | `/model` list and switch confirmation |
| `history_*` | `/history` usage and pages |
| `clear_text`, `clear_busy_text`, `stop_text`, `stop_idle_text` | `/clear` and `/stop` replies |
| `tool_failure_text`, `approval_requested_text` | the group notice about a failed tool and about a permission sent to admins |
| `command_error_text`, `message_error_text` | a failed command or message |
| `admin_required_text`, `chat_denied_text`, `user_denied_text`, `group_user_denied_text` | refusals by policy |
| `file_error_template` | a file that was not delivered (`{name}`, `{error}`) |

The manifest also declares the technical envelope:

```json
"limits": {
  "text_units": 4000,
  "document_bytes": 134217728,
  "video_bytes": 262144000,
  "audio_bytes": 268435456,
  "writes_per_second": 2,
  "requests_per_second": 30
},
"retry": { "text_ms": [2000, 4000, 8000], "media_ms": [3000, 6000, 9000] }
```

and the capabilities: `files`, `edit`, `typing`, `cards`, `steps`, `commands`, `stream`, `measure`
(`reasoning` is off: MAX shows its thoughts English and raw).

## Permission modes

How often the agent asks before doing something is a Coddy setting, not this channel's: it lives in
`<CODDY_HOME>/permission-mode.json`:

```json
{"permissionMode": "ask"}
```

`ask` — every request becomes a card; `accept_edits` — edits allowed, commands still asked;
`bypass` — nothing asked. In a group a card goes to the administrators in private, and the group
gets `approval_requested_text`; with `presentation.cards: false` the request still reaches the
administrators' private chats.

## A complete minimal config

```yaml
# <CODDY_HOME>/config.yaml
http:
  listen: "127.0.0.1:12345"

extensions:
  packages:
    - path: packages/max.zip
  channels:
    max-messenger/main:
      admins: ["123456789"]
      default_access: deny
      chats:
        "-1000000000001":
          access: admins
          workspace: /srv/data
          presentation:
            steps: false
            cards: false
```

`.env`:

```
MAX_BOT_TOKEN=<token>
```
