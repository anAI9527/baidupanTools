param(
  [ValidateSet("all", "windows-amd64")]
  [string]$Target = "all",
  [switch]$Package
)

$ErrorActionPreference = "Stop"
$Root = Resolve-Path (Join-Path $PSScriptRoot "..")
Set-Location $Root

if (-not (Get-Command wails3 -ErrorAction SilentlyContinue)) {
  $goBin = Join-Path (go env GOPATH) "bin"
  $env:PATH = "$goBin;$env:PATH"
}
if (-not (Get-Command wails3 -ErrorAction SilentlyContinue)) {
  throw "wails3 未安装。请运行：go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0"
}

Write-Host "`n==> 更新 Git 子模块"
git submodule update --init --recursive

Write-Host "`n==> 安装前端依赖"
npm ci --prefix frontend

Write-Host "`n==> 生成 Wails 绑定"
wails3 generate bindings -clean -ts -i -d frontend/bindings

Write-Host "`n==> 编译 Windows amd64"
if ($Package) {
  wails3 task package GOOS=windows ARCH=amd64 CGO_ENABLED=0
} else {
  wails3 task build GOOS=windows ARCH=amd64 CGO_ENABLED=0
}

$dest = Join-Path $Root "dist\windows-amd64"
New-Item -ItemType Directory -Force -Path $dest | Out-Null
Copy-Item "bin\baidupantools.exe" "$dest\baidupantools.exe" -Force
$installer = Get-ChildItem "bin" -Filter "*-amd64-installer.exe" -File -ErrorAction SilentlyContinue | Select-Object -First 1
if ($Package) {
  if (-not $installer) {
    throw "未生成 Windows NSIS 安装包。"
  }
  Copy-Item $installer.FullName "$dest\baidupantools-windows-amd64-installer.exe" -Force
}

Write-Host "`n输出：$dest"
