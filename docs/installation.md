# Installing the MAX gateway for Coddy

The gateway is an extension package, `max.zip`. Two things go in: Coddy itself (from its own
repository — this project is not a copy of Coddy) and this package.

## What you need

| What you need | What for |
|---|---|
| **Coddy 1.4.106 or newer with API 3 messenger channel extensions** | The gateway plugs into channel extensions; older builds have no `extensions.packages`. Channels are supported since 1.4.97, and the fixes the gateway relies on arrived in 1.4.106. Checked on Coddy 1.5.15: the channel API did not change since 1.4.106. |
| **Go 1.26 or newer** | To build Coddy or this package. `go.mod` asks for the `go1.27.5` toolchain. Download: <https://go.dev/dl/> |
| **Python 3** | Only `build.sh` needs it, to pack the ZIP. |
| **Git** | To clone both repositories. |
| **MAX bot token** | How to get one is in the [bot guide](max-bot.md). |
| **Your MAX user id** | It goes into `admins`. How to find it is in [this section](max-bot.md#how-to-find-your-user-id). |

## Where to take Coddy

```sh
git clone https://github.com/coddy-project/coddy-agent.git
cd coddy-agent
git describe --tags --always        # must be 1.4.106 or newer
```

Build Coddy the way its own README says (`go build ./cmd/coddy/` — add the build tags for the
surfaces you use). The channel extension needs no special tag: channels come with the core, and the
extension is a package, not a tag.

## Where to take the package

Download `max.zip` from a release of this repository, or build it yourself:

```sh
git clone https://github.com/mrbp-20/Max-GW-for-Coddy.git
git clone https://github.com/coddy-project/coddy-agent.git     # next to it: ../coddy-agent

cd Max-GW-for-Coddy
bash build.sh                 # → build/max.zip
```

The module takes `sdk/messenger` from the sibling `coddy-agent` checkout — that is why the two
repositories sit side by side. The script builds `max/backend.wasm` for `wasip1/wasm` and packs
`manifest.json`, `backend.wasm` and `mincifry-root.crt` into `build/max.zip`.

Check what came out:

```sh
unzip -l build/max.zip        # manifest.json, backend.wasm, mincifry-root.crt
```

## Step 1: the token

Create the file `<CODDY_HOME>/.env` (by default `~/.coddy/.env` on Linux and
`C:\Users\<name>\.coddy\.env` on Windows) and put the bot token there:

```
MAX_BOT_TOKEN=<token from the MAX partner platform>
```

Keep the file private: `chmod 600 .env`. Do not write the token into `config.yaml` — the manifest
declares `secret_env: ["MAX_BOT_TOKEN"]` and Coddy substitutes the value itself.

## Step 2: config.yaml

Put `max.zip` in a stable place (for example `<CODDY_HOME>/packages/max.zip`) and add to `config.yaml`:

```yaml
extensions:
  packages:
    - path: packages/max.zip          # relative to config.yaml, or an absolute path
  channels:
    max-messenger/main:
      admins: ["123456789"]            # your numeric MAX id (as a string)
```

A relative `path` is counted from the directory `config.yaml` lives in. The package is enabled as
soon as it is installed; `enabled: false` beside the path leaves it switched off.

Nothing else is needed for a direct chat with MAX. Groups and stricter access are in
[configuration](configuration.md).

## Step 3: check before you start

```sh
coddy serve --dry-run --test-config
```

The command reads the config, the package list and the policy without starting anything. A missing
package or a wrong `admins` entry shows up here rather than after the restart.

## Step 4: run

```sh
coddy serve
```

The first line tells you where the web UI opens (by default `http://127.0.0.1:12345`). In the log,
look for the channel line:

```
msg="extension messenger channel starting" channel=max-messenger/main
```

Then write to the bot in MAX in a direct chat: the message becomes a turn and the answer comes back
to the chat.

For permanent work use the daemon:

```sh
coddy serve --daemon
coddy serve status
coddy serve restart
coddy serve stop
```

On Linux, `coddy serve install` installs and starts the systemd user unit; on Windows it registers the
native Windows service.

## Step 5: groups (optional)

Groups do not work until something is listed for them: the channel policy's `default_access` decides.
To let a group in, add its `chat_id` under `chats` with the access you want:

```yaml
extensions:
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

Add the bot to the group from MAX. The bot does **not** create or open directories itself: the
`workspace` must already exist and be an absolute path. When the bot is added to a group, it sends
every admin of the channel a letter with the group's `chat_id` — that number is what you put into
`chats`. Full details are in [configuration](configuration.md).

## Updating

1. Build (or download) the new `max.zip`.
2. Stop Coddy (or just restart it — the package is read at start).
3. Replace the file `extensions.packages` points at.

An installed package is approved **by digest**: Coddy never swaps it for different bytes behind your
back. At start it prints a warning

```
extension "max-messenger" is already installed with a different digest (...)
```

and keeps the old one. To install the new package, remove the old catalog entry first:

- **Settings → Extensions** in the web UI; or
- with Coddy stopped, delete `<CODDY_HOME>/extensions/max-messenger.json` (the catalog lives in
  `<CODDY_HOME>/extensions/`) and start again.

Then `coddy serve --dry-run --test-config` and a restart.

## When something goes wrong

| What you see | Cause | What to do |
|---|---|---|
| `x509: certificate signed by unknown authority` | The Минцифры root is missing from the package, or `net.ca_file` does not name it | See [certificate.md](certificate.md); check `max.zip` contains `mincifry-root.crt` |
| `forbidden: backend.net.hosts does not name <host>` | MAX moved a call to a host not in the list | Add it to `net.hosts` in `max/manifest.json` and rebuild |
| No `extension messenger channel starting` line in the log | The package is not listed, the path is wrong, or Coddy is too old | Check `extensions.packages`, run `--dry-run --test-config`, check the Coddy version |
| The bot does not answer at all | Wrong token | `coddy serve --dry-run --test-config`; the log names the refused request |
| The bot is silent in a group | `default_access: deny` and no entry for this chat, or `access: admins` and you are not in `admins` | See [configuration.md](configuration.md) |
| Commands answer "this is for the admins" | Your id is not in `admins` | Put your numeric MAX id into `admins` |
| After updating: a warning about a different digest | The old catalog entry is still installed | Remove it (Settings → Extensions or `<CODDY_HOME>/extensions/max-messenger.json`) and restart |
| `permission denied` or failing tests while building | `../coddy-agent` is missing or of the wrong version | Clone Coddy next to this repository, version 1.4.106 or newer |

The Coddy log lives in `<CODDY_HOME>/logs/` (by default `~/.coddy/logs`), on Windows the same place
under the user's home directory.
