# A MAX bot and its token

The MAX Bot API needs a bot of its own: a token the platform issues after the bot has been created
and moderated on the MAX partner platform. Below is what the platform itself requires — the rules
are the platform's, and they change; the source documents are listed at the end.

## Who can create a bot

From the MAX partner documentation: connecting to the MAX partner platform — chat bots, mini-apps,
channels — is available to **legal entities, sole proprietors (ИП) and self-employed (самозанятые)
who are residents of the Russian Federation**. Digital ID and document-signing options are offered to
legal entities and ИП only.

A private individual without such a profile cannot create a bot on the platform.

## Where

- Web version of the platform: <https://business.max.ru/self> → **Чат-боты** → **Создать**
  (for another bot — **+ Создать**).
- The **«MAX для бизнеса»** mini-app inside MAX: <https://max.ru/business_bot?startapp>

Both give the same steps. Before creating a bot, the profile of the organisation, ИП or самозанятый
must be connected and verified on the platform.

## How many bots

| Profile | Bots per profile |
|---|---|
| Organisation or ИП | 5 |
| Самозанятый | 2 |

## What the bot card asks

| Field | Rules |
|---|---|
| Logo | 500×500 px, 1:1, up to 5 MB, `.jpg`, `.jpeg` or `.png` |
| Bot name | 1–59 characters, Latin or Cyrillic letters and digits; no emoji |
| Nickname | generated automatically: `idИНН_bot` for a legal entity or ИП, `se(orgid)_bot` for a самозанятый; it cannot be chosen or changed yet |
| Description | up to 200 characters |

After creation the bot goes to moderation; notifications come from the **«MAX для бизнеса»** bot in
direct messages.

## Moderation

Up to **48 hours on working days**. Statuses:

| Status | Meaning |
|---|---|
| «На модерации» | in review; the card cannot be edited |
| «Опубликован» | passed; users can find the bot by nickname in MAX |
| «Нужны исправления» | refused: fix the card as advised and send it again |

## The token

After moderation the bot's card gets its settings and the bot token (**«Получение токена бота»** in
the bot management section). That token is what Coddy needs.

1. Put it into `<CODDY_HOME>/.env` — by default `~/.coddy/.env` on Linux and
   `C:\Users\<name>\.coddy\.env` on Windows:

   ```
   MAX_BOT_TOKEN=<token>
   ```

2. Do **not** put the token into `config.yaml`. The extension manifest declares
   `secret_env: ["MAX_BOT_TOKEN"]`: the host substitutes the value from the environment and does not
   hand the raw variable to the guest.

The token is a secret: it opens the bot. It does not belong in this repository, in source code, or
in log files.

## How to find your user id

`admins` in the channel policy takes **numeric MAX user ids** — of people, not of the bot. Ways to
get one:

- In the Coddy log: the host writes the peer as `peer=user:<id>` when a person presses a card button.
- Through the Bot API: `GET https://platform-api2.max.ru/updates` with the bot token shows
  `sender.user_id` in message updates (and `callback.user.user_id` in callback updates).

The id is the same in a direct chat with the bot and in any group.

## Platform documentation

- Creating and moderating a bot: <https://dev.max.ru/docs/chatbots/bots-create/create>
- Preparing a bot and the Bot API: <https://dev.max.ru/docs/chatbots/bots-coding/prepare>
- Bot management (where the token is): <https://dev.max.ru/docs/chatbots/bots-create/manage/>
