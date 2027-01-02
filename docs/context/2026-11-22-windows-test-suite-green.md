# Windows 测试套件全绿的排障记录

- 日期：2026-11-22
- 状态：已完成（`go test ./internal/...` 在 Windows 本机首次全绿）
- 背景：Go/Wails 迁移后测试在 Unix 开发机上验收，Windows 本机长期 109+ 红灯。
  本文记录根因与修法，供后续「在 Windows 上跑测试 / 写夹具 / 动链接层」时对照。

## 根因清单（按修法归类）

### 1. 测试收尾必须先释放 SQLite 连接（夹具纪律）

Windows 删不掉仍被打开的文件：`t.TempDir` 清理时若 SQLite 连接未 Close，
`unlinkat` 报 "being used by another process"，测试即红（Unix 允许删打开中的
文件，所以只在 Windows 爆）。修法（约 109 例一并治愈）：

- `homeGuard`（session 包）收尾注册 `closeReaderSlots`：关闭全部全局读取器
  槽位（FamilyReader ×5、PiReaderInstance）与 usage-day 进程级连接；
- `engineAt` 夹具：引擎直构统一走它，收尾注册 `engine.Close`（在构造助手
  函数里 `defer` 会在函数返回时过早关闭，必须 `t.Cleanup`）；
- 直构 db 的测试（rows/summary）`defer db.Close()`；`SummaryDbAtStoreDirMust`
  注册 `t.Cleanup`。

### 2. junction 的两个生产 bug（link_windows.go）

skill 分发在 Windows 上此前实际不可用：

- **reparse 缓冲区**：substitute/print name 必须是 NUL 结尾宽串，长度不含
  NUL、偏移与 DataLength 含（`PrintNameOffset` 跨过 substitute 的 NUL）。
  少了 NUL 或偏移不含 NUL，NTFS 报 "data present in the reparse point
  buffer is invalid"。以 `mklink /J` 落盘的字节为对照逐字节校准。
- **句柄形态**：新内核（26300 起）不接受「OPEN_ALWAYS 建目录的同一句柄直接
  FSCTL_SET_REPARSE_POINT」（报 ERROR_DIRECTORY）。必须先 `os.MkdirAll`
  （顺带解决父目录不存在）再以 OPEN_EXISTING 重开句柄。junction crate 宣称
  的 OPEN_ALWAYS 行为在该形态上已失效。

### 3. `os.ReadDir` 对「路径是文件」在 Windows 报 NotExist 类错误

`enumerateLinks`（skill_install.go）原先把 `os.ErrNotExist` 一律当「目录不存
在=空清单」，Windows 上 skill_dir 是真实文件时被静默吞成空。修法：NotExist
分支用 `os.Stat` 复核确实不存在才按空处理，否则上报。

### 4. 路径断言的表达式要对齐生产的拼接语义（约 15 例测试移植 bug）

生产侧三种拼接、分隔符形态各不相同，期望表达式用错即在 Windows 红灯：

| 生产路径 | 语义 | Windows 形态 |
| --- | --- | --- |
| `GlobalRoot.Resolve` / `ResolvePath`（env.Resolve 兜底） | home + 平台分隔符 + 清单拼写 | `home\.pi/agent`（内嵌 `/` 保留） |
| workspace `joinPath`（项目级布局/相对 config） | 同上 | `root\project\.grok/skills` |
| `support.JoinManifestRelative` | pushPath 逐段 | 清洗为平台分隔符 |
| `DefaultConfigTemplate` 落盘 | `ToSlash` 归一（可移植） | 全 `/` |
| TOML 基本字符串值 | 反斜杠转义 | `\\`（断言要匹配转义形） |

判别口诀：先跑出 actual，再对齐到生产那条拼接链的同语义表达式；不要随手
`filepath.Join`。

### 5. 其余单点

- **`comparePaths`**：`splitPathComponents` 原按 `filepath.Separator` 切分，
  Windows 下转录里的 `/` 路径整串成分量，与 Rust `PathBuf` Ord 契约分叉；
  修为 `/` 与 `\` 都认（Rust 在 Windows 本就双分隔符）。
- **`parseGitOwnerRepo`**：Windows 本地路径反斜杠先归一 `/` 再取 owner/repo，
  否则本地 git 源（fetch-cancel 系测试）解析失败。
- **logger 测试**：Windows 的 `UserConfigDir` 读 `%AppData%` 而非 HOME，
  夹具需一并重定向 APPDATA，否则把真实应用日志读进断言。
- **符号链接特权**：无开发者模式/管理员时 `os.Symlink` 报
  ERROR_PRIVILEGE_NOT_HELD（0x522=**1314**，注意不是 1313）。夹具不可满足
  的前提以 `t.Skipf` 显式跳过（grokbuild 符号链接防线测试）。
- **`OpenCodeUsageHours` 连接泄漏（生产）**：函数级 `RowsDbAtStoreDir()` 句柄
  用完必须 `defer cache.Close()`——每次用量采集泄漏一条 SQLite 连接。

## 相关决策

- 槽位/连接的关闭纪律与换根重建同一条路径（`closeReaderSlots` 只清槽位，
  下个测试按新根重建），见 reader-engine 决策的「换根重建」口径。
- junction 修复不动安装面决策的判定边界，只修 Windows 物理层实现。

## 6. 2027-01-02 补记

- 背景：2027-01-01 按 NSGo 技能对齐项目结构后在本机用 `go tool nsgo test`
  复验，仍有 11 个 Windows 失败（名单见
  [2027-01-01 决策](../decisions/2027-01-01-nsgo-skill-structure-alignment.md)
  「验证结果」）。独立诊断 agent 只读诊断、验收方复核，归为三个根因：
  B、C 共 6 个测试已修并转绿；A 5 个为环境项，用户决定只记文档、不改代码。
- 本机解法已记入 [runbook](../runbooks/nsgo-development.md) §1，夹具纪律见其 §4。

### A. Windows MAX_PATH（环境项，5 个，不改代码）

- 失败测试（均在 `internal/workspace`）：
  `TestShallowCloneRefreshCreatesShallowCacheAndForceReplaces`、
  `TestSyncSkillSourcesDue12HoursAndFailureRefreshesGlobalTime`、
  `TestSyncSkillSourcesPartialFailureAndForceGlobal`、
  `TestRefreshGitSkillSourceOnlyUpdatesItselfAndNotGlobalTime`、
  `TestDiscoverGitSkillsRefreshFlagControlsFetchAndGlobalTime`。
- 原因：生产 `internal/workspace/skills.go` 执行
  `git clone --depth 1 <file://远端> <tmp>`（`<缓存父目录>/.reins-clone-<随机>`），
  git 的 `index-pack --fix-thin --keep=…` 在最终名写
  `<tmp>/.git/objects/pack/pack-<40hex>.keep`，这是整个克隆里最长的路径。
  `nsgo test` 默认把 `GOTMPDIR` 指到
  `%LOCALAPPDATA%\nsgo\test\nsgo-test-<hash>\...`，keep 路径 = 180 + 测试名长
  + `reins-<prefix>` 长，这些测试达到 260–267 字符。
- 实测边界：本机 git 2.56.1 未设 `core.longpaths`，259 过、260 起报
  `fatal: cannot write keep file … Filename too long` /
  `fatal: fetch-pack: invalid index-pack output`。
  `TestSyncSkillSourcesPartialFailureAndForceGlobal` 恰好 260，随两个 uint32
  随机后缀的位数抖动（约六成失败）。
- 生产不受影响：app 目录 `%APPDATA%\reins\git\<owner>\<repo>\…` 下 keep 路径
  约 150–165 字符。
- 为何本文开头记录的 2026-11-22 全绿成立：当时用裸 `go test`，临时根短
  （32 字符）；`nsgo test` 的长临时根才把 keep 路径推过 260。
- 解法（均实测有效，本机都未采用，需要本机全绿时按需选用）：
  - `GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.longpaths GIT_CONFIG_VALUE_0=true go tool nsgo test …`
  - 或设短 `GOTMPDIR`（如 `D:\t`）。

### B. `ListProfileDirectories` 在 Windows 把「路径是文件」吞成空（产品 bug，已修）

- `support.ListProfileDirectories`（`internal/support/profiles.go`）在
  `os.ReadDir` 报 NotExist 时直接返回空；Windows 上「路径是普通文件」时打开
  目录句柄同样报 NotExist 类错误，于是被静默吞成「没有 DSH 目标」。
- 受影响测试：`TestListProfileDirectoriesFilters`（直接）、
  `TestDshProfilesDiscoveryReadErrorExposed`（经 `internal/providers/app_dsh.go`）、
  `TestDshMcpPathPresetsPerProfile`（经 `internal/workspace/profile_paths.go`）。
- 修法：NotExist 分支先用 `os.Stat` 复核确实不存在才返回空，否则返回原错误
  ——与 §3 已修的 `enumerateLinks` 同一模式，当时漏改了这个共享函数。
  修复后 3 个测试转绿。
- 同日文案优化：错误信息已改为携带可读原因（路径存在但不是目录报
  `support.ErrNotDirectory`），不再透传系统的「找不到路径」。

### C. 测试夹具移植 bug（3 个，已修；生产行为正确）

- `TestEmptyMcpPathConfigFallsBackToBuiltinDefaultsByName`
  （`internal/workspace/workspace_test.go`）：期望用 `joinPath`（保留内嵌 `/`），
  生产 `profile_paths.go:48` 用 `support.JoinManifestRelative`（逐段清洗为
  平台分隔符）；期望改为同一拼接语义（desktop profile 与旧键 `dsh` 回落两处）。
  §4 同类。
- `TestSyncDetectedMcpPathsAddsOnlyExistingGlobalConfigFiles`
  （`internal/workspace/detected_paths_test.go`）：夹具把 Hermes 配置写到
  `~/.hermes`，Windows 默认目录是 `<home>\AppData\Local\hermes`
  （`internal/agents/agents.go` 按 GOOS 分叉）；夹具改用同包已有的
  `hermesHomeDefaultDir()`。
- `TestCodexApplyWritesCatalogBeforeConfig`
  （`internal/providers/providers_codex_test.go`）：测试按 TOML 基本字符串假定
  反斜杠转义（`\\`），go-toml 实际写的是字面量字符串 `'C:\…'`（反斜杠不转义，
  合法 TOML）；改为 `support.DecodeTOMLMap` 解码后比较 `model_catalog_json`
  的值，不再依赖序列化形态。
- §4 表末行按 `\\` 转义形断言的口径不适用于这类内容：go-toml 写出的是字面量
  字符串，两种形态都合法；断言一律解码后比值，不匹配任一序列化形态。
- 修复后 3 个测试转绿。
