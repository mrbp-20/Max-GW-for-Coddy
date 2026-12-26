# Configuration

Three places decide how the channel behaves:

- **`config.yaml`** — where the package comes from (`extensions.packages`) and who may do what
  (`extensions.channels`). Coddy's home directory is `~/.coddy` by default; another one is set with
  `-home <dir>` or the `CODDY_HOME` variable.
- **the token** — in `<CODDY_HOME>/.env` as `MAX_BOT_TOKEN=…` (not in `config.yaml`).
- **the package's `manifest.json`** — reply texts, limits, declared features. It travels inside
  `max.zip`: to change a text, edit `max/manifest.json` and run `build.sh` again.

## Connecting the package

```yaml
extensions:
  packages:
    - path: packages/max.zip          # relative to config.yaml, or an absolute path
    - path: /opt/coddy-packets/max.zip
```

| Key | Type | Meaning |
|---|---|---|
| `path` | string | Path to the ZIP: relative to the `config.yaml` directory or absolute |
| `enabled` | boolean | Omitted means `true`; `enabled: false` installs the package switched off |

Packages are approved by digest. Swapping the file at the same path for different bytes will not work:
at start Coddy warns about the other digest and keeps the old package. To install a new one, remove the
catalog entry first — **Settings → Extensions** or the file
`<CODDY_HOME>/extensions/max-messenger.json`. The package list is read at start.

The **Settings → Extensions** page shows the same list next to the installed catalog.

## Channel policy

The channel key is **`max-messenger/main`** (the extension id and the channel id).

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
| `admins` | list of strings | Numeric MAX user ids — the bot's administrators. They own the admin-only commands (`/clear`, `/resume`, `/history`, `/model`, `/mcp`), mode changes and permission cards |
| `default_access` | `allow` \| `deny` \| `admins` | Access by default for a conversation with no entry. Empty means `allow` |
| `require_workspace` | boolean | With `true` a group must have a working directory (see below); a group without one is refused |
| `resume_all` | list of ids from `admins` | Administrators who may view and switch to **any** session of the server; each id must already be in `admins` |
| `chats` | map: chat id → policy | Rules of its own for a group (table below). A chat id is negative and written as a quoted string |

### How access is decided

**A direct chat.** With `default_access` `deny` or `admins` a non-admin is refused; with `allow` or
empty anyone may write to the bot.

**A group.** The `access` from `chats[<chat id>]` wins; without an entry `default_access` applies:

| `access` | Who gets in |
|---|---|
| `deny` | nobody; the group gets `chat_denied_text` |
| `admins` | only `admins` plus the ids from this group's `users` |
| `allow` (or empty) | everyone — unless the group's `users` names specific people, then only `admins` and that list |

A non-administrator may read files inside the working directory and ask questions; a tool that needs
confirmation is not confirmed for them (`NonAdminTurn`).

### Group keys (`chats.<chat id>`)

| Key | Type | Meaning |
|---|---|---|
| `access` | `allow` \| `deny` \| `admins` | Who may write in this group (above) |
| `users` | list of strings | User ids admitted beside the administrators |
| `workspace` | string | An **absolute** path of the group's working directory; it must exist. The group's sessions are created with it, and resuming a session with another directory is refused with both paths named |
| `resume_all` | list of strings | Ids of this group's admins who may switch to any session of the server |
| `presentation` | object | What the group is shown (below) |

### `presentation` — what the chat is shown

The features stay declared by the extension; `presentation` only narrows what a chat sees. Omitted
fields keep the current behaviour.

| Key | Meaning |
|---|---|
| `steps` | Tool step cards (in a group `false` keeps commands and output out of the chat) |
| `cards` | Permission cards and questions |
| `narrative` | Intermediate assistant text between tool calls |
| `reasoning` | Pieces of the model's reasoning |

A group is usually given `steps: false` and `cards: false`. It is not left silent, though: the first
tool failure of a turn gives one plain line (`tool_failure_text`), and a permission request that went
to the administrators is announced with `approval_requested_text`.

## The command set

At start the bot publishes the command menu in MAX (`PATCH /me/commands`, 11 commands) — the hint the
MAX client shows on `/`:

`/start` · `/help` · `/model` · `/stop` · `/agent` · `/plan` · `/ask` · `/context` · `/goal` ·
`/resume` · `/clear`

| Command | Who | What it does |
|---|---|---|
| `/help`, `/start` | everyone | answered by the host, without calling the model |
| `/context` | everyone | session title, model, context window and token usage |
| `/goal <text>` | everyone | starts a turn with a goal (an empty `/goal` asks for the text) |
| `/stop` | everyone | stops the running turn |
| `/model [id]` | admins | lists models as buttons, switches the session's model |
| `/resume [id or part of a title]` | admins | lists sessions as buttons, switches the chat to the chosen one |
| `/history <session id> [page]` | admins | transcript pages, newest first, 15 lines each; the «Свернуть» button returns to the preview |
| `/clear` | admins | starts a new session; the previous one stays on disk |
| `/mcp <name> on\|off` | admins | turns an MCP server on or off |
| `/agent`, `/plan`, `/ask` | admins | switches the session's permission mode |

A command a user is not allowed to run simply replies that it is for administrators.

## Texts, limits and features (the manifest)

All reply texts live in `settings` of `max/manifest.json` and default to Russian. An empty value means
the host's English text is used. The main keys:

| Keys | For |
|---|---|
| `help_text`, `start_text` | `/help` and `/start` |
| `context_*` | `/context` lines and header (`context_header_template` with `{title}`) |
| `resume_*` | the `/resume` list, labels and refusals |
| `model_*` | the `/model` list and the switch confirmation |
| `history_*` | `/history` hints and pages |
| `clear_text`, `clear_busy_text`, `stop_text`, `stop_idle_text` | `/clear` and `/stop` replies |
| `tool_failure_text`, `approval_requested_text` | the group line about a failed tool and about a permission request sent to the admins |
| `command_error_text`, `message_error_text` | a command or a message that could not be handled |
| `admin_required_text`, `chat_denied_text`, `user_denied_text`, `group_user_denied_text` | policy refusals |
| `file_error_template` | a file was not delivered (`{name}`, `{error}`) |

The manifest also declares the technical frame:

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

and the features: `files`, `edit`, `typing`, `cards`, `steps`, `commands`, `stream`, `measure`
(`reasoning` is off: MAX shows reasoning in English and raw).

## Permission mode

How often the agent asks before acting is a Coddy setting, not a channel one: it lives in
`<CODDY_HOME>/permission-mode.json`:

```json
{"permissionMode": "ask"}
```

`ask` — every request becomes a card; `accept_edits` — edits are allowed, commands are still asked
about; `bypass` — nothing is asked. In a group the card goes to the administrators in a direct chat and
the group sees `approval_requested_text`; with `presentation.cards: false` the request still reaches
the administrators' direct chats.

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
