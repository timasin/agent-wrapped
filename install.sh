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
  revision=cad64ba98f121efdb23a6d6bd2a09c237bd9ddc7
  case "$target" in
    darwin-amd64) expected=0cd8958606cacd2b8f8c10c10311b22a3a313eb3b643fb0420ab7e0301ae6740 ;;
    darwin-arm64) expected=6123d43e9571b3acfbb5d83dfd4edc681fbe35a9d958c4d90440b964fdc97c76 ;;
    linux-amd64) expected=e228fba69f9408915fdf14fa85b731f26fbf8ae05cdf45db28b5ec4374eb6850 ;;
    linux-arm64) expected=310e4638626ff281d27a52b56afcbd85a3cd71d2ff991ba6c9b1742f52ac1143 ;;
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
