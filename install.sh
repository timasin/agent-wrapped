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
  revision=b87471e54ef3071a4504169893659c7f4abf0d0c
  case "$target" in
    darwin-amd64) expected=38c307d11c8ebdce7f53e279bd83618955b05a7e9373e31939dadce3e6acee93 ;;
    darwin-arm64) expected=f464acc2f569ebec2f2c0e59934e965724996b3cd4a958aac33fa8cc0fb6e052 ;;
    linux-amd64) expected=a3aa02195a3d1375c5fa19c80e2fddf3f4358dc13a314cce492ec23942191b32 ;;
    linux-arm64) expected=03ee78f1717f52e1bb6785e9e762f9b52188e3d4c07cc985ef8d8e66651a5441 ;;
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
