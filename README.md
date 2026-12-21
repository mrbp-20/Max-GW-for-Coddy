# MAX gateway for Coddy

**Russian version: [README.ru.md](README.ru.md)** — the same document in Russian.

Connect [Coddy](https://github.com/coddy-project/coddy-agent) to the [MAX](https://max.ru) messenger — and talk to the agent right in direct or group chats.

The gateway works as an **API 3 channel extension**. In this repository you will find a WASM package (`max.zip`), the source code, tests and documentation. Coddy handles sessions, turns, context and message delivery, and the extension is responsible for the connection to MAX.

## Features

- **Direct and group chats.** Write to the bot in MAX — Coddy answers in the same chat.
- **Text, photos and documents.** Incoming messages reach the turn together with their attachments. When you quote a message that carries a picture, the quote and the picture are passed to Coddy as well.
- **Reliable answer delivery.** Long answers are split automatically into parts of 4000 UTF-16 units. On a transient failure the send is retried, and if MAX is unreachable the messages are stored in a persistent queue.
- **Files up to 128 MiB.** Documents, images and captions are supported. When the same file arrives by two roads — as a tool image and as an artifact — no duplicate is created.
- **Interactive elements.** Direct chats offer step cards and permission cards. Questions can be extended with buttons and a free-text field.
- **Button commands.** `/help`, `/start`, `/context`, `/model`, `/resume`, `/history`, `/clear`, `/goal`, `/mcp`, `/stop`.
- **Separate rules for every group.** Set the access mode `access` (`allow` / `deny` / `admins`), the list of allowed users and a working directory. You can also choose what group members see: `steps`, `cards`, intermediate text or reasoning.
- **Notifications for administrators.** The bot tells the administrators when it is added to a group or removed from it. At start it also publishes the command menu in MAX.
- **Certificate out of the box.** The Минцифры root certificate is already part of the package — there is nothing to install by hand.

## Requirements

| What you need | What for |
|---|---|
| **Coddy 1.4.106 or newer with API 3 messenger channel extensions** | Channel extensions are supported in Coddy since version 1.4.97, and the fixes the gateway relies on arrived in release 1.4.106. You need version 1.4.106 or newer. Checked on Coddy 1.5.15: the channel API did not change between 1.4.106 and 1.5.15. |
| **Go 1.26 or newer** | Needed to build from source. `go.mod` asks for the `go1.27.5` toolchain. You can download Go at [go.dev/dl](https://go.dev/dl/). |
| **Python 3** | `build.sh` uses it to pack the ZIP archive. |
| **Git** | Needed to clone Coddy and this repository. |
| **MAX bot token** | Issued after moderation on the MAX partner platform. Details — in the [bot guide](docs/max-bot.md). |
| **Your MAX user id** | It goes into the `admins` list. How to find it is described in [this section](docs/max-bot.md#how-to-find-your-user-id). |

## Quick start

### 1. Create a bot in MAX

Register a bot and get its token. The step-by-step guide: [docs/max-bot.md](docs/max-bot.md).

### 2. Get the gateway package

Take the ready `max.zip` from a release, or build it yourself:

```sh
git clone https://github.com/mrbp-20/Max-GW-for-Coddy.git
git clone https://github.com/coddy-project/coddy-agent.git   # next to it: ../coddy-agent

cd Max-GW-for-Coddy
bash build.sh          # → build/max.zip
```

### 3. Connect the gateway to Coddy

Follow the [installation guide](docs/installation.md). In short, you need to:

1. Point `extensions.packages` at `max.zip`.
2. Add the token to `~/.coddy/.env` as `MAX_BOT_TOKEN=…`.
3. Add your id to `extensions.channels.max-messenger/main.admins`.
4. Run `coddy serve`.

### 4. Write to the bot

Open the chat with the bot in MAX and send the first message.

## Documentation

| Document | What is inside |
|---|---|
| [Installation and running](docs/installation.md) | Requirements, getting Coddy and the package, build, connection, first run, upgrading and solving common problems. |
| [Root certificate](docs/certificate.md) | Why the Минцифры certificate is needed, where it comes from, how the package uses it and how to install it system-wide. |
| [Creating a MAX bot](docs/max-bot.md) | Registering a bot and getting a token: access conditions, limits, moderation and finding your id. |
| [Configuration](docs/configuration.md) | Every setting: `extensions.packages`, channel policy (`admins`, `chats`, `access`, `workspace`, `presentation`, `resume_all`), texts from the manifest, limits and features. |
| [Architecture](docs/architecture.md) | How the gateway works: host and guest, the exchange protocol, files, and the data that stays on disk. |

## License and authors

The project is distributed under the MIT license. The full text is in [LICENSE](LICENSE).

The gateway is made for [Coddy](https://github.com/coddy-project/coddy-agent) by Pavel Rykov. The adapter started from the MAX messenger example in [coddy-project/coddy-extentions](https://github.com/coddy-project/coddy-extentions).
