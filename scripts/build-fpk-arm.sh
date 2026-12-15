#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

FNPACK_BIN="${FNPACK:-}"
if [ -z "$FNPACK_BIN" ]; then
  for candidate in .signing/fnpack-1.3.4 .signing/fnpack; do
    if [ -x "$candidate" ]; then FNPACK_BIN="$candidate"; break; fi
  done
fi
if [ -z "$FNPACK_BIN" ]; then FNPACK_BIN="$(command -v fnpack || true)"; fi
if [ -z "$FNPACK_BIN" ]; then
  echo "fnpack is required: https://developer.fnnas.com/docs/cli/fnpack" >&2
  exit 1
fi
if ! "$FNPACK_BIN" build --help 2>&1 | grep -q -- '--cert'; then
  echo "fnpack 1.3.4+ is required for signed FPK builds: https://developer.fnnas.com/docs/cli/fnpack" >&2
  exit 1
fi
SIGN_ARGS=()
if [ -f "${FNPACK_KEY:-.signing/developer.key}" ] && [ -f "${FNPACK_CERT:-.signing/developer.crt}" ]; then
  SIGN_ARGS=(--key "${FNPACK_KEY:-.signing/developer.key}" --cert "${FNPACK_CERT:-.signing/developer.crt}")
fi
if ! command -v aarch64-linux-gnu-gcc >/dev/null 2>&1; then
  echo "aarch64-linux-gnu-gcc is required (Debian: apt install gcc-aarch64-linux-gnu libc6-dev-arm64-cross)" >&2
  exit 1
fi

BINARY_VERSION="${BINARY_VERSION:-0.3.16}"
VERSION="$(sed -n 's/^version[[:space:]]*=[[:space:]]*//p' fpk-native/manifest | head -n 1 | tr -d '[:space:]')"
[ -n "$VERSION" ] || { echo "cannot read version from fpk-native/manifest" >&2; exit 1; }

WORK=".build/fpk-arm"
rm -rf "$WORK"
mkdir -p .build
cp -a fpk-native "$WORK"
sed -i 's/^platform=.*/platform=arm/' "$WORK/manifest"

export CGO_ENABLED=1 GOOS=linux GOARCH=arm64
export CC=aarch64-linux-gnu-gcc
${GO:-go} build -tags netgo,osusergo,sqlite_omit_load_extension -trimpath \
  -ldflags "-s -w -extldflags -static -X github.com/huohen92/anifeed/version.Version=${BINARY_VERSION}" \
  -o "$WORK/app/bin/anifeed" .
chmod 0755 "$WORK/app/bin/anifeed"

mkdir -p dist
rm -f anifeed.fpk
"$FNPACK_BIN" build "${SIGN_ARGS[@]}" --directory "$WORK"
mv -f anifeed.fpk "dist/AniFeed-${VERSION}-arm-native.fpk"
echo "built: dist/AniFeed-${VERSION}-arm-native.fpk"
