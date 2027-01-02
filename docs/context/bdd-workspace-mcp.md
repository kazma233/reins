# BDD：MCP 顶层页

- 对应功能说明：[features/workspace-mcp.md](../features/workspace-mcp.md)；公共规则见 [features/workspace.md](../features/workspace.md)、[features/shared-ui.md](../features/shared-ui.md)
- 测试规范同 [bdd-app-shell](bdd-app-shell.md)；workspace state/配置问题/刷新动作锁见 [bdd-workspace](bdd-workspace.md)；Skills 见 [bdd-workspace-skills](bdd-workspace-skills.md)。测试用 fake 工作区入口与临时目录/配置文件夹具；配置格式 writer 的具体文件手术由 Go 域测试与 UI 集成双层覆盖。

## MCP-01 动作区、首页与子页表格

**Given** MCP 顶层页（`id:mcp-page`，页头 MCP + `id:mcp-refresh`）已加载 MCP 服务与 MCP 路径（含巡检 paths present/missing/error、sseUnsupported、configPrefix 空/非空、createdAt/homepage、各类问题条目、文档级 `$zero` 问题）；首页只放 MCP 路径表（`mcp-paths-table`），服务通过页头「管理 MCP 服务」进入 MCP 服务子页（`PageHeaderWithBack` + `mcp-servers-back` + `mcp-servers-table`）。  
**Then** 首页页头动作区 `id:mcp-panel-actions` 只保留管理 MCP 服务（secondary，进入服务子页）；MCP 路径表头动作区 `mcp-paths-actions` 放同步（primary）、新增 MCP 路径（secondary）、刷新，均 `disabled=runningAction`；服务子页页头只放返回按钮/标题/说明，MCP 服务表头上方动作区 `mcp-servers-actions` 放新增 MCP 服务（primary）与刷新；进入/返回子页不重新读取工作区状态，刷新保持当前子页，切换顶层模式回首页。  
**And** 首页 MCP 路径表（标题「MCP 路径 · N 项」，`config.mcpPaths` 数量）：列 `名称 | 配置文件 | 前缀 | MCP`，先 `mcpPathProblems` 错误行再路径行（`mcp-path-card-N` 无卡片表面、表头对齐、hairline 分隔），空态「当前没有 MCP 路径。从预设（按工具预填）或自定义路径开始。」；服务子页 MCP 服务表（标题「MCP 服务 · N 项」，解析形态 `config.mcps` 数量，问题不计）：列 `服务 | 传输 | 摘要`，先 `mcpProblems` 错误行再服务行（`mcp-card-N`），无问题无服务显示「当前还没有 MCP 服务。」；页面上方文档级 `$zero` 问题提示条 hint `config.yaml 读不出来，没有条目可以显示。请直接修改该文件；文件位置见下方原因。` 无删除且不成卡。  
**And** 整页读取错误 AppLoadError（retrying=runningAction，重试 retryWorkspaceState）；不额外显示「正在检查状态...」面板级 loading 提示。  
**When** 在服务子页渲染 MCP 服务表行。  
**Then** 服务列 = 名称 + 有 createdAt 时第二行「新增于 {formatTimestamp}」；传输列 = `stdio`/`HTTP`/`SSE`；摘要列 = 命令或 URL（stdio `[command,...args].join(" ").trim()` 空则 `stdio`，远程 url 空则 `sse`/`http` 否则 url），有 homepage 时第二行 `主页 {homepage}`；整行或标题按钮（aria-label `编辑 MCP 服务：{name}`、disabled=loading/runningAction）打开编辑弹窗，整行 hover/active 高亮，标题按钮不叠加自身 hover/active 底色，行上无编辑/删除按钮。  
**When** 在首页渲染 MCP 路径表行。  
**Then** 名称单行截断 + Tooltip（绑定工具的路径在名称文字后紧跟对应工具图标，未绑定保持纯文本；绑定工具的路径在弹窗中整条只读、无保存按钮，只能删除后重建）；配置文件列为等宽 `configPath` 最多两行换行截断 + Tooltip；前缀列 configPrefix 非空时等宽显示，空显示弱化 `—`；MCP 列只展示该路径配置文件里已存在的条目：登记的 server 已写入为成功色（绿色）pill `mcp-state-{name}-{pathId}`（title=detail），存在但不在登记/非 Reins 认领的条目为白色中性 pill `mcp-state-unmanaged-{name}-{pathId}`（title 说明非受管）；列内不显示「已关联 / 未关联 / 非受管」文字标签，分组只靠 pill 颜色区分；未关联（missing）不展示；路径读取失败显示 `读取失败` 危险提示（title=detail）；无可展示条目显示弱化 `—`；不显示 configType/格式说明；整行或标题按钮（aria-label `编辑 MCP 路径：{name}`、runningAction 禁用）打开编辑弹窗，整行 hover/active 高亮，标题按钮不叠加自身 hover/active 底色；无删除按钮。

## MCP-02 服务表单校验、解析与 payload

**Given** 创建/编辑弹窗表单状态（originalName、transport、args/env/headers 多行固定高度滚动、timeout 数字输入）。  
**Then** 创建标题「新增 MCP 服务」/eyebrow MCP/确认「添加」/无删除按钮；编辑标题「编辑 MCP 服务」/确认「保存」/左下「删除 MCP 服务」/关闭 disabled=loading；字段：名称必填+tip（唯一标识、字母数字-_）、主页选填、传输方式 choice chips `mcp-transport-stdio/http/sse`（stdio/http/sse；`Pressed` 选中语义，选中 Accent tint+边框+实心点、未选中 Surface+Line+空心点）、stdio Command 必填+Args 每行一个参数+Env 每行 KEY=VALUE、远程连接地址必填+Headers 每行 KEY=VALUE、Timeout 选填毫秒数字输入框（带增减步进、最小值 0、留空不写入、超出高度的多行内容在框内滚动）；字段错误与对应输入 aria-invalid/aria-describedby 关联、顶部 form 错误。  
**When** 提交非法字段（一次展示全部字段错误，输入/字段修改清对应错误）。  
**Then** 名称 trim 空 → `请填写 MCP 名称。`；trim 新名≠originalName 且不匹配 `^[A-Za-z0-9_-]+$` → `MCP 名称只能包含字母、数字、- 和 _。`（存量名未改豁免）；stdio command 空 → `stdio 模式需要填写 command。`；远程 url 空 → `远程模式需要填写 MCP 链接。`（Timeout 使用数字输入框拒绝非法文本；`buildMcpErrors` 仍对逻辑状态校验非负整数并提供 `timeout 需要是大于等于 0 的数字。` 兜底）；env/headers 逐行按第一个 `=` 分 KEY=VALUE，空行忽略，值内 `=` 保留，无 `=` 或 `=` 在首位报 `Env 第「{trim line}」行缺少 “=”，每行需要写成 KEY=VALUE。` / Headers 同理，只报第一条坏行；stdio 只校验 env，远程只校验 headers。  
**And** 解析：args split 行/trim/去空；env/headers 值 trim、重复 key 后者覆盖、空值 `{}`；payload 只带当前 transport 字段（stdio：command/args/env、url=null/headers={}；非 stdio：command=null/args=[]/env={}/url/headers）；homepage trim 空→null；name trim；timeout trim 空→null 否则数字。编辑回填 `formFromMcp`：args `\n` 连接、env/headers `KEY=VALUE\n` 枚举顺序保持、timeout null→空串、errors 清空；切换 transport 清理过期错误并重新一次算全。  
**And** 旧 `mcpForm.test.ts` 全部解析/校验/往返用例迁 Go 单测保留：key-value 解析/错误/往返、args 行、name 字符集/存量豁免、transport 分支、timeout、一次收集全部错误、payload 裁剪、formFromMcp roundtrip。

## MCP-03 服务创建、保存、重命名确认与失败

**Given** fake CreateWorkspaceMCP/UpdateWorkspaceMCP 可成功/失败；inspection 中某服务安装到多条路径（present pathIds 去重列表）或未安装；workspace 动作锁。  
**When** 创建提交合法表单。  
**Then** 调 CreateWorkspaceMCP(payload)（service 填 created_at=当前毫秒，早于 Unix 纪元归 0）；弹窗 loading + 整页 runningAction；失败写 form.errors.form（fallback「添加 MCP 服务失败。」）留弹窗；成功先后台 reload workspace 再关闭并重置。  
**When** 编辑保存且名字未变。  
**Then** 无论是否已安装都直接 UpdateWorkspaceMCP(originalName,payload)，不弹确认。  
**When** 编辑改名且旧名已安装到至少一条路径。  
**Then** 不立即保存，打开重命名确认弹窗（叠在编辑弹窗上）：eyebrow `MCP`、标题 `重命名并同步: {old} → {new}`、说明 `该 MCP 服务已安装到 {N} 条 MCP 路径，重命名后需要同步更新这些路径的配置。`、取消「取消」、确认 `同步 {N} 条路径`（loading「同步中...」）；确认只调一次 UpdateWorkspaceMCP(originalName,payload)（域入口在锁内严格配置校验，先对新名 apply 再 remove 旧名，中途失败登记保留旧名、已改路径不回滚、重试幂等），成功后同时关闭两窗并后台 reload；失败发应用内错误通知 `mcp-rename-error`（fallback「更新 MCP 服务并同步已安装路径失败。」，常驻手动关闭）、确认弹窗保持可重试/取消、不预留错误位；取消只关确认弹窗保留编辑表单。  
**When** 改名但旧名未安装。  
**Then** 直接保存不弹确认；失败写 form.errors.form（fallback「更新 MCP 服务失败。」），loading 复位。  
**And** `useMcpMutations.test.ts` 各断言迁 Go 控制器测试：名字未变直接保存、改名且已装弹确认、改名未安装直接保存、确认只调一次更新并关两窗、失败确认弹窗保持并走 `mcp-rename-error` 通知、删除 duplicate 标记与关闭清状态。  

## MCP-04 服务删除确认与删除语义

**Given** 可解析 MCP 服务/问题条目、重名（duplicate 为 true/false）。  
**When** 从编辑弹窗点「删除 MCP 服务」。  
**Then** 先关闭编辑弹窗，再打开删除确认：eyebrow `MCP`、标题 `删除 MCP 服务: {names.join(", ")}`、描述基础 `删除后会一并移除各 MCP 路径配置文件里该 MCP 服务的条目。` + duplicate=true 前缀 `这个名字下的登记不止一条，删除时全部移除。`；取消 + 危险确认（loading「删除中...」/「确认删除」）；loading 中关闭/取消/确认禁用。  
**When** 取消/Esc/遮罩。  
**Then** 不调删除，关闭并清错误；再次打开重新计算。  
**When** 确认成功/失败。  
**Then** 调 DeleteWorkspaceMCP(names[0])；失败发应用内错误通知 `mcp-delete-error`（fallback「删除 MCP 服务失败。」，常驻手动关闭）、弹窗保持可重试/取消、不预留错误位；成功关闭并后台 reload；域入口在锁内删除所有同名 raw 登记，按 writers 认领键（`entryKeyFor`，如 dsh 清洗名）清理所有解析得了路径配置文件条目；全部清理成功才 commit，失败登记保留、已清理不回滚、重试幂等；解析不了路径（问题条目）跳过不报错；手写用户条目永不触碰；不自动恢复已清条目。  
**When** 从问题条目删除（kind mcp）。  
**Then** `serverNames=[problem.id]`、`duplicate = config.mcps.some(name===problem.id)`；无名字问题不可删；域仍按名字删全部同名 raw。

## MCP-05 MCP 路径表单与校验

**Given** 创建/编辑 MCP 路径弹窗，预设/格式信息 fake。  
**Then** 创建标题「新增 MCP 路径」/eyebrow MCP 路径/确认「添加」/无删除按钮；编辑标题「修改 MCP 路径」/确认「保存」/左下「删除 MCP 路径」/关闭 disabled=loading；保存失败走应用内通知（含「已存在」重复错误用警告通知），弹窗保留输入可重试；创建弹窗路径详情下方「快捷填充」分组列出项目目录控制器与全部工具（`mcp-path-tool-<agentKey>`），全局点击回填全局预设不绑定工具；字段名称必填（tip 显示名）、MCP 配置文件必填+「选择配置」、configPrefix 无条件显示且位于配置格式/MCP 配置格式上方（tip 节点路径/部分格式留空/预设回填）、配置格式仅创建必填（提示创建后不可更换）；字段错误关联输入。  
**And** 配置格式面板样式：创建态加载成功后配置格式选项保留在路径详情内 `mcp-path-format-panel`（无灰色背景/无边框，与快捷填充分组同样式，只放选项）；未选中选项 `Pressed=false`、Surface 底 + Line 边框 + 空心点；选中项 `Pressed=true`、Accent tint 底 + Accent 边框/文字 + 实心点（与未选中项背景不同），悬停保持选中态；格式说明与示例预览移到弹窗最底部 `mcp-path-format-preview` Inset 面板（位于快捷填充工具分组之后，顶部标题「格式预览」）：正文说明 + 每个示例带弱化 label 和独立代码井（Surface 底 + Line 边框 + 圆角 + 可复制等宽代码正文，样式区别于外层面板），示例/选项不溢出面板宽度；格式加载中保留字段 label；加载失败走应用内错误通知 `mcp-path-formats-error`，不在弹窗内显示 LoadError/重试；编辑态有 formatDescription 时在 `mcp-path-format-info` Inset 面板显示标题+正文+示例代码井（同样位于路径详情下方最底部），无描述不渲染。  
**When** 提交非法字段。  
**Then** 一次展示全部：name 空 → `请填写条目名。`；configPath 空 → `请填写 MCP 配置文件路径，或先选一个预设。`；创建且 configType 空 → `请选择 MCP 配置格式。`；prefixRequired 且 configPrefix 空 → `请填写 configPrefix。`；输入按字段清错。  
**And** 创建时预设加载：loading「正在读取预设...」；失败走应用内错误通知 `mcp-path-presets-error`（显示域入口错误原话，无错误文案时 fallback「读取预设失败。」；DSH profiles 路径存在但不是目录时原话为 `读取 DeepSeek Harness profile 目录失败：<DisplayPath>：该路径不是目录（请检查是否被同名文件占用）`），不显示弹窗内 LoadError/重试；下方工具区按 `mcp-path-tool-<agentKey>` 点击回填对应全局预设（`agent` 为空、字段可编辑）；工具按钮在上、项目目录控制器在下；DeepSeek Harness 全局 MCP 保留每 profile 一个选项，工具行内按钮与其它工具按钮同样式（`mcp-path-tool-dsh`），点击弹出浮动面板，面板内 flex 横排每个 profile 的 choice chip 选项（`mcp-path-preset-<name>`，保留 `Pressed` 选中态、busy 禁用，文案仅 profile 名如 `web`/`desktop`），选中后回填并关闭浮层；无 profile 时按钮禁用并 hover 提示 `未发现 DeepSeek Harness 的 profile，无法添加该工具的 MCP 路径。`；项目级下 HermesAgent / DeepSeek Harness 禁用并 hover 提示；全局选中 DSH/Hermes 后项目目录选择禁用并 hover 提示（双向互斥），改选支持项目级的工具后恢复；项目目录选定后点击支持项目布局的工具绑定 `agent`、名称固定目录名（只读）、回填配置路径/格式/前缀、格式选项禁用，清除项目目录恢复全局预设；选择配置按钮只锁弹窗（不占整页），传 `configPath.trim() || undefined`，取消无变化、成功填 `workspaceDir` 清 configPath 错误、失败走应用内错误通知 `mcp-path-pick-config-error`（fallback「选择 MCP 配置文件失败。」）；格式信息 loading「正在读取配置格式...」/失败走应用内错误通知 `mcp-path-formats-error`（fallback「读取配置格式失败。」），格式按钮 title=description，选中格式的说明与示例在弹窗最底部 `mcp-path-format-preview` 显示；未选/找不到无预览；编辑态显示存量 formatDescription/formatExamples（位于最底部 `mcp-path-format-info`）；编辑已绑定条目整条只读、标题「查看 MCP 路径」。  
**When** 切换配置格式。  
**Then** 设置 form.configType；取该格式代表预设前缀；当前 prefix 为空或等于其他格式非空预设前缀时设为代表预设 configPrefix（无代表空），用户自定义前缀不覆盖；不改路径；清理格式相关错误。创建 prefixRequired 来自 formatInfos；formatInfos 为空/加载失败且缺项时除 `dsh` 外仍要求前缀（与业务域一致），编辑用 path.prefixRequired 且不传 configType（业务域保留存量值）。  
**And** `model.test.ts` MCP 部分（默认表单、buildMcpPathErrors 创建/编辑/prefixRequired、formatMcpTransport）迁 Go 单测：formatMcpTransport 输出 `本地命令（stdio）`/`HTTP`/`SSE`。

## MCP-06 项目内路径 composer（MCP 侧）

**Given** 项目路径预设 `GetProjectPathPresets(projectDir)` 返回含 mcpConfigPath/mcpConfigPrefix/mcpConfigType 的预设；技能路径/MCP 路径弹窗共用工具区与项目目录控制器行为见 SKILLS-05。  
**When** 在 MCP 路径创建弹窗输入项目根并点击某工具。  
**Then** 绑定 `agent=preset.agentKey`、回填 `name=preset.folderName`（名称只读）、`configPath=preset.mcpConfigPath`、`configType=preset.mcpConfigType`、`configPrefix=preset.mcpConfigPrefix`，清字段错误与旧格式说明/示例；只列有 `mcpConfigPath` 的工具；项目根不写入配置；详见 SKILLS-05。

## MCP-07 路径创建/更新

**Given** 合法创建/编辑表单；fake CreateMcpPath/UpdateMcpPath 可成功/失败。  
**When** 提交创建。  
**Then** 调 `CreateMcpPath(name.trim, configPath.trim, configType.trim, configPrefix.trim, agent)`；弹窗 loading+整页 runningAction；失败走应用内通知（重复类为警告通知，其余为错误通知，fallback「添加 MCP 路径失败。」），弹窗保持可重试；成功后台 reload 后关闭并重置表单/预设/错误。  
**When** 提交编辑。  
**Then** 调 `UpdateMcpPath(currentID, name.trim(), configPath.trim(), configPrefix.trim())`（不传 configType；绑定条目域入口拒绝修改）；失败走应用内通知（fallback「更新 MCP 路径失败。」，重复类为警告通知），弹窗保持可重试；成功后台 reload 并关闭；重名等域入口错误原样展示。  
**And** 域规则由域测试保留：路径名只 trim 非空（`路径条目名不能为空。`），config_path 空报 `MCP 路径 {name} 的 config_path 不能为空。`，创建同名同工具 `MCP 路径已存在：...`、同工具同配置文件 `MCP 路径配置文件已存在：...`、不同工具可同名同路径；编辑绑定工具的条目拒绝修改；更新不存在 `MCP 路径不存在：...`，config_prefix 空且 writer prefixRequired 报 `MCP 路径 {name} 的 config_prefix 不能为空。`（dsh 允许空），未知 config_type 整份 YAML 解析拒绝 `未知 config_type：{value}`，旧 `hermes` 归一 common。

## MCP-08 删除 MCP 路径：只删登记，不删配置文件

**Given** 可解析路径、解析不了的问题路径、`DeleteMcpPath` fake。  
**When** 从编辑弹窗或问题条目删除。  
**Then** 确认弹窗 eyebrow MCP 路径/标题 `删除 MCP 路径: {name}`/描述 `删除只移除这条 MCP 路径登记，不会删除任何工具配置文件里的 MCP 条目：已写入的配置原样保留。`/取消+危险确认（loading「删除中...」/「确认删除」）；不运行任何清理预演、无清理开关。  
**When** 确认删除。  
**Then** 调 `DeleteMcpPath(id)`（只传条目 id）；失败发应用内错误通知 `mcp-path-delete-error`（fallback「删除 MCP 路径失败。」，常驻手动关闭）、弹窗保持可重试/取消；成功关闭+后台 reload。  
**And** 域语义：删除只删 raw 登记，不动任何工具配置文件里的 MCP 条目；解析不了的问题条目也可删；不存在报 `MCP 路径不存在：`。

## MCP-09 预设与格式信息接口展示

**Given** `GetMcpPathPresets` 与 `GetMcpFormatInfos` fake（按 AgentSpecs 顺序，含 Codex/Claude Code/OpenCode/ZCode/Grok Build/Pi/DSH 的各 profile/HermesAgent，dsh prefix 空，Hermes 归一 common；DSH profile 预设名为 `DeepSeek Harness · <profile>`）。  
**When** 打开创建 MCP 路径弹窗。  
**Then** 预设按钮按返回顺序展示（Label 含 DSH profile 名、真实路径跟随 env 重定向与 profile 目录）；格式列表按格式首次出现顺序 common/opencode/grokbuild/dsh，选中格式显示 description 与 formatExamples（示例使用该格式首个工具前缀生成 `my-server`，构造失败返回空示例不报错）；`prefixRequired` 与 `mcpFormatDescription/formatExamples/sseUnsupported` 来自路径视图（McpPathView 不含 configType）。

## MCP-10 同步弹窗：打开重置、空态与矩阵渲染

**Given** 工作区状态含多个 server（stdio/http/sse）与多条 MCP 路径；巡检（present/missing/error、路径 sseUnsupported/detail）；矩阵无巡检数据/无 server/无 path 边界。  
**When** 点击动作区「同步」。  
**Then** 打开标题「同步 MCP 服务到 MCP 路径」、eyebrow MCP 同步、关闭 disabled=busy；每次 open=true 重置 `checked=defaultCheckedCells`（present 且可选全勾）、清 `previewWarnings`；说明文案保留期望态语义（勾选即期望态；取消已装条目同步时移除；默认已装全勾纯刷新；读取失败路径整列禁用）；空态：无 server `还没有登记 MCP 服务。先「新增 MCP 服务」再回来同步。`，无 path `还没有登记 MCP 路径。先「新增 MCP 路径」再回来同步。`。  
**And** 表格：行=解析 `config.mcps`，列=解析 `config.mcpPaths` 按 pathId 字典序；角格全选复选框+文本 `服务 \ 路径`；列头每 path 复选框+名称（单行尾省略，Tooltip 含完整 path 名 + `configPath` +（prefix 非空 `\n前缀：{prefix}`）+`\n{formatDescription}`）；行头每 server 复选框+名称（单行尾省略，Tooltip 含完整 server 名 + formatMcpTransport 标签）；单元格可选时复选框 checked/disabled=busy/title=pathItem.detail/toggleCell；不可选显示 `—` + title 禁用原因（error 格优先 detail||`读取目标配置失败。` 否则 SSE `该工具不接受 SSE transport 的 MCP。`）；格子样式仅按巡检 present/missing/error（无执行结果标记样式）；底部显示 `已勾选 N 格`；按钮「开始同步」/loading「同步中...」+Busy disabled=!canConfirm，canConfirm=!busy && servers>0 && paths>0（允许空勾选）；底部不预留结果区/结果文本槽位。  
**And** `mcpSync.test.ts` 全部迁 Go 纯逻辑测试：可选性/禁用原因、默认勾选、toggle/set 不可变、collectCheckedCells 按 server 名字典序/pathId 字典序、excludeCells、count、mcpSyncFailureText（failedCreates→`服务 → 路径：detail||条目构造失败，未执行。`，failed→`服务 → 路径：detail||同步失败。`，按行换行）。

## MCP-11 矩阵全选/行选/列选与禁用规则

**Given** 矩阵含可选格（present/missing 混合）、error 不可选格、SSE 不支持不可选格；可有某 server 全无可选路径、某 path 全不可选。  
**When** 点击单元格/行头/列头/角格全选。  
**Then** 勾选集合为期望态不可变 Set；行/列/全选只作用于可选格子；禁用格永不入集合；点击行/列头：当前该行/列所有可选格已全选→取消该集合，否则补齐该集合（旧无 indeterminate，重写可三态显示但行为一致，建议以“所有可选格全选”判断并补测试）；角格：全部可选格全选→全清，否则全部勾选；某行无可选格/某列无可选格时状态稳定不误勾禁用格；更新计数随集合变化；busy 时全部复选框禁用；同步后 props/inspection 刷新不重置用户勾选（期望态保持编辑；若服务/路径集合变化可按新集合裁剪不存在的勾选）。

## MCP-12 预演成功：清单、构造失败与纯刷新直执

**Given** checked 集合（过滤不存在/不可选后为 cells）；fake PreviewMcpSync 返回 items/failedCreates/warnings；`SyncMcpsToPaths` fake 可成功/失败/返回逐格 failed/warnings。  
**When** 点击「开始同步」。  
**Then** 收集 cells（按矩阵序归一）；`mcpSyncDialog.loading=true`、busy 锁关闭和全部复选框；调 `PreviewMcpSync({cells})`；失败：发应用内错误通知 `mcp-sync-error`（fallback「预演同步失败。」，常驻手动关闭），不打开确认，弹窗保持，loading 在 finally 复位。  
**When** 预演成功 items 非空。  
**Then** `failedCreates` 对应格子从执行集合剔除（`executable=excludeCells(cells, failedCreates)`）；`items.length===0` 时**不弹确认**直接执行 `SyncMcpsToPaths({cells: executable})`；否则打开确认弹窗（叠在上层，loading=false、items/failedCreates/pending=executable）。确认弹窗 eyebrow MCP 同步/标题「确认同步」/说明期望态收敛语义/取消「取消」/确认「确认同步」（loading「同步中...」）；内容分组：`将写入 N 项`（create items：每行 `{serverName} → {pathId}` + 折叠「写入内容」pre 原文）、`将移除 N 项`（remove items pair）、`无法写入 N 项（已跳过）`（failedCreates pair+detail 红语义）；无项组不渲染；纯 refresh/none 不进清单。  
**And** 预演返回的 warnings 不静默丢弃：非空时发应用内警告通知 `mcp-sync-warning`（常驻手动关闭，不在弹窗内占位），为空或关闭同步弹窗时关闭仅由预演产生的旧通知；域入口预览 items 仅列状态会变化的格子（create 带 configPath/format/content/detail「条目不存在，将新建。」；remove 带 configPath/detail「条目已存在，将移除。」）；构造失败只进 failedCreates 不进 items/不执行；坏路径 warning `MCP 路径 {name} 读取失败，本次同步不涉及该路径：{err}。`。

## MCP-13 确认执行、逐格失败汇总与通知

**Given** 确认弹窗 pending 集合与 failedCreates；fake SyncMcpsToPaths 返回 applied/removed/failed/warnings 或整命令抛错。  
**When** 确认「确认同步」。  
**Then** `mcpSyncPreviewDialog.loading=true`+`mcpSyncDialog.loading=true`；调 `SyncMcpsToPaths({cells: pending})`（failedCreates 不进请求只用于失败汇总）；成功后 warnings=result.warnings??[]，与 previewWarnings 合并去重，非空发应用内警告通知 `mcp-sync-warning`（常驻手动关闭）；失败/构造失败用 `mcpSyncFailureText(result.failed, failedCreates)` 汇总，非空发应用内错误通知 `mcp-sync-error`（常驻手动关闭）；成功格不逐条显示、不写格标记、不设底部结果区，刷新后的矩阵状态表达成功；关闭确认弹窗、同步弹窗保持打开、用户勾选不重置；后台 `reloadWorkspaceState({background:true})` 刷新巡检（不切整页 loading）；两个 loading 复位。  
**When** 执行整命令抛错。  
**Then** 确认弹窗保持打开并行，发应用内错误通知 `mcp-sync-error`（extractErrorMessage(err,"同步失败。")，常驻手动关闭）、可重试/取消；两个 loading 复位，弹窗内不预留错误位。  
**When** 同步产生逐格失败/构造失败或 warnings。  
**Then** 不渲染矩阵格结果标记（无 `mcp-sync-cell-outcome-*`）、同步弹窗无底部 `mcp-sync-result` 槽位；失败原因在 `mcp-sync-error` 通知按 `服务 → 路径：detail` 行展示，warnings 在 `mcp-sync-warning` 通知展示，手动关闭（执行结果 warnings 在关闭同步弹窗后仍保留，仅预演 warnings 随弹窗关闭清理）。  
**And** 域执行语义由域测试保留：严格配置校验（任意问题条目整份拒绝首错）→ 按路径字典序、server 字典序串行逐格原子写；单格失败不中断其他；create/refresh 成功 Applied（detail 含 `已写入 {DisplayPath}`），remove 成功且有实际移除 Removed（`已从 {path.Name} 移除 {server}`），remove 已不存在为 noop 不进 Removed，失败 Failed{server,path,detail=err}；未知格子/空 server/path/不存在登记 warning `跳过未知格子：{原 server} → {原 path}（登记里不存在）。`，重复 cell 合并；只动登记 server 名（writer `entryKeyFor` 认领键），工具文件其他手工条目永不触碰；只处理解析得了路径；预演/执行各自面对当下盘面最新快照（不设自动重试，盘面漂移按当次结果回执）。

## MCP-14 取消确认与状态保持

**When** 确认弹窗取消/Esc/关闭（非 busy）。  
**Then** 只关确认弹窗、不调 SyncMcpsToPaths、不改盘、保留同步弹窗与勾选；重开（关闭同步弹窗再打开）重置默认勾选、previewWarnings；预演/执行/确认期间确认与同步弹窗关闭按钮禁用；同步完成后预演确认弹窗关闭但同步弹窗保持，用户可继续调整期望态发起下一轮。  
**And** 空勾选确认流程：`canConfirm` 允许 servers>0 && paths>0 时开始同步；空 cells 预演若 items.length===0 直接执行空集合（收敛为全部已装登记 server 被移除，这是明确期望态语义）；若有可移除 items，确认弹窗列将移除项后执行；UI 测试需覆盖空勾选路径不崩溃并产生域入口 `cells: []` 调用与结果呈现（若产品决定加二次提示，需更新功能文档并保留收敛语义）。

## MCP-15 配置格式 writer：扩展名判定与 common

**Given** 临时配置文件与 writers 测试夹具（域测试 + UI 经入口集成）。  
**Then** 格式判定只看小写 basename 最后点后缀：`.json`→JSON、`.toml`→TOML、`.yaml/.yml`→YAML，其他报 `无法从文件名推断 MCP 配置格式：{path}，仅支持 json、toml 与 yaml`（隐藏文件 `.json` 无扩展名同规则；不做内容探测）。  
**And** `common`（prefixRequired=true，支持 JSON/TOML/YAML）：JSON stdio `{type:"stdio", command, args(空写[]), env(空写{})}`，http/sse `{type:"http"|"sse", url, headers?(非空才写)}`，不写 timeout/enabled；TOML stdio `command`+非空 `args/env`，http/sse `url`+非空 `http_headers`（非 headers），`timeout` 写 `tool_timeout_sec = float64(ms)/1000`，不写 type/enabled；YAML stdio `command/args?/env?`，http/sse `url/headers?`，不写 type/timeout，空集合省略，用 `yaml.Node` 手术保留注释/键序/无关键，缺失创建映射，根/中间非映射报含「必须是映射」语义错误，删空保留空映射/集合。  
**And** JSON 读取缺失/空→空 map，容忍 JSONC 注释/尾逗号再严格解码（失败 `JSON 配置解析失败：{path}`；根非 object `JSON 配置根节点必须是 object：{path}`），写入 2 空格缩进、键字典序、尾换行、不转义 HTML、原子写自动建父目录（错误 `写入 JSON 配置失败：{path}`）；TOML 缺失/空→空 map，解析失败 `TOML 配置解析失败：{path}：{err}`，写入用 `pelletier/go-toml/v2` 的 `unstable/edit` 文档级无损编辑：只改 Reins 条目及其键，保留其他注释/空行/键序/拼写，已有条目按键级同步并保留注释、旧式数组表按元素同步并保留元素注释、新建条目表（含空表）写独立表头并追加在最近父表子树之后，头部 UTF-8 BOM 写回保留，非法 TOML 写前解析失败且不写盘，合法 TOML+语义往返+幂等+未改动区域逐字节保留（`TestMcpTOMLApplyPreservesCommentsAndSyncsKeys`、`TestMcpTOMLApplyAppendsNewTableAfterParentSubtree`、`TestMcpTOMLApplyIsByteIdempotent`、`TestMcpTOMLRemovePreservesOtherComments`、`TestMcpTOMLPreservesUTF8BOM`、`TestMcpTOMLMalformedConfigReportsContractWithoutWriting` 覆盖）；YAML 缺失/空白/根 null→空映射节点，根非映射 `YAML 配置根节点必须是映射：{path}`。入口构造防御：stdio 缺 command `stdio MCP 缺少 command`、远程缺 url `远程 MCP 缺少 mcp 链接`、未知 transport。

## MCP-16 OpenCode、Grok Build、DSH 格式 writer

**Given** 各格式夹具与对应扩展名。  
**Then** `opencode`（prefixRequired=true，仅 JSON；写根 `$schema: https://opencode.ai/config.json` 与 `mcp.servers`；stdio `{type:"local", command:[command,...args], environment?(非空)}`，remote `{type:"remote", url, headers?(非空)}`，`timeout` 毫秒整数，不写 enabled；TOML 报 `OpenCode config type 不支持 TOML。`；YAML 载体报 `该 config type 不支持 YAML 载体。`；新建/空文件时仍须核对并测试 `$schema` 实际写入，修正旧依赖缺失/空返回空 map 导致未注入的问题）。  
**And** `grokbuild`（prefixRequired=true，仅 TOML；其他扩展名四操作报 `Grok Build config type 仅支持 TOML。`；stdio/remote 用 `headers`、`command/args?/env?`、`url`；timeout 毫秒须为 1000 倍数，否则 `Grok Build MCP timeout 必须是整秒（毫秒值须为 1000 的倍数）。`；写整数 `tool_timeout_sec`；不写 enabled/type/http_headers）。  
**And** `dsh`（prefixRequired=false，无 prefix；Cordis patch YAML；认领 `name=="@deepseek-ai/dsh-mcp-client"` 且 `config.serverName==dshServerName(serverName)` 的 insert；serverName 清洗 trim→非 `[A-Za-z0-9_-]` 替换 `-`→截断 32 字节；entry `id: reins-{mcp}-{serverName}`、name 单引号样式；stdio config 键序 `serverName, transport:"stdio", command, args, env, cwd: UserHomeDir(), toolCallTimeoutMs: timeout ?? 60000, failOnStartupError:false`（无 HOME `无法解析 HOME 目录。`）；remote http/sse 都 `transport:"streamable-http"` + `serverName,url,headers?`；apply 命中原地替换 whole entry 否则追加 insert；保留其他用户操作/`!!js` 标签不整文件重写；remove 删除命中 entry、insert list 空删 op、删空仍写 `[]\n`；缺失文件 remove noop 不创建；preview 返回操作序列 YAML 文本）。  
**And** SSE 防呆知识在 `internal/agents`，业务域按配置文件路径（展开/项目相对路径后缀、大小写不敏感）判定 sseUnsupported，与路径条目名无关；矩阵禁用 SSE server 在该路径格子原因 `该工具不接受 SSE transport 的 MCP。`；巡检 mcps：解析得了 server 对每条解析路径按 writer 认领键查在场，present detail「目标配置里已经存在同名条目。」、missing「目标配置里还没有同名条目。」、error「读取目标配置失败：{err}」，同次巡检按路径缓存读取，只读不改文件。

## MCP-17 严格解析、问题条目与 `enabled` 废弃

**Given** 手工损坏/含问题条目的 config.yaml、旧 enabled 字段、未知 transport/config_type、空/重复名等。  
**Then** YAML 层未知 `transport`/`config_type`/字段类型错误 → 整份解析失败的 `$zero` 问题（无条目/无巡检）；其余逐条问题：空 mcp name `发现空的 mcp name。`/重复 `mcp name 重复：{name}`/空 mcp path/config_path/prefix 等原文由 Go 域测试保留；`WorkspaceState` 按条目解析（好条目仍显示/巡检，问题卡按解析顺序且对应列），`PreviewMcpSync`/`SyncMcpsToPaths`/清理等盘面操作严格解析（任意问题条目整份拒绝首错）。`enabled` 废弃：不展示开关、不写回 tools 配置、旧值被忽略不再写回；MCP 无启停开关，盘上条目存在与否由矩阵同步决定。  
**And** 错误文案契约集合（UI fallback 与业务域原文）见 [features/workspace-mcp.md §7](../features/workspace-mcp.md)，重写不得遗漏/改写被域测试断言的原文。

## MCP-18 与工作区共享行为及应用内通知

**Given** 任一 MCP 写操作（创建/更新/删除服务或路径/同步）。  
**Then** 整页锁（弹窗局部选择器/预演只锁弹窗）；成功由后台 `reloadWorkspaceState({background:true})` 与对象/矩阵状态表达；字段/表单错误与 LoadError 原位保留；操作结果错误/警告与无法归属的临时信息走应用内通知（错误与警告常驻手动关闭，其他通知 3 秒），不在列表/卡片/弹窗内预留临时结果或错误位；对话框栈叠放顺序遵循 shared-ui（确认/重命名确认叠在编辑弹窗上，预演确认叠在同步弹窗上）；Esc 只关栈顶；关闭按钮 loading/busy 时禁用；恢复焦点；无取消同步的旧批量/Abort 功能不复活。  
**And** workspace 共享状态/动作/问题卡/刷新/对话框规则由 [bdd-workspace](bdd-workspace.md) 覆盖；不重复实现格式/字段映射/判重/冲突判定于 UI，UI 只消费域返回的类型化结果。

## MCP-19 新增服务弹窗：未受管控 MCP 快捷回填

**Given** 工作区巡检 `inspection.mcpPaths` 含未受管控条目（`managed=false`，带 writer 反读的 canonical `prefill`）与受管条目，跨路径有同名未受管控条目，或含无法解析 `prefill` 的未受管控条目；无候选边界。  
**When** 打开「新增 MCP 服务」弹窗。  
**Then** 创建形态 body 顶部渲染 `mcp-unmanaged-row`：文本 `未受管控：` + 去重后按名称字典序排列的可点击名称按钮（`mcp-unmanaged-fill-{name}`，`RoleButton`，可访问名含「快速填写 MCP：{name}」）；受管条目不出现、同名只出现一次、同名优先展示带 `prefill` 的条目；无未受管控条目不渲染该行；编辑形态不渲染；工作区状态刷新后候选随之更新。  
**When** 点击未受管控名称。  
**Then** 按该条目 `prefill` 回填表单 `name` 与 `transport/command/args/env/url/headers/timeout`（args 每行一个、env/headers 排序 `KEY=VALUE` 每行、timeout 毫秒数字字符串），清空全部字段与 `errors.form`；`prefill` 缺失时只填 `name` 并回到 stdio 空连接字段；弹窗保持创建形态不关闭、不调用 `CreateWorkspaceMCP`；切换另一候选覆盖回填；回填字段可编辑并按正常校验提交 `CreateWorkspaceMCP`。  
**And** 域/writer 测试覆盖：common JSON/TOML/YAML、opencode（local command 数组/environment、remote url/headers、timeout 毫秒）、grokbuild（`headers`、整数秒→毫秒）、dsh（stdio/streamable-http、toolCallTimeoutMs）反读 `prefill`；common TOML 只认 `http_headers`、grokbuild 只认 `headers`；受管条目不携带 `prefill`，无法解析的未受管控条目 `prefill` 省略且仍出现在列表；`McpPathEntryInspection` wire 形状与 `prefill` 省略语义；`TestMCP19UnmanagedMcpQuickFill`、`TestMcpUnmanagedCandidateRules`、`TestMcpEntryPrefillDecodeCommonFormats`、`TestMcpEntryPrefillDecodeOpenCodeGrokDsh`、`TestInspectionMCPPathListsManagedAndUnmanagedEntries` 覆盖。

## MCP-20 同步已存在 MCP 路径（自动识别全局配置文件）

**Given** 隔离 HOME/重定向下若干全局 MCP 配置文件存在（如 `~/.codex/config.toml`、`~/.claude.json`、`~/.config/opencode/opencode.json`、`$GROK_HOME/config.toml`、`~/.pi/agent/mcp.json`），另一些缺失或该路径是目录；config.yaml 已有同名不同路径/同路径不同名/无关 MCP 路径条目。  
**When** 在 MCP 首页点击页头「同步已存在路径」（`id:mcp-sync-detected`）。  
**Then** 仅按钮触发（首载/刷新不自动调用 `SyncDetectedMcpPaths`）；按钮 runningAction 期间禁用；调用 `SyncDetectedMcpPaths()` 占整页锁并后台 reload；成功由 MCP 路径表出现新增行表达，无成功提示；失败发应用内错误通知 `mcp-sync-detected-error`（常驻手动关闭，显示域入口错误原话，无错误文案时 fallback「同步已存在 MCP 路径失败。」）。  
**And** 域规则：按 `AgentSpecs` 顺序检测磁盘上真实存在的 MCP 配置文件（解析 env 重定向、必须是文件、目录/缺失/解析失败跳过）；普通工具检测全局路径，DSH 逐个检测各 profile 的 `profiles/<profile>/cordis.patch.yml`（不检测全局 `cordis.patch.yml`；profile 目录读取失败（非不存在）整次返回错误 `读取 <工具> profile 目录失败：<DisplayPath>：<原因>`，路径存在但不是目录时原因固定为「该路径不是目录（请检查是否被同名文件占用）」（`support.ErrNotDirectory`，`errors.Is` 可判）），新条目名非 DSH 取产品名 `spec.Label`、DSH 取 `DeepSeek Harness · <profile>`，`config_path` 为解析后的规范路径、`config_type`/`config_prefix` 取 `spec.Mcp`（config_type 恒显式写入，空 prefix 如 dsh/hermes 写 null）；已有条目名与候选名/内置键同名（忽略大小写）或已有条目规范化 config_path 与候选相同则跳过（旧全局 `DeepSeek Harness` 条目留在配置里不阻止新增 profile 路径）；已有条目保留不覆盖；无新增不写盘，有新增单次原子提交；返回 `{added, updatedPaths}`（`added` 按清单顺序/DSH profile 名称排序，空新增 `updatedPaths=[]`）；幂等重复点击不重复添加；用户删除自动加入条目不自动回补，再点按钮可补回。`TestMCP20SyncDetectedPathButton`、`TestSyncDetectedMcpPathsAddsOnlyExistingGlobalConfigFiles`、`TestWorkspaceToplevelPagesTablesFitWindow` 覆盖。

## 测试命名建议（仅命名建议，不作为覆盖证据；实际测试函数名以覆盖矩阵 §1 为准）

- `TestMCP01PanelActionsColumnsAndCards`
- `TestMCP02McpFormValidationParsingAndPayload`
- `TestMCP03McpCreateSaveRenameConfirm`
- `TestMCP04McpDeleteConfirmAndOrder`
- `TestMCP05McpPathFormValidationPresetsFormats`
- `TestMCP06McpPathProjectComposer`
- `TestMCP07McpPathCreateUpdate`
- `TestMCP08McpPathDeleteCleanupPreviewAndBranches`
- `TestMCP09PresetsAndFormatInfosDisplay`
- `TestMCP10SyncDialogResetEmptyAndMatrixRender`
- `TestMCP11MatrixSelectionTogglesAndDisableRules`
- `TestMCP12SyncPreviewChecklistAndPureRefresh`
- `TestMCP13SyncExecutePerCellOutcomesAndWarnings`
- `TestMCP14SyncCancelConfirmStateAndEmptySelection`
- `TestMCP15CommonWriterFormatsAndJSONTOMLYAML`
- `TestMCP16OpenCodeGrokDSHWriterAndSSE`
- `TestMCP17StrictParsingProblemsAndEnabledRemoved`
- `TestMCP18SharedWorkspaceBehaviorAndInlineFeedback`
- `TestMCP19UnmanagedMcpQuickFill`
- `TestMCP20SyncDetectedPathButton`

## MCP-21 DSH profile 独立 MCP 路径

**Given** `$DSH_HOME/profiles` 下存在多个 profile 目录（如 `web`、`desktop`、自定义名）与应忽略的隐藏/`node_modules`/普通文件，或 profiles 目录缺失/为空；各 profile 的 `cordis.patch.yml` 可能存在或不存在；已有旧全局 `$DSH_HOME/cordis.patch.yml` 或旧 `DeepSeek Harness` mcp_paths 登记。  
**When** 调用 `GetMcpPathPresets` 或打开「新增 MCP 路径」弹窗。  
**Then** 每个发现的 DSH profile 生成一条独立预设（名称 `DeepSeek Harness · <profile>`，按 profile 名排序，configPath 指向 `profiles/<profile>/cordis.patch.yml`，configType=`dsh`、prefix 空；目录缺失/为空时不生成任何 DSH 预设，Reins 不创建 profile）；不再生成单一全局 DSH 预设；弹窗按钮可分别点击回填 profile 名称/路径/格式/空前缀。  
**When** 点击「同步已存在路径」。  
**Then** 只有磁盘上真实存在（且为文件）的每个 profile patch 才新增独立 `mcp_paths` 条目，名称 `DeepSeek Harness · <profile>`，`config_path=DisplayPath(...)`、`config_type=dsh`、空 prefix；隐藏/`node_modules`/不存在 profile 跳过；无可用 profile 目录时不检测/不生成 DSH 候选；全局 `cordis.patch.yml` 不被检测为 DSH 候选；旧全局 DSH 登记保留不覆盖且不阻止新增 profile 条目；已有同名或同路径候选跳过；幂等重复同步不重复添加。  
**And** 多个 profile 路径在 MCP 路径表与同步矩阵中作为独立列/条目：可为 `web` 与 `desktop` 分别勾选/移除服务，writer 分别写入各自的 `profiles/<profile>/cordis.patch.yml`，互不影响；删除 MCP 服务会清理所有已登记 profile 路径中的同名受管条目。`TestDshMcpPathPresetsPerProfile`、`TestDshProfileMcpPathsIndependentSync`、`TestDshMcpPathPresetAndPrefixRelaxation`、`TestSyncDetectedMcpPathsAddsOnlyExistingGlobalConfigFiles`、`TestMCP21DshProfilePathPresetsAndRows` 覆盖。

## 旧测试去向

- `mcpForm.test.ts` → Go 表单纯逻辑测试 `TestMCP02`（全部用例保留）。
- `mcpSync.test.ts` → Go 纯逻辑测试 `TestMCP10/11/13`（全部用例保留）。
- `useMcpMutations.test.ts` → Go 控制器测试 `TestMCP03/04`。
- `useMcpPathMutations.test.ts` → Go 控制器测试 `TestMCP08/05`（选文件只锁弹窗等）。
- `model.test.ts` MCP 部分 → Go 单测 `TestMCP05`；`configProblems.test.ts` 通用 → workspace BDD；`useProjectPathPresets.test.ts` → skills 文档 + `TestMCP06`。
- 旧 `useMcpSync`（旧实现无单测）→ `TestMCP10–14` 首次覆盖；McpPanel/McpCard/McpCreateDialog/McpPathCreateDialog/McpSyncDialog 无组件测试 → 上述 BDD 首次覆盖。
- 业务域测试全保留：`workspace_mcp_sync_test.go`、`mcp_formats_test.go`、`mcp_hermes_test.go`、`workspace_dsh_test.go`、`workspace_grokbuild_test.go`、`workspace_test.go`、`workspace_config_test.go`、`config_document_test.go`、`types_wire_test.go`（仅 TS wire 形状约束按架构决策清理或保留持久化需要部分）、`service_test.go`（参数 enum 解析错误文案等壳测试迁到新域入口测试）；对应 `TestMCP15/16/17` 合并验证。
