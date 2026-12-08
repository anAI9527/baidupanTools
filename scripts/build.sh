#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=common.sh
source "$SCRIPT_DIR/common.sh"

usage() {
  cat <<'EOF'
用法：scripts/build.sh <target|all>

目标：
  linux-amd64
  windows-amd64
  darwin-amd64
  darwin-arm64
  all

Linux 主机上的 all 会编译 Linux amd64 与 Windows amd64。
macOS 主机上的 all 会编译 macOS amd64 与 arm64。
EOF
}

target="${1:-}"
if [[ -z "$target" || "$target" == "-h" || "$target" == "--help" ]]; then
  usage
  exit 0
fi

ensure_wails
prepare

if [[ "$target" == "all" ]]; then
  for item in $(host_targets); do
    build_one "$item"
  done
else
  build_one "$target"
fi
