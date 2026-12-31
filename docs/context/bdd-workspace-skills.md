# BDD：Skills 顶层页

- 对应功能说明：[features/workspace-skills.md](../features/workspace-skills.md)；公共规则见 [features/workspace.md](../features/workspace.md)、[features/shared-ui.md](../features/shared-ui.md)
- 测试规范同 [bdd-app-shell](bdd-app-shell.md)；workspace state/配置问题/刷新动作锁公共场景见 [bdd-workspace](bdd-workspace.md)；MCP 见 [bdd-workspace-mcp](bdd-workspace-mcp.md)。以下覆盖 Skills 顶层页特有功能与流程；测试用 fake 工作区入口与临时目录夹具。

## SKILLS-01 动作区、来源搜索与导出集合

**Given** Skills 顶层页（`id:skills-page`，页头 Skills + `id:skills-refresh`）已加载固定来源（local/git，含 label、description、patterns、associatedPathCount 0/null/非 0）与路径；首页只放技能路径表（`skills-paths-table`），来源通过页头「管理来源」进入技能来源子页（`PageHeaderWithBack` + `skills-sources-back` + `skills-sources-table`）。  
**Then** 首页页头动作区 `id:skills-panel-actions` 放「同步已存在路径」与「管理来源」（进入来源子页）；技能路径表头动作区 `skills-paths-actions` 放新增技能路径（主按钮）与刷新；来源子页页头左侧放返回按钮/标题/说明、右侧不放拉取动作；子页顶部一行含分类 Tab（`skills-source-tabs`：`Git 来源 · N` / `本地来源 · N`，Git 在前且默认选中）与动作区 `skills-sources-actions`（来源搜索 placeholder「按来源搜索...」、新增来源主按钮、刷新）；Git 分类表头行 `skills-git-sources-actions` 按「上次拉取时间 `skills-sources-last-fetched`、全部拉取 `skills-sync-sources`、导出 `skills-export-json`（文案「导出」，disabled=runningAction 或无可见 git 来源）」从左到右排布，本地分类不出现这些控件；runningAction 时按钮按规则禁用；进入/返回子页不重新读取工作区状态，刷新保持当前子页并清空搜索。  
**When** 在来源子页输入来源搜索关键字（大小写不敏感、按 label/description 子串，200ms 防抖）。  
**Then** 当前分类只显示该分类匹配来源且 Tab 计数显示过滤后数量；分类内空态分别显示「当前没有匹配的本地来源。」/「当前没有匹配的 Git 来源。」；技能路径首页不受来源搜索影响；无描述时标题取 label，有描述时标题取描述并在来源列第二行显示机器值副标题（git 为 repo，local 为路径）。  
**And** 「导出 JSON」只导出当前可见（过滤后）的 git 来源（不导 local），可见 git 来源为空时按钮禁用。

## SKILLS-02 来源表行显示、编辑入口与管理关联入口

**Given** 各种来源：git 有 ref/上次拉取时间为 0 或时间戳、local 无 ref、有/无 description、有 patterns（name/path 各自含）或无 patterns（「匹配全部」）；associatedPathCount 分别 0、正数、null。  
**When** 在技能来源子页渲染来源表行（Git 分类列模板 `来源 | 分支 / 上次拉取 | 匹配规则 | 操作`，本地分类列模板 `来源 | 匹配规则 | 操作`；行 TestID `source-card-N` 无卡片表面、表头对齐、hairline 分隔）。  
**Then** git 来源「分支 / 上次拉取」列分两行显示 `分支：<ref ?? main>` 与 `上次拉取：<时间/尚未拉取>`（每行单行截断）；patterns 有则纯文字展示名称/路径匹配规则（`名称：<逗号分隔>` 与 `路径：<逗号分隔>` 同一段文本、允许换行），无则「匹配全部」；标题与 Tooltip 单行截断；来源列标题与其下方机器值副标题左对齐；整行（aria-label `编辑来源：<标题>`，loading 时 disabled 且点击被拦截；Git 来源在全局拉取或该来源自身更新中同样 disabled 且点击被拦截，其他 Git 来源与本地来源不受影响）或标题按钮打开来源编辑弹窗，整行 hover/active 高亮，标题按钮不叠加自身 hover/active 底色；操作列 git 来源有「更新」（`source-force-update-N`，全局拉取中或该来源自身更新中 disabled，busy 时只显示转圈（不显示忙碌文案、不额外预留宽度），失败后警告色文字/边框并 Tooltip 显示原因；点击只更新该来源、不改全局时间）与「管理关联」；local 来源只有「管理关联」。  
**And** 「管理关联」按钮（aria-label `管理关联：<标题>`）位于卡片行头右侧：loading 或 count===0 时禁用；count===0 且非 loading 时 tooltip「这个来源还没有已关联路径。先到技能路径的『管理技能』里把这个来源的技能装进路径。」；count 为 null 时不禁用（未知≠无关联）；点击打开管理关联弹窗；卡片无独立编辑/删除按钮；拉取中管理关联仍可点。

## SKILLS-03 技能路径表行、计数与目录七态

**Given** 技能路径配置与 inspection（dirState 各值/ dirStateDetail / dirLink.target+linkedPathId）、overview（installedCount/pendingCleanupCount/externalCount/dirLinkTarget）。  
**When** 在 Skills 首页渲染技能路径表行（列模板 `名称 | 已装 | 外部 / 待清理 | 技能目录 | 操作`，行 TestID `skill-path-card-N` 无卡片表面、表头对齐、hairline 分隔）。  
**Then** 标题按钮 aria-label：overview 存在且非别名时 `编辑技能路径：<name>，已装 N 个技能`，否则 `编辑技能路径：<name>`；整行或标题按钮可点（runningAction 禁用）打开创建/编辑弹窗，整行 hover/active 高亮，标题按钮不叠加自身 hover/active 底色；操作列「管理技能」/别名「查看技能」（runningAction 禁用）独立可点不触发编辑。  
**And** 显示：已装数为独立列；外部数与待清理数合并为「外部 / 待清理」一列，始终展示 `<外部>/<待清理>` 形式文本（含 `0/0`，Tooltip 分别说明外部技能与待清理语义，wrapper 可访问标签形如「外部/非受管 2 个技能，待清理 1 项」）；已装数只渲染为彩色纯数字（已装绿色 Success 等宽 Semibold + tooltip「已装 N 个技能：…」与可访问名称「已装 N 个技能」）；外部数大于 0 为 Danger 红、为 0 弱化 Muted，待清理数大于 0 为 Warn、为 0 弱化 Muted；overview 缺失或别名路径该列显示弱化 `—`；行内不出现字面标签文案；目录文本最多换行 2 行 + 尾省略 + Tooltip，按七态着色（ready/$zero muted、missing warning、alias info、brokenLink/notDirectory/inaccessible/unreadable danger）并带 dirStateDetail tooltip（无 inspection 时 muted/detail 兜底「正在读取目录状态。」）；别名路径第二行显示落点（linkTarget）与归属 id；overview 未返回/缺失时仍渲染行（无计数，动作默认管理技能，aria-label 无已装数）。  
**When** overview 读取失败。  
**Then** 不阻塞面板/表格行操作；路径表头显示「计数读取失败」（title 含错误原因）；成功/刷新后恢复计数；configDocument/inspection 变化自动重读 overview（无 configDocument 时不请求并清空计数）。

## SKILLS-04 新增/编辑技能路径（预设、快捷填充、校验、选择目录）

**Given** 打开「新增技能路径」：`GetSkillPathPresets` fake 可延迟/失败/成功、目录选择 fake。  
**Then** 创建弹窗标题「新增技能路径」/按钮「添加」/无删除按钮；打开即请求预设（不占整页锁），loading 显示「正在读取预设...」；失败走应用内错误通知 `skill-path-presets-error`（fallback「读取预设失败。」），不显示弹窗内 LoadError/重试；成功后下方工具区列出全部工具（`skill-path-tool-<agentKey>`）；项目目录为空时点击工具回填该工具全局预设（name/dir，`agent` 为空、字段可编辑，不记工具图标）；编辑弹窗标题「修改技能路径」/按钮「保存」/左下「删除技能路径」/不显示工具区、不请求预设；绑定工具的路径编辑弹窗整条只读（标题「查看技能路径」、无保存按钮，仅删除/关闭）。  
**When** 提交空表单。  
**Then** 一次显示 `请填写条目名。` 与 `请填写技能目录，或先选一个预设。`，不调用域入口；分别输入后对应字段错误清除；字段错误与输入带 aria-invalid/describedby 关联（语义）。  
**When** 点击「选择目录」且选择器返回 `{workspaceDir:"/p"}`。  
**Then** 选目录期间只锁弹窗（页面 runningAction=false），成功后 dir 填 `/p` 并清 dir 错误；取消不改变表单不报错；选择失败走应用内错误通知 `skill-path-pick-dir-error`（fallback「选择技能目录失败。」），不在弹窗内预留错误位。  
**When** 提交合法创建/编辑。  
**Then** 调用 `CreateSkillPath(name.trim,dir.trim,agent)` / `UpdateSkillPath(currentID,name.trim,dir.trim)`（不要求目录存在/不限制名字字符集；域入口校验 `(名称, agent)` 唯一与同工具内目录唯一并返回错误；绑定工具条目拒绝修改）；提交期整页锁 + 弹窗 loading/按钮显示忙碌；成功先后台重读工作区状态后关闭并重置；保存失败走应用内通知（重复类为警告通知，其余为错误通知，fallback「添加技能路径失败。」/「更新技能路径失败。」），弹窗保持可重试；编辑删除按钮先关闭编辑再打开删除确认。

## SKILLS-05 快捷填充（下方工具列表 + 项目目录切换全局/项目级）

**Given** 技能路径/MCP 路径创建弹窗的 `GetSkillPathPresets` / `GetMcpPathPresets` 与 `GetProjectPathPresets` / `SelectProjectDirectory` fake 可控。  
**Then** 创建弹窗顶部为路径详情；下方「快捷填充」分组（`skill-path-tool-group` / `mcp-path-tool-group`）中工具按钮在上、项目目录控制器在下：工具按钮（`*-tool-<agentKey>`，按 AgentSpecs 顺序）在上，项目目录控制器（`*-project-root` 输入、「选择项目」`*-project-pick`、有内容时「清除」`*-project-clear`）在下。项目目录为空（全局）：点击工具回填全局预设、`agent` 为空、字段可编辑、不记工具图标；再次点击其他工具覆盖。  
**When** 选择/输入项目目录。  
**Then** 进入项目级模式：点击支持项目布局的工具回填项目级预设并绑定 `agent`、名称固定为项目目录文件夹名（只读）、字段只读、MCP 格式选项禁用；改选工具或更换项目目录覆盖当前值；不支持项目布局的工具置灰并 hover 提示（HermesAgent 技能/MCP、DeepSeek Harness MCP）；清除项目目录回到全局模式并按当前选中工具恢复其全局预设（无则解除绑定、字段恢复可编辑）；根目录即时校验（空/`/`/`~/`/盘符/UNC 合法，相对/`~`/`C:code` 报 `项目根目录需为绝对路径或以 ~/ 开头。`）；加载/选择失败走应用内错误通知（`*-project-error`/`*-project-pick-error`）；编辑弹窗不显示工具区。  
**And** 双向互斥：全局模式选中不支持项目级的工具后，项目目录输入与选择按钮禁用并 hover 提示原因（`*-project-blocked-tip`）；改选支持项目级的工具后恢复可选。

## SKILLS-06 删除技能路径（只删登记）

**Given** 可编辑/问题条目技能路径；`DeleteSkillPath` success/fail fake。  
**Then** 确认弹窗 eyebrow 技能路径/title `删除技能路径: <name>`/取消+危险确认（loading 文案 删除中.../确认删除）；描述 `删除只移除这条技能路径，不会移除任何 skills：已写入的目录链接与目录里的内容都原样保留。想清掉某条链接，先在「管理技能」里单独移除。`；无清理预演/列表。  
**When** 取消/Esc/遮罩（非 loading）。  
**Then** 不调用 DeleteSkillPath、关闭并清错误。  
**When** 确认且失败。  
**Then** 弹窗保持、发应用内错误通知 `skill-path-delete-error`（fallback「删除技能路径失败。」，常驻手动关闭）、loading 复位可重试；弹窗内不预留错误位。  
**When** 确认成功。  
**Then** 先后台 reload 工作区状态后关闭确认；路径行消失；磁盘链接/目录不被动（域内只删 raw 登记；不解析全配置，问题条目也可删；不存在报 `技能路径不存在：<name>`）。  
**And** 确认弹窗无取消按钮（旧实现 ConfirmDialog 未传 cancel-label，关闭用右上 X/Esc/遮罩；重设计可提供取消按钮但取消语义必须保留）。

## SKILLS-07 新增来源导入弹窗（三形态、扫描、本地目录、批量 JSON、确认条件）

**Given** 动作区「新增来源」打开 SkillImportDialog；`discoverGitSkills`/`discoverLocalSkills`/`selectLocalSkillSourceDirectory`/`selectSkillBatchImportFile`/`importDiscoveredSkills`/`importBatchGitSkills` fake 可控。  
**Then** 标题「导入 skills」；关闭 disabled=importDialogBusy（runningAction 或 dialog loading）；顶部错误显示 previewError；三态 choice chips（`skill-import-kind-git/local/batch`，`Pressed` 选中语义：Git 仓库/本地目录/批量 Git，选中 Accent tint+边框+实心点、未选中 Surface+Line+空心点）；重开保留上次 sourceKind，关闭重置其他状态（ref 默认 main，切回 git 有默认值）。  
**When** Git 仓库：填描述/repo/ref/patterns，点「扫描来源」。  
**Then** 只锁弹窗不锁整页（页面 runningAction=false、dialog busy=true）；清空旧 discovery/error 并 loading；缺 repo 抛 `缺少 git 仓库地址。` 落 previewError；调用 `DiscoverGitSkills(repo, ref, refresh=true)`（浅克隆拉取一次保证缓存存在）；扫描成功且有 patterns 时自动调 Filter；扫描按钮 Busy「扫描中...」/预览区「正在读取来源...」；成功后摘要 `将导入 N 个 skills`（+ ` · 匹配 M 项` + ` · 排除 E 项`）与 SkillDiscoveryPreview 双列（将导入/被排除列表，空态与描述 tooltip，错误优先）；调整 patterns 触发 300ms 防抖重筛（无 discovery 不请求；已匹配跳过；loading 期间 loading true；失败保留旧列表并写 previewError fallback「刷新预览失败。」；过期响应丢弃）；确认按钮仅当 discovery.skills 非空；导入时整页锁+reload，成功关闭弹窗；失败发应用内错误通知 `skill-import-error`（fallback「导入 skills 失败。」，常驻手动关闭）、弹窗保持可重试；导入只写 config 不建链接。  
**When** 本地目录：点「选择目录」。  
**Then** 选择器只锁弹窗；取消无变化不报错；成功后清预览并立即本地 discover+filter；选择按钮 Busy「读取中...」，loading 由预览区显示「正在读取来源...」；选择失败走应用内错误通知 `skill-import-pick-local-error`（fallback「选择本地目录失败。」），后续 discover 失败落 previewError（fallback「发现本地 skills 失败。」）；local 无扫描按钮；导入缺 rootPath 抛 `缺少本地来源目录。`。  
**When** 批量 Git：textarea JSON 输入/「选择 JSON 文件」。  
**Then** 选文件只锁弹窗；返回 `{path, content}` 回填内容、显示文件名 basename（title 完整路径）；选择失败走应用内错误通知 `skill-import-pick-batch-error`（fallback「选择批量导入文件失败。」），不写 previewError；取消无变化；确认仅当 JSON trim 非空；确认后调用 ImportBatchGitSkills（整页锁+reload，域内对每个来源浅克隆一次留下缓存），成功后关闭弹窗、由来源列表刷新表达成功；失败项（repo：error）汇总为应用内错误通知 `skill-import-error`（常驻手动关闭），不保留导入结果列表/`batch-import-results`；命令级失败同通知 fallback「导入 skills 失败。」；批量 JSON schema 严格校验错误（空/非数组/未知字段/缺 repo/ref/空 pattern）由域入口返回原文。

## SKILLS-08 预览管线防抖与竞态

**Given** 使用 useSkillPreview 的 fake 入口（或导入/来源编辑弹窗 fixture）：discover 延迟请求、filter 延迟请求、invalidate 关闭。  
**Then**（旧 `useSkillPreview.test.ts` 全部迁移）无 patterns 时 discover 结果直接应用不调 filter；新请求覆盖旧请求时旧 discovery 丢弃；filter 阶段 invalidate 后旧结果丢弃；filter 返回时 pattern 文本已改则丢弃（expected 文本/返回 include arrays 比对）；快速连续编辑只在 300ms 后合并一次 filter；loaded discovery 与输入解析数组相等时跳过 filter 并清 loading；重筛失败保留上次成功 discovery、loading false、previewError 有值；discover 失败只有最新请求才抛出由调用方落 previewError；关闭/重置清理防抖 timer/令牌；错误优先于空态/加载显示。  
**And** `SkillDiscoveryPreview` 两列计数/空态/aria-label（将导入的列表/被排除的列表）与摘要文本精确规则覆盖。

## SKILLS-09 编辑来源与删除来源（含问题条目）

**Given** 已登记 git/local 来源（description、ref/rootPath、patterns），来源编辑弹窗 fake discover；config 问题来源条目（只有 id/label 或缺字段）。  
**When** 打开来源编辑弹窗。  
**Then** 标题 `编辑导入来源: <label>`；description 可编辑、git repo 只读+ref 可编辑、local rootPath 只读、patterns 文本预填（`, ` join）；打开即自动刷新预览（预览区 loading→discover/filter→双列预览/摘要），git 来源调用 `DiscoverGitSkills(repo, ref, refresh=false)` 只读现有缓存、不触发拉取（缓存不存在时预览区原位显示读取错误，不自动 clone）；「刷新预览」按钮 disabled=loading||previewLoading（Busy「刷新中...」）；预览错误落预览/顶部（fallback「刷新导入来源预览失败。」）；关闭只作废界面请求/丢弃响应。  
**When** 保存（按钮「保存」；loading「保存中...」）。  
**Then** 调用 UpdateSkillSource({sourceId, ref: git? trim 后显式回写（空串=清空）: null, description: trim||null, includeNamePatterns, includePathPatterns})；不改 source type/repo/root、不 clone 不同步、不改旧链接；提交整页锁+background reload，成功关闭；失败发应用内错误通知 `source-edit-error`（fallback「更新导入来源失败。」，常驻手动关闭）、弹窗保持可重试；清空 git ref 保存后域入口落盘为 null、后续拉取/发现走仓库默认分支（旧「清空不生效」语义撤销，补测试）；local 来源不传 ref。  
**When** 编辑弹窗点击「删除来源」。  
**Then** 先关闭编辑弹窗再打开删除确认（无取消回编辑）。删除确认 eyebrow Source/标题 `删除来源: <label>`/取消+危险确认（loading 文案 删除中.../确认删除，loading=runningAction）；描述三分支：来源在解析视图中找不到（问题条目）→`这条来源解析不了，删除只移除登记：不会移除任何软链接，也不会删除来源目录里的任何内容。`；duplicate=true→`这个名字下的来源登记不止一条：删除会把它们一并移除，并移除技能路径中指向该来源的软链接；不会删除来源目录里的原始 skills。`；正常→`删除后会移除技能路径中指向该来源的软链接，但不会删除来源目录里的原始 skills。`；确认后调用 DeleteSkillSource(id)，失败发应用内错误通知 `source-delete-error`（fallback `删除来源 <label> 失败。`，常驻手动关闭）且弹窗保持可重试、不预留错误位；成功关闭+reload；域内先盘面清理（解析得了来源的指向链接）再提交登记、失败登记保留；问题来源只删登记；git cache 仅无其他引用时删除；local 原目录不删；重复 id 一并移除；来源行编辑删除与问题行删除统一计算 duplicate：同 id 存在重复登记问题条目时传 true 并显示多条登记警告（补测试）。  
**When** 问题条目删除（来自 ConfigProblemCard）。  
**Then** 只传 `{id, label:id, duplicate: configSkillSources 含同 id}`；成功/失败同上。

## SKILLS-10 导出批量导入 JSON 与剪贴板

**Given** 面板可见 git/local 来源（含空 ref、空 description、空 patterns、无 git 来源）。  
**When** 打开「导出 JSON」。  
**Then** 弹窗 eyebrow Source/title「导出批量导入 JSON」；说明「导出全部远端来源；复制保存为 JSON 文件，或在『新增来源 → 批量 Git』中直接粘贴。」；预览 pre 为 pretty JSON；仅含 git 来源；每条键顺序 repo/ref/description?/include_name_patterns?/include_path_patterns?（snake_case）；ref 空/缺省写 `"main"`；description trim 空省略；patterns 非空才写；无 git 则 jsonText=null、复制按钮禁用；无业务域调用。  
**When** 点击「复制 JSON」。  
**Then** 调用 NSGo 剪贴板写入（敏感内容语义）；成功按钮文案变「已复制」（1.5s 后恢复「复制 JSON」）；失败变「复制失败」（同样恢复）；无额外状态行/无 toast；空 JSON 不执行；关闭/卸载清理计时器；再次点击会重置计时不重叠。  
**And** 导出范围是当前来源搜索过滤后的可见 git 来源（旧实现；重写统一文案并保留可见/仅有 git/禁用语义）。

## SKILLS-11 路径侧管理技能：打开/加载内容/别名只读

**Given** 技能路径 `p1`（非别名）与非别名内容 links/externalSkills；`GetSkillPathContent`/`GetSyncSkillOptions` fake 可延迟/失败；别名路径内容含 `dirLinkTarget` 与可选 linkedPathId。  
**When** 从技能路径表行打开「管理技能」/别名「查看技能」。  
**Then** 标题 `管理技能: <name>`；关闭 disabled=busy；打开清状态并调用 GetSkillPathContent（latest-wins；loading 且无内容显示「正在读取技能路径内容...」；失败显示错误文本 fallback「读取技能路径内容失败。」，无内联重试按钮，可通过关闭重开/刷新重试；重写可加显式重试但不隐藏错误）；成功渲染顶栏工具行、状态与区块；切换路径/关闭 invalidate 在途并清确认/冲突弹窗/错误。  
**And** 别名路径（dirLinkTarget 非空）：顶部只读提示 `该技能路径的目录是软链接，内容由链接另一端负责（归属于技能路径 <id> 若存在）。这里只读展示，请到所有者路径管理。`；不显示加载/刷新/移除/删除/勾选/应用按钮；不触发 loadSource；仍可展开查看已加载内容/链接状态、待清理/非受管/外部技能只读展示；业务域写操作对别名同样拒绝。  
**And** 非别名工具栏提示 + InfoTip 语义（期望态、失败不影响其他来源、单路径移除非永久排除会被来源更新装回）；顶栏工具行 `skill-manage-toolbar` 把提示与搜索框合并同一行（有来源区块时显示搜索框 placeholder「搜索技能名、路径或描述」，无来源区块不占位）；非别名无来源且无外部/非受管内容时显示「还没有登记技能来源。先在来源列表『新增来源』，再回来管理技能。」或「这个路径还是空的。」；搜索词非空时自动展开并加载未加载来源（只读别名不加载），已加载来源自动展开命中区块，并过滤来源技能、待清理/非受管链接与外部技能的名称/路径/描述。

## SKILLS-12 路径侧来源区块加载队列、状态与只读缓存

**Given** 两个来源区块未加载；`GetSyncSkillOptions` fake 支持 gate/失败；域只读本地缓存不拉取。  
**Then** 每来源一个可折叠区块：标题（description 优先否则 label）、副标题（description 存在时 label）、chevron/行可点击（aria-expanded/aria-controls），状态点/pill 规则：读取来源失败 danger pill、有未应用改动 warning pill；应用/跳过失败不发来源行/展开体结果位，汇总为应用内错误通知 `skill-manage-apply-error`；正常态「已关联 N 项 / 未关联」不使用彩色 pill，而是弱化状态点（实心=已关联、空心=未关联）+ `Muted` caption；tooltip 文案按读取失败/未应用改动/已关联/未关联语义。
**And** 区块标题是机器值（来源没有 description，label 即路径或 repo·分支）时用 `TypeCode` 单行尾省略 + Tooltip，不换行成两行；有 description 时标题用 `TypeLabel`、最多 2 行尾省略。  
**When** 展开未加载来源。  
**Then** 仅一个来源加载（loadingSourceId 单槽；busy/当前 loading 时其他展开排队，前一个完成后自动接续 nextSectionToLoad；读失败区块不自动重试，body 错误行显示「重试」`skill-manage-retry-<sourceId>`，收起再展开不自动重试）；加载中区块保持展开不能收起；body 显示「正在读取来源技能...」（无取消拉取按钮）；读取只读本地缓存，不检查新鲜度、不 clone/fetch；成功 loaded=true 计算默认勾选（已装且匹配）并清 error；失败 section.error 保留 fallback「读取来源技能失败。」；来源行不提供加载/刷新按钮（展开即加载）；加载期间整窗关闭 disabled=busy。  
**And** 展开未 loaded 区块显示该来源已存在的链接列表（状态 pill/源路径/sourceMissing 可移除）或空态「这个路径还没有该来源的技能。」；已 loaded 空技能「这个来源里没有发现技能。」；搜索无匹配「没有匹配的技能。」（搜索词非空时未 loaded 链接列表也按名称/路径/描述过滤，无命中同样显示「没有匹配的技能。」）；展开 body 内容左缘与区块标题文字左缘对齐（不贴卡片或 chevron 左缘），未匹配组与已匹配组同款组头（全选 + 右侧项数 + 右端 chevron），默认收起，展开后行与已匹配行同列。

## SKILLS-13 路径侧勾选、全选、搜索、待清理与提交范围

**Given** 已加载来源技能集合（matched/unmatched、已装/已排除/未装/sourceMissing 链接、sourceRelatives 同名不同路径）。  
**Then** 默认勾选规则：只勾 `matched` 且已装（`linked`）对应技能（relatives 优先相对路径、否则名称回退；已排除/未装不勾；sourceMissing 不在技能列表）；匹配组全选（仅当前搜索可见匹配行）与未匹配组全选（仅当前可见未匹配行，组头默认收起、点 chevron 展开）各自独立；全选状态含 checked/indeterminate（三态可访问）；点击组内全选在“该可见组全选→清空该组、否则补齐该组”间切换且不改组外；单行勾选切换按 relativePath；搜索大小写不敏感匹配来源技能 name/relativePath/description 与待清理/非受管链接、外部技能的名称/路径/描述，搜索词非空自动展开并加载未加载来源（只读别名不加载）、已加载来源自动展开命中区块，过滤后无可见未匹配行不渲染未匹配组；待清理区显示 sourceMissing 列表 N 项与逐行移除按钮；已排除链接默认不勾，若在未匹配区被同名自身技能行重新勾选=本次保留（同名的已匹配行勾选不算保留）；`sectionNeedsApply`= 已加载且（勾选≠初始 ∪ 有 sourceMissing ∪ 有未保留 excluded）；主按钮「应用更改」仅在非 busy、非只读、dirtySections 非空启用（左侧仅 `N 个来源有未应用改动` 提示，不预留错误槽位）；提交输入只含 dirtySections，每来源带选中 relativePaths（全不勾也保留 `[]` 表示收敛到空）；内容刷新时保留 dirty 区块当前勾选，仅重算非 dirty 已加载区块初始集合；勾选变化清字段/预览错误，不自动清除已发出的应用结果通知。  
**And** 旧 `skillPathManage.test.ts` 13 组全部规则（归属/默认勾选/相对路径对应/dirty/set 不可变/提交输入/全选状态与切换/搜索/接续加载/已装链接对应/保留判定/提交范围）迁 Go 单测并在本场景/UI fixture 覆盖。  
**And** 技能行布局：勾选框 + 技能名（占剩余宽度、单行尾省略 + Tooltip）+ 状态徽标在同一行（状态徽标带 Tooltip 说明下一步）；description 在下方独立一行并缩进到技能名左缘（24pt）、最多 2 行尾省略 + 完整 Tooltip；超长描述不得挤压勾选框/名称或与徽标重叠，描述框保持在行/弹窗宽度内且高度不超过两行。
**And** 组结构：已匹配组与未匹配组同款组头（左侧三态全选 + 右侧项数）、hairline 分隔，组内多行有稳定边界；未匹配组默认收起，chevron 在组头右端（放左端会把该组全选整体右移一个图标宽度）；待清理/非受管/外部条目复用同一行结构（名称+状态首行、路径/说明次行、动作固定右缘），长路径在行内省略而不是把动作按钮顶出弹窗；行内不加水平内边距，技能勾选框与组头全选同列、状态徽标右缘与项数右缘同列（`TestSkillManageSectionStatusAndEntryRowsStayCompact`）。

## SKILLS-14 路径侧应用更改：预演、冲突确认、执行与回执

**Given** dirtySections（含来源 A 有冲突、来源 B 无冲突、来源 C 应用失败）、fake `PreviewSkillPathChanges` / `ApplySkillPathChanges` 可返回冲突/计划拒绝/部分失败。  
**When** 点击「应用更改」。  
**Then** applying=true、按钮文案「应用中...」禁用；先调 PreviewSkillPathChanges(input=buildSkillPathChangeInput(pathName, dirtySections))；无冲突直接调 ApplySkillPathChanges(input, overwrite=[])；预演整份抛错（同名竞争/来源重复/来源内容不可读/越界/别名等）→发应用内错误通知 `skill-manage-apply-error`（fallback「同步预演失败。」，常驻手动关闭），不执行、不改盘；applying 复位。  
**When** 预演返回 conflicts。  
**Then** 打开冲突确认弹窗（叠在主弹窗上）：eyebrow 同步确认/标题「覆盖已有内容」/描述 `以下落点已有其它内容，确认后会先移除再写入。取消则本次所有来源都不执行。`/确认按钮 `覆盖并应用`（loading `应用中...` danger）/列表逐条 skillName + `sourceLabel · pathId` + existingKind pill + detail；无取消按钮（关闭/Esc/遮罩取消）；取消关闭弹窗且**不调用执行、主弹窗保持 dirty**；确认关闭弹窗并执行执行，overwrite=冲突来源 id 去重集合（非冲突来源不带 overwrite）；应用期间主弹窗 busy 禁关。  
**When** 执行返回回执（A applied、B applied、C failed/skipped、另有已不存在于当前 sections 的回执等）。  
**Then** applied 来源记入成功集合；非 applied 用 distributionFailureOf(label skipped=已跳过/failed=应用失败，text 由 receipt reason/conflicts 拼) 组成 `来源标题：label：text` 行，汇总为非空时发应用内错误通知 `skill-manage-apply-error`（常驻手动关闭）；回执文本规则：Applied `移除 N 个旧链接，写入/刷新 M 个链接。`；非 applied 冲突拼 `reason：冲突：<skillName（detail）>。`；成功来源 `initialChecked=checked`，失败保持 dirty；随后 loadContent() + 后台 reload workspace，弹窗保持打开、applying 复位；不设底部汇总提示栏、不在来源行/展开体预留结果标记；执行命令整体抛错（重算计划失败等）→发应用内错误通知 `skill-manage-apply-error` fallback「应用更改失败。」。  
**And** 冲突确认后若执行阶段某未确认来源在新盘面出现冲突→回执 Failed `落点已有其它内容，未覆盖。`；确认来源覆盖整来源先删除落点再写入；同名竞争来源内/跨来源整份拒绝；域内执行只扫本地不拉取；测试以冒烟/Go 域测试保留并 UI fake 覆盖参数传递与回执渲染。

## SKILLS-15 路径侧移除链接/外部技能确认（含二次确认）

**Given** 路径内容含 sourceMissing 链接、非受管链接、外部技能（真实目录含 SKILL.md）、分类目录/普通文件/别名路径。  
**Then** 受管已装技能无行内移除（取消勾选+应用移除）；sourceMissing/非受管链接显示危险「移除」；外部技能区独立（标题「外部技能」N 项，说明真实目录/删除内容）显示「删除」；普通文件/分类目录不出现可删入口；别名只读不显示。  
**When** 点击链接「移除」。  
**Then** 打开确认弹窗：eyebrow 移除确认/标题 `移除 <name>`/desc `只删除这条目录链接，来源目录和其中的技能内容不会被删除。`/危险确认 `确认移除`（loading 时 `移除中...`）；无取消按钮（X/Esc/遮罩可取消，removing 时不可关）；确认调用 RemoveSkillPathEntry(pathName, entryName, kind=link)，loading=removing；失败发应用内错误通知 `skill-manage-remove-error`（fallback「移除失败。」，常驻手动关闭）且弹窗保持可重试/取消、不预留错误位；成功关闭确认、重新 loadContent + 后台 reload；条目消失（无底部成功栏）。  
**When** 点击外部技能「删除」。  
**Then** 第一次确认：eyebrow 删除确认/标题 `删除外部技能 <name>`/desc `该目录不是 Reins 写入的链接。继续后将删除目录 <path> 及其中的全部内容，无法撤销。`/确认 `继续`；点击「继续」仅推进到第二次确认（reconfirmed=true）**不调用域入口**；第二次：eyebrow 二次确认/标题 `再次确认删除外部技能 <name>`/desc `这是最后一道确认：目录 <path> 及其中的全部内容会被永久删除，无法撤销。`/确认 `确认删除目录`（loading `移除中...`）；点击才调 RemoveSkillPathEntry(kind=externalSkill)；取消/关闭重置 reconfirmed；域入口二次校验真实目录/含 SKILL.md/不是其它技能路径目录且不互相包含，失败发应用内错误通知 `skill-manage-remove-error`（常驻手动关闭）且弹窗保持可重试/取消；分类目录/普通文件/链接被拒绝并显示对应错误；成功重读内容/工作区。  
**And** 域入口拒绝别名路径所有写操作/非法条目名/越界路径保留错误文案；旧二次确认按钮文案不同防连点误删。

## SKILLS-16 来源侧管理关联：双预演只读本地与降级

**Given** git/local 来源；`PreviewSourceAssociatedUpdate`/`PreviewSourceAssociatedRemoval` fake；update 预演可失败（含 git 无本地缓存/来源不可发现）；row 数据含 conflicts/alias/remove-only 路径。  
**When** 从来源行「管理关联」打开（无关联按钮禁用见 SKILLS-02）。  
**Then** 标题 `更新已关联路径: <label>`；打开立即并行调用 update/remove 双预演（域只读本地缓存，不调刷新、不 clone/fetch、不检查新鲜度；弹窗无「取消拉取」/「强制刷新」按钮）；前台 loading 占位规则（无任何预览「正在读取已关联路径...」）；成功后显示 toolbar 说明「按来源的匹配规则收敛已关联路径：新增 X、净移除 Y、刷新 Z。冲突路径整条跳过，其余路径仍会更新。」与跳过提示（有 skippedRows）；行集=update+remove-only 并集；每行 meta（count 摘要 `新增 A · 净移除 R · 刷新 F` 或只移除行 `移除 N 个链接`，不渲染成功/失败 outcome 覆盖）、statuses（冲突跳过/别名跳过 danger pill）、移除按钮 disabled=busy/skipped/removeLinks=0；双预演 warnings 发应用内警告通知 `source-associated-warning`（常驻手动关闭），后台失败发 `source-associated-refresh-warning`，弹窗正文不预留警告/提示区；warnings 跟随预览数据：预览/数据变空或关闭弹窗时关闭同 ID 通知，文本未变的后台静默重读不重复触发（用户手动关闭后不弹回）。  
**When** update 预演失败且 remove 预演成功。  
**Then** 降级：显示 `无法发现来源内容：<degradedReason> 已降级为仅可移除，更新动作不可用。`；隐藏开始更新；行仅来自移除预演（counts null → meta 移除数）；全部移除仍可用；后台重读不再调用 update 预演只读 removal；`degradedReason` fallback「来源不可发现。」；双预演都失败且无任何结果→整窗 error + 重试（重试重新前台读）。  
**And** 管理关联全程（打开预演、后台重演、开始更新、移除）不调用 `RefreshGitSkillSource` 或 `SyncSkillSources`，不因缓存缺失自动 clone；后台重读失败发 `source-associated-refresh-warning` 通知；请求令牌丢弃过期读数；reset/关闭丢弃在途并清状态。`TestSKILLS16SourceAssociatedNoPullAndDegraded`、`TestSourceAssociatedPreviewReadsLocalCacheOnly`、`TestSourceUpdateExecutionDoesNotFetch` 覆盖。

## SKILLS-17 来源侧开始更新与三层移除

**Given** 来源关联行集（applicableRows / skippedRows / remove-only / 行展开内容）；`UpdateSourceAssociated` 返回逐路径回执（applied/failed/skipped），`RemoveSourceSync`/`RemoveSkillPathEntry` 可成功/失败。  
**Then** 「开始更新 (N)」（N=applicableRows 数）disabled=busy 或 N=0，applying 时 BusyLabel「更新中...」并保留宽度；点击 applying=true；调 UpdateSourceAssociated(source.id) 一次（只收来源 id；域入口重算并执行分发计划，只扫本地）；遍历本次 attempted pathId 的回执：Applied 不写成功结果（成功由后台重演后的内容/行状态表达）；Skipped/Failed 用 distributionFailureOf(label 已跳过/更新失败，text 含冲突细节) 组成 `路径ID：label：text` 行汇总，非空时发应用内错误通知 `source-associated-update-error`（常驻手动关闭）；命令级异常同样发 `source-associated-update-error` 通知（fallback「更新失败。」）；applying 结束；完成调 afterMutate：失效全部展开缓存并重读已展开行、后台静默 loadPreviews、后台 reload workspace；不在行内回写结果、不设汇总栏或逐对象结果位；冲突路径不提供覆盖重试。  
**When** 行展开。  
**Then** 懒加载 GetSkillPathContent(pathId) 并只过滤 matchedSourceIds 含当前 sourceId 的 links；loading「正在读取路径内容...」；失败错误文本 + 重试（确保重试触发，重写需避免迟到响应覆盖）；空「这个路径还没有该来源的技能。」；每项名称/状态 pill/源路径/「移除」按钮（disabled=busy 或 row.skipped）；行展开内容不显示外部技能；行展开 body 内容左缘与行头 pathId 标题文字左缘对齐（不贴卡片左缘）；内容替换/变更后缓存失效重读展开行。  
**When** 点「全部移除 (N)」/行「移除」/展开行技能「移除」。  
**Then** 共用确认弹窗（ConfirmDialog eyebrow 默认删除确认；title/desc/确认「移除」；loading=removing；取消按钮无；关闭/Esc/遮罩在 non-removing 生效）：全部 `将从 <removableRowCount> 条技能路径移除该来源的全部 <totalRemoveLinks> 个目录链接。只删链接，来源目录、真实目录和普通文件不会被删除。`；行 `移除路径关联: <pathId>` + `将移除该路径上指向本来源的 <row.removeLinks.length> 个目录链接。只删链接，真实目录和普通文件不会被删除。`；单技能 `移除链接: <skillName>` + `将删除「<destinationPath>」的目录链接。单路径移除不是永久排除，「开始更新」仍会按来源规则装回。`。  
**And** 确认：全部/行依次调 RemoveSourceSync(sourceId,[pathId])（全部遍历 rows 中 removeLinks>0 的行顺序执行；单路径失败汇总为 `路径ID：错误` 行，不中断后续）；路径级成功无结果位（行随重演消失）；单技能调 RemoveSkillPathEntry(pathId, skillName, link)，成功无 result 写入；失败/跳过（含单技能异常）汇总后发应用内错误通知 `source-associated-remove-error`（常驻手动关闭，fallback「移除失败。」），弹窗保持可重试/取消、不预留错误位；确认完成关闭、afterMutate（行内容/双预演后台重演/workspace reload）；无底部提示栏；空 removeLinks 行按钮 disabled；全部移除计数与执行只包含未跳过且 removeLinks>0 的行：skipped 行即使有 removeLinks 也不计入按钮数量/确认文案，也不调用 RemoveSourceSync（补测试）。  
**And** 域规则保留：来源移除不依赖来源根存在（本地目录删了仍可删旧链接）；只删归一化后落在来源根下的目录链接；别名路径 skip 且给 warning 不删除链接另一端；只读全文；问题条目与严格解析报错文案保留。

## SKILLS-18 问题条目、只读权限与边界错误文案（Skills 侧）

**Given** 技能来源/技能路径问题条目、YAML 读不出来、重复 id/空名。  
**Then** 技能路径问题按 [bdd-workspace §WS-06/07](bdd-workspace.md) 展示删除；解析不了的来源（`skillSource` 问题）按不存在处理：不在任何分类显示、不提供删除入口；技能路径问题删除确认只删登记；无名字不显示删除、`$zero` 顶部说明无删除。  
**And** 常见错误文案契约由 Go 域测试保留并能经 UI 展示：路径条目名/目录不能为空、`技能路径已存在：`/`技能路径不存在：`、`未找到来源：`、`skill source id 重复：`、`发现空的 skill source id。`、`发现空的 skill path 条目名。`、`未找到 discovery：`、`批量导入内容不能为空。`、`内容至少需要 1 个 git 来源。`、`第 N 个来源缺少 repo/ref。`、`include patterns 不能包含空字符串。`、`无法解析 git 仓库 owner/repo：`、`加载来源失败。`、`读取预设失败。`、`选择技能目录失败。`、`添加/更新/删除技能路径失败。`、`读取来源技能失败。`、`读取技能路径内容失败。`、`同步预演失败。`、`应用更改失败。`、`移除失败。`、`读取来源更新预演失败。`、`读取来源移除预演失败。`、`来源不可发现。`、`拉取 git 仓库失败：`、`正在…`、`该工具没有可用的项目内路径。`、`读取项目内路径失败。`、`选择项目目录失败。`、`缺少本地来源目录。`、`缺少 git 仓库地址。`、`发现 git skills 失败。`、`未找到来源`、`读取批量导入文件失败：`、`更新导入来源失败。`、`删除来源 <label> 失败。`。业务域严格/按条目解析文案以现有测试为准。

## SKILLS-19 同步已存在技能路径（自动识别全局技能目录）

**Given** 隔离 HOME/重定向下若干全局技能目录存在（如 Codex `~/.agents/skills`、Claude Code `~/.claude/skills`、OpenCode `~/.config/opencode/skills`、Grok `$GROK_HOME/skills`），另一些缺失或该路径是普通文件；config.yaml 已有同名不同路径/同路径不同名/无关条目。  
**When** 在 Skills 首页点击页头「同步已存在路径」（`id:skills-sync-detected`）。  
**Then** 仅按钮触发（首载/刷新不自动调用 `SyncDetectedSkillPaths`）；按钮 runningAction 期间禁用；调用 `SyncDetectedSkillPaths()` 占整页锁并后台 reload；成功由路径表出现新增行表达，无成功提示；失败发应用内错误通知 `skills-sync-detected-error`（常驻手动关闭，fallback「同步已存在技能路径失败。」）。  
**And** 域规则：按 `AgentSpecs` 顺序检测磁盘上真实存在的全局技能目录（解析 env 重定向、必须是目录；不存在/文件/解析失败跳过）；新条目名取产品名 `spec.Label`、目录为解析后的规范路径；已有条目名与产品名或内置键同名（忽略大小写）或已有条目规范化目录与候选相同则跳过；已有条目保留不覆盖；无新增不写盘，有新增单次原子提交；返回 `{added, updatedPaths}`（`added` 按清单顺序，空新增 `updatedPaths=[]`）；幂等重复点击不重复添加；用户删除自动加入条目不自动回补，再点按钮可补回。`TestSKILLS19SyncDetectedPathButton`、`TestSyncDetectedSkillPathsAddsOnlyExistingGlobalDirs`、`TestWorkspaceToplevelPagesTablesFitWindow` 覆盖。

## SKILLS-20 Skills 来源全局与单来源拉取策略

**Given** 隔离 HOME/config 与本地 git 远端（或 fake `SyncSkillSources`/`RefreshGitSkillSource` 可阻塞/成功/部分失败/失败）；配置含多个 git 来源或 local 来源；`skillSourcesLastFetchedAt` 为 nil 或时间戳。  
**When** 进入 Skills 顶层页首次加载成功。  
**Then** 若存在 git 来源且从未拉取、距上次 ≥12 小时或时钟回退：后台自动调用 `SyncSkillSources(force=false)` 一次；12 小时内、无 git 来源或进入 MCP 顶层页均不调用；全局按钮/自动拉取不阻塞页面加载。  
**And** 全局拉取期间首页「管理来源」按钮显示 `skills-open-sources-border-marquee`（四边五颜六色彩虹渐变虚线跑马灯，reduced motion 静态），仍可点；完成后无错误恢复无边框，存在错误显示 `skills-open-sources-border-warning` 警告框。Git 来源分类表头行有「全部拉取」（`skills-sync-sources`，Busy「拉取中...」，无 git 来源禁用）、全局上次拉取时间（`skills-sources-last-fetched`，`上次拉取：<formatTimestamp/尚未拉取>`）与「导出」；本地分类不显示这些控件。  
**When** 点击「全部拉取」。  
**Then** 调用 `SyncSkillSources(force=true)`；拉取中只禁用 Git 来源编辑（标题按钮/整行点击）、Git 来源删除（编辑弹窗与删除确认）、全部更新按钮；本地来源仍可正常编辑、保存与删除；管理关联及「开始更新」应用按钮、新增来源、导出 JSON 不被禁用；完成后操作恢复并更新全局时间（部分/全部失败也更新）与后台重读状态。全部成功发 3 秒成功通知 `skills-sources-sync`（成功更新 N 个来源）；部分/全部失败发常驻警告通知同 ID（成功/失败数与逐来源 `标题：error` 行）；命令级错误发常驻错误通知 `skills-sources-sync-error`。失败来源行「更新」按钮转警告色（文字+实线边框）并 hover 显示 `source-force-update-error-N` 原因 Tooltip；成功来源不警告。  
**When** 点击某 git 来源「更新」。  
**Then** 只调用 `RefreshGitSkillSource(sourceID)` 更新该来源（浅克隆替换，失败保留旧缓存并返回错误，失败后不残留临时/备份目录）；不触发全局拉取、不改变全局上次拉取时间；该来源按钮 busy 时只显示转圈（不显示忙碌文案），全局按钮与该来源自身的编辑/更新禁用，其他 Git 来源的编辑/删除确认/更新不受影响（业务域按仓库缓存锁串行，不占全局锁）；成功发 3 秒通知 `skills-source-refresh`（来源「X」已更新），失败发常驻警告通知同 ID 并令按钮转警告态；重试成功清除该来源警告。  
**And** 全局与单来源失败状态挂在 Skills 页 VM：首页↔来源子页切换保留；切到 MCP/其他顶层页再回来页面重建、失败边框与来源警告态清空（全局时间已刷新则不重复自动拉取）。  
**And** 域行为：浅克隆使用 `git clone --depth 1 [--branch ref]` 到临时目录后备份换位替换缓存，失败保留旧缓存；每来源标记 `<cache>/.git/reins-last-fetch`，全局标记 `<appDir>/git/reins-last-fetch`（内容 `skills`）；`DiscoverGitSkills(refresh=true)`（新增来源扫描）与批量导入各拉取一次生成缓存，`DiscoverGitSkills(refresh=false)`（编辑来源预览）与 `GetSyncSkillOptions`/管理关联双预演与执行只读本地缓存不拉取。`TestSKILLS20SkillsEntryAutoSyncDueAndHomeMarquee`、`TestSKILLS20SkillSyncSkippedWhenNotDueOrNoGitOrMcp`、`TestSKILLS20GlobalSyncLocksSourceManagementFailureAndPersistence`、`TestSKILLS20SyncFailureStateClearsAfterLeavingTopLevelTab`、`TestSKILLS20PerSourceForceUpdateIsolationAndErrorRetry`、`TestSKILLS20CommandErrorNotificationAndClear`、`TestSKILLS20AllFailedSummaryAndSuccessClearsSourceErrors`、`TestSKILLS20SummaryCountsStartSnapshotWhenSourceAddedMidSync`、`TestSKILLS20DeletedFailedSourceClearsStaleError`、`TestSKILLS20MarqueeReducedMotionStaticAndClickable`、`TestSKILLS20LocalSourceEditableDuringGitSync`、`TestSKILLS20PerSourceUpdateDoesNotLockOtherGitSources`、`TestWorkspaceServiceLocalSourceMutationsSkipGitSyncLock`、`TestWorkspaceServiceRefreshGitSourceDoesNotHoldGlobalSyncLock` 及各域浅克隆/标记/只读缓存测试覆盖。

## 测试命名建议（仅命名建议，不作为覆盖证据；实际测试函数名以覆盖矩阵 §1 为准）

- `TestSKILLS01PanelActionsSearchAndExportScope`
- `TestSKILLS02SourceCardDisplayAndManageEntry`
- `TestSKILLS03PathCardCountsAndSevenDirStates`
- `TestSKILLS04SkillPathCreateEditValidationPresetsPicker`
- `TestSKILLS05ProjectPathComposer`
- `TestSKILLS06DeleteSkillPathKeepsContent`
- `TestSKILLS07ImportDialogModesScanLocalBatch`
- `TestSKILLS08SkillPreviewPipelineAndDebounce`
- `TestSKILLS09SourceEditPreviewSaveAndDelete`
- `TestSKILLS10ExportJSONAndClipboardFeedback`
- `TestSKILLS11SkillPathManageLoadAndAliasReadOnly`
- `TestSKILLS12SourceSectionsLoadQueueAndStatus`
- `TestSKILLS13SkillPathSelectionGroupingAndDirtyScope`
- `TestSKILLS14SkillPathApplyPreviewConflictAndReceipts`
- `TestSKILLS15EntryRemovalAndExternalSkillDoubleConfirm`
- `TestSKILLS16SourceAssociatedPreviewsLocalOnlyAndDegrade`
- `TestSKILLS17SourceAssociatedUpdateAndThreeLevelRemoval`
- `TestSKILLS18SkillProblemsAndDomainErrorMessages`
- `TestSKILLS19SyncDetectedPathButton`
- `TestSKILLS20SkillSourcesGlobalAndPerSourceFetch`

## 旧测试去向

- Skills 纯模块/控制器（按 [features/workspace-skills.md §12](../features/workspace-skills.md) 全部迁移，不删弱）：
  - `skillPathManage.test.ts` → Go 单测 `TestSkillPathManageRules`（13 组）
  - `syncAssociations.test.ts` → Go 单测（receipt/appliedDistribution/distributionFailure/state info）
  - `skillDirLink.test.ts` → Go 单测/UI 展示
  - `model.test.ts`（Skills 部分）→ Go 单测（buildSkillPathErrors/buildSkillSourcesBatchJson）
  - `useSkillPreview.test.ts`（6/7 断言）→ Go 控制器单测 `TestSkillPreview*`
  - `useSkillImport.test.ts`（4 断言）→ Go 控制器单测 + SKILLS-07
  - `useSkillPathMutations.test.ts`（2）→ 控制器/BDD SKILLS-04
  - `useSkillSourceEdit.test.ts`（1）→ BDD SKILLS-09
  - `useSourceAssociatedPreview.test.ts`（11，历史）→ 旧拉取/取消/强制刷新行为已于 2026-12-29 移除；当前只读缓存/降级/无拉取由 SKILLS-16 与 `TestSKILLS16SourceAssociatedNoPullAndDegraded`、`TestSourceAssociatedPreviewReadsLocalCacheOnly` 覆盖
  - `useProjectPathPresets.test.ts`（10+校验）→ Go 控制器单测 `TestProjectPathPresets*` + SKILLS-05
  - `configProblems.test.ts` → Go 单测/BDD WS-06/07
  - `useWorkspaceState/Action.test.ts` → Go 控制器/BDD WS-01/03/05
- 旧 Vue 组件无测试（SkillsPanel/SourceRow/各 dialog）→ 上述 BDD 首次覆盖，含删除/确认文案、编辑器交互、预览/应用/移除状态流。
- `workspace_fetch_cancel_test.go` 已被 `workspace_source_sync_test.go` 取代（浅克隆/全局标记/只读缓存测试）；`skill_distribution_test.go`、`workspace_*_test.go`、`workspace_source_sync_test.go`、`config_document_test.go`、`service_test.go` 等。
