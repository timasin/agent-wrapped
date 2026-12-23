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
  revision=d7fe464a8cd198429b53afd1e2d3c8bc819d5bda
  case "$target" in
    darwin-amd64) expected=ee218e18bf3a810427b69b2f424f1bbb71a8299d95db1e2a04c5d3bde09735f0 ;;
    darwin-arm64) expected=67a3d8b23875d8bf412b8e7285d8e3e3f5dc4a155ccc16a71f9485fbc034c5d8 ;;
    linux-amd64) expected=e9e9b57f85300549c42d9148db0735936142eae5c4545fa96c8b1bbf9a62f4c9 ;;
    linux-arm64) expected=3810d479c73bc0a64f639b17990b227229cb20ae9adadd07b76e97d40ccaa3ae ;;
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
