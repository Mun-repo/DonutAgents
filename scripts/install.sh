#!/bin/sh
# Donut Agents installer for macOS and Linux.
#   curl -fsSL https://raw.githubusercontent.com/Mun-repo/DonutAgents/main/scripts/install.sh | sh
# Downloads the latest release, checks its SHA-256, and puts /donut in Claude Code. No sudo needed.
set -eu

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in darwin|linux) ;; *) echo "Unsupported system: $os" >&2; exit 1 ;; esac
case "$(uname -m)" in x86_64|amd64) arch=amd64 ;; arm64|aarch64) arch=arm64 ;; *) echo "Unsupported processor: $(uname -m)" >&2; exit 1 ;; esac

name="donut-$os-$arch"
base="https://github.com/Mun-repo/DonutAgents/releases/latest/download"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

printf '\n  Donut Agents\n  Downloading...\n'
curl -fsSL "$base/$name" -o "$tmp/donut"
curl -fsSL "$base/checksums.txt" -o "$tmp/sums"
want=$(grep " $name\$" "$tmp/sums" | awk '{print $1}')
if command -v sha256sum >/dev/null 2>&1; then got=$(sha256sum "$tmp/donut" | awk '{print $1}'); else got=$(shasum -a 256 "$tmp/donut" | awk '{print $1}'); fi
if [ -z "$want" ] || [ "$want" != "$got" ]; then echo "The download does not match its checksum. Nothing was installed." >&2; exit 1; fi

chmod +x "$tmp/donut"
"$tmp/donut" install
echo
