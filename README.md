# BaiduPan Tools

BaiduPan Tools 是一个基于 Wails v3 和 Vue 3 的跨平台百度网盘桌面工具，提供 Cookie 登录、文件管理、批量改名、批量删除、分享管理、分享链接转存和回收站操作。

## 功能范围

- 使用百度网盘 Cookie 登录，默认自动保存登录状态。
- 读取选定目录后同时展示文件和文件夹，不递归扫描子目录。
- 支持点击文件夹名称或“目录内容”顶部面包屑进入子目录，并按页“加载更多”目录内容。
- 支持从侧栏切换多用户，并使用 Cookie 添加新用户。
- 支持删除本机保存的废弃账号，并同步更新 BaiduPCS-Go 配置。
- 文件管理支持目录导航、递归搜索、单个重命名、批量删除、移动、分享和文件名列表导出。
- 分享管理支持分页查看已创建的分享、逐项勾选、全选本页、批量取消，以及扫描全部分页后清理已失效分享。
- 转存支持粘贴分享链接或整段分享文本，保存到指定目录；目标目录不存在时自动创建，多文件分享可整合到一个文件夹。
- 回收站支持分页查看、勾选还原、永久删除和清空。
- 支持按指定目录、文件后缀或正则规则批量删除文件。
- 删除默认只处理当前目录，可勾选递归处理子目录。
- 删除预览支持逐项勾选和全选，只删除已勾选项目。
- 可勾选“包含目录”；删除目录时会递归删除目录和其中全部内容。
- 删除前展示待删除预览并要求二次确认；删除文件进入百度网盘回收站。
- 默认只处理文件名主体并保留扩展名，也可处理完整文件名。
- 普通替换支持全量替换；正则支持 `$1` 捕获组引用。
- 执行前展示原名称、新名称、冲突和非法名称。
- 冲突策略支持整批拒绝、跳过冲突项和自动追加序号。
- 冲突策略默认选择“自动追加序号”。
- 逐文件执行并展示成功、失败和跳过结果。

当前不包含用户名密码登录、上传、下载和离线下载任务。

## 环境要求

- Go 1.26
- Node.js 22 或更高版本
- Wails v3.0.0
- Git 子模块

Ubuntu 构建依赖：

```bash
sudo apt-get install libgtk-4-dev libwebkitgtk-6.0-dev pkg-config build-essential
```

## 从源码运行

克隆时必须初始化 BaiduPCS-Go 子模块：

```bash
git clone --recurse-submodules git@github.com:anAI9527/baidupanTools.git
cd baidupanTools
```

已有仓库执行：

```bash
git submodule update --init --recursive
```

安装 Wails CLI，并确保 Go bin 目录在 `PATH` 中：

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
export PATH="$(go env GOPATH)/bin:$PATH"
```

安装依赖、生成绑定并启动：

```bash
go mod download
npm --prefix frontend install
wails3 generate bindings -clean -ts -i -d frontend/bindings
wails3 dev
```

## 构建与测试

```bash
go test ./... -race
go vet ./...
npm --prefix frontend run build
wails3 build
```

Linux 构建产物位于 `bin/`。其他平台应使用对应的 Wails 构建任务或在目标操作系统上执行 `wails3 build`。

## 一键编译与打包

Linux/macOS：

```bash
./scripts/build.sh linux-amd64
./scripts/build.sh windows-amd64
./scripts/build.sh darwin-amd64
./scripts/build.sh darwin-arm64
./scripts/build.sh all
```

打包使用：

```bash
./scripts/package.sh windows-amd64
./scripts/package.sh linux-amd64
./scripts/package.sh darwin-amd64
./scripts/package.sh darwin-arm64
./scripts/package.sh all
```

在 Linux 主机上可直接执行：

```bash
./scripts/build.sh windows-amd64
./scripts/package.sh windows-amd64
```

这会生成 PE32+ x86-64 可执行文件，并在安装了 `makensis` 时生成 Windows NSIS 安装包。Windows 原生环境使用：

```powershell
.\scripts\build.ps1 -Target windows-amd64
.\scripts\package.ps1 -Target windows-amd64
```

所有制品写入 `dist/<platform>-<arch>/`：

- Linux：可执行文件、`tar.gz`、`.deb`
- Windows：x86-64 `.exe`、NSIS 安装包
- macOS：`.app`、`.dmg`、应用压缩包

macOS 的 `.app`、`.dmg` 必须在 macOS 主机打包。CI 会在 Ubuntu 上同时生成 Linux 和交叉编译的 Windows 制品。
macOS 上的 `all` 默认构建当前机器架构；需要另一架构时显式传入 `darwin-amd64` 或 `darwin-arm64`。窗口缩窄时左侧导航保持固定，仅收窄宽度。

## 使用流程

1. 从浏览器登录百度网盘，复制包含 `BDUSS` 和 `STOKEN` 的 Cookie。
2. 在应用内粘贴 Cookie 并登录。
3. 输入百度网盘目录，例如 `/我的资源`，读取文件和文件夹列表。
4. 点击文件夹名称或顶部面包屑路径进入子目录，或使用“加载更多”继续读取当前目录。
5. 选择普通替换或正则替换，生成预览。
6. 检查冲突和非法名称，选择冲突策略。
7. 执行改名并查看逐文件结果。

批量删除流程：

1. 在左侧选择“批量删除”。
2. 输入百度网盘目录，选择“后缀匹配”或“正则匹配”。
3. 后缀模式可填写 `.tmp` 或 `tmp`；正则模式匹配完整文件名，使用 Go RE2。
4. 按需勾选“递归处理子目录”和“包含目录”，生成待删除预览。
5. 在预览中勾选要删除的项目，或使用表头全选。
6. 确认勾选数量后勾选确认项，再执行删除。

文件管理流程：

1. 在左侧选择“文件管理”，输入目录或点击文件夹、面包屑进行导航。
2. 可递归搜索文件名，并勾选一个或多个文件、目录。
3. 对单个项目修改名称，对选中项目执行删除、移动或生成分享链接。
4. 可导出当前目录的文件名列表，选择单文件名或完整路径，并按需递归子目录。

分享管理流程：

1. 在左侧选择“分享管理”，查看已创建的分享链接、内容路径、有效状态和浏览次数。
2. 勾选单个分享，或使用“全选本页”选择当前页全部记录。
3. 勾选“确认取消选中的分享”后点击“取消分享”。
4. 也可点击“清理已失效分享”，确认扫描到的数量后批量取消全部失效链接。
5. 列表刷新后显示剩余分享记录。

转存流程：

1. 在左侧选择“转存”，粘贴分享链接或整段分享文本。
2. 填写提取码（链接中已包含时可留空）和目标目录。
3. 多文件分享可勾选“整合到一个文件夹中转存”。
4. 执行后查看实际保存路径；创建目标目录或整合文件夹的结果会单独提示。

回收站流程：

1. 在左侧选择“回收站”，分页查看已删除项目。
2. 勾选项目后可还原或永久删除。
3. 清空回收站前必须勾选“我已了解后果”，该操作无法撤销。

正则替换使用 Go RE2，不支持回溯引用或 lookbehind。例如把数字编号转换为 `第01集`：

```text
查找：(\d+)
替换：第$1集
```

## 安全说明

Cookie 等同于账号访问凭据。应用默认优先保存到系统凭据管理器；不可用时回退到用户配置目录下权限为 `0600` 的 `BaiduPanTools/session.json`。应用不会记录 Cookie，也不会向前端返回 Cookie。不要提交 Cookie、截图凭据或将 Cookie 粘贴到公开 Issue。

## 与 BaiduPCS-Go 共用登录状态

应用会按 BaiduPCS-Go 的规则查找 `pcs_config.json`，读取活动账号的 `cookies`、`BDUSS` 和 `STOKEN`。支持 `BAIDUPCS_GO_CONFIG_DIR` 环境变量；非 Windows 默认路径为 `~/.config/BaiduPCS-Go/pcs_config.json`，Windows 默认使用 `%APPDATA%\BaiduPCS-Go\pcs_config.json`。

使用 Cookie 登录或添加用户时，应用会：

- 校验 Cookie 并获取 UID。
- 更新同 UID 账号的 Cookie；新 UID 追加到 `baidu_user_list`。
- 将新账号设置为 `baidu_active_uid`。
- 保留配置中已有的其他字段，并以 `0600` 权限原子写入。
- 写入前生成 `pcs_config.json.bak`。

侧栏账号选择器支持多用户切换，并同步更新 BaiduPCS-Go 的活动账号。目录列表使用分页读取；批量预览和执行始终读取目录全部文件，不受列表分页限制。

“删除账号”会从应用配置和 BaiduPCS-Go `baidu_user_list` 中移除所选账号，不会注销百度账号本身。删除活动账号时自动切换到剩余列表第一个账号；删除最后一个账号后退出登录。

## 项目结构

```text
internal/app/       账号、文件、改名、删除、分享、转存和回收站服务
internal/baidu/     BaiduPCS-Go API 适配
internal/deleter/   删除规则与目录折叠
internal/renamer/   文件规则、预览和冲突策略
internal/session/   共享会话和凭据存储
frontend/           Vue 3 界面与生成的绑定
third_party/        BaiduPCS-Go v4.0.2 子模块
docs/               设计文档和实施计划
```

## 后续规划

账号域将扩展当前账号详情和 accessToken 管理。网盘域将继续增加目录树、元信息、复制、离线下载、上传和下载任务。

## 许可证

项目使用 GPL-3.0。`baidupcs` 间接使用 Baidu-Login 的 GPL-3.0 加密代码，因此源码和分发构建均需遵守 GPL-3.0。第三方组件说明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
