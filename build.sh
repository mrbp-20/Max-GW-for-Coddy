#!/usr/bin/env bash
# Собирает пакет расширения MAX для Coddy: build/max.zip.
# Нужен Go (см. go.mod: go 1.26, toolchain go1.27.5) и Python 3 для упаковки ZIP.
set -euo pipefail

root="$(cd "$(dirname "$0")" && pwd)"
out="$root/build"
python="${PYTHON:-python3}"
pkg="$root/max"
stage="$out/max"

mkdir -p "$stage"

echo "building max"
(
  cd "$pkg"
  GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 GOWORK=off env -u GOFLAGS \
    go build -trimpath -buildvcs=false -buildmode=c-shared -ldflags="-s -w" \
    -o "$stage/backend.wasm" .
)

cp "$pkg/manifest.json" "$stage/manifest.json"
assets=(manifest.json backend.wasm)
if [ -f "$pkg/mincifry-root.crt" ]; then
  cp "$pkg/mincifry-root.crt" "$stage/mincifry-root.crt"
  assets+=(mincifry-root.crt)
fi

(
  cd "$stage"
  # Хост одобряет пакет по отпечатку ZIP, поэтому отметки времени не должны его
  # менять: файлы кладутся с фиксированной датой.
  "$python" - "$out/max.zip" "${assets[@]}" <<'PYTHON'
import sys
from pathlib import Path
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

with ZipFile(sys.argv[1], "w") as archive:
    for name in sys.argv[2:]:
        info = ZipInfo(name, date_time=(2026, 1, 1, 0, 0, 0))
        info.compress_type = ZIP_DEFLATED
        archive.writestr(info, Path(name).read_bytes())
PYTHON
)

echo "package is in $out/max.zip"
ls -l "$out/max.zip"
