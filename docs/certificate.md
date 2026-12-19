# The Минцифры root certificate

MAX serves its Bot API over TLS, and that chain ends at the **Russian Trusted Root CA** — the root
certificate of the Russian Ministry of Digital Development (Минцифры). That root is not in the usual
system and browser stores, so a request to `https://platform-api2.max.ru` fails with

```
x509: certificate signed by unknown authority
```

unless the root is named explicitly. This is the most common place where a working bot breaks, so
this page covers it all: what the package already does, and what to do when that did not help.

## What the package already does

Nothing has to be installed into the system for the extension to work:

- the certificate lives in this repository as `max/mincifry-root.crt` and ends up in `max.zip` next to
  `manifest.json` and `backend.wasm`;
- the manifest points at it:

  ```json
  "backend": {
    "type": "wazero",
    "entry": "backend.wasm",
    "abi": 1,
    "secret_env": ["MAX_BOT_TOKEN"],
    "net": {
      "hosts": ["platform-api2.max.ru", "iu.oneme.ru", "i.oneme.ru", "fu.oneme.ru", "fd.oneme.ru", "oneme.ru"],
      "ca_file": "mincifry-root.crt"
    }
  }
  ```

- the host adds the certificates from `net.ca_file` to the system roots **for this backend only**
  (from Coddy's documentation, `docs/features/extensions.md`: "A PEM bundle inside the package. Its
  certificates join the system roots for the requests of this backend only").

A fresh `max.zip` therefore works out of the box. Everything below is for the cases when it did not
work, and for those who want the certificate trusted system-wide.

## The certificate

| | |
|---|---|
| File in the repository | `max/mincifry-root.crt` (2057 bytes) |
| In `max.zip` | `mincifry-root.crt` |
| Format | PEM, a single block (`-----BEGIN CERTIFICATE-----`) |
| Subject | `C=RU, O=The Ministry of Digital Development and Communications, CN=Russian Trusted Root CA` |
| Issuer | the same (it is the root) |
| SHA-256 fingerprint | `D2:6D:2D:02:31:B7:C3:9F:92:CC:73:85:12:BA:54:10:35:19:E4:40:5D:68:B5:BD:70:3E:97:88:CA:8E:CF:31` |
| Valid from | 2022-03-01 21:04:15 UTC |
| Valid to | 2032-02-27 21:04:15 UTC |

## Where it comes from

Минцифры publishes the root on Gosuslugi:

<https://gu-st.ru/content/lending/russian_trusted_root_ca_pem.crt>

Check it yourself:

```sh
curl -sSLO https://gu-st.ru/content/lending/russian_trusted_root_ca_pem.crt
openssl x509 -in russian_trusted_root_ca_pem.crt -noout -subject -dates -fingerprint -sha256
```

The fingerprint must match the table. The file in this repository is the same certificate; next to
the downloaded one it differs only in spaces and line breaks.

There is also an intermediate — **Russian Trusted Sub CA**; servers usually send it along with their
own leaf. It is not needed as a separate anchor: trusting the root is enough.

## When it does not work: symptoms and what they mean

| Message | What it means | What to do |
|---|---|---|
| `x509: certificate signed by unknown authority` | The chain is not trusted: the manifest has no `ca_file`, the file is missing from the package, or it is not that root | Check `net.ca_file` and that `mincifry-root.crt` is inside `max.zip` (see below) |
| `forbidden: backend.net.hosts does not name <host>` | A request went to a host outside `net.hosts` | Add the host to `net.hosts` in `max/manifest.json` and rebuild the package |
| `tls: failed to verify certificate` after replacing the file | Wrong file or wrong encoding (see below about DER) | Re-save as PEM |
| The failure appeared after turning on a VPN or TLS-inspecting antivirus | A proxy substitutes the chain with its own | Turn off TLS inspection for the MAX hosts, or add the proxy root to `ca_file` |

## Traps: what actually goes wrong

1. **DER instead of PEM.** Минцифры also publishes a `.cer` (DER). A file that starts with
   `-----BEGIN CERTIFICATE-----` is PEM; anything else is DER. Convert it:

   ```sh
   openssl x509 -inform DER -in mincifry-root.cer -out mincifry-root.crt
   ```

2. **More than one certificate in the file.** The anchor must be the root (Russian Trusted Root CA). A
   multi-block file is allowed, but check the root is among the blocks:

   ```sh
   grep -c 'BEGIN CERTIFICATE' mincifry-root.crt
   ```

3. **Windows changes the encoding.** If you save the certificate with Notepad on Windows, make sure
   it did not become UTF-16 or gain a BOM: a PEM reader wants ASCII. Download the file with `curl`
   and do not open it in an editor that may re-save it.

4. **A platform host is not in the list.** When the adapter was still being brought up, file uploads
   went to `fu.oneme.ru`, which was not in `net.hosts`, and we got
   `forbidden: backend.net.hosts does not name fu.oneme.ru`. The working list is the one in the
   manifest above. If MAX moves uploads to another host, the same message names it: add it and
   rebuild.

5. **The certificate expired.** The root is valid until 2032-02-27. When it is replaced, take the new
   one from the same page, compare the fingerprint and replace `max/mincifry-root.crt`.

6. **This is not the Минцифры root at all.** The Russian Trusted Root CA is not the same thing as a
   user certificate on Gosuslugi or the Минцифры signing certificates. The TLS anchor for MAX is only
   the root named above.

7. **Not to be confused with the old layer gateway.** The first-generation MAX gateway (a layer over
   Coddy, not an extension) took a path in `gateways.max.ca_file`. This extension takes the
   certificate from its own manifest (`backend.net.ca_file`) — there is nothing to configure.

## How to check the chain by hand

```sh
openssl s_client -connect platform-api2.max.ru:443 -servername platform-api2.max.ru \
  -CAfile mincifry-root.crt -verify_return_error </dev/null 2>&1 | grep -E 'Verify return code|subject='
```

`Verify return code: 0 (ok)` means the root in your file is the anchor the server's chain needs.

## Installing into the system (optional)

Only needed when something besides Coddy talks to MAX from the same machine — `curl`, a Python
script, a browser. The extension itself does not need it.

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

**Windows (as administrator):**

```powershell
certutil -addstore -f Root mincifry-root.crt
```

or double-click the file → "Install Certificate" → "Trusted Root Certification Authorities".

A browser keeps its own trust store: Firefox and Chrome on Linux may still complain until the system
store is enabled for them or the certificate is imported into the browser itself.
