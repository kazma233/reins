# 项目内路径拼接：创建技能/MCP 路径的快捷入口

- 日期：2026-12-02
- 状态：生效中（2026-12-30 补充：新建弹窗改为下方统一工具选择器 + 项目目录切换全局/项目级，见 [2026-12-30 决策](2026-12-30-workspace-source-tabs-and-agent-binding.md)）
- 来源：用户需求（自定义 skills/MCP 路径时，先选项目目录，再点 agent 自动拼出完整路径；当前用户需精确导航到各工具的隐藏目录）

## 结论

### 1. 项目布局知识回归，但只服务“创建路径”的拼接

`AgentSpec` 恢复 `Project *ProjectLayout`（`SkillDir` / `McpConfigPath`，相对项目根），
用于创建弹窗按项目根目录拼出预填值。**不恢复**项目注册表、项目级分发、
`project:agent` 复合地址或任何项目级同步行为；`config.yaml` 不新增项目字段。
项目根目录只在弹窗内存在，不持久化。

### 2. 新增两个命令

- `GetProjectPathPresets(projectDir) -> []ProjectPathPreset`：按 `AgentSpecs`
  顺序下发所有带项目布局的工具；`SkillDir`/`McpConfigPath` 为空串表示该工具
  没有对应落点。`SuggestedName` 按项目分组为 `<项目目录名> · <工具名>`。
- `SelectProjectDirectory(currentPath) -> WorkspaceSelection`：复用
  `DialogPort` 的目录选择器，不引入新的文件系统能力。

项目根目录必须是绝对路径或以 `~/` 开头；相对路径跟随进程 cwd，桌面应用里
不可预测，直接拒绝。拼接统一走 `support.JoinManifestRelative`，前端不自行
拼路径，避免 Windows 分隔符与 `~` 展开分叉。

### 3. 前端交互

技能/MCP 路径创建弹窗把全局预设与“项目内路径”合并在“快捷填充（可选）”
区，项目路径在预设下方：选项目根目录 → 点工具名 → 回填表单。技能回填
目录；MCP 同时回填配置文件、`configType`、`configPrefix`。条目名按
“项目 · 工具”预填，已有同名条目时前端追加 ` (2)` 序号。手填、原生目录/
文件选择器、全局预设全部保留；编辑弹窗不增加该区块。项目根目录切换或
清除后旧预填值不自动套用，需再次点 agent；表单里已回填/手改的值保留，
避免误删用户输入。输入根目录时前端即时校验绝对路径/`~/` 格式，不合法
直接在输入框下提示，不等到 blur 后才由后端报错。

### 4. 项目内落点

| Agent | Project.SkillDir | Project.McpConfigPath |
| --- | --- | --- |
| Codex | `.agents/skills` | `.codex/config.toml`（仅 trusted project） |
| Claude Code | `.claude/skills` | `.mcp.json` |
| OpenCode | `.opencode/skills` | `opencode.json`（官方也读取 `.opencode/opencode.json`） |
| ZCode | `.zcode/skills` | `.zcode/config.json` |
| Grok Build | `.grok/skills` | `.grok/config.toml`（项目级只贡献 MCP 等允许段） |
| Pi | `.pi/skills` | `.pi/mcp.json`（需 trust；不接受 legacy SSE） |
| DSH | `.dsh/skills` | 无项目级 MCP |
| Hermes | 无项目布局，弹窗不出现 | 无 |

### 5. SSE 防呆覆盖项目路径

`McpPathView.sseUnsupported` 原先只按全局配置文件绝对路径判定。项目路径
`<project>/.pi/mcp.json` 必须同样置灰，否则快捷入口会把 SSE server 写进 Pi
明确拒连的配置。实现按清单里的项目相对路径做组件级后缀匹配（大小写不敏感，
兼容 Windows），与全局精确路径共用同一份 writer 知识。

## 取舍与边界

- 不校验项目目录是否存在：路径条目本身允许在目录创建前登记，安装/同步时
  再创建。
- Codex 与 Pi 的项目配置文件受各自 trust 机制约束；Reins 只负责写入位置，
  不改变工具的信任状态。
- OpenCode 项目级允许根 `opencode.json` 与 `.opencode/opencode.json` 两种
  载体；本条固定写根文件，保持与旧 Reins 落点一致。
- 名称只是表单默认值，用户可改；后端仍只校验“非空 + 同组唯一”。

## 验证

- `internal/agents`：清单快照含项目布局；项目路径必须为安全相对路径。
- `internal/workspace`：项目预填值拼接、`~/` 展开、拒绝相对根目录、项目 Pi
  配置 SSE 标记、项目目录选择器端口测试。
- 前端：`uniquePathName`、`useProjectPathPresets` 单测；`pnpm check`、`pnpm test`。
- 手工验收：macOS/Windows 各选一次项目根目录，检查技能与 MCP 路径回填、
  MCP 格式与前缀、重名序号、清除后手填仍可用。
