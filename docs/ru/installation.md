# Установка шлюза MAX для Coddy

Шлюз — это пакет-расширение `max.zip`. Ставятся две вещи: сам Coddy (из его репозитория — этот
проект не копия Coddy) и этот пакет.

## Что понадобится

| Что нужно | Зачем |
|---|---|
| **Coddy 1.4.106 или новее с каналами-расширениями API 3** | Шлюз встраивается в каналы-расширения; в более старых сборках нет `extensions.packages`. Каналы поддерживаются с 1.4.97, а исправления, на которые опирается шлюз, вошли в 1.4.106. Проверено на Coddy 1.5.15: API каналов с 1.4.106 не менялся. |
| **Go 1.26 или новее** | Собрать Coddy или этот пакет. В `go.mod` указан набор инструментов `go1.27.5`. Скачать: <https://go.dev/dl/> |
| **Python 3** | Нужен только `build.sh` — упаковать ZIP. |
| **Git** | Клонировать оба репозитория. |
| **Токен бота MAX** | Как получить — в [инструкции по созданию бота](max-bot.md). |
| **Ваш ID пользователя MAX** | Вписывается в `admins`. Как найти — в [этом разделе](max-bot.md#как-узнать-свой-id). |

## Откуда взять Coddy

```sh
git clone https://github.com/coddy-project/coddy-agent.git
cd coddy-agent
git describe --tags --always        # должно быть 1.4.106 или новее
```

Собирайте Coddy так, как написано в его README (`go build ./cmd/coddy/` — добавьте теги сборки для
тех поверхностей, которыми пользуетесь). Каналу-расширению особый тег не нужен: каналы входят в
ядро, а расширение — это пакет, а не тег.

## Откуда взять пакет

Можно скачать `max.zip` из выпуска этого репозитория или собрать самому:

```sh
git clone https://github.com/mrbp-20/Max-GW-for-Coddy.git
git clone https://github.com/coddy-project/coddy-agent.git     # рядом: ../coddy-agent

cd Max-GW-for-Coddy
bash build.sh                 # → build/max.zip
```

Модуль берёт `sdk/messenger` из соседнего клона `coddy-agent` — поэтому два репозитория должны лежать
рядом. Скрипт собирает `max/backend.wasm` под `wasip1/wasm` и упаковывает `manifest.json`,
`backend.wasm` и `mincifry-root.crt` в `build/max.zip`.

Проверить, что получилось:

```sh
unzip -l build/max.zip        # manifest.json, backend.wasm, mincifry-root.crt
```

## Шаг 1. Токен

Создайте файл `<CODDY_HOME>/.env` (по умолчанию `~/.coddy/.env` в Linux и
`C:\Users\<имя>\.coddy\.env` в Windows) и положите туда токен бота:

```
MAX_BOT_TOKEN=<токен с партнёрской платформы MAX>
```

Закройте файл от чужих глаз: `chmod 600 .env`. В `config.yaml` токен не пишут — в манифесте
объявлено `secret_env: ["MAX_BOT_TOKEN"]`, и значение подставляет сам Coddy.

## Шаг 2. config.yaml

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

Относительный `path` считается от каталога, где лежит `config.yaml`. Пакет включается сразу при
установке; `enabled: false` рядом с путём оставит его выключенным.

Для личной беседы с MAX больше ничего не нужно. Группы и более строгий доступ — в
[настройке](configuration.md).

## Шаг 3. Проверка до запуска

```sh
coddy serve --dry-run --test-config
```

Команда читает конфиг, список пакетов и политику, ничего не запуская. Отсутствующий пакет или
неверный `admins` видны здесь, а не после перезапуска.

## Шаг 4. Запуск

```sh
coddy serve
```

Первая строка скажет, где открывается веб-интерфейс (по умолчанию `http://127.0.0.1:12345`). В
журнале ищите строку канала:

```
msg="extension messenger channel starting" channel=max-messenger/main
```

После неё напишите боту в MAX в личную беседу: сообщение станет ходом, а ответ вернётся в чат.

Для постоянной работы — демон:

```sh
coddy serve --daemon
coddy serve status
coddy serve restart
coddy serve stop
```

В Linux `coddy serve install` поставит и запустит пользовательский юнит systemd; в Windows —
штатную службу Windows.

## Шаг 5. Группы (необязательно)

Группы не работают, пока для них ничего не перечислено: решает `default_access` политики канала. Для
группы добавьте её `chat_id` в `chats` с нужным доступом:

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

Добавьте бота в группу из MAX. Каталоги бот сам **не** создаёт и не открывает: `workspace` должен
уже существовать, путь — абсолютный. Когда бота добавляют в группу, он присылает каждому админу
канала письмо с `chat_id` группы — этот номер и вписывают в `chats`. Подробно — в
[настройке](configuration.md).

## Обновление

1. Соберите (или скачайте) новый `max.zip`.
2. Остановите Coddy (или просто перезапустите — пакет читается при старте).
3. Замените файл, на который указывает `extensions.packages`.

Установленный пакет одобрен **по отпечатку**: Coddy никогда не подменит его другими байтами за вашей
спиной. При старте он напечатает предупреждение

```
extension "max-messenger" is already installed with a different digest (...)
```

и оставит старый. Чтобы поставить новый пакет, сначала уберите старую запись каталога:

- **Настройки → Расширения** в веб-интерфейсе; либо
- при остановленном Coddy удалите `<CODDY_HOME>/extensions/max-messenger.json` (каталог лежит в
  `<CODDY_HOME>/extensions/`) и запустите снова.

Затем `coddy serve --dry-run --test-config` и перезапуск.

## Если что-то пошло не так

| Что видно | Причина | Что делать |
|---|---|---|
| `x509: certificate signed by unknown authority` | Корня Минцифры нет в пакете или на него не указывает `net.ca_file` | См. [certificate.md](certificate.md); проверить, что в `max.zip` лежит `mincifry-root.crt` |
| `forbidden: backend.net.hosts does not name <хост>` | MAX перевёл вызов на хост не из списка | Добавить его в `net.hosts` в `max/manifest.json` и пересобрать |
| В журнале нет строки `extension messenger channel starting` | Пакет не перечислен, путь неверный или Coddy слишком старый | Проверить `extensions.packages`, `--dry-run --test-config`, версию Coddy |
| Бот вообще не отвечает | Неверный токен | `coddy serve --dry-run --test-config`; в журнале будет назван отказанный запрос |
| Бот молчит в группе | `default_access: deny` и записи для этого чата нет, либо `access: admins`, а вас нет в `admins` | См. [configuration.md](configuration.md) |
| Команды отвечают «это для админов» | Вашего id нет в `admins` | Вписать числовой id MAX в `admins` |
| После обновления предупреждение о другом отпечатке | Старая запись каталога всё ещё установлена | Убрать её (Настройки → Расширения или `<CODDY_HOME>/extensions/max-messenger.json`) и перезапустить |
| При сборке `permission denied` или падают тесты | Нет `../coddy-agent` или он не той версии | Клонировать Coddy рядом с этим репозиторием, версия 1.4.106 или новее |

Журнал Coddy — в `<CODDY_HOME>/logs/` (по умолчанию `~/.coddy/logs`), в Windows — там же, в домашнем
каталоге пользователя.
