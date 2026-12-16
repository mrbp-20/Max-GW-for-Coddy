# Шлюз MAX для Coddy

**English version: [README.md](README.md)** — тот же документ по-английски.

Канал мессенджера MAX ([max.ru](https://max.ru)) для [Coddy](https://github.com/coddy-project/coddy-agent),
оформленный как **расширение-канал API 3**: пакет WASM (`max.zip`) вместе с исходниками, тестами и
документацией. Сессии, ходы, контекст и доставку ведёт Coddy; подключение к MAX — на стороне
расширения.

## Что умеет

- Личная беседа или группа в MAX становится беседой Coddy: агент отвечает там, где человек написал.
- Входящие текст, фото и документы; цитата приходит вместе с цитируемой картинкой; всё уходит в ход.
- Исходящие ответы режутся по 4000 единиц UTF-16, повторяются при временных сбоях и складываются в
  постоянную очередь, если MAX молчит.
- Документы и картинки до 128 МиБ, подписи, дедупликация одного файла, пришедшего двумя дорогами
  (картинка инструмента и артефакт).
- Карточки шагов в личной беседе, карточки разрешений, вопросы с кнопками и своим ответом.
- Команды с кнопками: `/help`, `/start`, `/context`, `/model`, `/resume`, `/history`, `/clear`,
  `/goal`, `/mcp`, `/stop`.
- Политика для групп по каждому чату: `access` (`allow` / `deny` / `admins`), список допущенных
  пользователей, рабочий каталог и то, что группе показывается (`steps`, `cards`, промежуточный
  текст, рассуждения).
- Письмо админам при добавлении бота в группу и удалении из неё, а также меню команд, публикуемое
  в MAX при старте.
- Корневой сертификат Минцифры лежит внутри пакета: ставить его руками не нужно.

## Что нужно

| Что | Зачем |
|---|---|
| **Coddy с каналами-расширениями (API 3)** — 1.4.97 или новее | Каналы появились в 1.4.97 (PR #833). Исправления, найденные при обкатке (issue #859–#865, #872, #874, #875), — в PR #870: нужна сборка Coddy, где он есть (выпуск с ним готовится). |
| **Go 1.26 или новее** | сборка из исходников; `go.mod` просит набор инструментов `go1.27.5`: <https://go.dev/dl/> |
| **Python 3** | `build.sh` упаковывает ZIP |
| **git** | взять Coddy и этот репозиторий |
| **Токен бота MAX** | выдаётся после модерации на партнёрской платформе MAX: [docs/ru/max-bot.md](docs/ru/max-bot.md) |
| **Ваш id пользователя в MAX** | вписывается в `admins`: [docs/ru/max-bot.md](docs/ru/max-bot.md#как-узнать-свой-id) |

## Быстрый старт

1. Завести бота в MAX и получить токен: [docs/ru/max-bot.md](docs/ru/max-bot.md).
2. Собрать пакет (или взять `max.zip` из выпуска):

   ```sh
   git clone https://github.com/mrbp-20/Max-GW-for-Coddy.git
   git clone https://github.com/coddy-project/coddy-agent.git   # рядом: ../coddy-agent

   cd Max-GW-for-Coddy
   bash build.sh          # → build/max.zip
   ```

3. Установить и настроить: [docs/ru/installation.md](docs/ru/installation.md). Коротко — указать
   `extensions.packages` на `max.zip`, положить токен в `~/.coddy/.env` как `MAX_BOT_TOKEN=…`,
   вписать себя в `extensions.channels.max-messenger/main.admins`, запустить `coddy serve`.
4. Написать боту в MAX.

## Документация

| Документ | О чём |
|---|---|
| [docs/ru/installation.md](docs/ru/installation.md) | Что нужно, откуда взять Coddy и пакет, сборка, подключение, первый запуск, обновление, разбор неполадок. |
| [docs/ru/certificate.md](docs/ru/certificate.md) | Корневой сертификат Минцифры: зачем нужен, откуда берётся, как пакет его использует, как поставить в систему. |
| [docs/ru/max-bot.md](docs/ru/max-bot.md) | Как завести бота MAX и получить токен: кому доступно, где, лимиты, модерация, как узнать свой id. |
| [docs/ru/configuration.md](docs/ru/configuration.md) | Все настройки: `extensions.packages`, политика канала (`admins`, `chats`, `access`, `workspace`, `presentation`, `resume_all`), тексты из манифеста, лимиты, возможности. |
| [docs/ru/architecture.md](docs/ru/architecture.md) | Как устроено: хост и гость, протокол, файлы, что остаётся на диске. |

## Лицензия и авторы

MIT — см. [LICENSE](LICENSE).

Основано на [Coddy](https://github.com/coddy-project/coddy-agent) Павла Рыкова и на примере
мессенджера MAX из [coddy-project/coddy-extentions](https://github.com/coddy-project/coddy-extentions).
