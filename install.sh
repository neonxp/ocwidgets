#!/bin/sh
set -eu
REPO="neonxp/ocwidgets"
BASE="https://gitrepo.ru/${REPO}/releases/download"
BIN="ocwidgets"
DEST="${OCPROG_HOME:-$HOME/.local/bin}"
UA="git/2.52.0"

os=$(uname -s | tr 'A-Z' 'a-z')
case "$os" in
  linux) os=linux ;;
  darwin) os=darwin ;;
  *) echo "ocwidgets: неподдерживаемая ОС: $os" >&2; exit 1 ;;
esac
arch=$(uname -m)
case "$arch" in
  x86_64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "ocwidgets: неподдерживаемая архитектура: $arch" >&2; exit 1 ;;
esac

tag=$(curl -fsSL "https://gitrepo.ru/api/v1/repos/${REPO}/releases/latest" | sed -n 's/.*"tag_name":"\([^"]*\)".*/\1/p')
if [ -z "$tag" ]; then
  echo "ocwidgets: не удалось определить последнюю версию" >&2
  exit 1
fi

file="${BIN}_${tag#v}_${os}_${arch}.tar.gz"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "ocwidgets: скачиваю ${tag} (${os}/${arch})..."
curl -fsSL -A "$UA" -o "${tmp}/${file}" "${BASE}/${tag}/${file}"
curl -fsSL -A "$UA" -o "${tmp}/checksums.txt" "${BASE}/${tag}/checksums.txt"

want=$(awk -v f="$file" '$2==f{print $1}' "${tmp}/checksums.txt")
if command -v sha256sum >/dev/null 2>&1; then
  got=$(sha256sum "${tmp}/${file}" | cut -d' ' -f1)
else
  got=$(shasum -a 256 "${tmp}/${file}" | cut -d' ' -f1)
fi
if [ "$want" != "$got" ]; then
  echo "ocwidgets: контрольная сумма не совпала" >&2
  exit 1
fi

tar -xzf "${tmp}/${file}" -C "$tmp" "$BIN"
mkdir -p "$DEST"
mv "${tmp}/${BIN}" "${DEST}/${BIN}"
chmod +x "${DEST}/${BIN}"
echo "ocwidgets: установлен ${DEST}/${BIN} (${tag})"
case ":$PATH:" in
  *":$DEST:"*) ;;
  *) echo "ocwidgets: добавь $DEST в PATH" >&2 ;;
esac
