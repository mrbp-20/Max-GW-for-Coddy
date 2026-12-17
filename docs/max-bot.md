# A MAX bot and its token

MAX Bot API needs a bot of its own: the platform gives a token only after the bot is created and
passes moderation on the MAX partner platform. Below is what the platform itself requires; its rules
change, and the source links are at the end.

## Who can create a bot

According to the MAX partner platform documentation, access to it — chatbots, mini-applications,
channels — is available to **legal entities, sole proprietors (ИП) and the self-employed who are
residents of the Russian Federation**. A digital ID and document signing are available to legal
entities and sole proprietors only.

A private person without such a profile cannot create a bot.

## Where it is done

- The platform's web version: <https://business.max.ru/self> → **Чат-боты** → **Создать** (another
  bot — **+ Создать**).
- The **«MAX для бизнеса»** mini-application right inside MAX:
  <https://max.ru/business_bot?startapp>

The steps are the same in both places. Before creating a bot, the profile of the organisation, sole
proprietor or self-employed person has to be connected and verified on the platform.

## How many bots you can have

| Profile | Bots per profile |
|---|---|
| Organisation or sole proprietor | 5 |
| Self-employed | 2 |

## What the bot card asks for

| Field | Requirements |
|---|---|
| Logo | 500×500 px, 1:1, up to 5 MB, `.jpg`, `.jpeg` or `.png` |
| Bot name | 1–59 characters: Latin, Cyrillic, digits; emoji are not supported |
| Nickname | made automatically: `idИНН_bot` for a legal entity or sole proprietor, `se(orgid)_bot` for the self-employed; you cannot choose or change it yet |
| Description | 200 characters at most |

After creation the bot goes to moderation. The **«MAX для бизнеса»** bot sends the notifications into
direct messages.

## Moderation

Up to **48 hours on working days**. What the statuses mean:

| Status | Meaning |
|---|---|
| «На модерации» | under review; the card cannot be edited |
| «Опубликован» | passed; the bot can be found in MAX by its nickname |
| «Нужны исправления» | rejected: fix the card as the notes say and send it again |

## The token

Once moderation is passed, the bot card shows the settings and the **bot token** («Получение токена
бота» in the bot management section). That token is what Coddy needs.

1. Put it into `<CODDY_HOME>/.env` — by default `~/.coddy/.env` on Linux and
   `C:\Users\<name>\.coddy\.env` on Windows:

   ```
   MAX_BOT_TOKEN=<token>
   ```

2. Do **not** write the token into `config.yaml`. The extension manifest declares
   `secret_env: ["MAX_BOT_TOKEN"]`: the host substitutes the value from the environment itself and
   does not hand the variable to the guest.

The token is a secret: it opens the bot. It has no place in this repository, in source files or in
logs.

## How to find your user id

The `admins` entry of the channel policy holds **numeric MAX user ids** — of people, not the bot.
Where to get yours:

- In the Coddy log: when you press a button on a card, the host writes the peer as `peer=user:<id>`.
- Through the Bot API: `GET https://platform-api2.max.ru/updates` with the bot token shows
  `sender.user_id` in message updates (and `callback.user.user_id` in callback updates).

The id is the same in a direct chat with the bot and in any group.

## Platform documentation

- Creating and moderating a bot: <https://dev.max.ru/docs/chatbots/bots-create/create>
- Preparing a bot and the Bot API: <https://dev.max.ru/docs/chatbots/bots-coding/prepare>
- Managing a bot (where the token is): <https://dev.max.ru/docs/chatbots/bots-create/manage/>
