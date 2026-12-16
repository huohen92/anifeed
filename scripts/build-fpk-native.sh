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
if ! command -v musl-gcc >/dev/null 2>&1; then
  echo "musl-gcc is required (Debian: apt install musl-tools)" >&2
  exit 1
fi

BINARY_VERSION="${BINARY_VERSION:-0.3.18}"
VERSION="$(sed -n 's/^version[[:space:]]*=[[:space:]]*//p' fpk-native/manifest | head -n 1 | tr -d '[:space:]')"
[ -n "$VERSION" ] || { echo "cannot read version from fpk-native/manifest" >&2; exit 1; }

export CGO_ENABLED=1 GOOS=linux GOARCH=amd64
export CC=musl-gcc
${GO:-go} build -trimpath \
  -ldflags "-s -w -extldflags -static -X github.com/huohen92/anifeed/version.Version=${BINARY_VERSION}" \
  -o fpk-native/app/bin/anifeed .

mkdir -p dist
"$FNPACK_BIN" build "${SIGN_ARGS[@]}" --directory fpk-native
mv -f anifeed.fpk "dist/AniFeed-${VERSION}-x86-native.fpk"
echo "built: dist/AniFeed-${VERSION}-x86-native.fpk"
