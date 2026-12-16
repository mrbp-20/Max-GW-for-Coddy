# Architecture

The gateway is a **messenger channel extension** for Coddy (extension API 3). Coddy and the
extension split the work:

- **Coddy (host)** — sessions, turns, context, model, tools, permissions, command dispatch, splitting
  text into platform-sized pieces, retries, the persistent outbox, file blobs, key-value storage, the
  access policy.
- **The MAX extension (guest, WASM)** — everything MAX-specific: long polling, parsing updates,
  sending messages, uploads and downloads, cards, typing, the command menu.

The extension runs inside Coddy's Wazero runtime as `wasip1/wasm`; it never holds sessions and never
stores the bot token.

## Files

| File | What is in it |
|---|---|
| `max/adapter.go` | `Serve`: the long-poll loop (`GET /updates`, limit 50, timeout 30, persistent marker), `handleUpdate` (messages, callbacks, `bot_started`, group events), sending, `peer`, `Health` |
| `max/commands.go` | `command()`: asks the host with `channel.command` and renders the answer — the paged `/model` and `/resume` menus (10 per page), buttons, in-place edit; after `/resume` the history card |
| `max/history.go` | `/history`: transcript card and page buttons (`historyPage`) |
| `max/cards.go` | permission and question cards: the answer note, settling a card once, retry of unfinished cards in KV (`retryCards`) |
| `max/files.go` | incoming files and photos (`/files/{token}`, `/videos/{token}`) through blobs; outgoing files via `/uploads` with a KV token and retry of the attachment message |
| `max/steps.go` | tool step cards: deliverable steps, in-place text, paged details, the 12-card turn budget |
| `max/typing.go` | «печатает…» as `POST /chats/{id}/actions`, including a direct chat (its chat id is remembered in KV) |
| `max/updates.go` | the pending-update queue in KV: an update that failed permanently is skipped, a transient one is replayed after a restart |
| `max/menu.go` | **ours**: publishes the bot's command list at start — `PATCH /me/commands`, 11 commands |
| `max/groupnotice.go` | **ours**: `bot_added` / `bot_removed` → a letter to each channel administrator with the group title and `chat_id` |
| `internal/wire` | small helpers over the host call: JSON requests, media |
| `testutil/host.go` | a test host that answers the SDK calls, for the unit tests |

The first nine files are the MAX example of
[coddy-project/coddy-extentions](https://github.com/coddy-project/coddy-extentions) plus the fixes
from PR #870 (`coddy-extentions#3`); the last two are this repository's additions.

## The manifest

`max/manifest.json` declares what the package is and what it may do:

- `api: 3`, `id: "max-messenger"`, `backend.type: "wazero"`, `entry: "backend.wasm"`;
- `secret_env: ["MAX_BOT_TOKEN"]` — the token is read by the host from the environment;
- `net.hosts` — the allowlist of hosts the guest may call (`platform-api2.max.ru`, `iu.oneme.ru`,
  `i.oneme.ru`, `fu.oneme.ru`, `oneme.ru`), and `net.ca_file: "mincifry-root.crt"` — the Минцифры
  root, added to the system roots for this backend only ([certificate.md](certificate.md));
- `permissions` — `channels.serve`, `channels.deliver`, `channels.commands`, `net.fetch`, `blobs`,
  `kv`;
- `contributes.channels[0]`: `id: "main"`, `driver: "messenger"`, the `settings` texts,
  `features`, `limits`, `retry`, and the two surfaces `permissions_surface: true` and
  `questions_surface: true`.

The channel key used in `config.yaml` is the extension id plus the channel id:
`extensions.channels.max-messenger/main`.

## A message from MAX

1. `GET https://platform-api2.max.ru/updates?limit=50&timeout=30&marker=…` returns updates.
2. Each update is first put into the KV queue (`max-pending-updates`), then processed and removed.
3. `handleUpdate` turns `message_created` into a `messenger.Incoming` — text, attachments, the
   quoted message — and calls `client.Deliver`. The host checks the channel policy, resolves or opens
   the session, runs the turn and splits the answer.
4. `message_callback` — a card button: `client.Answer` with the card and the person's choice; a
   free-text answer after «Свой ответ» is returned to the pending question.
5. `bot_started` — the same as `/start`.
6. `bot_added` / `bot_removed` — a letter to the administrators (this repository's `groupnotice.go`).

Commands are handled by the host: the adapter calls `channel.command` and puts the answer on buttons
(or sends text). `/help` and `/start` are answered by the host without a model turn.

## How answers travel

- **Text** is split by the host at **4000 UTF-16 units** along paragraph boundaries; each piece is
  sent as a message with the same idempotency key, retried at 2, 4, 8 seconds on transient failures
  and parked in the host's persistent outbox when the platform stays quiet.
- **Files and images** go through `channel.file`: the host uploads the blob, the adapter sends the
  attachment message and retries only the message (3, 6, 9 s) when MAX says
  `400 attachment.not.ready`; the upload itself is never repeated. Within one turn the host sends a
  path once and de-duplicates a tool image and an artifact with the same name, size and SHA-256.
- **Steps** (`features.steps`): the host normalises tool call states and calls `channel.step`;
  the adapter keeps a card per call, folds repeats («ещё N раз»), shows output pages.
- **Stream** (`features.stream`): intermediate assistant text is buffered by message id and sent
  after a tool boundary, 700 ms of quiet or the end of the turn; the final answer carries only the
  rest.
- **Typing** (`features.typing`): the host asks for it; the adapter refreshes it on the interval
  the host names (`limits.typing_interval_ms`), because MAX shows «печатает…» for a few seconds only.

## What is kept on disk

- `<CODDY_HOME>/extensions/` — the installed catalog (`max-messenger.json` with the digest).
- `<CODDY_HOME>/extension-data/max-messenger/` — the extension's KV: `max-marker`,
  `max-pending-updates`, `max-dialog:<user id>` (a direct chat's chat id), `max-upload:<turn>:file:N`
  (an uploaded file's token), card state.
- `<CODDY_HOME>/…` — the host's own files: sessions, `channel-max-messenger-steps.json` (step card
  ↔ message), `channel-max-messenger-sessions.json` (session binding), the outbox.
- Incoming attachments are saved in the session workspace under `.coddy/messenger/<session-id>/`.

## What needs a recent Coddy

API 3 messenger channels appeared in Coddy **1.4.97**. The fixes found while bringing the channel up
are in PR #870 (issues #859–#865, #872, #874, #875):

| Issue | Without the fix |
|---|---|
| #859 | `/resume` shows only the chat's own sessions; `resume_all` has nothing to whitelist |
| #860 | `/context` names the session by id instead of its title |
| #861 | the typing indicator is requested once per turn and goes out after a few seconds |
| #862 | an adapter cannot check whether a peer is admitted without a side effect |
| #863 | `/help` and `/start` are not host commands and start a model turn |
| #864 | host replies are English-only and cannot be translated |
| #865 | a refused host operation is not logged on the host |
| #872 | there is no `/history`: a channel cannot read the transcript |
| #874 | one file arrives twice when it is both an artifact and a tool image |
| #875 | with `presentation.steps: false` a failed tool is not mentioned at all |

The build in this repository already carries the adapter side of those fixes.

## Tests

```sh
# next to a Coddy checkout at 1.4.97+ with PR #870 (the module reads sdk/messenger from ../coddy-agent)
go test ./...
```

The `max` package has tests for update parsing, command rendering, step cards, files and history; the
`internal/wire` package has its own. They run against `testutil.Host`, not against MAX.
