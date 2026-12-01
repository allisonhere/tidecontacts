#!/bin/sh
# Install the latest TideContacts release into ~/.local/bin (no sudo).
#   curl -fsSL https://raw.githubusercontent.com/allisonhere/tidecontacts/main/install.sh | sh
# Set INSTALL_DIR to use another directory. The download is checked against the
# release's SHA256SUMS, and the new binary must run before the old one is replaced.
set -e

REPO="allisonhere/tidecontacts"
BINARY="tidecontacts"
if [ -z "${INSTALL_DIR:-}" ]; then
  [ -n "${HOME:-}" ] || { echo "HOME is not set; set INSTALL_DIR" >&2; exit 1; }
  INSTALL_DIR="${HOME}/.local/bin"
fi

info() { printf '  -> %s\n' "$1"; }
ok()   { printf '  ok %s\n' "$1"; }
fail() { printf '  !! %s\n' "$1" >&2; exit 1; }

case "$(uname -s)" in
  Linux*)  OS="linux" ;;
  Darwin*) OS="darwin" ;;
  *) fail "Unsupported OS: $(uname -s)" ;;
esac
case "$(uname -m)" in
  x86_64|amd64)  ARCH="x86_64" ;;
  aarch64|arm64) ARCH="aarch64" ;;
  *) fail "Unsupported architecture: $(uname -m)" ;;
esac
ASSET="${BINARY}-${OS}-${ARCH}"
BASE="https://github.com/${REPO}/releases/latest/download"

TMP=$(mktemp -d)
INSTALL_TMP=""
cleanup() { rm -rf "$TMP"; [ -z "$INSTALL_TMP" ] || rm -f "$INSTALL_TMP"; }
trap cleanup EXIT
trap 'cleanup; exit 130' INT
trap 'cleanup; exit 143' TERM

info "Downloading ${ASSET}.tar.gz"
curl -fsSL -o "${TMP}/${ASSET}.tar.gz" "${BASE}/${ASSET}.tar.gz" ||
  fail "No release asset at ${BASE}/${ASSET}.tar.gz (is there a release yet? https://github.com/${REPO}/releases)"
curl -fsSL -o "${TMP}/SHA256SUMS" "${BASE}/SHA256SUMS" ||
  fail "The release has no SHA256SUMS; refusing to install an unverified download"

WANT=$(awk -v f="${ASSET}.tar.gz" '{ n=$2; sub(/^\*/, "", n) } n == f { print $1 }' "${TMP}/SHA256SUMS")
[ -n "$WANT" ] || fail "SHA256SUMS does not list ${ASSET}.tar.gz"
if command -v sha256sum >/dev/null 2>&1; then
  GOT=$(sha256sum "${TMP}/${ASSET}.tar.gz" | awk '{ print $1 }')
else
  GOT=$(shasum -a 256 "${TMP}/${ASSET}.tar.gz" | awk '{ print $1 }')
fi
[ "$GOT" = "$WANT" ] || fail "Checksum mismatch for ${ASSET}.tar.gz (expected ${WANT}, got ${GOT})"
ok "Checksum verified"

tar -xzf "${TMP}/${ASSET}.tar.gz" -C "$TMP" || fail "Could not extract the archive"
[ -f "${TMP}/${ASSET}" ] || fail "The archive does not contain ${ASSET}"
chmod +x "${TMP}/${ASSET}"
"${TMP}/${ASSET}" --version >/dev/null 2>&1 || fail "The downloaded binary does not run; existing install left untouched"

mkdir -p "$INSTALL_DIR" 2>/dev/null || fail "Could not create ${INSTALL_DIR}; set INSTALL_DIR"
[ -w "$INSTALL_DIR" ] || fail "${INSTALL_DIR} is not writable; set INSTALL_DIR"
INSTALL_TMP="${INSTALL_DIR}/.${BINARY}.tmp.$$"
install -m 0755 "${TMP}/${ASSET}" "$INSTALL_TMP" || fail "Could not stage the binary in ${INSTALL_DIR}"
VERSION=$("$INSTALL_TMP" --version 2>/dev/null) || fail "The staged binary does not run; existing install left untouched"
mv -f "$INSTALL_TMP" "${INSTALL_DIR}/${BINARY}"
INSTALL_TMP=""
ok "Installed ${VERSION} to ${INSTALL_DIR}/${BINARY}"

# An earlier copy earlier on PATH would still run instead of this one.
OLD=$(command -v "$BINARY" 2>/dev/null || true)
if [ -n "$OLD" ] && [ "$OLD" != "${INSTALL_DIR}/${BINARY}" ]; then
  printf '  !! %s comes first on your PATH and will run instead.\n     Remove it: sudo rm -f %s\n' "$OLD" "$OLD"
fi
case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *) printf '  !! %s is not on your PATH; add it to your shell profile.\n' "$INSTALL_DIR" ;;
esac
