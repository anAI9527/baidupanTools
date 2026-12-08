#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

log() {
  printf '\n==> %s\n' "$*"
}

ensure_wails() {
  if ! command -v wails3 >/dev/null 2>&1; then
    export PATH="$(go env GOPATH)/bin:$PATH"
  fi
  command -v wails3 >/dev/null 2>&1 || {
    echo "wails3 未安装。请运行：go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0" >&2
    exit 1
  }
}

prepare() {
  log "更新 Git 子模块"
  git submodule update --init --recursive
  log "安装前端依赖"
  npm ci --prefix frontend
  log "生成 Wails 绑定"
  wails3 generate bindings -clean -ts -i -d frontend/bindings
}

target_parts() {
  case "$1" in
    linux-amd64) echo "linux amd64 1" ;;
    windows-amd64) echo "windows amd64 0" ;;
    darwin-amd64) echo "darwin amd64 1" ;;
    darwin-arm64) echo "darwin arm64 1" ;;
    *)
      echo "不支持的目标：$1" >&2
      echo "可用目标：linux-amd64, windows-amd64, darwin-amd64, darwin-arm64" >&2
      exit 1
      ;;
  esac
}

host_targets() {
  case "$(uname -s)" in
    Darwin*) echo "darwin-$(go env GOARCH)" ;;
    Linux*) echo "linux-amd64 windows-amd64" ;;
    MINGW*|MSYS*|CYGWIN*) echo "windows-amd64" ;;
    *) echo "windows-amd64" ;;
  esac
}

copy_built_binary() {
  local target="$1"
  local goos="${target%%-*}"
  local dest="dist/$target"
  mkdir -p "$dest"
  case "$goos" in
    windows)
      cp "bin/baidupantools.exe" "$dest/baidupantools.exe"
      ;;
    *)
      cp "bin/baidupantools" "$dest/baidupantools"
      ;;
  esac
}

build_one() {
  local target="$1"
  local goos arch cgo
  read -r goos arch cgo <<< "$(target_parts "$target")"
  if [[ "$goos" == "darwin" && "$(uname -s)" != "Darwin" ]]; then
    if ! docker info >/dev/null 2>&1; then
      echo "构建 macOS 需要 macOS 主机，或已启动的 Docker 与 wails-cross 镜像。" >&2
      exit 1
    fi
  fi
  if [[ "$goos" == "linux" && "$arch" == "amd64" && "$(uname -s)" == "Linux" ]]; then
    cgo=1
  fi

  log "编译 $target"
  rm -f bin/baidupantools bin/baidupantools.exe
  wails3 task build GOOS="$goos" ARCH="$arch" CGO_ENABLED="$cgo"
  copy_built_binary "$target"
  log "输出：dist/$target"
}
