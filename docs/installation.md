# Installing the MAX gateway for Coddy

Two things are installed: Coddy itself (from its own repository — this project is not a Coddy copy)
and the `max.zip` extension package.

## What you need

| What | Why |
|---|---|
| **Coddy with messenger channels (API 3)** — 1.4.97 or newer | This extension plugs into channels; older builds have no `extensions.packages`. The fixes from issues #859–#865, #872, #874, #875 are in PR #870: use a build that includes it. |
| **Go 1.26 or newer** | to build Coddy or this package; `go.mod` asks for toolchain `go1.27.5`. Download: <https://go.dev/dl/> |
| **Python 3** | only `build.sh` uses it, to pack the ZIP |
| **git** | to clone both repositories |
| **MAX bot token** | see [max-bot.md](max-bot.md) |
| **Your MAX user id** | goes into `admins`; see [max-bot.md](max-bot.md#how-to-find-your-user-id) |

## Where to take Coddy

```sh
git clone https://github.com/coddy-project/coddy-agent.git
cd coddy-agent
git describe --tags --always        # must be 1.4.97 or newer (or a commit of PR #870)
```

Build Coddy the way its own README says (`go build ./cmd/coddy/` — add the build tags for the
surfaces you use). The messenger channel itself needs no special build tag: channels come with the
core, the extension is a package, not a tag.

## Where to take the package

Either download `max.zip` from a release of this repository, or build it:

```sh
git clone https://github.com/mrbp-20/Max-GW-for-Coddy.git
git clone https://github.com/coddy-project/coddy-agent.git     # must be next to it: ../coddy-agent

cd Max-GW-for-Coddy
bash build.sh                 # → build/max.zip
```

The module resolves `sdk/messenger` from the sibling `coddy-agent` checkout — that is why the two
repositories lie side by side. The script builds `max/backend.wasm` for `wasip1/wasm` and packs
`manifest.json`, `backend.wasm` and `mincifry-root.crt` into `build/max.zip`.

Check the build you are about to install:

```sh
unzip -l build/max.zip        # manifest.json, backend.wasm, mincifry-root.crt
```

## Step 1: the token

Create the file `<CODDY_HOME>/.env` (by default `~/.coddy/.env` on Linux, `C:\Users\<name>\.coddy\.env`
on Windows) and put the bot token there:

```
MAX_BOT_TOKEN=<token from the MAX partner platform>
```

Keep the file private (`chmod 600 .env`). Do not put the token into `config.yaml`: the manifest
declares `secret_env: ["MAX_BOT_TOKEN"]` and the host substitutes the value.

## Step 2: config.yaml

Put `max.zip` in a stable place (for example `<CODDY_HOME>/packages/max.zip`) and add to
`config.yaml`:

```yaml
extensions:
  packages:
    - path: packages/max.zip          # relative to config.yaml, or an absolute path
  channels:
    max-messenger/main:
      admins: ["123456789"]            # your numeric MAX user id(s), as strings
```

A relative `path` is resolved against the directory of `config.yaml`. The package is enabled on
install; `enabled: false` beside a path installs it disabled.

Nothing else is required to talk to MAX in a direct chat. Groups and stricter access are described in
[configuration.md](configuration.md).

## Step 3: check before you start

```sh
coddy serve --dry-run --test-config
```

This reads the config, the package list and the policy without serving anything. A missing package
or a wrong `admins` entry shows up here rather than after the restart.

## Step 4: run

```sh
coddy serve
```

The first line says where the web UI opens (by default `http://127.0.0.1:12345`). Look for the
channel in the log:

```
msg="extension messenger channel starting" channel=max-messenger/main
```

Then write to the bot in MAX in a direct chat. A message becomes a turn and the answer comes back.

For permanent operation use the daemon:

```sh
coddy serve --daemon
coddy serve status
coddy serve restart
coddy serve stop
```

On Linux, `coddy serve install` installs and starts the systemd user unit; on Windows it registers the
native Windows service.

## Step 5: groups (optional)

Groups are off by default only in the sense that nothing is listed for them: the channel policy
`default_access` decides. For a group, add its `chat_id` under `chats` with the access you want:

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

Add the bot to the group from MAX. The bot itself does **not** create or open directories: the
`workspace` must exist and be an absolute path. When the bot is added to a group it sends a letter to
every admin of the channel with the group's `chat_id` — the number you then paste into `chats`.
Full details: [configuration.md](configuration.md).

## Updating

1. Build (or download) the new `max.zip`.
2. Stop Coddy (or simply restart it: the package is read at startup).
3. Replace the file `extensions.packages` points at.

An installed package is approved **by digest**: Coddy never replaces a package with different bytes
behind your back. The startup prints a warning

```
extension "max-messenger" is already installed with a different digest (...) 
```

and keeps the old one. To install the new package, remove the old catalog entry first:

- **Settings → Extensions** in the web UI; or
- with Coddy stopped, delete `<CODDY_HOME>/extensions/max-messenger.json` (the catalog file lives in
  `<CODDY_HOME>/extensions/`) and start again.

Then `coddy serve --dry-run --test-config` and a restart.

## Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| `x509: certificate signed by unknown authority` | The Минцифры root is not in the package or not named by `net.ca_file` | See [certificate.md](certificate.md); check `max.zip` contains `mincifry-root.crt` |
| `forbidden: backend.net.hosts does not name <host>` | MAX moved a call to a host not listed | Add it to `net.hosts` in `max/manifest.json`, rebuild |
| No `extension messenger channel starting` in the log | Package not listed, path wrong, or Coddy too old | Check `extensions.packages`, run `--dry-run --test-config`, check the Coddy version |
| Bot answers nothing at all | Token wrong | `coddy serve --dry-run --test-config`; the log names the refused request |
| The bot is silent in a group | `default_access: deny` and no entry for the chat, or `access: admins` and you are not in `admins` | See [configuration.md](configuration.md) |
| Commands answer «this is for the admins» | Your user id is not in `admins` | Put your numeric MAX user id into `admins` |
| Warning about a different digest after updating | The old catalog entry is still installed | Remove it (Settings → Extensions or `<CODDY_HOME>/extensions/max-messenger.json`) and restart |
| `permission denied` / broken tests while building | `../coddy-agent` is missing or at the wrong version | Clone Coddy next to this repository, version 1.4.97+ (with #870) |

The Coddy log is in `<CODDY_HOME>/logs/` (by default `~/.coddy/logs`); on Windows the same path under
the user's home.
