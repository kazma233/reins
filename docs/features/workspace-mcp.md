# MCP 顶层页

- 功能域：workspace MCP 顶层页（模式 `mcp` / `rail-mcp`；MCP 服务登记、MCP 路径、矩阵同步与预演确认）
- 历史参考（旧 Wails/Vue 前端已于 2026-12-24 删除，仅作背景）：`frontend/src/features/workspace/components/panels/McpPanel.vue`、`McpCard.vue`、`ConfigProblemCard.vue`、`ProjectPathPresets.vue`、`dialogs/{McpCreateDialog,McpPathCreateDialog,McpSyncDialog}.vue`、`composables/{useMcpMutations,useMcpPathMutations,useMcpSync,useProjectPathPresets}.ts`、`mcpForm.ts`、`mcpSync.ts`、`model.ts`、`types.ts`、`api.ts` 及相关测试；文档依据 `docs/decisions/2026-11-28-mcp-matrix-sync.md`、`2026-11-19-mcp-format-detection-by-extension.md`、`2026-12-05-workspace-panel-entry-and-display.md`、`2026-12-09-provider...` 不适用，`2026-12-12-config-entry-problems.md`、`2026-12-13-mcp-matrix-cell-actions.md`、`2026-12-13-mcp-writer-interface-narrowing.md`、`2026-12-21-mcp-name-charset.md`、`2026-12-12-delete-cleans-disk-before-registration.md`、`docs/context/2026-09-15-mcp-config-mapping.md`、`docs/decisions/2026-12-29-dsh-profile-mcp-paths.md`
- 壳/公共约定：[workspace.md](workspace.md)、[shared-ui.md](shared-ui.md)
- BDD：[bdd-workspace-mcp](../context/bdd-workspace-mcp.md)

## 1. 核心模型（业务语义，必须保留）

### 1.1 MCP 服务登记（`mcps:`）

字段：`name`（登记名/条目名）、`transport`（`stdio` / `http` / `sse`）、`created_at`（创建时间毫秒，service 创建时填、更新保留；可为空）、`homepage`（可选）、stdio 用 `command`（必填）/`args`/`env`；远程用 `url`（必填）/`headers`；`timeout`（可选，毫秒）。**`enabled` 已废弃**：旧配置里的 `enabled` 被忽略、不再写回、不再写入工具配置。MCP 无启停开关，登记在盘上由矩阵同步决定写入/移除。

- 创建/改名名规则：`mcp name` trim 非空；新建与改名（新名 != 旧名）只收 `[A-Za-z0-9_-]+`（`mcp name 只能包含字母、数字、- 和 _：{name}`）；**存量名未改名豁免字符集**（历史名原地编辑/删除放行）。创建同名已存在报 `mcp name 已存在：{name}`；删除按名字移除所有同名（重复）raw 登记。
- 创建/更新 `normalizeRawMcp`：`homepage/command/url` trim 空变 nil；`args` trim 去空行；`env`/`headers` 只 trim 键并丢弃空键，**值不 trim**（界面解析时 trim 值；域入口归一按现有契约）；transport 分支校验：stdio 无 command 报 `stdio MCP 必须提供 command。`；http/sse 无 url 报 `远程 MCP 必须提供 mcp 链接。`；未知 transport `未知 transport：{value}`。
- service 侧（旧 wire 入口）：`CreateWorkspaceMCP` 解析 transport 字符串，壳内填 `created_at = currentTimestampMs()`（系统时钟早于 Unix 纪元归 0）；`UpdateWorkspaceMCP` 解析 transport 不填 created_at。新 Go UI 直接传类型化枚举/参数，参数校验仍保留。
- 删除 `DeleteWorkspaceMCP(name)`：**先盘面清理、后提交登记**：配置锁内 `Document()`；从 raw 移除同名（全部重复）登记；对**解析得了的** MCP 路径（`document.Config().McpPaths`）逐个按 writer 的认领键（`entryKeyFor(serverName)`，如 dsh 清洗名）移除条目；全部清理成功才 commit 写回 config.yaml。清理失败（路径文件读/解析/写失败）立即返回错误、登记保留、已清理的其他路径不回滚；重试幂等可继续完成。解析不了的路径（问题条目）跳过不报错、不清理。删除后不自动恢复已清条目；若放弃删除，可通过同步按登记装回。`updatedPaths` 返回 config.yaml 与有移除的路径去重排序。

### 1.2 MCP 路径（`mcp_paths:`）

字段：`name`（条目名，只 trim 非空 `路径条目名不能为空。`，无字符集限制；通过「项目内路径」绑定 `agent` 后条目名固定为项目根目录文件夹名且整条不可修改；存储键与展示名不同时可选 `name` 字段保留展示名，语义同技能路径；条目名带首尾空白的配置项按问题条目处理）、`agent`（可选，创建时项目内快捷拼接选定的工具规范键；空=未绑定）、`config_path`（配置文件真实路径，空报 `MCP 路径 {name} 的 config_path 不能为空。`）、`config_type`（配置格式，创建时选定，**创建后不可更换**；未知 `config_type` 整份配置在 YAML 解析层拒绝，错误 `未知 config_type：{value}`；旧 `hermes` 归一为 `common`）、`config_prefix`（写入节点前缀，按格式 `prefixRequired` 决定必填；留空时按**条目名**回落内置默认前缀，如条目名 `codex` 回落 `mcp_servers`；编辑不传 configType，业务域保留存量值；`config_prefix` 显式 `""` 在解析时不回落默认并可能触发 common 必填错误）。

- 删除 `DeleteMcpPath(name)`：只删除登记，不主动删除任何工具配置文件里的 MCP 条目（解析不了的条目也可删）。
  - 只删 raw 登记，不动任何工具配置文件；解析不了的问题条目也可删。已写入的 MCP 条目原样保留，需要移除请用同步弹窗收敛。

- 预设 `GetMcpPathPresets`：按 `AgentSpecs` 顺序为路径非空的工具生成 `{name=Label, configPath=DisplayPath, configPrefix, configType, formatDescription}`（当前含 Codex/Claude Code/OpenCode/ZCode/Grok Build/Pi/DeepSeek Harness 的各 profile/HermesAgent；路径跟随 env 重定向；Hermes 归一 common；dsh prefix 空）。DSH 按 `$DSH_HOME/profiles` 发现每个 profile 单独生成预设，`name` 为 `DeepSeek Harness · <profile>`、`configPath` 指向该 profile 的 `cordis.patch.yml`（无可用 profile 目录时不生成任何 DSH 预设，Reins 不创建 profile；目录读取失败返回错误，不静默当作空）；不再生成单一全局 `DeepSeek Harness` 预设。`GetMcpFormatInfos`：按格式首次出现顺序给 `{configType, description, formatExamples, prefixRequired}`（common/opencode/grokbuild/dsh；示例用该格式首个工具约定前缀生成 `my-server` 示例；构造失败返回空示例不报错）。
- 项目内路径快捷拼接：`GetProjectPathPresets` 只给有项目布局的工具（无 Hermes），字段含 `skillDir/mcpConfigPath/mcpConfigPrefix/mcpConfigType`；见 skills 文档 §7.2 通用 composer 行为。DSH 项目级仍只分发 skills（无 MCP 项目落点），profile 选择发生在全局 MCP 路径条目层面。

### 1.3 配置格式 writer 与文件操作（业务域，必须保持）

- 格式判定**只看扩展名**（小写 basename 最后一个点后缀；隐藏文件 `.json` 无扩展名）：`.json` → JSON；`.toml` → TOML；`.yaml/.yml` → YAML；其他报 `无法从文件名推断 MCP 配置格式：{path}，仅支持 json、toml 与 yaml`（不再内容探测）。
- `common`（prefixRequired=true，支持 JSON/TOML/YAML）：
  - JSON：stdio `{type:"stdio", command, args(空写[]), env(空写{})}`；http/sse `{type:"http"|"sse", url, headers?(非空才写)}`；不写 timeout / enabled。
  - TOML：stdio `command`, `args`/`env` 仅非空；http/sse `url`, `http_headers`（不是 headers）仅非空；`timeout` 写 `tool_timeout_sec = float64(ms)/1000` 浮点秒；不写 type/enabled。
  - YAML：stdio `command/args?/env?`；http/sse `url/headers?`；不写 type/timeout；空集合省略；用 `yaml.Node` 手术保留注释/键序/无关键；节点缺失创建映射，根/中间非映射报错（含「必须是映射」语义）；删空保留空映射/空集合。
- `opencode`（prefixRequired=true）：JSON（带根 `$schema` 头 `https://opencode.ai/config.json`，写 `mcp.servers`；stdio `{type:"local", command:[command,...args], environment?(非空)}`；remote `{type:"remote", url, headers?(非空)}`；`timeout` 毫秒整数；不写 enabled）；仅 JSON；TOML 报 `OpenCode config type 不支持 TOML。`；YAML 载体不支持报 `该 config type 不支持 YAML 载体。`。
- `grokbuild`（prefixRequired=true）：仅 TOML（其他扩展名四操作报 `Grok Build config type 仅支持 TOML。`）；stdio/remote 用 `headers`、`command/args?/env?`、`url`；`timeout` 必须整秒（毫秒须为 1000 倍数，否则 `Grok Build MCP timeout 必须是整秒（毫秒值须为 1000 的倍数）。`），写整数 `tool_timeout_sec`；不写 enabled/type、不写 http_headers。
- `dsh`（prefixRequired=false，无 prefix 概念）：Cordis patch YAML，认领 `name == "@deepseek-ai/dsh-mcp-client"` 且 `config.serverName == dshServerName(serverName)` 的 insert 条目；`serverName` 清洗：trim → 非 `[A-Za-z0-9_-]` 替换 `-` → 截断 32 字节；条目 `id: reins-{mcp}-{serverName}`、name 单引号样式；stdio config 键序 `serverName, transport:"stdio", command, args, env, cwd: UserHomeDir(), toolCallTimeoutMs: timeout ?? 60000, failOnStartupError:false`（无 HOME 报错 `无法解析 HOME 目录。`）；remote http/sse 都映射 `transport:"streamable-http"`，`serverName,url,headers?`；apply 命中原地替换 whole entry，否则追加 insert；保留其余用户操作（含 `!!js` 标签）不整文件重写；remove 删除命中 entry，insert list 变空则删该 op，删空仍写 `[]\n`；缺失文件 remove 为 noop 不创建文件；preview 返回操作序列 YAML 文本。
- JSON 读写：读取缺失/空 → 空 map；容忍 JSONC 注释/尾逗号再严格解码（`JSON 配置解析失败：{path}`；根非 object → `JSON 配置根节点必须是 object：{path}`）；写入整文件 2 空格缩进、键字典序、尾部换行、不转义 HTML，`WriteAtomic` 自动建父目录临时文件 rename；错误 `写入 JSON 配置失败：{path}` 等。
- TOML 读写：缺失/空 → 空 map；解析失败 `TOML 配置解析失败：{path}：{err}`；写入改用 `pelletier/go-toml/v2` 的 `unstable/edit` 文档级无损编辑，只修改 Reins 写入的条目及其键（已有条目按键级同步并保留注释，旧式数组表按元素同步并保留元素注释，新建表含空表写独立表头并追加在最近父表子树之后），保留其余注释、空行、键序与拼写，头部 UTF-8 BOM 写回保留；非法 TOML 解析失败且不写盘，错误不携带整份配置内容；契约是合法 TOML + 语义往返 + 幂等 + 未改动区域逐字节保留。
- YAML：缺失/空白/根 null → 空映射节点；根非映射报 `YAML 配置根节点必须是映射：{path}`；节点手术保留注释/键序。
- 条目构造防御校验：stdio 缺 command → `stdio MCP 缺少 command`；远程缺 url → `远程 MCP 缺少 mcp 链接`；未知 transport。`previewEntry` 先确认目标文件可解析再构造条目——写不进的文件不参与预览（构造失败进 `failedCreates`）。
- 配置视图 `McpPathView` **不含 configType**：包含 id（存储键）、name（展示名）、agent（可选工具规范键）、configPath(DisplayPath)、configPrefix、mcpFormatDescription、mcpFormatExamples、prefixRequired、sseUnsupported；按 pathId 字典序输出。
- SSE 防呆知识在 `internal/agents`（当前 pi 的 `mcp.json` 不接受 legacy SSE），业务域按**配置文件路径**判定（展开/项目相对路径后缀、大小写不敏感），与路径条目名无关，下发 `sseUnsupported`；矩阵禁用 SSE server 在该路径的格子并给出原因 `该工具不接受 SSE transport 的 MCP。`。
- 巡检 `inspection.mcps`：每个解析得了的 server 对每条解析得了的路径按 writer 认领键查在场：存在 `present`（detail「目标配置里已经存在同名条目。」）；缺失 `missing`（detail「目标配置里还没有同名条目。」）；读取/解析失败 `error`（detail「读取目标配置失败：{err}」）。同一次巡检按路径缓存条目读取；只读不改文件。问题条目没有巡检。
- 路径侧的条目视图 `inspection.mcpPaths`：每条解析得了的路径列出其配置文件里实际存在的条目（`entries`）：登记的 server 且按 writer 认领键命中为 `managed: true`（名称取登记 server 名）；配置文件里存在但不在 `config.mcps` 登记/不是 Reins 认领键的条目为 `managed: false`（名称取文件里的条目键，含工具自有前缀条目与手工条目）；登记 server 缺失不列出。路径读取失败时该路径 `state: error`、`detail` 带「读取目标配置失败：{err}」，`entries` 为空。未登记条目只读展示，不参与同步矩阵。
- 未受管控条目的预填配置 `prefill`（仅 `managed: false` 条目携带，无法识别时省略）：由条目所属 writer 反读该格式的既有条目，得到 canonical `transport/command/args/env/url/headers/timeout`（超时统一毫秒；空集合归一为 `[]`/`{}`，无值可空字段写 `null`）。反读与写入同源归属 writer：`common` JSON/TOML/YAML（JSON 识别 `type` 或按 command/url 推断，TOML 只认 `http_headers` 与浮点秒，YAML 读 `url/headers`）、`opencode` JSON（`local` command 数组 + `environment`、`remote` url/headers、`timeout` 毫秒）、`grokbuild` TOML（`headers`、整数秒）、`dsh` Cordis patch（`stdio` / `streamable-http`、`toolCallTimeoutMs`）。`prefill` 只服务新增弹窗快捷回填，不改变路径条目展示、巡检在场判断与同步矩阵语义。

### 1.4 矩阵同步语义

- 行 = 登记的 MCP server（解析形态），列 = MCP 路径。格子状态取巡检；勾选集合 = 期望态，**未传/未勾 = 未勾选**：每条路径收敛到该列勾选集合：
  - 勾选 + 未装（missing）→ `create` 写入；
  - 勾选 + 已装（present）→ `refresh` 刷新（覆盖为登记内容，纯刷新不进确认清单）；
  - 未勾 + 已装 → `remove` 移除；
  - 未勾 + 未装 → `none`。
  只收敛**登记在册的 server 名**（writer 的 `entryKeyFor` 口径），工具配置文件里手工其他条目永不触碰；同时只处理解析得了的路径，读失败路径整列/格禁用并在预演 warning 记录跳过，不中断其他路径。
- 梳理：`planMcpSync` 对输入 cells trim 后未知格子（空 server/path、server 不在 Mcp、path 不在 McpPaths）记 warning `跳过未知格子：{原值 server} → {原值 path}（登记里不存在）。`；重复 cell 合并。预演/执行在 store 锁内用同一份最新配置快照，执行严格要求配置整份可解析（`StrictConfig`，有任何问题条目整份拒绝报第一条）；预演 `PreviewMcpSync` 用 `store.Parse()` 严格入口同样整份拒绝；未知格子/坏路径 warning 进入预演/执行结果 warnings。
- **预演 `PreviewMcpSync({cells})`**：只读；返回 `{items, failedCreates, warnings}`：
  - items 只列状态会变化的格子：create（带 `configPath`、`format`、`content` 条目本体序列化文本、`detail:"条目不存在，将新建。"`）、remove（带 configPath、`detail:"条目已存在，将移除。"`）；refresh/none 不进清单（纯刷新 items 为空）。
  - 创建项构造失败（含目标文件不可解析/格式不支持/超时不能整秒等）只进 `failedCreates`（带 action=create、detail 错误原因；ConfigPath 空、Format/Content nil），不进 items、不执行；预演阶段 path 读取失败 → warning `MCP 路径 {name} 读取失败，本次同步不涉及该路径：{err}。` 并跳过该路径。
  - 预演返回的 `warnings` 非空时发应用内警告通知 `mcp-sync-warning`（常驻手动关闭），不在同步弹窗或确认弹窗内占位；每次开始同步重置为当前预演 warnings，预演失败/变空或关闭同步弹窗时关闭仅由预演产生的通知（执行结果 warnings 仍保留到手动关闭）。
- **执行 `SyncMcpsToPaths({cells})`**：严格配置校验后按路径字典序、server 字典序串行逐格原子写；一处失败不中断其余：成功 create/refresh → `Applied`（detail 含 `已写入 {DisplayPath}` 语义），成功 remove 且有实际移除 → `Removed`（detail 含 `已从 {path.Name} 移除 {server}`），remove 发现条目已不存在为 noop 不进 `Removed`；失败 create/refresh/remove → `Failed{server,path,detail=err.Error()}`；未知/坏路径/跳过 → `Warnings`。返回 `{applied, removed, failed, warnings}`。同步整批不自动取消/不抛半途中止；执行失败按格返回 `failed` 列表，由 UI 汇总到应用内错误通知（不写矩阵格子）。
- 同步完成后：status 表达成功（刷新后的矩阵），预演确认弹窗关闭，同步弹窗保持打开，用户勾选不重置；逐格失败/构造失败不写矩阵格子结果标记，汇总为 `服务 → 路径：原因` 行写应用内错误通知 `mcp-sync-error`（常驻手动关闭）；无对象归属的 warnings 合并预演/执行警告后写应用内警告通知 `mcp-sync-warning`（常驻手动关闭；含执行结果 warnings 时关闭弹窗仍保留，仅预演 warnings 则在关闭弹窗时关闭）；同步弹窗底部不预留结果文本槽位。
- 默认勾选（打开同步弹窗）= `present` 且可选格子全部勾选，因此默认动作纯刷新；错误格（路径状态 error）与 SSE 不支持格不可选、不参与行列全选/全选、不进勾选集合；disabled 格显示 `—` 与原因 title。

## 2. MCP 顶层页主视图

MCP 是模式栏顶层页（`mcp-page`），包含**首页（MCP 路径表）**与**MCP 服务子页（MCP 服务表）**两个视图，同一页面内切换。首页单一页头左侧标题「MCP」+ 说明，右侧页头动作区 `mcp-panel-actions` 含「同步已存在路径」（`mcp-sync-detected`，扫描磁盘上存在的全局 MCP 配置文件并自动补登记）与「管理 MCP 服务」（`mcp-open-servers`）；首页展示区 `mcp-panel-body` 只放 MCP 路径表（`mcp-paths-table`），表头动作区 `mcp-paths-actions` 放同步、新增 MCP 路径与刷新 `mcp-refresh`。「管理 MCP 服务」进入 MCP 服务子页，页头改用统一 `PageHeaderWithBack`（仅图标返回按钮 `mcp-servers-back`，可访问名称/Tooltip「返回 MCP」+ 标题「MCP 服务」，页头不放动作按钮），MCP 服务表头上方动作区 `mcp-servers-actions` 含「新增 MCP 服务」与刷新，展示区 `mcp-servers-panel-body` 只放 MCP 服务表（`mcp-servers-table`）。子页开关保存在 `workspaceVM`：进入/返回不重新读取工作区状态；刷新停留在当前子页并重置面板局部状态；切换顶层模式再进入回首页。不再有 skills/mcp tab，也不再有页头下方的第二道动作栏。

- 页头动作区：首页页头含**同步已存在路径**（次按钮，`mcp-sync-detected`，runningAction 禁用；点击整页 pageLock 并后台 reload，成功由路径表表达，失败发应用内错误通知 `mcp-sync-detected-error` 常驻手动关闭、fallback `同步已存在 MCP 路径失败。`）与**管理 MCP 服务**（secondary，进入服务子页）；MCP 路径表头动作区 `mcp-paths-actions` 为**同步**（primary）、**新增 MCP 路径**（secondary）、刷新 `mcp-refresh`，均按 runningAction 禁用；服务子页页头只放返回按钮与标题，MCP 服务表头上方动作区 `mcp-servers-actions` 放**新增 MCP 服务**（primary）与刷新 `mcp-refresh`（与首页不同时渲染）。
- 首页与子页各自一个独立滚动区（`mcp-paths-scroll` / `mcp-servers-scroll`），表头固定在滚动区上方，展示区为单张全宽无卡片表格（共享 `GridTracks` 列模板、单行表头、行间 hairline、整行 hover/active 与点击编辑）：
  - **MCP 路径表**（`mcp-paths-table`，标题 `mcp-paths-header`「MCP 路径 · N 项」，N=`config.mcpPaths` 数量）：列 `名称 | 配置文件 | 前缀 | MCP`；先渲染 `mcpPathProblems` 作为同表错误行，再渲染 MCP 路径行；空态「当前没有 MCP 路径。从预设（按工具预填）或自定义路径开始。」。
  - **MCP 服务表**（`mcp-servers-table`，标题 `mcp-servers-header`「MCP 服务 · N 项」，N=解析形态 `config.mcps` 数量，问题不计）：列 `服务 | 传输 | 摘要`；先渲染 `mcpProblems` 错误行，再渲染 MCP 服务行；空态「当前还没有 MCP 服务。」。
  - 两页视图上方渲染文档级问题提示条（kind `$zero`，hint `config.yaml 读不出来，没有条目可以显示。请直接修改该文件；文件位置见下方原因。`，无删除，不成卡）。
  - 整页读取错误 `AppLoadError`（retrying=runningAction，重试 `retryWorkspaceState`）；不额外显示「正在检查状态...」面板级 loading 提示。
- **MCP 服务行**：
  - 整行（`mcp-card-N`）或标题按钮（`mcp-card-edit-{name}`，`aria-label="编辑 MCP 服务：{name}"`，`disabled=runningAction`）点击打开编辑弹窗，hover/active 高亮整行，标题按钮仅保留焦点环与禁用态、不叠加自身 hover/active 底色；runningAction 时不可点；行上无编辑/删除按钮。
  - 列显示：服务 = 名称 + 有 `createdAt` 时第二行「新增于 {formatTimestamp(createdAt)}」；传输 = `stdio` / `HTTP` / `SSE`；摘要 = 命令或 URL（stdio 为 `[command, ...args].join(" ").trim()` 空则 `stdio`，远程为 url 空则 `sse`/`http`），有 `homepage` 时第二行「主页 {homepage}」，等宽单行截断 + Tooltip。
- **MCP 路径行**：
  - DSH profile 路径作为多条普通 MCP 路径条目展示，名称形如 `DeepSeek Harness · web`，配置文件显示对应的 `profiles/web/cordis.patch.yml`；无专用 profile 字段/标签，独立通过配置文件路径与条目名区分。
  - 整行（`mcp-path-card-N`）或标题按钮（`mcp-path-card-edit-{id}`，`aria-label="编辑 MCP 路径：{name}"`，runningAction 禁用）点击打开编辑弹窗（`id` 为存储键；展示名 `name` 同名时按工具区分键）；绑定工具的路径在弹窗中全部字段只读、标题「查看 MCP 路径」、无保存按钮（只能删除后重建）；未绑定条目正常可编辑；无删除按钮。
  - 列显示：名称（单行截断 + Tooltip；绑定工具的路径在名称文字后紧跟对应工具图标 `mcp-path-agent-icon-<id>`（`<id>` 为存储键），未绑定保持纯文本）；配置文件（等宽 `configPath` 最多两行换行截断 + Tooltip）；前缀（`configPrefix` 非空时等宽显示，空时弱化 `—`）；MCP = 只展示该路径配置文件里已存在的条目，不展示未关联：登记的 server 且命中认领键为成功色（绿色）pill `mcp-state-{name}-{pathId}`（tooltip=detail）；存在但不在登记/非 Reins 认领的条目为中性（白色）pill `mcp-state-unmanaged-{name}-{pathId}`（tooltip=「该条目不在 Reins 登记里，非受管。」）；列内**不渲染「已关联 / 未关联 / 非受管」文字标签**，分组只靠 pill 颜色区分；路径读取失败时显示 `读取失败` 危险色提示（tooltip=detail）。登记 server 缺失（`missing`）不展示；没有可展示条目时显示弱化 `—`；不显示 configType/格式说明。
- 问题条目：MCP 类（kind `mcp`）删除 → 打开删除 MCP 确认，`serverNames=[problem.id]`，`duplicate = config.mcps.some(name===problem.id)`；MCP 路径类（kind `mcpPath`）删除 → 打开路径删除确认（只删登记）；无名字不可删；详见 §3、§4。

## 3. MCP 服务创建 / 编辑 / 删除

### 3.1 表单模型与回填

`McpFormState`: `originalName string|null`、`name`、`transport`（默认 `stdio`）、`createdAt`、`homepage`、`command`、`args`（每行一个参数）、`env`（每行 `KEY=VALUE`）、`url`、`headers`（每行 `KEY=VALUE`）、`timeout`（文本）、`errors`。

- 创建：重置为空表单（transport=stdio，其余空）。编辑：`formFromMcp`：originalName=name；`name`；transport；createdAt；`homepage/command/url` null→空串；`args` 用 `\n` 连接；`env/headers` 用 `KEY=VALUE\n` 连接（保持对象枚举顺序，值 `?? ""`）；`timeout` null→空串否则数字字符串；errors 清空。
- 字段改动按字段清除错误；transport 切换旧实现未清错误（以功能语义为准：切换时可按 transport 清理对应字段错误，不保留过期错误，至少校验时重新一次算全）。
- 逐字段校验 `buildMcpErrors`（提交时计算全部并展示）：
  - 名称 trim 空 → `请填写 MCP 名称。`；trim 后新名 != `originalName` 且不匹配 `^[A-Za-z0-9_-]+$` → `MCP 名称只能包含字母、数字、- 和 _。`（存量名未改豁免）。
  - stdio 且 command trim 空 → `stdio 模式需要填写 command。`。
  - 非 stdio 且 url trim 空 → `远程模式需要填写 MCP 链接。`。
  - 弹窗 Timeout 使用数字输入框（`base.NumberInput` 自定义语义样式）：非负整数毫秒（最小值 0、step 100、snap 1），留空表示 `nil` 不写入，清空/删除可恢复为空；非法文本由数字控件拒绝或恢复，不产生字段错误。`buildMcpErrors` 仍保留 `timeout 需要是大于等于 0 的数字。` 作为非 UI 入口/逻辑状态校验兜底，与 Go `*uint64` 整数契约一致。
  - stdio 校验 `env`（不校验 headers）；远程校验 `headers`（不校验 env）：逐行 `KEY=VALUE`，分隔取第一个 `=`（值内 `=` 保留）；空行忽略；trim 后行无 `=` 或 `=` 在首位 → `Env 第「{该行 trim 文本}」行缺少 “=”，每行需要写成 KEY=VALUE。`（Headers 同理，label 为 Headers/Env）；错误只报第一条坏行。
  - 其余（homepage、args）无错误槽；不解析引号、不支持注释；`args` 按行 split、trim、去空行；env/headers 值 trim、重复 key 后者覆盖；空值解析为 `{}`。
- Payload 组装（只带当前 transport 字段，提交时界面与域入口各再做一次 normalize）：
  - `name` trim；`transport`；`homepage` trim 空→null；
  - stdio：`command` trim、`args` 行数组、`env` map、`url=null`、`headers={}`；
  - 非 stdio：`command=null`、`args=[]`、`env={}`、`url` trim、`headers` map；
  - `timeout`：trim 空→null 否则数字（Go wire `*uint64`）。
- 创建弹窗快捷回填（未受管控）：从 `inspection.mcpPaths[*].entries` 收集 `managed=false` 的条目，按名称去重（同一名称优先取带 `prefill` 的条目，否则取首个出现项）并按名称字典序；仅创建形态有候选时在弹窗 body 顶部渲染 `mcp-unmanaged-row`：文本 `未受管控：` + 可点击名称按钮（`mcp-unmanaged-fill-{name}`，`RoleButton` 带「快速填写 MCP：{name}」可访问名，重名只出现一次，受管条目不出现）；无候选或编辑形态不渲染该行。点击名称按该条目 `prefill` 回填 `name` 与 `transport/command/args/env/url/headers/timeout`（`args` 每行一个、`env/headers` 排序为 `KEY=VALUE` 每行、`timeout` 为毫秒数字字符串），清空 `errors`（含 `form`），保持创建形态与弹窗打开、不自动调用域入口；`prefill` 缺失时只填 `name`、transport 回 `stdio`、连接字段清空。回填不自动清洗名称，提交仍走原有校验与 `CreateWorkspaceMCP`，所有字段可继续编辑；切换另一候选覆盖回填。候选随工作区状态刷新更新。
- 弹窗 UI（McpCreateDialog）：标题 创建「新增 MCP 服务」/编辑「编辑 MCP 服务」；eyebrow MCP；确认「添加」/「保存」；编辑形态左下「删除 MCP 服务」危险按钮（disabled=loading），创建不显示；关闭 disabled=loading；body 顶部（创建形态有未受管控候选时）为 `mcp-unmanaged-row` 快捷回填行；顶部表单错误 `errors.form`；字段：
  - 名称（必填 `*`，tip `唯一标识。会作为配置里的 MCP 名称，只能包含字母、数字、- 和 _。`，错误槽 `mcp-name-error`）；
  - 主页（选填，tip `选填。用于记录作者主页、项目地址或文档地址，不参与连接。`，无错误槽）；
  - 传输方式：三段 choice chips `stdio` / `http` / `sse`（`mcp-transport-stdio/http/sse`，`RoleButton` + `Pressed`；tip 说明 stdio 本地命令、http/sse 远程连接）；选中项 Accent tint 底 + Accent 边框/文字 + 实心点，未选中项 Surface 底 + Line 边框 + 空心点；
  - stdio：`Command`（必填，tip 示例 npx/uvx/docker，错误槽 `mcp-command-error`）、`Args`（每行一个参数，按序写数组，空行忽略；多行输入固定高度 72pt，内容超出在输入框内滚动）、`Env`（每行 `KEY=VALUE`，错误槽 `mcp-env-error`；固定高度 72pt，超出滚动）；
  - 远程：`连接地址`（必填，tip http/sse 都填这里，错误槽 `mcp-url-error`）、`Headers`（每行 `KEY=VALUE`，错误槽 `mcp-headers-error`；固定高度 86pt，超出滚动）；
  - `Timeout`（选填，毫秒，留空不写；数字输入框 + 增减步进按钮，输入框 placeholder「毫秒」，最小值 0，错误槽 `mcp-timeout-error`）。
  字段错误通过 `aria-invalid`/`aria-describedby` 与对应输入关联（错误 id 固定语义，可重设计改名但关联与可读性保留）；错误一次展示全部字段。

### 3.2 保存与重命名确认

- 提交：校验失败不调用域入口、不置 loading；成功后置弹窗 loading + 整页 runningAction。
- 编辑且**名字真的变化**（`payload.name != originalName`）且该旧名已安装到至少一条路径（`inspection.mcps[name].paths` 中 `state===present` 的 pathId 去重列表非空）→ 不立即保存，打开**重命名并同步确认弹窗**（叠在编辑弹窗之上）：
  - eyebrow `MCP`；标题 `重命名并同步: {originalName} → {nextName}`；说明 `该 MCP 服务已安装到 {N} 条 MCP 路径，重命名后需要同步更新这些路径的配置。`；取消 `取消`；确认 `同步 {N} 条路径`（loading 时 `同步中...`）；失败弹窗保持可重试/取消，错误发应用内错误通知 `mcp-rename-error`（常驻手动关闭，fallback `更新 MCP 服务并同步已安装路径失败。`），不预留错误位。
  - 确认调用**一次** `UpdateWorkspaceMCP(originalName, payload)`：域入口在锁内严格配置校验 → 对每个已装旧名的解析路径先 apply 新名条目再 remove 旧名条目（旧名按 writer `entryKeyFor` 判断已装；中途失败立即返回、登记仍保留旧名、已改路径不回滚，重试幂等）→ 全部成功才替换登记。成功后同时关闭重命名确认与编辑弹窗；取消只关确认弹窗，编辑弹窗与表单保留。
  - 名字未变：即使已安装也直接 `UpdateWorkspaceMCP`（不弹确认）；内容变化不自动传播，由同步弹窗刷新。改名但未安装：直接保存不弹确认。
- 创建直接 `CreateWorkspaceMCP(...)`；保存失败：错误写入 `form.errors.form`（替换所有字段错误）并留在编辑弹窗；fallback：创建 `添加 MCP 服务失败。` / 编辑 `更新 MCP 服务失败。`；loading 复位；成功后台 reload workspace（先重读再 onSuccess 关闭弹窗并重置状态）。保存/确认过程中按钮 loading 文案语义（「保存」可显示保存中，确认「同步中...」等）。
- 删除入口：编辑弹窗左下「删除 MCP 服务」→ 先关闭编辑弹窗，再打开删除确认弹窗（不直接从编辑提交）。
- 删除 MCP 确认：eyebrow `MCP`；标题 `删除 MCP 服务: {names.join(", ")}`；描述：基础 `删除后会一并移除各 MCP 路径配置文件里该 MCP 服务的条目。`；`duplicate=true` 时前缀 `这个名字下的登记不止一条，删除时全部移除。`；取消 + 危险确认按钮（loading「删除中...」/否则「确认删除」）；失败弹窗保持可重试、错误发应用内错误通知 `mcp-delete-error`（常驻手动关闭，fallback `删除 MCP 服务失败。`），不预留错误位；执行 `DeleteWorkspaceMCP(serverNames[0])`；成功后关闭并后台 reload（沿壳动作规则）；loading 中关闭/取消/确认禁用。问题条目删除只传一个 id，duplicate 按当前可解析同名是否存在计算。

## 4. MCP 路径创建 / 编辑 / 删除

### 4.1 表单与校验

`McpPathFormState`：`originalName string|null`、`name`、`configPath`、`configType`（仅创建可填）、`configPrefix`、`errors`。创建默认全空（不预填工具）；编辑回填 originalName/name/configPath(=path.configPath)/configType 置空（不传）/configPrefix/errors；configPrefix 必填取 `path.prefixRequired`，格式说明/示例取 path 视图。

`buildMcpPathErrors(form, prefixRequired)`：

- name trim 空 → `请填写条目名。`；
- configPath trim 空 → `请填写 MCP 配置文件路径，或先选一个预设。`；
- 创建模式（originalName===null）且 configType trim 空 → `请选择 MCP 配置格式。`（编辑不要求）；
- `prefixRequired` 且 configPrefix trim 空 → `请填写 configPrefix。`。
提交时计算全部错误展示；字段修改按字段清错；错误与输入关联。

### 4.2 弹窗 UI 与字段

标题 创建「新增 MCP 路径」/编辑「修改 MCP 路径」；eyebrow MCP 路径；确认「添加」/「保存」；编辑左下「删除 MCP 路径」危险按钮（disabled=loading），创建不显示；关闭 disabled=loading；字段错误原位显示，保存/加载/选择失败走应用内通知（不在弹窗顶部预留错误位）；内容：

- 创建形态「快捷填充」分组在路径详情下方（`mcp-path-tool-group`；编辑不显示）：
  - 工具按钮在上、项目目录控制器在下：工具按钮（`mcp-path-tool-<agentKey>`）按 `AgentSpecs` 顺序排列；项目目录控制器（`mcp-path-project-root` 输入、`mcp-path-project-pick` 选择项目、`mcp-path-project-clear` 清除）位于工具行下方。项目目录为空为全局模式，已填为项目级模式。
  - 全局模式点击工具回填该工具全局预设（不绑定 `agent`，字段可编辑，不记工具图标）；项目级模式点击支持项目布局的工具回填项目级预设并绑定 `agent`（名称固定目录名、字段只读、格式选项禁用）；HermesAgent 与 DeepSeek Harness 不支持项目级 MCP，项目级下置灰并 hover 提示 `HermesAgent 不支持项目级 MCP 路径。` / `DeepSeek Harness 不支持项目级 MCP 路径。`；清除项目目录恢复当前工具的全局预设并解锁。
  - 双向互斥：全局模式选中 DeepSeek Harness（profile）或 HermesAgent 后，项目目录输入与选择按钮禁用并 hover 提示原因（`mcp-path-project-blocked-tip`）；改选支持项目级的工具后恢复可选。
  - 工具预设加载：loading「正在读取预设...」；失败走应用内错误通知 `mcp-path-presets-error`（默认错误 `读取预设失败。`），不在弹窗内显示 LoadError/重试。
  - **DeepSeek Harness profile**：全局 MCP 保留每个 profile 一个选项；工具行内按钮与其它工具按钮同样式（`choiceChip` 外观：圆点 + 边框 + 选中强调，`mcp-path-tool-dsh`），点击用 `base.Popover` 弹出浮动面板，面板内按 flex 横排（`shared.Toolbar`）放每个 profile 的 choice chip 选项（`mcp-path-preset-<profile name>`，保留 `Pressed` 选中态，busy 禁用），按钮文案只显示 profile 名（去掉 `DeepSeek Harness · ` 前缀，如 `web`/`desktop`）；选中后回填 `name/configPath/configType/configPrefix`（`agent` 为空、字段可编辑）并关闭浮层；没有可用 profile 时按钮禁用并 hover 提示 `未发现 DeepSeek Harness 的 profile，无法添加该工具的 MCP 路径。`；项目级下按上面规则禁用。
- 路径详情：
  - 名称必填 `*`（tip 显示名；错误 `mcp-path-name-error`）；
  - MCP 配置文件必填 `*`（tip 写进该配置文件；错误 `mcp-path-config-error`）+「选择配置」次按钮（`selectMcpPathConfigFile(currentPath.trim() || undefined)`；取消无变化；成功填 `workspaceDir` 并清 configPath 错误；失败走应用内错误通知 `mcp-path-pick-config-error`（fallback `选择 MCP 配置文件失败。`），不在弹窗内预留错误位；只锁弹窗不占整页）；
  - `configPrefix` 输入（无条件显示，无必填星；位于配置格式 / MCP 配置格式上方；tip 写入配置文件的节点路径，部分格式无前缀概念留空即可，预设回填为该工具固定约定；错误 `mcp-path-prefix-error`）；
  - 配置格式（仅创建）必填 `*`（tip 条目形态由格式决定；创建后不可更换；示例按该格式约定前缀生成；错误 `mcp-path-type-error`）：loading「正在读取配置格式...」；失败走应用内错误通知 `mcp-path-formats-error`（默认 `读取配置格式失败。`），不在弹窗内显示 LoadError/重试；加载成功后**配置格式选项保留在路径详情内**（`mcp-path-format-panel` 无背景/无边框，与快捷填充分组同样式；绑定工具创建时仍显示该区域但选项禁用）；格式选项（`info.configType`，`TestID mcp-path-format-<type>`，`RoleButton` + `Pressed` 选中语义，loading 禁用）选中态用 Accent tint 底 + Accent 边框 + Accent 文字 + 实心小圆点，未选中态用 Surface 底 + Line 边框 + 中性文字 + 空心小圆点，悬停保持选中态；**格式说明与示例预览移到弹窗最底部**（`mcp-path-format-preview` Inset 面板，位于「快捷填充」工具分组之后，顶部带标题「格式预览」）：正文说明 + 示例（每个示例 = 弱化 label + 独立代码井：Surface 底 + Line 边框 + 圆角 + 等宽可复制代码正文），未选或找不到时无预览面板；
  - 编辑态若 `formatDescription` 非空在 `mcp-path-format-info` 独立 Inset 面板显示 `MCP 配置格式` 标题 + 正文说明 + 示例，同样放在弹窗最底部（路径详情下方）；每个示例同创建态用 label + 独立代码井（Surface 底 + Line 边框 + 圆角 + 等宽可复制代码正文），与普通字段/裸文本明确分层；无描述时不渲染该面板；
- 切换配置格式行为：设置 `form.configType`；取 `presets.find(item.configType===configType)` 为该格式代表；`currentPrefix = form.configPrefix.trim()`；若 `currentPrefix===""` 或它等于**其他格式**预设的约定前缀且非空 → 把 configPrefix 设为代表预设的 configPrefix（无代表则空）；用户手填自定义前缀**不覆盖**；路径/configPath 不改；不清字段错误（重写可改为清对应错误，但语义需保留：自定义前缀不被覆盖）。创建时 prefixRequired 由 `formatInfos.find(configType)?.prefixRequired` 决定；formatInfos 加载失败缺项时按已知格式兜底（除 `dsh` 外均要求前缀；`dsh` 允许空），编辑时用 `path.prefixRequired`，与业务域 writer 校验保持一致。
- 提交：校验失败停止；创建 `CreateMcpPath(name.trim, configPath.trim, configType.trim, configPrefix.trim, agent)`；编辑 `UpdateMcpPath(currentID, name.trim(), configPath.trim(), configPrefix.trim())`（不传 configType；绑定条目域入口拒绝修改；编辑绑定条目的弹窗整条只读）；弹窗 loading + 整页 runningAction；失败写应用内通知（含「已存在」类重复错误用警告通知，其余用错误通知），弹窗保持输入与可重试；字段必填校验仍原位显示；成功后台 reload 并关闭弹窗、重置表单/预设/错误。

### 4.3 删除 MCP 路径（只删登记）

- 从编辑弹窗删除：先关闭编辑弹窗，再打开删除确认（`openMcpPathDeleteDialog(id, name)`；不运行清理预演）。
- 从问题条目删除：`openMcpPathDeleteDialog(problem.id, problem.id)`。
- 确认弹窗：eyebrow MCP 路径；标题 `删除 MCP 路径: {name}`；取消 + 危险确认（loading `删除中...`/否则 `确认删除`）；描述固定：`删除只移除这条 MCP 路径登记，不会删除任何工具配置文件里的 MCP 条目：已写入的配置原样保留。`；无清理预演、无清理开关。
- 确认执行：调用 `DeleteMcpPath(id)`（只删登记）；失败弹窗保持可重试、错误发应用内错误通知 `mcp-path-delete-error`（常驻手动关闭，fallback `删除 MCP 路径失败。`）、不预留错误位；成功关闭并后台 reload。取消/关闭清空全部删除弹窗状态。
- 删除永不清理工具配置文件：已写入的 MCP 条目原样保留，需要移除请用同步弹窗收敛。

### 4.4 同步已存在 MCP 路径（自动识别全局配置文件）

- 入口仅 MCP 首页页头按钮「同步已存在路径」（`mcp-sync-detected`）；启动/刷新/进入页面不自动扫描或改写 config.yaml，删除自动加入的路径后不会自动补回，需要时由用户再次点击按钮。
- 业务域 `SyncDetectedMcpPaths` 在配置锁内按 `AgentSpecs` 顺序检测每个工具的 MCP 配置文件（`Root.ResolvePath` 解析 env 重定向；`os.Stat` 跟随符号链接且必须是文件、不能是目录）：普通工具检测全局路径，DSH 逐个检测各 profile 的 `profiles/<profile>/cordis.patch.yml`；解析失败、不存在或不是文件跳过；profile 目录读取失败（非不存在）返回错误，格式 `读取 <工具> profile 目录失败：<DisplayPath>：<原因>`（`<工具>` 为工具产品名 `spec.Label`）：路径存在但不是目录时原因固定为「该路径不是目录（请检查是否被同名文件占用）」（`support.ErrNotDirectory`，`errors.Is` 可判），其余附系统错误；只有磁盘上真实存在的配置文件才补齐。
- 去重与命名：非 profile 工具的新条目名取工具产品名 `spec.Label`（Codex / Claude Code / OpenCode / Grok Build / Pi / HermesAgent 等），DSH 按发现的每个 profile 生成独立候选名 `DeepSeek Harness · <profile>`（profile 排序；无可用 profile 目录时不生成候选，且只在该 profile patch 文件真实存在时加入），`config_path` 写 `DisplayPath(resolved)`，`config_type` 与 `config_prefix` 取清单 `spec.Mcp`（始终显式写入 config_type；prefix 非空写字符串、为空（dsh/hermes）写 null 由格式自身判定）；已有条目名与候选名或内置键同名（忽略大小写）跳过（旧全局 `DeepSeek Harness` 登记不阻止新增 profile 条目），已有条目（任意名字）解析/规范化后的 config_path 与候选相同也跳过；已有条目一律保留不覆盖/不删除；DSH 不再检测全局 `$DSH_HOME/cordis.patch.yml`。
- 单次扫描后一次性 `Commit` 写回；无新增不写盘。返回 `{added, updatedPaths}`（`added` 按清单顺序；`updatedPaths` 为 config.yaml，空新增时为空数组）。写盘失败整份不生效，UI 发应用内错误通知 `mcp-sync-detected-error`（常驻手动关闭，fallback `同步已存在 MCP 路径失败。`）；成功由后台 reload 后的路径表表达。操作幂等。

## 5. 矩阵同步弹窗（McpSyncDialog）与确认执行

### 5.1 弹窗结构

- 标题「同步 MCP 服务到 MCP 路径」；eyebrow MCP 同步；关闭 disabled=busy（busy=confirming || 父 loading，后者含预演/执行/整页 runningAction）；底部 actions：只保留右侧主按钮 `开始同步`（loading 时 `同步中...` + Busy；disabled=`!canConfirm`，canConfirm=!busy && servers>0 && paths>0；**不要求至少勾一格**——空勾选同步会把所有已装登记 server 从所有路径移除，是明确收敛语义，界面确认流程需覆盖；如担心误操作可保留系统预演确认，见下）；不预留结果区/结果槽位。
- 空态：无 server → `还没有登记 MCP 服务。先「新增 MCP 服务」再回来同步。`；无 path → `还没有登记 MCP 路径。先「新增 MCP 路径」再回来同步。`。
- 说明文案语义：勾选就是期望状态；每条路径收敛到该列勾选：勾选写入/刷新，取消勾选已装条目会在同步时移除；默认已装全勾（纯刷新）；读取失败的路径整列禁用。
- 表格：行 = `configDocument.config.mcps`（解析形态），列 = `configDocument.config.mcpPaths`（按视图顺序 pathId 字典序）；行列头：
  - 角格：select-all 复选框（`checked=allSelectableChecked`）+ 文本 `服务 \ 路径`；
  - 列头：每 path 一个复选框（`checked=columnAllChecked(pathId)`，toggleColumn）+ 名称（单行尾省略）；列头 title 提示拼接完整 path 名 + `configPath` +（prefix 非空时 `\n前缀：{prefix}`）+ `\n{mcpFormatDescription}`；
  - 行头：每 server 复选框（`checked=rowAllChecked(server.name)`，toggleRow）+ server 名称（单行尾省略）；行头 title 含完整 server 名 + `formatMcpTransport(transport)`（`本地命令（stdio）`/`HTTP`/`SSE`）。
  - 单元格：可选时显示复选框（checked=isCellChecked，disabled=busy，title=pathItem.detail，toggleCell）；不可选时显示 `—` 与 title=禁用原因（error 格优先 `pathItem.detail || "读取目标配置失败。"`；否则 SSE 不支持原因 `该工具不接受 SSE transport 的 MCP。`）；格子底色按巡检状态 present/missing/error（缺失默认 neutral）；不渲染逐格执行结果标记。
  - 列/行/全选只作用于**可选格子**；禁用格永不在勾选集合。旧实现列/行头复选框无 indeterminate（仅 checked 布尔）；重写可用三态显示部分选中但**行为必须一致**：点击行头/列头在全选当前可选集合时取消该集合，否则补齐该集合；全选角格同理（全部可选 server 的 rowAllChecked 驱动；若某 server 无可选路径，旧 `rowAllChecked` 恒 false，重写建议以“所有可选格全选”判断并保持可操作语义并补测试）；`toggleAll` 在 `!allSelectableChecked` 时把所有可选格勾上，否则全部取消；不禁用格。选中计数显示 `已勾选 N 格`。
  - 每格执行/预演结果：不渲染逐格结果标记；失败与构造失败统一在同步完成时汇总到应用内错误通知 `mcp-sync-error`（`服务 → 路径：detail` 行，手动关闭）。
- 打开/关闭状态：每次 open 变为 true 时重置 `checked = defaultCheckedCells(servers, paths, cellStates)`（present 且可选全勾），清 `previewWarnings`；关闭不作要求，下次打开重置；同步后 props/inspection 刷新但**不重置用户勾选**（勾选是期望态，保持编辑；若路径/服务集合变化重写可按新集合裁剪已不存在的勾选）。预演/执行期间 busy 锁关闭与全部复选框；`confirming` 在点击开始同步后置 true 并保持到流程结束（父通过 loading 兜住异步阶段）。

### 5.2 纯逻辑规则（mcpSync.ts，迁 Go 单测+BDD）

- `buildMcpCellStates(inspection)`：server name → pathId → `McpPathStateInspection`；无 inspection 为空。
- `isCellSelectable(transport, sseUnsupported, pathItem)`：pathItem.state === error → false；transport === sse 且 sseUnsupported → false；否则 true。
- `defaultCheckedCells(servers, paths, cellStates)`：只勾 present 且可选的格子；其他（missing/error/不可选）不勾。
- `toggleCell`、`setCellsChecked` 均不可变返回新集合；`collectCheckedCells` 展开为 `[]McpSyncCell`：server 名字典序、每 server pathId 字典序。
- `excludeCells(cells, excluded)`：按 `serverName + "\n" + pathId` 过滤（用于剔除预演 `failedCreates` 对应格子，保证确认清单即执行集合）；`countCheckedCells`。
- `mcpSyncFailureText(failed, failedCreates)`：先 `failedCreates` 生成 `{server} → {path}：{detail || "条目构造失败，未执行。"}`，再 `failed` 生成 `{server} → {path}：{detail || "同步失败。"}`；按行换行连接，供 `mcp-sync-error` 通知文案使用；null/空为空串。

### 5.3 预演 → 确认 → 执行流程（useMcpSync）

- 用户点击「开始同步」：收集当前 `checked` 过滤掉已不存在/不可选格 → `cells`；`mcpSyncDialog.loading=true`；调用 `PreviewMcpSync({cells})`：
  - 成功：`items=preview.items ?? []`、`failedCreates=preview.failedCreates ?? []`、`warnings=preview.warnings ?? []`（非空发应用内警告通知 `mcp-sync-warning`，常驻手动关闭；为空时关闭旧通知）；`executable = excludeCells(cells, failedCreates.map({serverName,pathId}))`。
    - 若 `items.length === 0`（纯刷新/只有构造失败/无变化）：**不弹确认**，直接执行 `SyncMcpsToPaths({cells: executable})`（携带 `failedCreates` 用于失败通知汇总），流程同下；
    - 否则打开确认弹窗（叠在同步弹窗上方）：loading=false、items、failedCreates、pending=executable；不显示预演 warnings 或错误槽位（已走通知）；
  - 失败（例如严格配置校验拒绝、预演报错）：发应用内错误通知 `mcp-sync-error`（fallback `预演同步失败。`，常驻手动关闭）；不打开确认；弹窗不关；按钮解锁（finally `mcpSyncDialog.loading=false`）；预演 warnings 与执行 warnings 一致走通知，不静默丢弃。
- 确认弹窗（ConfirmDialog 语义 + 自定义内容）：eyebrow `MCP 同步`；标题 `确认同步`；说明 `勾选集合就是期望状态：确认后按清单收敛，未列出的已装条目只做刷新。`（该说明措辞与“未勾选已装会移除”的单向一致；更准确表述可优化为“未勾选的已装条目将移除”，不改变行为）；取消 `取消`；确认 `确认同步`（loading `同步中...`）；失败走应用内错误通知 `mcp-sync-error`、弹窗保持可重试/取消、不预留错误位；内容按动作分组：
  - **将写入 N 项**：`McpSyncActionCreate` items；每行 `{serverName} → {pathId}` + 折叠 `<details>`「写入内容」展示 `<pre>{item.content}</pre>`（条目本体序列化文本；构造失败的创建项不在本组）；
  - **将移除 N 项**：`McpSyncActionRemove` items；每行 pair；
  - **无法写入 N 项（已跳过）**：`failedCreates` 每行 pair + `{item.detail}` 错误文本（红色语义）；
  - 某组无项不渲染。
- 确认执行：`mcpSyncPreviewDialog.loading=true` + `mcpSyncDialog.loading=true`；调用 `SyncMcpsToPaths({cells: pending})`（注意：传入待执行的 executable，`failedCreates` 仅传给 UI 失败汇总不入请求）；成功后：
  - `warnings = result.warnings ?? []`，与预演 warnings 合并去重后非空发应用内警告通知 `mcp-sync-warning`（常驻手动关闭，同 ID 替换；结果 warnings 记录为执行结果，关闭同步弹窗时保留通知；为空且无预演警告时关闭通知）；
  - 失败/构造失败用 `mcpSyncFailureText(result.failed, failedCreates)` 汇总，非空发应用内错误通知 `mcp-sync-error`（常驻手动关闭）；成功格子由刷新后的矩阵状态表达，不逐条显示、不写格标记、不设底部结果区；
  - 关闭确认弹窗（同步弹窗保持打开）；`reloadWorkspaceState({background:true})`（先/后按动作规则，不切整页 loading；矩阵刷新为新巡检状态，用户勾选不重置）；
  - `mcpSyncDialog.loading` 复位。
  - 执行失败（命令级异常，如严格配置校验/写前失败）：发应用内错误通知 `mcp-sync-error`（fallback `同步失败。`，常驻手动关闭），确认弹窗保持打开可重试/取消；两个 loading 复位。取消确认只关确认、不改盘、保留勾选；结果清空规则按打开/开始同步重置。
- 结果关键语义：勾选集合是期望态；执行与预演各自面对当下盘面算动作（预演→执行间漂移不设重试；执行新出现冲突/不可写按失败或跳过回执；用户可重新发起）；只动登记 server 名；单格失败不中断；成功由刷新表达；失败/无法写入原因汇总进应用内错误通知可读；整批 warnings 进应用内警告通知。

## 6. 域入口映射

| 功能 | 旧方法（WorkspaceService） | 说明 |
|---|---|---|
| MCP 路径预设/格式信息 | `GetMcpPathPresets`、`GetMcpFormatInfos` | env 解析后真实路径；格式描述/示例/prefixRequired |
| 项目路径预填/选择 | `GetProjectPathPresets`、`SelectProjectDirectory`、`SelectMcpPathConfigFile` | 见 skills/统一工具选择器；文件选择取消 null |
| 工作区状态（巡检） | `GetWorkspaceState` | document（config + problems）+ inspection（每个 server 各路径 present/missing/error、路径 sseUnsupported、未受管控条目的 `prefill` 等） |
| MCP 服务 CRUD | `CreateWorkspaceMCP`、`UpdateWorkspaceMCP`、`DeleteWorkspaceMCP` | 创建填 created_at；更新改名锁内路径手术、内容不传播；删除先清理后提交登记 |
| MCP 路径 CRUD | `CreateMcpPath`、`UpdateMcpPath`、`DeleteMcpPath` | 更新保留 config_type；删除只删登记不清理配置文件；重复判定带工具 |
| 同步已存在 MCP 路径 | `SyncDetectedMcpPaths` | 按 `AgentSpecs` 检测磁盘上真实存在的全局 MCP 配置文件并补写未登记路径；仅按钮触发；返回 `{added, updatedPaths}` |

| 矩阵预演/执行 | `PreviewMcpSync`、`SyncMcpsToPaths` | 见 §1.4；执行锁内严格配置；返回 items/failedCreates/warnings 与 applied/removed/failed/warnings |

业务域测试保留（`workspace_mcp_sync_test.go`、`mcp_formats_test.go`、`mcp_hermes_test.go`、`workspace_dsh_test.go`、`workspace_grokbuild_test.go`、`workspace_test.go`、`workspace_config_test.go`、`config_document_test.go`、`types_wire_test.go`、`service_test.go` 等；具体断言见矩阵）。UI 不重新实现格式/字段映射/判重/冲突判定。

## 7. 错误、边界与重写需核对点

- 重复判定：`(名称, agent)` 唯一，且同一工具内配置文件路径唯一；不同工具可登记同一配置文件（存储键不同时附加工具后缀）；未绑定条目按名称与路径唯一。
- 错误文案契约（原文/语义保留）：`未知 transport：…`、`stdio MCP 必须提供 command。`、`远程 MCP 必须提供 mcp 链接。`、`mcp name 不能为空。`、`mcp name 只能包含字母、数字、- 和 _：…`、`mcp name 已存在：…`、`MCP not found: …`、`路径条目名不能为空。`、`MCP 路径 {name} 的 config_path 不能为空。`、`未知 config_type：…`、`MCP 路径 {name} 的 config_prefix 不能为空。`、`MCP 路径已存在：…`、`MCP 路径不存在：…`、`MCP 路径配置文件已存在：…`、各 writer 错误（仅支持 TOML/整秒/必须是 object/table/map/无法从文件名推断格式/JSON/TOML/YAML 解析失败/写入失败/JSON 根 object 等）；界面 fallback：`读取预设失败。`、`读取配置格式失败。`、`选择 MCP 配置文件失败。`、`添加 MCP 服务失败。`、`更新 MCP 服务失败。`、`更新 MCP 服务并同步已安装路径失败。`、`删除 MCP 服务失败。`、`添加/更新/删除 MCP 路径失败。`、`预演同步失败。`、`同步失败。`、字段校验文案见 §3.1/§4.1；`timeout 需要是大于等于 0 的数字。`、`Env/Headers 第「…」行缺少 “=”，每行需要写成 KEY=VALUE。`、`请填写 MCP 名称。`、`MCP 名称只能包含字母、数字、- 和 _。`、`stdio 模式需要填写 command。`、`远程模式需要填写 MCP 链接。`、`请填写条目名。`、`请填写 MCP 配置文件路径，或先选一个预设。`、`请选择 MCP 配置格式。`、`请填写 configPrefix。`。
- `enabled` 废弃：不展示开关，不写回工具配置；旧配置含 enabled 被忽略/丢弃。
- DSH MCP profile 路径：每个 profile 是独立 `mcp_paths` 条目（`DeepSeek Harness · <profile>`，指向 `profiles/<profile>/cordis.patch.yml`，`config_type=dsh`、空 prefix）；预设与“同步已存在路径”按与 providers 相同的 `$DSH_HOME/profiles` 实际目录规则发现（隐藏/`node_modules` 跳过、无可用目录不生成 DSH 预设/候选，Reins 不创建 profile）；旧全局 `DeepSeek Harness` 条目保留不自动迁移/删除；同步矩阵按列独立收敛，删除服务清理全部已登记 profile 路径。
- 别名路径/SSE 防呆/格式只看扩展名/未知 config_type 整份拒绝/问题条目删除只删登记/删除先清理后提交/改名失败登记保留旧名/同步严格配置拒绝/勾选空集移除行为/默认纯刷新/构造失败不执行且不标格/失败/构造失败/预演与执行 warnings 汇总到应用内通知/单失败不中断/成功靠矩阵刷新。
- 现有实现遗留待重写修正（记录，不作为旧行为强制复刻的缺陷）：
  1. 界面上的 timeout 输入已改为数字输入框（整数毫秒 >=0、留空非法不写入），与 Go wire `*uint64` 对齐；`buildMcpErrors` 的 `timeout 需要是大于等于 0 的数字。` 仅作为逻辑/非 UI 状态兜底。
  2. OpenCode JSON 新建/空文件时 `$schema` 根注入依赖 `root==nil` 但 `readJSONConfig` 对缺失/空返回空 map；重写需核对新建 `opencode.json` 是否实际写入 `$schema` 并补测试。
  3. 预演 warnings 已纳入可观察结果：预演与执行 warnings 合并去重后发 `mcp-sync-warning` 通知（常驻手动关闭），不再静默丢弃；同步弹窗与确认弹窗不预留结果/错误位。
  4. MCP 服务弹窗主页字段无错误槽；切换 transport/格式不清对应旧错误；创建时格式信息加载失败时 prefixRequired 界面拿不到（域内兜底）；以“一次算全字段错误、切换清理过期错误、界面层与业务域同规则”重写。
  5. 同步弹窗行/列/全选复选框旧实现没有 indeterminate 显示；重写可用三态状态并保留点击批量语义。
  6. 重复名 MCP 问题若所有同名条目皆不可解析时界面 `duplicate` 为 false 但域入口仍按名字删全部 raw；确认文案可统一为“按名称删除所有同名登记，并清理解析得了路径的条目”。
  7. 预演与执行之间盘面漂移不设重试；执行返回 warnings 可能覆盖预演 warnings。
- 预演确认弹窗取消不执行；执行中禁止关闭确认与同步弹窗；同步完成后同步弹窗保持打开、勾选不重置。

## 8. 测试与旧测试去向

- `mcpForm.test.ts`（key-value 解析/错误/往返、args 行、name 字符集/存量豁免、transport 分支校验、timeout、一次收集全部错误、payload 组装/裁剪、`formFromMcp` 往返/timeout null）→ Go 表单纯逻辑测试 + BDD。
- `mcpSync.test.ts`（可选性/禁用原因、默认勾选、toggle/set 不可变、collect 字典序、exclude、mcpSyncFailureText 失败/构造失败文案汇总）→ Go 纯逻辑测试 + BDD。
- `useMcpMutations.test.ts`（名字未变直接保存、改名且已装弹确认、改名未安装直接保存、确认只调一次更新并关两窗、失败确认弹窗保持并走 `mcp-rename-error` 通知、删除 duplicate 标记与关闭清）→ Go 控制器测试 + BDD。
- `useMcpPathMutations.test.ts`（路径删除只删登记（无清理预演）、选文件只锁弹窗）→ Go 控制器测试 + BDD。
- `model.test.ts` MCP 部分（默认表单、`buildMcpPathErrors` 含创建/编辑/prefixRequired、`formatMcpTransport`）→ Go 单测 + BDD。
- `configProblems.test.ts` 通用见 workspace BDD；`useProjectPathPresets.test.ts` 见 skills 文档；`useWorkspaceAction/State` 见 workspace BDD。
- 旧组件无测试（McpPanel/McpCard/McpCreateDialog/McpPathCreateDialog/McpSyncDialog/useMcpSync 无单测）→ 必须由 BDD 场景补齐（见 bdd-workspace-mcp：MCP-01…MCP-19）。
- 域测试保留见 §6。

## 9. 重设计自由度

- 布局可完全重设计：首页路径表与来源/服务子页表格样式、页头进入/返回导航、弹窗表单分组、matrix 表格（可使用 `base/datatable`/`base.Table` 或自定义 `core.List` 网格，必须保留虚拟化/滚动/固定表头能力或按数据量等价）、复选框样式（可用 NSGo Checkbox 三态）、格式说明折叠、预演确认清单分组展示方式；不要求复刻旧 DOM/CSS。
- 必须保留：所有入口与字段、校验/错误语义、默认勾选与期望态收敛、只动登记 server 名、SSE/读取失败禁用、预演确认/纯刷新直执、构造失败不执行且与失败统一汇总进应用内错误通知、warnings 进应用内警告通知、MCP 路径删除只删登记不清理配置文件的固定文案、重命名确认与锁内改名手术、问题条目可删规则、矩阵同步弹窗保持打开与勾选保持、应用内通知反馈（错误/警告手动关闭，其他 3 秒；无临时结果槽位）。
