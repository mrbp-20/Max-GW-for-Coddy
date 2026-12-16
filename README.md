# MAX Messenger gateway for Coddy

**Русская версия: [README.ru.md](README.ru.md)** — тот же документ по-русски.

MAX ([max.ru](https://max.ru)) messenger channel for [Coddy](https://github.com/coddy-project/coddy-agent),
packed as an **API 3 messenger extension**: a WASM package (`max.zip`) plus its sources, tests and
documentation. Coddy keeps sessions, turns, context and delivery; this extension owns the connection
to MAX.

## What it does

- A direct chat or a group chat in MAX becomes a Coddy session: the agent answers where the user wrote.
- Incoming text, photos and documents; a reply quote travels with the quoted picture; everything is
  handed to the turn.
- Outgoing answers are split at 4000 UTF-16 units, retried on transient failures and parked in a
  persistent outbox when MAX stays quiet.
- Documents and images up to 128 MiB, captions, de-duplication when the same file comes from two roads
  (a tool image and an artifact).
- Tool step cards in a direct chat, permission cards, structured questions with buttons and a
  free-text answer.
- Commands with inline buttons: `/help`, `/start`, `/context`, `/model`, `/resume`, `/history`,
  `/clear`, `/goal`, `/mcp`, `/stop`.
- Per-chat group policy: `access` (`allow` / `deny` / `admins`), allowed users, a workspace directory,
  and what a group is shown (`steps`, `cards`, intermediate text, reasoning).
- A letter to the admins when the bot is added to a group or removed from it, and the command menu
  published to MAX at start.
- The Минцифры root certificate ships inside the package: nothing to install by hand.

## Requirements

| What | Why |
|---|---|
| **Coddy with messenger channels (API 3)** — 1.4.97 or newer | Channels appeared in 1.4.97 (PR #833). The fixes found while running it here (issues #859–#865, #872, #874, #875) are in PR #870 — use a Coddy build that includes it (the release with it is being prepared). |
| **Go 1.26 or newer** | to build from source; `go.mod` asks for toolchain `go1.27.5`: <https://go.dev/dl/> |
| **Python 3** | `build.sh` packs the ZIP |
| **git** | to clone Coddy and this repository |
| **MAX bot token** | obtained after moderation on the MAX partner platform: [docs/max-bot.md](docs/max-bot.md) |
| **Your MAX user id** | goes into `admins`: [docs/max-bot.md](docs/max-bot.md#how-to-find-your-user-id) |

## Quick start

1. Get a MAX bot and its token: [docs/max-bot.md](docs/max-bot.md).
2. Build the package (or take `max.zip` from a release):

   ```sh
   git clone https://github.com/mrbp-20/Max-GW-for-Coddy.git
   git clone https://github.com/coddy-project/coddy-agent.git   # next to it: ../coddy-agent

   cd Max-GW-for-Coddy
   bash build.sh          # → build/max.zip
   ```

3. Install and configure: [docs/installation.md](docs/installation.md). In short — point
   `extensions.packages` at `max.zip`, put the token into `~/.coddy/.env` as `MAX_BOT_TOKEN=…`,
   list yourself in `extensions.channels.max-messenger/main.admins`, then run `coddy serve`.
4. Write to the bot in MAX.

## Documentation

| Document | About |
|---|---|
| [docs/installation.md](docs/installation.md) | Requirements, where to take Coddy and this package, build, connect, first run, upgrade, troubleshooting. |
| [docs/certificate.md](docs/certificate.md) | The Минцифры root certificate: why it is needed, where it comes from, how the package uses it, how to install it system-wide. |
| [docs/max-bot.md](docs/max-bot.md) | How to get a MAX bot and a token: who can, where, limits, moderation, how to find your user id. |
| [docs/configuration.md](docs/configuration.md) | Every setting: `extensions.packages`, channel policy (`admins`, `chats`, `access`, `workspace`, `presentation`, `resume_all`), manifest texts, limits, features. |
| [docs/architecture.md](docs/architecture.md) | How it is built: host and guest, the protocol, the files, the data kept on disk. |

## License and credits

MIT — see [LICENSE](LICENSE).

Made for [Coddy](https://github.com/coddy-project/coddy-agent) by Pavel Rykov; the adapter
started from the MAX messenger example in [coddy-project/coddy-extentions](https://github.com/coddy-project/coddy-extentions).
