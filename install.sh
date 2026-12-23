#!/bin/sh
set -eu
install_and_run() {
  case "$(uname -s)" in
    Darwin) os=darwin ;;
    Linux) os=linux ;;
    *) echo "Use the npx command on Windows." >&2; exit 1 ;;
  esac
  case "$(uname -m)" in
    arm64|aarch64) arch=arm64 ;;
    x86_64|amd64) arch=amd64 ;;
    *) echo "Unsupported CPU architecture." >&2; exit 1 ;;
  esac
  target="$os-$arch"
  revision=fb636b7348c4268334b2f384d49eff91f78c93e1
  case "$target" in
    darwin-amd64) expected=ab3b4d972a3f44f98c758439506bd642210d7201c97c6ea14e8575f8673178ec ;;
    darwin-arm64) expected=a052a2a7b673ba5d6581a8b0d06e9cee0dcb5edbf08b259d2bb133a19502769d ;;
    linux-amd64) expected=efbbdb075bf8808dab350e7ea8c46f6fe9202d3f87fbc43354a10168f0bb4457 ;;
    linux-arm64) expected=2dafd884a74ed3609c34bdea881395481dd1eeeb0202a38b66176c4cbededbf6 ;;
  esac
  dir="$HOME/.local/bin"
  mkdir -p "$dir"
  tmp=$(mktemp -d "$dir/.wrapped.XXXXXXXX")
  trap 'rm -rf "$tmp"' EXIT
  curl -fsSL --max-time 90 "https://raw.githubusercontent.com/timasin/agent-wrapped/$revision/$target.gz" -o "$tmp/cli.gz"
  if command -v sha256sum >/dev/null; then
    actual=$(sha256sum "$tmp/cli.gz")
  else
    actual=$(shasum -a 256 "$tmp/cli.gz")
  fi
  if [ "${actual%% *}" != "$expected" ]; then
    echo "CLI checksum mismatch. Download discarded." >&2
    exit 1
  fi
  gzip -dc "$tmp/cli.gz" > "$tmp/agent-wrapped"
  chmod 755 "$tmp/agent-wrapped"
  mv -f "$tmp/agent-wrapped" "$dir/agent-wrapped"
  echo "Installed $dir/agent-wrapped" >&2
  "$dir/agent-wrapped" "$@"
}
install_and_run "$@"
