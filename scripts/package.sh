#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=common.sh
source "$SCRIPT_DIR/common.sh"

usage() {
  cat <<'EOF'
用法：scripts/package.sh <target|all>

目标：
  linux-amd64
  windows-amd64
  darwin-amd64
  darwin-arm64
  all

Windows 可在 Linux 上交叉编译并生成 NSIS 安装包。
macOS 安装包必须在 macOS 主机生成。
EOF
}

package_linux() {
  local target="linux-amd64" dest="dist/linux-amd64"
  log "打包 Linux amd64"
  wails3 task linux:create:deb GOOS=linux ARCH=amd64
  mkdir -p "$dest"
  cp bin/baidupantools "$dest/baidupantools"
  tar -C bin -czf "$dest/baidupantools-linux-amd64.tar.gz" baidupantools
  local deb
  deb="$(find bin -maxdepth 1 -type f -name '*.deb' -print -quit)"
  if [[ -z "$deb" ]]; then
    echo "未生成 Linux deb 安装包。" >&2
    exit 1
  fi
  cp "$deb" "$dest/"
  log "输出：$dest"
}

package_windows() {
  local dest="dist/windows-amd64"
  log "在 $(uname -s) 上交叉编译并打包 Windows amd64"
  wails3 task package GOOS=windows ARCH=amd64 CGO_ENABLED=0
  mkdir -p "$dest"
  cp bin/baidupantools.exe "$dest/baidupantools.exe"
  local installer
  installer="$(find bin -maxdepth 1 -type f -iname '*-amd64-installer.exe' -print -quit)"
  if [[ -z "$installer" ]]; then
    echo "未生成 Windows NSIS 安装包。" >&2
    exit 1
  fi
  cp "$installer" "$dest/baidupantools-windows-amd64-installer.exe"
  log "输出：$dest"
}

package_darwin() {
  local target="$1"
  local arch="${target##*-}"
  local dest="dist/$target"
  if [[ "$(uname -s)" != "Darwin" ]]; then
    echo "macOS 打包必须在 macOS 主机执行。" >&2
    exit 1
  fi

  log "打包 $target"
  rm -rf bin/baidupantools.app
  wails3 task package GOOS=darwin ARCH="$arch"
  wails3 task darwin:package:dmg ARCH="$arch"
  mkdir -p "$dest"
  cp -R bin/baidupantools.app "$dest/"
  if command -v ditto >/dev/null 2>&1; then
    ditto -c -k --sequesterRsrc --keepParent bin/baidupantools.app "$dest/baidupantools-$target.zip"
  fi
  local dmg
  dmg="$(find bin -maxdepth 1 -type f -name '*.dmg' -print -quit)"
  if [[ -z "$dmg" ]]; then
    echo "未生成 macOS DMG。" >&2
    exit 1
  fi
  cp "$dmg" "$dest/"
  log "输出：$dest"
}

package_one() {
  case "$1" in
    linux-amd64) package_linux ;;
    windows-amd64) package_windows ;;
    darwin-amd64|darwin-arm64) package_darwin "$1" ;;
    *) target_parts "$1" ;;
  esac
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
    package_one "$item"
  done
else
  package_one "$target"
fi
