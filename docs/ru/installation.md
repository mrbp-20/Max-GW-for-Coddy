# Установка шлюза MAX для Coddy

Ставятся две вещи: сам Coddy (из своего репозитория — этот проект не копия Coddy) и пакет-расширение
`max.zip`.

## Что нужно

| Что | Зачем |
|---|---|
| **Coddy с каналами-расширениями (API 3)** — 1.4.97 или новее | Расширение встраивается в каналы; в более старых сборках нет `extensions.packages`. Исправления по issue #859–#865, #872, #874, #875 — в PR #870: нужна сборка, где он есть. |
| **Go 1.26 или новее** | собрать Coddy или этот пакет; `go.mod` просит набор инструментов `go1.27.5`. Скачать: <https://go.dev/dl/> |
| **Python 3** | только для `build.sh` — упаковать ZIP |
| **git** | клонировать оба репозитория |
| **Токен бота MAX** | см. [max-bot.md](max-bot.md) |
| **Ваш id пользователя в MAX** | вписывается в `admins`; см. [max-bot.md](max-bot.md#как-узнать-свой-id) |

## Откуда взять Coddy

```sh
git clone https://github.com/coddy-project/coddy-agent.git
cd coddy-agent
git describe --tags --always        # должно быть 1.4.97 или новее (либо коммит PR #870)
```

Собирайте Coddy, как написано в его README (`go build ./cmd/coddy/` — добавьте теги сборки для нужных
поверхностей). Самому каналу-расширению особый тег сборки не нужен: каналы входят в ядро, расширение
— это пакет, а не тег.

## Откуда взять пакет

Либо скачать `max.zip` из выпуска этого репозитория, либо собрать:

```sh
git clone https://github.com/mrbp-20/Max-GW-for-Coddy.git
git clone https://github.com/coddy-project/coddy-agent.git     # рядом: ../coddy-agent

cd Max-GW-for-Coddy
bash build.sh                 # → build/max.zip
```

Модуль берёт `sdk/messenger` из соседнего клона `coddy-agent` — поэтому два репозитория лежат рядом.
Скрипт собирает `max/backend.wasm` под `wasip1/wasm` и упаковывает `manifest.json`, `backend.wasm` и
`mincifry-root.crt` в `build/max.zip`.

Проверить сборку перед установкой:

```sh
unzip -l build/max.zip        # manifest.json, backend.wasm, mincifry-root.crt
```

## Шаг 1: токен

Создайте файл `<CODDY_HOME>/.env` (по умолчанию `~/.coddy/.env` в Linux,
`C:\Users\<имя>\.coddy\.env` в Windows) и положите туда токен бота:

```
MAX_BOT_TOKEN=<токен с партнёрской платформы MAX>
```

Файл держите закрытым (`chmod 600 .env`). Токен не вписывают в `config.yaml`: в манифесте объявлено
`secret_env: ["MAX_BOT_TOKEN"]`, значение подставляет хост.

## Шаг 2: config.yaml

Положите `max.zip` в постоянное место (например, `<CODDY_HOME>/packages/max.zip`) и добавьте в
`config.yaml`:

```yaml
extensions:
  packages:
    - path: packages/max.zip          # относительно config.yaml либо абсолютный путь
  channels:
    max-messenger/main:
      admins: ["123456789"]            # ваш числовой id в MAX (строкой)
```

Относительный `path` считается от каталога `config.yaml`. Пакет включается при установке;
`enabled: false` рядом с путём ставит его выключенным.

Больше для личной беседы с MAX ничего не нужно. Группы и более строгий доступ — в
[configuration.md](configuration.md).

## Шаг 3: проверка до запуска

```sh
coddy serve --dry-run --test-config
```

Читает конфиг, список пакетов и политику, ничего не поднимая. Отсутствующий пакет или неверный
`admins` видны здесь, а не после перезапуска.

## Шаг 4: запуск

```sh
coddy serve
```

Первая строка говорит, где открывается веб-интерфейс (по умолчанию `http://127.0.0.1:12345`). В
журнале ищите строку канала:

```
msg="extension messenger channel starting" channel=max-messenger/main
```

После неё напишите боту в MAX в личную беседу: сообщение становится ходом, ответ возвращается в чат.

Для постоянной работы — демон:

```sh
coddy serve --daemon
coddy serve status
coddy serve restart
coddy serve stop
```

В Linux `coddy serve install` ставит и запускает пользовательский юнит systemd; в Windows
регистрирует штатную службу Windows.

## Шаг 5: группы (необязательно)

Группы не включаются «по умолчанию» в том смысле, что для них ничего не перечислено: решает
`default_access` политики канала. Для группы добавьте её `chat_id` в `chats` с нужным доступом:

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

Добавьте бота в группу из MAX. Сам бот каталоги **не** создаёт и не открывает: `workspace` должен
существовать и быть абсолютным путём. При добавлении бота в группу он присылает каждому админу
канала письмо с `chat_id` группы — этот номер и вписывается в `chats`. Подробно —
[configuration.md](configuration.md).

## Обновление

1. Собрать (или скачать) новый `max.zip`.
2. Остановить Coddy (или просто перезапустить: пакет читается при старте).
3. Заменить файл, на который указывает `extensions.packages`.

Установленный пакет одобрен **по отпечатку**: Coddy никогда не подменяет пакет другими байтами за
спиной. При старте он печатает предупреждение

```
extension "max-messenger" is already installed with a different digest (...)
```

и оставляет старый. Чтобы поставить новый пакет, сначала уберите старую запись каталога:

- **Настройки → Расширения** в веб-интерфейсе; либо
- при остановленном Coddy удалить `<CODDY_HOME>/extensions/max-messenger.json` (каталог лежит в
  `<CODDY_HOME>/extensions/`) и запустить снова.

Затем `coddy serve --dry-run --test-config` и перезапуск.

## Разбор неполадок

| Что видно | Причина | Что делать |
|---|---|---|
| `x509: certificate signed by unknown authority` | Корня Минцифры нет в пакете или на него не указывает `net.ca_file` | См. [certificate.md](certificate.md); проверить, что в `max.zip` лежит `mincifry-root.crt` |
| `forbidden: backend.net.hosts does not name <хост>` | MAX перевёл вызов на хост не из списка | Добавить в `net.hosts` в `max/manifest.json`, пересобрать |
| В журнале нет строки `extension messenger channel starting` | Пакет не перечислен, путь неверный или Coddy слишком старый | Проверить `extensions.packages`, `--dry-run --test-config`, версию Coddy |
| Бот вообще не отвечает | Неверный токен | `coddy serve --dry-run --test-config`; в журнале будет назван отказанный запрос |
| Бот молчит в группе | `default_access: deny` и записи для этого чата нет, либо `access: admins`, а вы не в `admins` | См. [configuration.md](configuration.md) |
| Команды отвечают «это для админов» | Вашего id нет в `admins` | Вписать числовой id MAX в `admins` |
| После обновления предупреждение о другом отпечатке | Старая запись каталога всё ещё установлена | Убрать её (Настройки → Расширения или `<CODDY_HOME>/extensions/max-messenger.json`) и перезапустить |
| При сборке `permission denied` или падают тесты | Нет `../coddy-agent` или он не той версии | Клонировать Coddy рядом с этим репозиторием, версия 1.4.97+ (с #870) |

Журнал Coddy — в `<CODDY_HOME>/logs/` (по умолчанию `~/.coddy/logs`), в Windows — там же в домашнем
каталоге пользователя.
