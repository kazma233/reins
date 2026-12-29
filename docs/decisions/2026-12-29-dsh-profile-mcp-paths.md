# DSH profile 独立 MCP 路径

- 日期：2026-12-29
- 状态：生效中
- 来源：用户需求（MCP 也按 DSH profile 独立配置，和 providers 一样每个 profile 独立）
- 前置：[2026-12-28 DSH profile 目标条目](2026-12-28-dsh-profile-targets.md)

## 背景

DSH 的 Cordis patch 分层允许全局 `$DSH_HOME/cordis.patch.yml` 对所有 profile 生效，也允许 `$DSH_HOME/profiles/<profile>/cordis.patch.yml` 只对一个 profile 生效。旧 workspace 把 DSH 视为普通单路径工具：预设与「同步已存在路径」只给出/发现全局 `cordis.patch.yml`，因此 MCP 服务无法像 providers 模型配置那样按 profile 独立选择。

## 结论

- workspace MCP 仍以 `mcp_paths` 的每条路径为独立配置目标；不新增 profile schema 字段，也不改变 writer：每个 DSH profile 直接对应一条独立 MCP 路径条目，`config_type` 固定为 `dsh`、`config_prefix` 为空，`config_path` 指向 `$DSH_HOME/profiles/<profile>/cordis.patch.yml`。同步矩阵中的每个 profile 因此是独立列，可分别勾选/移除 MCP 服务。
- profile 发现与 providers 共用同一规则：在 `internal/agents` 的 DSH `GlobalLayout` 声明 profile 布局（目录 `profiles`、patch 文件名 `cordis.patch.yml`），经 `internal/support` 的目录枚举原语列出 `$DSH_HOME/profiles` 下的直接子目录（跳过隐藏/staging 目录、`node_modules`、非目录，按名称排序；目录缺失或无可用 profile 时返回空——Reins 不创建或假设 profile；目录读取失败向上暴露错误）。providers 与 workspace 不各自复制路径与发现规则。
- `GetMcpPathPresets`：DSH 不再给出单一的全局路径预设，而是每个发现的 profile 一条预设，名称 `${产品名} · ${profile}`（如 `DeepSeek Harness · web`），`config_path` 为 `~/.dsh/profiles/web/cordis.patch.yml`；无可用 profile 目录时不给出任何 DSH 预设。
- `SyncDetectedMcpPaths`：对非 profile 工具保持原行为；对 DSH 只检测各 profile 的真实 `cordis.patch.yml` 文件，存在才补齐同名/同 config_path 去重的独立条目，名称同样为 `DeepSeek Harness · <profile>`；不检测全局 `$DSH_HOME/cordis.patch.yml`，也不修改/删除已有的旧全局 DSH `mcp_paths` 登记（已有配置保持原样，用户可手动移除）。
- `builtinMcpPathDefaults` 为每个实际存在的 profile 生成 `${产品名} · ${profile}` 的格式/默认路径回落；无 profile 目录时不生成 profile 默认项。旧键名 `dsh` 的既有解析回落保留（不作为预设或自动检测入口）。
- 测试覆盖：域测试守 profile 预设/发现/空目录不合成/去重与多 profile 独立写入；UI 测试守 profile 预设按钮与回填；文档同步 `docs/features/workspace-mcp.md`、`docs/context/bdd-workspace-mcp.md`（MCP-21）、`docs/context/nsgo-parity-matrix.md` 与 `GLOSSARY.md`。

## 影响面

- `internal/agents`：`GlobalLayout` 增加 ProfileLayout 与 DSH 清单声明。
- `internal/support`：新增共享 profile 目录枚举原语（providers 与 workspace 复用）。
- `internal/providers/app_dsh.go`、`internal/workspace/{paths_crud,workspace,detected_paths}.go` 与对应测试；workspace UI 无需新增字段，预设按钮/路径表按返回条目自然呈现独立 profile 名称。
