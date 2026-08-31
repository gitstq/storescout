#!/usr/bin/env bash
# Cross-compile StoreScout for every supported OS/architecture, package each
# build into a .tar.gz (Unix) or .zip (Windows), and emit SHA256 checksums.
# Uses only the Go toolchain + tar; zip falls back to python3 when `zip` is absent.
set -euo pipefail

VERSION="${VERSION:-1.0.0}"
MODULE="github.com/gitstq/storescout/internal/cli"
LDFLAGS="-s -w -X ${MODULE}.Version=${VERSION}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST="${ROOT}/dist"
STAGE="$(mktemp -d)"
trap 'rm -rf "${STAGE}"' EXIT

# target triples: goos/goarch/archive
TARGETS=(
  "linux amd64 tar.gz"
  "linux arm64 tar.gz"
  "darwin amd64 tar.gz"
  "darwin arm64 tar.gz"
  "windows amd64 zip"
  "windows arm64 zip"
)

rm -rf "${DIST}"
mkdir -p "${DIST}"

echo "==> Building StoreScout v${VERSION} for ${#TARGETS[@]} targets"
for triple in "${TARGETS[@]}"; do
  read -r GOOS GOARCH FMT <<<"${triple}"
  NAME="storescout_${VERSION}_${GOOS}_${GOARCH}"
  OUTDIR="${STAGE}/${NAME}"
  mkdir -p "${OUTDIR}"
  BIN="storescout"
  [ "${GOOS}" = "windows" ] && BIN="storescout.exe"
  echo "    - ${GOOS}/${GOARCH}"
  CGO_ENABLED=0 GOOS="${GOOS}" GOARCH="${GOARCH}" \
    go build -trimpath -ldflags "${LDFLAGS}" -o "${OUTDIR}/${BIN}" "${ROOT}"
  cp "${ROOT}/LICENSE" "${OUTDIR}/"
  cp "${ROOT}/README.md" "${OUTDIR}/" 2>/dev/null || true

  if [ "${FMT}" = "zip" ]; then
    ARCHIVE="${DIST}/${NAME}.zip"
    if command -v zip >/dev/null 2>&1; then
      (cd "${STAGE}" && zip -qr "${ARCHIVE}" "${NAME}")
    else
      python3 - "$STAGE" "$NAME" "$ARCHIVE" <<'PY'
import os, sys, zipfile
stage, name, out = sys.argv[1], sys.argv[2], sys.argv[3]
with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
    base = os.path.join(stage, name)
    for root, _, files in os.walk(base):
        for f in files:
            full = os.path.join(root, f)
            z.write(full, os.path.relpath(full, stage))
PY
    fi
  else
    ARCHIVE="${DIST}/${NAME}.tar.gz"
    tar -C "${STAGE}" -czf "${ARCHIVE}" "${NAME}"
  fi
done

echo "==> Generating SHA256SUMS.txt"
(cd "${DIST}" && sha256sum * > SHA256SUMS.txt)

echo "==> Artifacts in ${DIST}:"
ls -lh "${DIST}"
