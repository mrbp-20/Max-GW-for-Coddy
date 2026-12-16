# The Минцифры root certificate

MAX serves its Bot API over TLS with a certificate chain rooted at the **Russian Trusted Root CA** —
the root certificate of the Ministry of Digital Development of Russia (Минцифры). Ordinary operating
systems and browsers do not carry this root, so a request to `https://platform-api2.max.ru` ends with

```
x509: certificate signed by unknown authority
```

unless that root is trusted. This is the one piece that breaks a working bot more often than
anything else, so it is described here in full — including what the package already does for you.

## What the package already does

Nothing has to be installed into the operating system for the extension to work:

- the certificate lies in this repository as `max/mincifry-root.crt` and is packed into `max.zip`
  next to `manifest.json` and `backend.wasm`;
- the manifest points at it:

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

- the host joins the certificates of `net.ca_file` to the system roots **for this backend only**
  (Coddy docs, `docs/features/extensions.md`: «A PEM bundle inside the package. Its certificates join
  the system roots for the requests of this backend only»).

So a fresh `max.zip` works out of the box. The rest of this page is for the cases when it does not —
or when you want the certificate trusted by the whole system.

## The certificate

| | |
|---|---|
| File in this repository | `max/mincifry-root.crt` (2057 bytes) |
| In `max.zip` | `mincifry-root.crt` |
| Format | PEM, one block (`-----BEGIN CERTIFICATE-----`) |
| Subject | `C=RU, O=The Ministry of Digital Development and Communications, CN=Russian Trusted Root CA` |
| Issuer | the same (it is a root) |
| SHA-256 fingerprint | `D2:6D:2D:02:31:B7:C3:9F:92:CC:73:85:12:BA:54:10:35:19:E4:40:5D:68:B5:BD:70:3E:97:88:CA:8E:CF:31` |
| Valid from | 2022-03-01 21:04:15 UTC |
| Valid to | 2032-02-27 21:04:15 UTC |

## Where it comes from (the official source)

The Ministry publishes the root on Госуслуги:

<https://gu-st.ru/content/lending/russian_trusted_root_ca_pem.crt>

Check it yourself:

```sh
curl -sSLO https://gu-st.ru/content/lending/russian_trusted_root_ca_pem.crt
openssl x509 -in russian_trusted_root_ca_pem.crt -noout -subject -dates -fingerprint -sha256
```

The fingerprint must match the table above. The file kept in this repository is that same
certificate; it differs from the downloaded one only in whitespace and line breaks.

There is also an intermediate certificate, **Russian Trusted Sub CA**, which servers normally send
along with their own. It is not required as a separate anchor: trust in the root is enough.

## When it fails: the symptoms and their meaning

| Message | What it means | What to do |
|---|---|---|
| `x509: certificate signed by unknown authority` | The chain was not trusted: `ca_file` is not set in the manifest, the file is missing from the package, or it is not the right root | Check `net.ca_file` and that `mincifry-root.crt` is inside `max.zip` (see below) |
| `forbidden: backend.net.hosts does not name <host>` | A request went to a host outside the `net.hosts` list | Add the host to `net.hosts` in `max/manifest.json` and rebuild the package |
| `tls: failed to verify certificate` after you have changed the file | Wrong file or wrong encoding (see the DER note below) | Re-export to PEM |
| Failure appeared after you enabled a VPN or an antivirus with TLS inspection | The proxy replaces the chain with its own | Disable TLS inspection for the MAX hosts, or add the proxy's root to `ca_file` |

## The tambourine dance: what actually goes wrong

1. **DER instead of PEM.** The Ministry also distributes a `.cer` (DER-encoded) copy. A file that
   starts with `-----BEGIN CERTIFICATE-----` is PEM; anything else is DER. Convert:

   ```sh
   openssl x509 -inform DER -in mincifry-root.cer -out mincifry-root.crt
   ```

2. **More than one certificate in the file.** The anchor must be the root (Russian Trusted Root CA).
   A file with several blocks is fine but check that the root is among them:

   ```sh
   grep -c 'BEGIN CERTIFICATE' mincifry-root.crt
   ```

3. **Windows adds its own encoding.** If you save the certificate in Notepad on Windows, watch out
   for UTF-16 or BOM — the PEM reader needs ASCII. Download the file with `curl` and do not open it
   in a text editor that can save it again.

4. **A platform host you have not listed.** At the time this adapter was being brought up, MAX
   uploads arrived at `fu.oneme.ru`, which was not in `net.hosts` and was refused with
   `forbidden: backend.net.hosts does not name fu.oneme.ru`. The working list is the one in the
   manifest above. If MAX moves uploads to another host, the same message names it: add it and
   rebuild.

5. **The certificate has expired.** The root is valid until 2032-02-27. When it is replaced, take the
   new one from the same page, check the fingerprint and replace `max/mincifry-root.crt`.

6. **It is not the Минцифры root at all.** The Russian Trusted Root CA is not the same thing as the
   Госуслуги user certificate or the НУЦ Минцифры signing certificates. Only the root CA named above
   is the anchor for MAX's TLS.

7. **Do not confuse with the old gateway layer.** The first-generation MAX gateway (a Coddy overlay,
   not an extension) took the path in `gateways.max.ca_file`. This extension takes the certificate
   from its own manifest (`backend.net.ca_file`) and has nothing to configure.

## How to check that the chain is right, by hand

```sh
openssl s_client -connect platform-api2.max.ru:443 -servername platform-api2.max.ru \
  -CAfile mincifry-root.crt -verify_return_error </dev/null 2>&1 | grep -E 'Verify return code|subject='
```

`Verify return code: 0 (ok)` means the root in your file is the anchor the server's chain needs.

## Installing it into the system (optional)

Only needed if something besides Coddy talks to MAX from the same machine — `curl`, a Python
script, a browser you point at the API. The extension does not need this.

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

or double-click the file → «Установить сертификат» → «Доверенные корневые центры сертификации».

A browser keeps its own trust store: Firefox and Chrome on Linux may still complain unless the
system store is enabled for them or the certificate is imported into the browser itself.
