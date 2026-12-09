# 百度网盘工具第一期设计与功能扩展规划

**状态：** 已确认  
**日期：** 2026-12-08  
**项目：** `github.com/anAI9527/baidupanTools`

## 目标与范围

项目提供一个基于 Wails v3 的跨平台桌面应用。用户粘贴百度网盘 Cookie 登录后，可以浏览和管理网盘目录、执行批量改名和删除、管理已创建分享、转存分享链接，并管理回收站。

第一期包含：

- Cookie 登录，默认保存登录状态，并兼容读取 BaiduPCS-Go 配置。
- 浏览指定网盘目录并列出当前目录中的文件和文件夹。
- 点击文件夹进入子目录，目录列表按页加载更多；批量预览和执行扫描当前目录全部文件。
- 普通文本替换和 Go RE2 正则替换。
- 默认仅处理文件名主体，可切换为处理完整文件名。
- 改名预览、冲突提示和用户选择的冲突策略。
- 逐文件执行、逐文件成功或失败结果。

当前扩展包含：

- 文件管理：目录导航、递归搜索、单个重命名、批量删除、移动、分享链接和文件名列表导出。
- 分享管理：分页列出已创建的分享，支持逐项选择、全选本页和批量取消。
- 转存：解析分享链接或整段分享文本，转存到指定目录；目录不存在时创建；多文件分享可整合文件夹。
- 回收站：分页列表、还原、永久删除和清空。

当前不包含：

- 用户名密码、短信或图片验证码登录。
- 批量改名递归扫描子目录；文件搜索、删除和导出可按需递归。
- 离线下载。
- 上传、下载和文件内容修改。
- 本地文件系统批量改名。

## 已确认决策

| 主题 | 决策 |
|---|---|
| 百度 API 接入 | 通过 Git 子模块固定 BaiduPCS-Go v4.0.2，复用其公开 `baidupcs` 包，不调用 CLI 二进制 |
| 桌面框架 | Wails v3 |
| 前端 | Vue 3、TypeScript、Vite |
| 登录 | 第一期仅 Cookie，默认持久化；兼容读取 BaiduPCS-Go 配置，预留用户名密码登录扩展点 |
| 服务边界 | 按账号、文件、改名、删除、分享、转存和回收站等功能域拆分 Wails Service |
| 扫描范围 | 批量改名仅处理当前目录普通文件；搜索、删除和导出提供可选递归 |
| 规则类型 | 普通文本替换、Go RE2 正则替换 |
| 扩展名 | 默认保留，界面可切换为处理完整文件名 |
| 冲突策略 | 整批拒绝、跳过冲突项、自动追加序号，由用户在预览后选择；默认自动追加序号 |
| 执行前校验 | 后端重新读取目录并重新生成计划，不信任前端提交的目标路径 |
| 执行方式 | 逐文件调用改名 API，保证每个文件都有明确结果 |

## 领域架构

已实现 `AccountService`、`FileService`、`RenameService`、`DeleteService`、`ShareService`、`TransferService` 和 `RecycleService`。各功能域使用独立 Wails Service，不堆入单一 `AppService`。

```mermaid
flowchart LR
    UI[Vue 3 界面] --> ACCOUNT[AccountService]
    UI --> RENAME[RenameService]
    UI --> DELETE[DeleteService]
    UI --> FILE[FileService]
    UI --> SHARES[ShareService]
    UI --> TRANSFER[TransferService]
    UI --> RECYCLE[RecycleService]
    UI -. 后期 .-> OFFLINE[OfflineService]
    ACCOUNT --> SESSION[共享会话与凭据存储]
    RENAME --> SESSION
    DELETE --> SESSION
    FILE --> SESSION
    SHARES --> SESSION
    TRANSFER --> SESSION
    RECYCLE --> SESSION
    OFFLINE -.-> SESSION
    SESSION --> BAIDU[internal/baidu]
    BAIDU --> PCS[BaiduPCS-Go baidupcs]
    RENAME --> RENAMER[internal/renamer]
```

职责划分：

- `AccountService`：Cookie 登录、恢复会话、添加用户、账号列表、活动账号切换和登出。
- `RenameService`：目录文件读取、改名预览和改名执行。
- `DeleteService`：按当前目录或递归目录收集文件和可选目录，按后缀或正则生成删除预览，并只删除用户勾选的项目。
- `FileService`：目录分页、搜索、单项重命名、批量删除、移动、分享和文件名列表导出。
- `ShareService`：已创建分享的分页列表和批量取消。
- `TransferService`：分享链接校验、目标目录创建和转存。
- `RecycleService`：回收站分页、还原、永久删除和清空。
- `internal/session`：共享会话、活动客户端和系统凭据存储。
- `internal/baidu`：封装 `baidupcs.BaiduPCS`，隔离第三方 API 和错误类型。
- `internal/renamer`：纯业务逻辑，负责名称拆分、规则应用、冲突检测和执行计划。
- `frontend/`：账号、目录、规则、预览和执行结果界面。

## 界面结构

未登录时显示独立登录页：左侧为产品说明和文件管理语义的品牌视觉，右侧为 Cookie 登录卡。登录成功后进入应用工作区，不再保留登录表单。

已登录界面使用固定左侧导航和右侧功能工作区：

- 左侧导航依次提供“文件管理”“批量改名”“批量删除”“转存”“分享管理”和“回收站”，并以不可交互的“规划中”条目预留离线下载。
- 导航底部显示活动账号切换器、添加用户入口、网盘容量和退出登录。
- 右侧工作区按“目录与规则设置、改名预览、执行结果”的顺序组织。
- 窄屏时侧栏保持左侧固定，仅从 252px 收窄至 220px；目录表在自身容器内滚动。

## 功能域规划

`/usr/bin/BaiduPCS-Go -h` 中百度账号相关功能映射如下：

| CLI 命令 | 后期界面能力 | 目标服务 |
|---|---|---|
| `login` | Cookie 登录；后续增加用户名密码登录 | `AccountService` |
| `loglist` | 已保存账号列表 | `AccountService` |
| `su` | 切换活动账号 | `AccountService` |
| `who` | 当前账号信息 | `AccountService` |
| `logout` | 清理活动会话与已保存凭据 | `AccountService` |
| `setastoken` | 设置或清除当前账号 accessToken | `AccountService` |

百度网盘相关功能映射如下：

| CLI 命令 | 后期界面能力 | 目标服务 |
|---|---|---|
| `cd` / `pwd` | 目录导航和当前路径 | 前端导航状态 + `FileService` |
| `ls` / `tree` | 目录列表、树形浏览 | `FileService` |
| `meta` | 文件或目录详情 | `FileService` |
| `match` | 通配符匹配预览 | `FileService` |
| `quota` | 容量与已用空间 | `FileService` |
| `mkdir` | 创建目录 | `FileService` |
| `cp` | 批量复制 | `FileService` |
| `mv` | 批量移动、重命名 | `FileService` |
| `rm` | 删除并二次确认 | `FileService` |
| `search` | 文件搜索 | `FileService` |
| `download` / `locate` | 下载、直链和进度任务 | `DownloadService` |
| `upload` | 本地文件上传任务 | `UploadService` |
| `share` / `export` | 分享管理和导出信息 | `ShareService` |
| `transfer` | 分享链接转存 | `TransferService` |
| `offlinedl` | 离线任务增删查 | `OfflineService` |
| `recycle` | 回收站列表、恢复、删除 | `RecycleService` |

## 扩展原则

- 第一期只实现实际使用的 `AccountService` 和 `RenameService`，不创建空 Wails Service。
- 新增功能域时复用共享 `session.Manager`，禁止各服务自行保存第二份活动 Cookie。
- 底层能力按账号、文件、分享与转存、离线任务、回收站分组扩展 `internal/baidu` 接口。
- 长任务统一使用任务模型，包含任务 ID、类型、状态、进度、取消和错误信息。
- 文件列表统一返回稳定的条目模型，区分文件、目录及 `fs_id`，供改名、复制、删除、分享等功能复用。
- 多账号能力从后期开始保存账号标识和活动账号，但第一期只保存一个 Cookie。

## 源码复用边界

`ls`、`tree`、`meta`、`search`、`match`、`quota`、`mkdir`、`cp`、`mv`、`rm`、`share`、`offlinedl` 和 `recycle` 可通过公开 `baidupcs` 方法实现。

完整下载和上传编排位于 BaiduPCS-Go 的 `internal/pcscommand` 与 `internal/pcsfunctions`，外部项目不能直接导入。后期下载和上传优先在 `internal/baidu` 中重实现任务编排；只有在临时兼容需求下才评估调用 CLI 二进制，避免长期依赖文本输出。

分享转存的 CLI 编排位于 `internal/pcscommand`，本项目已基于公开 `baidupcs` 分享接口实现 `TransferService`，并使用范围受限的假 API 覆盖链接解析、目标目录创建和整合转存参数。

BaiduPCS-Go 的 v4 tag 没有在 `go.mod` 中声明 `/v4` 主版本后缀，无法直接作为 Go module 依赖。本项目使用 `third_party/BaiduPCS-Go` 子模块固定在 `v4.0.2`，并通过 `replace github.com/qjfoidnh/BaiduPCS-Go => ./third_party/BaiduPCS-Go` 复用源码。克隆项目时必须初始化子模块。

## 改名规则

文件名拆分为“主体 + 扩展名”。最后一个点位于首字符之后时视为扩展名分隔符。例如：

| 文件名 | 主体 | 扩展名 |
|---|---|---|
| `报告.old.pdf` | `报告.old` | `.pdf` |
| `.gitignore` | `.gitignore` | 空 |
| `archive.tar.gz` | `archive.tar` | `.gz` |

普通替换使用 `strings.ReplaceAll`，替换所有匹配文本。正则替换使用 Go `regexp` 包和 `ReplaceAllString`，支持 `$1` 捕获组引用。默认作用域为主体；选择完整文件名时，规则有机会修改扩展名。

以下结果视为非法：空名称、`.`、`..`、包含 `/` 或 `\`、包含控制字符。其他百度接口限制由服务端错误返回。

## 预览与冲突

预览为每个文件生成原名称、新名称、状态和原因。状态包括：待执行、未变化、冲突、非法名称。

冲突包括：

- 新名称与目录中已有文件或目录同名。
- 多个源文件计算得到相同的新名称。

| 策略 | 行为 |
|---|---|
| 整批拒绝 | 存在任何冲突或非法名称时禁止执行 |
| 跳过冲突 | 跳过冲突和非法文件，执行其余文件 |
| 自动追加序号 | 为冲突名称追加 ` (1)`、` (2)`，保留扩展名；非法名称仍阻止执行 |

自动追加序号最多尝试 999 次，仍无可用名称时返回错误。

## 登录与会话

用户粘贴的 Cookie 通过 `baidupcs.NewPCSWithCookieStr` 创建 API 客户端，并通过配额查询验证有效性。应用使用 BaiduPCS-Go 默认应用 ID `266719`。登录成功后始终尝试持久化：

- 服务名：`BaiduPanTools`
- 账号键：`baidu-cookie`

恢复顺序为系统凭据管理器、本应用 `BaiduPanTools/session.json`、BaiduPCS-Go `pcs_config.json`。前两者可写；BaiduPCS-Go 配置只读。系统凭据管理器不可用时，本应用配置文件以 `0600` 权限保存 Cookie。Cookie 不写日志，也不返回前端。

BaiduPCS-Go 配置兼容 `BAIDUPCS_GO_CONFIG_DIR`。默认 Windows 使用 `%APPDATA%\BaiduPCS-Go\pcs_config.json`，Linux 和 macOS 使用 `~/.config/BaiduPCS-Go/pcs_config.json`。只读取 `baidu_active_uid` 对应账号的 `cookies`、`BDUSS` 和 `STOKEN`。

Cookie 登录成功后，应用通过 `BaiduPCS.UK()` 获取 UID，并将账号写回 BaiduPCS-Go 配置：

- 同 UID 账号更新 `cookies`、`bduss` 和 `stoken`。
- 新 UID 追加到 `baidu_user_list`。
- `baidu_active_uid` 更新为刚登录账号。
- 保留未知配置字段和已有账号数据。
- 写入前备份为 `pcs_config.json.bak`，临时文件原子替换，权限为 `0600`。

多用户切换读取指定 UID 的配置凭据，验证成功后更新活动会话与 `baidu_active_uid`。

删除账号会从 `baidu_user_list` 移除指定 UID，并保留其他账号和未知字段。删除活动账号时自动切换到剩余列表中的第一个账号；删除最后一个账号时将 `baidu_active_uid` 设为 `0` 并退出应用登录。该操作仅清理本机应用和 BaiduPCS-Go 配置，不注销百度账号本身。

## 目录分页与导航

目录内容由 `PrepareFilesDirectoriesList` 按 50 项分页读取。点击文件夹名称，或点击“目录内容”顶部面包屑中的任一层级，都会更新目录路径并读取目标目录第一页。列表底部使用“加载更多”按钮追加下一页，并按路径去重。

分页只影响目录展示。预览和执行通过完整目录列表读取当前目录全部文件，不受已加载页数限制。

## 批量删除

批量删除默认扫描指定目录的普通文件，可勾选递归处理全部子目录，也可勾选“包含目录”。匹配支持：

- 后缀模式：大小写不敏感，`.tmp` 和 `tmp` 等价。
- 正则模式：使用 Go RE2 匹配完整文件名。

执行前必须生成预览。预览表支持逐项勾选和全选，只有已勾选项目会提交删除。执行时后端重新扫描目录、重新匹配并过滤勾选路径，不信任前端提交的任意路径。逐个调用百度网盘 `Remove`，单个失败不影响后续项目，最终显示成功和失败数量。删除项目进入百度网盘回收站。

勾选“包含目录”后，目录名称也按相同规则匹配。选择目录会递归删除其全部内容；预览会自动折叠该目录下已匹配的子项，避免重复提交。

## 文件管理

文件管理以 `/` 为初始目录，支持输入路径、点击文件夹名称和点击面包屑导航。目录列表使用分页加载，搜索可按需递归。勾选项目后可执行：

- 仅对单个文件或目录修改名称，后端校验空名称和路径分隔符。
- 逐个删除选中项目，并展示逐项结果。
- 移动到目标目录；目标不存在时先创建，同名冲突由服务端返回错误。
- 为选中项目生成分享链接和提取码。

文件名列表可导出到本地 TXT 文件。导出内容可选择单文件名或完整网盘路径，并可选择是否递归子目录；目录本身不写入导出文件。

## 分享管理

分享管理使用 `BaiduPCS.ShareList` 按页读取已创建的分享，展示分享 ID、内容路径、短链接、有效性、公开状态、剩余有效期和浏览次数。列表支持：

- 逐项勾选，或全选当前页。
- 勾选确认项后批量提交所选分享 ID。
- 使用 `BaiduPCS.ShareCancel` 取消分享，成功后重新读取当前页。
- 空选择不会调用取消接口。
- “清理已失效分享”扫描全部分页，按分享 ID 去重，收集服务端标记失效或剩余有效期已小于零的记录。
- 扫描遇到空页或连续重复记录时停止；发现失效项后先显示数量，用户确认后再批量取消。

“全选”只作用于当前页，避免一次加载全部分享记录。取消分享会立即使链接失效，界面在提交前要求二次确认。

## 分享链接转存

转存先解析分享链接和提取码，再依次访问分享页、验证提取码、读取分享元数据并提交转存请求。目标目录由用户指定，不再隐式使用当前浏览目录：

- 链接支持 `pan.baidu.com/s/...`、`share/init?surl=...` 以及带提取码的整段分享文本。
- 显式填写的提取码优先于链接中的 `pwd`。
- 目标目录不存在时创建。
- 分享包含多个项目且启用整合时，创建“分享名称等文件”文件夹并转存到其中。
- 提取码错误、链接失效、文件数量超限和同名冲突由后端转换为可读错误。

## 回收站

回收站支持按页读取。用户可勾选项目后还原或永久删除，也可在二次确认后清空回收站。永久删除和清空不可撤销；界面分别要求勾选确认项。

## 执行与错误处理

执行时，后端重新读取目标目录、重新应用相同规则并重新检查冲突。前端不能提交任意源路径和目标路径。

计划中的文件按稳定顺序逐个调用 `BaiduPCS.Rename`。单个文件失败不会终止后续文件，结果中包含失败原因和成功、失败、跳过数量。网络或登录失效错误会映射为用户可读信息，但不会包含 Cookie。

## 实施路线

| 阶段 | 内容 |
|---|---|
| 第一期 | Cookie 登录、目录读取、批量普通/正则改名 |
| 第二期 | 多账号列表与切换、当前账号、配额、目录树、元信息和搜索 |
| 第三期 | 创建目录、移动、删除与回收站已完成；复制待实现 |
| 第四期 | 分享创建、分享管理与转存已完成；离线下载任务待实现 |
| 第五期 | 下载、上传、直链和统一任务中心 |

## 测试策略

- `internal/renamer` 使用表驱动单元测试覆盖扩展名拆分、普通替换、正则替换、非法名称、重复目标和三种冲突策略。
- `internal/baidu` 使用假实现覆盖目录映射、登录验证、错误传播、搜索、移动、分享、转存和回收站的第三方 API 映射。
- `AccountService` 和 `RenameService` 使用假百度客户端与内存凭据存储分别测试会话和改名流程。
- `FileService`、`ShareService`、`TransferService` 和 `RecycleService` 使用假客户端验证目录操作、分享跨页扫描与 ID 传递、转存参数和回收站 ID 传递。
- 前端以 TypeScript 编译、Vite 生产构建和手工端到端流程验证。
- 发布前在 Windows、macOS 和 Linux 上分别执行 Wails 构建。

## 发布与许可证

第一期使用 Wails（MIT）和 BaiduPCS-Go 的 Apache-2.0 `baidupcs` 包。`baidupcs/internal/panhome` 会间接链接 Baidu-Login 的 GPL-3.0 `bdcrypto` 包，因此项目整体采用 GPL-3.0，并附带第三方许可证说明。

## 验收标准

- 粘贴有效 Cookie 后能列出指定目录中的文件和文件夹。
- 普通替换和正则替换均能生成正确预览，扩展名默认保持不变。
- 预览能识别与已有条目及计划内部重名的冲突。
- 用户可以选择三种冲突策略并看到对应结果。
- 执行后每个文件都有成功、失败或跳过状态。
- `AccountService` 与 `RenameService` 共享同一活动会话，不重复暴露 Cookie。
- 登录成功后可跨启动恢复，且能导入 BaiduPCS-Go 活动账号。
- Cookie 登录和新增用户会把账号同步到 BaiduPCS-Go 配置，并保留未知字段和其他账号。
- 侧栏能在多个已保存账号之间切换，并更新 BaiduPCS-Go 活动账号。
- 可以删除废弃账号，配置同步更新；删除活动账号时自动切换或退出登录。
- 文件夹名称可点击进入子目录；“加载更多”按页追加目录内容。
- 批量预览和执行覆盖当前目录全部文件，不受已加载页数影响。
- 批量删除支持当前目录或递归目录，支持后缀和正则匹配，并在执行前要求确认。
- 删除预览支持逐项勾选和全选，只删除勾选项目。
- 勾选“包含目录”后可删除匹配目录，目录内容会递归删除。
- 文件管理可导航、搜索、重命名、删除、移动、分享并导出文件名列表。
- 分享管理可分页查看、多选或全选本页，并在确认后批量取消分享；可跨页扫描并清理全部已失效分享。
- 转存可保存到指定目录，自动创建目录，并将多文件分享整合到一个文件夹。
- 回收站可查看、还原、永久删除和清空。
- Cookie 不出现在日志或前端返回值中；文件回退存储权限必须为 `0600`。
- `go test ./...`、前端生产构建和三个桌面平台的 Wails 构建通过。
