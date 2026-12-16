# Корневой сертификат Минцифры

MAX отдаёт Bot API по TLS с цепочкой, корень которой — **Russian Trusted Root CA**, корневой
сертификат Минцифры России. В обычных хранилищах операционных систем и браузеров этого корня нет,
поэтому запрос к `https://platform-api2.max.ru` заканчивается ошибкой

```
x509: certificate signed by unknown authority
```

если только этот корень не указан явно. Это то самое место, где рабочий бот ломается чаще всего,
поэтому здесь описано всё: и что пакет уже делает сам, и что делать, если не сработало.

## Что пакет уже делает

Ставить что-либо в операционную систему для работы расширения не нужно:

- сертификат лежит в этом репозитории как `max/mincifry-root.crt` и попадает в `max.zip` рядом с
  `manifest.json` и `backend.wasm`;
- манифест ссылается на него:

  ```json
  "backend": {
    "type": "wazero",
    "entry": "backend.wasm",
    "abi": 1,
    "secret_env": ["MAX_BOT_TOKEN"],
    "net": {
      "hosts": ["platform-api2.max.ru", "iu.oneme.ru", "i.oneme.ru", "fu.oneme.ru", "oneme.ru"],
      "ca_file": "mincifry-root.crt"
    }
  }
  ```

- хост добавляет сертификаты из `net.ca_file` к системным корням **только для этого бэкенда**
  (документация Coddy, `docs/features/extensions.md`: «A PEM bundle inside the package. Its
  certificates join the system roots for the requests of this backend only»).

То есть свежий `max.zip` работает сразу. Всё остальное на этой странице — для случаев, когда не
сработало, и для тех, кто хочет, чтобы сертификату доверяла вся система.

## Сертификат

| | |
|---|---|
| Файл в репозитории | `max/mincifry-root.crt` (2057 байт) |
| В `max.zip` | `mincifry-root.crt` |
| Формат | PEM, один блок (`-----BEGIN CERTIFICATE-----`) |
| Субъект | `C=RU, O=The Ministry of Digital Development and Communications, CN=Russian Trusted Root CA` |
| Издатель | он же (это корень) |
| Отпечаток SHA-256 | `D2:6D:2D:02:31:B7:C3:9F:92:CC:73:85:12:BA:54:10:35:19:E4:40:5D:68:B5:BD:70:3E:97:88:CA:8E:CF:31` |
| Действует с | 2022-03-01 21:04:15 UTC |
| Действует по | 2032-02-27 21:04:15 UTC |

## Откуда он берётся (официальный источник)

Минцифры публикует корень на Госуслугах:

<https://gu-st.ru/content/lending/russian_trusted_root_ca_pem.crt>

Проверить самому:

```sh
curl -sSLO https://gu-st.ru/content/lending/russian_trusted_root_ca_pem.crt
openssl x509 -in russian_trusted_root_ca_pem.crt -noout -subject -dates -fingerprint -sha256
```

Отпечаток должен совпасть с таблицей. Файл в этом репозитории — тот же сертификат; от скачанного он
отличается только пробелами и переносами строк.

Есть и промежуточный сертификат — **Russian Trusted Sub CA**; серверы обычно присылают его вместе со
своим. Отдельным якорем он не нужен: доверия к корню достаточно.

## Когда не работает: признаки и что они значат

| Сообщение | Что это значит | Что делать |
|---|---|---|
| `x509: certificate signed by unknown authority` | Цепочке не доверено: в манифесте не указан `ca_file`, файла нет в пакете или это не тот корень | Проверить `net.ca_file` и что `mincifry-root.crt` лежит внутри `max.zip` (см. ниже) |
| `forbidden: backend.net.hosts does not name <хост>` | Запрос ушёл на хост вне списка `net.hosts` | Добавить хост в `net.hosts` в `max/manifest.json` и пересобрать пакет |
| `tls: failed to verify certificate` после замены файла | Не тот файл или не та кодировка (см. ниже про DER) | Пересохранить в PEM |
| Отказ появился после включения VPN или антивируса с проверкой TLS | Прокси подменяет цепочку своей | Отключить проверку TLS для хостов MAX либо добавить корень прокси в `ca_file` |

## Танцы с бубном: что реально идёт не так

1. **DER вместо PEM.** Минцифры раздаёт и `.cer` (DER). Файл, начинающийся с
   `-----BEGIN CERTIFICATE-----`, — это PEM; всё остальное — DER. Перевести:

   ```sh
   openssl x509 -inform DER -in mincifry-root.cer -out mincifry-root.crt
   ```

2. **В файле больше одного сертификата.** Якорем должен быть корень (Russian Trusted Root CA).
   Файл из нескольких блоков допустим, но проверьте, что корень среди них:

   ```sh
   grep -c 'BEGIN CERTIFICATE' mincifry-root.crt
   ```

3. **Windows добавляет свою кодировку.** Если сохранить сертификат Блокнотом в Windows, следите,
   чтобы не получилась UTF-16 или BOM: читалке PEM нужен ASCII. Скачивайте файл `curl`'ом и не
   открывайте редактором, который умеет его пересохранить.

4. **Хост платформы не в списке.** Когда адаптер только начинали поднимать, выгрузка файлов шла на
   `fu.oneme.ru`, которого в `net.hosts` не было, и прилетало
   `forbidden: backend.net.hosts does not name fu.oneme.ru`. Рабочий список — тот, что в манифесте
   выше. Если MAX переведёт загрузки на другой хост, это же сообщение его назовёт: добавьте и
   пересоберите.

5. **Сертификат истёк.** Корень действует до 2032-02-27. Когда его заменят, возьмите новый с той же
   страницы, сверьте отпечаток и замените `max/mincifry-root.crt`.

6. **Это вообще не корень Минцифры.** Russian Trusted Root CA — не то же самое, что сертификат
   пользователя на Госуслугах или сертификаты подписи НУЦ Минцифры. Якорь для TLS MAX — только
   корень, названный выше.

7. **Не путать со старым шлюзом-слоем.** Первое поколение шлюза MAX (слой поверх Coddy, а не
   расширение) брало путь в `gateways.max.ca_file`. Это расширение берёт сертификат из своего
   манифеста (`backend.net.ca_file`), настраивать нечего.

## Как проверить цепочку руками

```sh
openssl s_client -connect platform-api2.max.ru:443 -servername platform-api2.max.ru \
  -CAfile mincifry-root.crt -verify_return_error </dev/null 2>&1 | grep -E 'Verify return code|subject='
```

`Verify return code: 0 (ok)` значит, что корень из вашего файла — тот самый якорь, который нужен
цепочке сервера.

## Установка в систему (необязательно)

Нужна, только если с MAX с той же машины говорит что-то кроме Coddy — `curl`, скрипт на Python,
браузер. Самому расширению это не нужно.

**Linux (Debian, Ubuntu):**

```sh
sudo cp mincifry-root.crt /usr/local/share/ca-certificates/mincifry-root.crt
sudo update-ca-certificates
```

**Linux (Fedora, RHEL, CentOS Stream):**

```sh
sudo cp mincifry-root.crt /etc/pki/ca-trust/source/anchors/mincifry-root.crt
sudo update-ca-trust
```

**Windows (от администратора):**

```powershell
certutil -addstore -f Root mincifry-root.crt
```

или двойной щелчок по файлу → «Установить сертификат» → «Доверенные корневые центры
сертификации».

У браузера своё хранилище доверия: Firefox и Chrome в Linux могут всё ещё ругаться, пока
системное хранилище им не включено или сертификат не импортирован в сам браузер.
