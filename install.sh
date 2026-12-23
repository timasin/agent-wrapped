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
  revision=0bbb83bff42545fcf3077cb7adade0d67c905727
  case "$target" in
    darwin-amd64) expected=63fa0fdfe9102df803196bc803a160fcbe22df975e3da93b90056b1f0aecee87 ;;
    darwin-arm64) expected=152f9f6a4fa329b01ac43fbcdb127062878a21d84918ae232e5f5bb7b5292e4b ;;
    linux-amd64) expected=523d41bae919dca16bc3aad31fd54f04367de105789fae60391839e97c172099 ;;
    linux-arm64) expected=92bd8cc2570bc9dd01610dbe7814f04aed227d0db5c5f2c3c47ee5896e88c729 ;;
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
