# How it is built

The gateway is a **messenger channel extension** for Coddy (extensions API 3). Coddy and the extension
share the work:

- **Coddy (the host)** — sessions, turns, context, the model, tools, permissions, command handling,
  splitting text to the platform's size, retries, the persistent outbox, file blobs, the key-value
  store, the access policy.
- **The MAX extension (the guest, WASM)** — everything that belongs to MAX: long polling, update
  parsing, sending messages, uploading and downloading files, cards, "typing…", the command menu.

The extension runs in the Wazero runtime inside Coddy as `wasip1/wasm`; it holds no sessions and no bot
token.

## Files

| File | What is in it |
|---|---|
| `max/adapter.go` | `Serve`: the long-poll loop (`GET /updates`, limit 50, timeout 30, a persistent marker), `handleUpdate` (messages, callbacks, `bot_started`, group events), sending, `peer`, `Health` |
| `max/commands.go` | `command()`: asks the host through `channel.command` and draws the reply — pages of `/model` and `/resume` (10 per page, the host counts the pages), buttons, editing in place; after `/resume` a history card |
| `max/history.go` | `/history`: the transcript card, page buttons and «Свернуть» back to the preview (`historyPage`) |
| `max/cards.go` | permission and question cards: marking the answer, closing a card once, retrying unclosed cards from the KV (`retryCards`) |
| `max/files.go` | incoming files and photos (`/files/{token}`, `/videos/{token}`) through blobs; outgoing files through `/uploads` with the token in the KV and a retry of the message that carries the attachment |
| `max/steps.go` | tool step cards: delivering a step, editing text in place, detail pages, a budget of 12 cards per turn |
| `max/typing.go` | "typing…" as `POST /chats/{id}/actions`, in direct chats too (their chat id is remembered in the KV) |
| `max/updates.go` | the queue of unfinished updates in the KV: a permanent error drops one, a transient error retries after a restart |
| `max/menu.go` | publishes the bot's command menu at start — `PATCH /me/commands`, 11 commands |
| `max/groupnotice.go` | `bot_added` / `bot_removed` → a letter to every admin of the channel with the group's title and `chat_id` |
| `internal/wire` | small helpers on top of the host call: JSON requests, media |
| `testutil/host.go` | a test host answering the SDK calls, for unit tests |

The adapter came from the MAX example in
[coddy-project/coddy-extentions](https://github.com/coddy-project/coddy-extentions); `menu.go` and
`groupnotice.go` were added by this repository.

## The manifest

`max/manifest.json` declares what the package is and what it may do:

- `api: 3`, `id: "max-messenger"`, `backend.type: "wazero"`, `entry: "backend.wasm"`;
- `secret_env: ["MAX_BOT_TOKEN"]` — the host reads the token from the environment;
- `net.hosts` — the hosts the guest may reach (`platform-api2.max.ru`, `iu.oneme.ru`, `i.oneme.ru`,
  `fu.oneme.ru`, `fd.oneme.ru`, `oneme.ru`), and `net.ca_file: "mincifry-root.crt"` — the Минцифры root added to the
  system roots for this backend only ([certificate.md](certificate.md));
- `permissions` — `channels.serve`, `channels.deliver`, `channels.commands`, `net.fetch`, `blobs`,
  `kv`;
- `contributes.channels[0]`: `id: "main"`, `driver: "messenger"`, the `settings` texts, `features`,
  `limits`, `retry` and two surfaces, `permissions_surface: true` and `questions_surface: true`.

The channel key in `config.yaml` is the extension id plus the channel id:
`extensions.channels.max-messenger/main`.

## A message from MAX

1. `GET https://platform-api2.max.ru/updates?limit=50&timeout=30&marker=…` returns updates.
2. Each update goes into the KV queue first (`max-pending-updates`), then is handled and removed.
3. `handleUpdate` turns `message_created` into a `messenger.Incoming` — text, attachments, a quote —
   and calls `client.Deliver`. The host checks the channel policy, finds or opens the session, runs the
   turn and splits the answer.
4. `message_callback` — a card button: `client.Answer` with the card and the user's choice; free text
   after "your own answer" goes back into the waiting question.
5. `bot_started` — the same as `/start`.
6. `bot_added` / `bot_removed` — a letter to the admins (`groupnotice.go`).

The host handles commands: the adapter calls `channel.command` and shows the reply with buttons (or as
text). `/help` and `/start` the host answers itself, without a model turn.

## How answers travel

- **Text** is split by the host into **4000 UTF-16 units** at paragraph boundaries; each piece goes out
  as a message with the same idempotency key, retries after 2, 4, 8 seconds on transient failures and
  is parked in the host's persistent outbox when the platform stays quiet.
- **Files and pictures** go through `channel.file`: the host uploads the blob, the adapter sends the
  message with the attachment and retries only the message (3, 6, 9 s) when MAX answers
  `400 attachment.not.ready`; the upload itself is not retried. The host sends a path once per turn and
  folds a tool image and an artifact with the same name, size and SHA-256 into one.
- **Steps** (`features.steps`): the host normalises tool call states and calls `channel.step`; the
  adapter keeps one card per call, folds repeats ("N more times") and shows output pages.
- **Stream** (`features.stream`): intermediate assistant text accumulates per message id and goes out
  after a tool call boundary, 700 ms of silence or the end of the turn; the final answer carries only
  the remainder.
- **Typing** (`features.typing`): the host asks for it; the adapter refreshes it at the interval the
  host names (`limits.typing_interval_ms`), because MAX shows "typing…" for a few seconds only.

## What stays on disk

- `<CODDY_HOME>/extensions/` — the installed catalog (`max-messenger.json` with the digest).
- `<CODDY_HOME>/extension-data/max-messenger/` — the extension's KV: `max-marker`,
  `max-pending-updates`, `max-dialog:<user id>` (the direct chat's chat id), `max-upload:<turn>:file:N`
  (the uploaded file token), card state.
- `<CODDY_HOME>/…` — host files: sessions, `channel-max-messenger-steps.json` (a step card mapped to a
  message), `channel-max-messenger-sessions.json` (the session binding), the outbox.
- Incoming attachments are saved into the session's working directory under
  `.coddy/messenger/<session id>/`.

## A recent Coddy is required

Messenger channel extensions of API 3 appeared in Coddy in version **1.4.97**, and everything the
gateway relies on is in release **1.4.106**. You need version 1.4.106 or newer. Checked on Coddy
1.5.15: the channel API did not change since 1.4.106.

## Tests

```sh
# with a Coddy clone next to it (the module takes sdk/messenger from ../coddy-agent)
go test ./...
```

The `max` package has tests for update parsing, command rendering, step cards, files and history;
`internal/wire` has its own. They run against `testutil.Host`, not against MAX.
