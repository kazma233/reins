# Skills 顶层页：技能分发

- 功能域：workspace Skills 顶层页（模式 `skills` / `rail-skills`；技能来源、技能路径、导入/编辑/导出、路径侧与来源侧的技能分发）
- 历史参考（旧 Wails/Vue 前端已于 2026-12-24 删除，仅作背景）：`frontend/src/features/workspace/components/panels/SkillsPanel.vue`、`SourceRow.vue`、`ConfigProblemCard.vue`、`ProjectPathPresets.vue`、`SkillDiscoveryPreview.vue`、`SkillOptionRow.vue`、`SelectAllCheckbox.vue`、`BatchGitImportResultList.vue`、`dialogs/{SkillPathManageDialog,SourceAssociatedDialog,SkillImportDialog,SkillPathCreateDialog,SkillSourceEditDialog,SkillSourceExportDialog}.vue`、`composables/{useSkillPathMutations,useSkillSourceEdit,useSkillImport,useSkillPreview,useSourceAssociatedPreview,useProjectPathPresets}.ts`、`skillPathManage.ts`、`syncAssociations.ts`、`skillDirLink.ts`、`model.ts`、相关测试；文档依据 `docs/context/2026-09-06-skills-sync-logic.md`、`docs/decisions/2026-12-04-skill-path-first-sync.md`、`2026-12-12-skill-distribution-plan.md`、`2026-12-11-skill-path-delete-keeps-content.md`、`2026-12-05-workspace-panel-entry-and-display.md`、`2026-12-02-project-path-composer.md`（2026-12-30 修订：新建弹窗改为下方统一工具选择器 + 项目目录切换全局/项目级）、`2026-11-03-skill-source-fetch-cancellation.md`（已废弃，仅历史背景）、`2026-12-12-skill-path-correspondence-module.md`、`2026-12-13-skill-path-form-errors-to-model.md`、`2026-12-12-config-entry-problems.md`、`2026-12-29-skills-source-global-fetch.md`
- 壳/公共约定：[workspace.md](workspace.md)、[shared-ui.md](shared-ui.md)
- BDD：[bdd-workspace-skills](../context/bdd-workspace-skills.md)

## 1. 核心模型（业务语义，必须保留）

- **来源（source）**：config.yaml 中登记的 Skills 来源，两种 `type`：`local`（`root_path`）与 `git`（`repo` + 可选 `ref`）；公共字段 `id`（业务域生成 UUID）、`description`、`include_name_patterns`、`include_path_patterns`、`label`。来源只写 config，不在导入时创建任何链接。解析不了的来源条目（`skill_source` 问题）按不存在处理：来源分类页不显示、不提供删除入口（文档级 `$zero` 仍走顶部提示条）。
- **技能路径（skill path）**：config.yaml `skill_paths:` 下的命名目录（基于 `AgentSpec` 预设或自定义）；条目名同组唯一；技能以目录链接装入。可选 `agent` 字段记录创建时通过「项目内路径」快捷拼接选定的工具（`AgentSpec.Key`）；绑定后条目名固定为项目根目录文件夹名、整条不可修改（只能删除后重建）；存量条目无 `agent` 视为未绑定（名称可自由编辑）。重复判定带上工具：`(名称, agent)` 唯一，且同一工具内目录路径唯一（不同工具可登记同一目录，存储键被占用时附加工具后缀；未绑定条目与已占用存储键同名时附加「 · 未绑定」后缀并以可选 `name` 字段保留展示名）；未绑定条目仍按名称唯一与目录唯一。条目名带首尾空白的配置项按问题条目处理。
- **别名路径**：技能路径目录本身是软链接时，内容属于链接另一端；该条目不参与安装/清理/同步，路径侧只读，来源侧跳过并警告。
- **发现规则**：递归查找来源根目录下名为 `SKILL.md` 的文件，目录名为技能名，相对来源根路径为 `relative_path`，frontmatter `description` 可选；结果按 `relative_path` 排序。include patterns：name/path 维度内 OR、两维度同时存在时 AND、某维度空不限制；pattern 支持 `*`（任意长度）与 `?`（单字符）；pattern 只 trim 与去空串（`,` 分隔编辑）。
- **安装/链接分类与展示**：
  - `linked` 已装（受管且存在/匹配）；
  - `excluded` 已排除（已装但当前 include patterns 排除；在路径侧显示已排除，未重新勾选则应用时移除）；
  - `sourceMissing` 源已缺失（链接还在、技能已不在来源扫描结果里；**待清理项**）；
  - `unmanaged` 非受管链接（解析后不在任何已配置来源根目录下的目录链接；可按条移除）；
  - 外部技能（external skill）：技能路径**直接子目录**中自身含 `SKILL.md` 且不是 Reins 写入的目录链接的真实目录（不递归识别；可强确认删除）；分类目录（无自身 `SKILL.md`）与普通文件只读；
  - 链接若同时落在多个来源根目录下，展示归属为来源列表顺序中**最靠前**的来源（业务域 `matchedSourceIds` 判归属，展示 `primarySourceId`）；对应技能优先按 `sourceRelatives` 相对路径匹配，无 relatives 时回退技能名匹配（`linkCorrespondsToSkill`）。
- **已关联路径**：至少有一条链接解析后落在该来源根目录下的技能路径（含 `excluded`/`sourceMissing` 待清理项）。
- **分发计划**：预演与执行同一份域内计算；路径侧期望集合 = 各来源用户勾选的相对路径集合；来源侧期望集合 = 来源扫描 matched 集合。计划校验同名竞争：同一路径上两个单元竞争同一技能名（大小写不敏感，含同来源不同相对路径同名）或同来源重复提交 → 整份计划拒绝并列出原因，一个链接都不落盘。执行阶段只扫本地目录，不 fetch/clone；无状态、不保存计划句柄、不界面回填快照。回执按单元（路径 × 来源）一次返回：`applied` / `skipped` / `failed`，带原因、冲突明细、落盘条目；失败单元不中断其余单元；界面成功由区块/行状态与内容刷新表达，失败/跳过汇总到应用内错误通知（常驻手动关闭），不在列表行/弹窗内预留结果位。
- **git cache**：位于 `<config_dir>/reins/git/<owner>/<repo>/`，同一 repo 的 source/ref 共享工作树。拉取统一为浅克隆：`git clone --depth 1 [--branch <ref>]` 到缓存父目录下的临时目录，成功后写入每来源刷新记录 `<cache>/.git/reins-last-fetch`（内容保存 ref，mtime 为来源上次拉取时间），再以备份目录换位方式替换旧缓存并删除备份；失败清理临时目录并保留旧缓存。全局上次拉取时间保存在 `<config_dir>/reins/git/reins-last-fetch`（内容 `skills`，mtime 即时间）。只在进入 Skills 顶层页时按全局 12 小时时间检查触发一次全局拉取，以及来源子页页头的「全部拉取」和来源行的「更新」；其他使用路径（路径侧「管理技能」、来源侧「管理关联」预演/执行、来源编辑预览）只读本地缓存，不检查新鲜度、不 fetch/clone、不提供取消。**执行**不触发拉取（只扫本地缓存/根目录），来源本地内容不可读时执行/预演整份报错（不当作空来源）。详见 §2.6 与 [2026-12-29 决策](../decisions/2026-12-29-skills-source-global-fetch.md)。

## 2. Skills 顶层页主视图

Skills 是模式栏顶层页（`skills-page`），包含**首页（技能路径表）**与**技能来源子页（本地 / Git 两个分类）**两个视图，同一页面内切换。首页单一页头左侧标题「Skills」+ 说明，右侧页头动作区 `skills-panel-actions` 含「同步已存在路径」（`skills-sync-detected`，扫描磁盘上存在的全局技能目录并自动补登记）与「管理来源」（`skills-open-sources`）；首页展示区 `skills-panel-body` 只放技能路径表（`skills-paths-table`），表头动作区 `skills-paths-actions` 放新增技能路径与刷新 `skills-refresh`。「管理来源」进入技能来源子页（`skills-sources-page`，根仍在 `skills-page` 内），页头改用统一 `PageHeaderWithBack`（左侧仅图标返回按钮 `skills-sources-back`，可访问名称/Tooltip「返回 Skills」+ 标题「技能来源」；右侧不放拉取动作）；子页顶部一行含分类 Tab（Git 来源在前、本地来源在后，`skills-source-tabs` / `skills-source-tab-git` / `skills-source-tab-local`，默认 Git）与动作区 `skills-sources-actions`（来源搜索、新增来源、刷新），展示区 `skills-sources-panel-body` 按当前分类只放对应表：本地表（`skills-local-sources-table`）或 Git 表（`skills-sources-table`）；Git 分类表头行（`skills-git-sources-header` / `skills-git-sources-actions`）按上次拉取时间、全部拉取、导出的顺序排布（`skills-sources-last-fetched`、`skills-sync-sources`、`skills-export-json`），本地分类不出现这些控件。子页开关保存在 `workspaceVM`：进入/返回不重新读取工作区状态；刷新停留在当前子页并重置面板局部状态；切换顶层模式再进入回首页。拉取忙碌态与来源错误状态同样保存在本页 `workspaceVM`，随顶层页退出清空。不再有 skills/mcp tab，也不再有页头下方的第二道动作栏。

### 2.1 页头动作区

- 首页：页头放 `同步已存在路径`（次按钮，`skills-sync-detected`，runningAction 禁用）与 `管理来源`（次按钮，`skills-open-sources`，进入技能来源子页）；「管理来源」外层按拉取/错误状态显示活动边框（拉取中 `skills-open-sources-border-marquee` 四边彩虹渐变虚线跑马灯，有错误且未在拉取时 `skills-open-sources-border-warning` 警告色实线；正常无边框装饰）。点击同步进入整页 pageLock 并后台 reload，成功由刷新后的路径表表达，无成功提示；失败发应用内错误通知 `skills-sync-detected-error`（常驻手动关闭，fallback `同步已存在技能路径失败。`）。技能路径表头动作区（`skills-paths-actions`）放 `新增技能路径`（主按钮，打开创建技能路径弹窗，runningAction 禁用）与 `刷新`（`skills-refresh`）。
- 技能来源子页：顶部一行左侧是 Git 来源/本地来源两个分类 Tab（Git 在前、默认 Git，切换见 §2.2），右侧 `skills-sources-actions`：按来源搜索输入框（`placeholder="按来源搜索..."`，200ms 防抖；按 `label`/`description` 大小写不敏感过滤；搜索词在面板局部状态，刷新重置）、「新增来源」主按钮、刷新。Git 分类表头行（动作区右对齐）依次为时间文本 `skills-sources-last-fetched`（`上次拉取：<formatTimestamp（全局）>`，无/0 显示「上次拉取：尚未拉取」），随后是全局次按钮「全部拉取」（`skills-sync-sources`，Busy「拉取中...」并保留宽度，disabled=整页 runningAction/任意来源拉取中/无 git 来源；点击 `SyncSkillSources(force=true)`）与「导出」次按钮（`skills-export-json`，文案「导出」，disabled 当 runningAction 或无可见 git 来源；导出范围是当前搜索过滤后可见的 git 来源）。全局拉取中不禁用搜索/新增来源/导出/刷新与管理关联，只禁用 Git 来源的编辑/删除与更新；单来源更新中只禁用该来源自身，其他 Git 来源可正常编辑/删除/更新；本地来源始终不受 Git 拉取影响，可正常编辑、保存与删除。
- 展示区顶部：整页读取错误条（LoadError，retrying=runningAction，重试 `retryWorkspaceState`）、文档级问题提示条（YAML 读不出来时 hint 提示直接改文件；不显示卡片表面）；不额外放「正在检查状态...」等面板级 loading 提示，加载态由按钮 Busy/弹窗按钮自身忙态与内容占位表达。

### 2.2 两张全宽表格式列表

首页与来源子页按分类各自只有一个独立滚动区（`skills-paths-scroll` / `skills-local-sources-scroll` / `skills-sources-scroll`），表头固定在滚动区上方，页内为单张全宽无卡片表格：共享 `GridTracks` 列模板、单行表头、行间 hairline、整行 hover/active 高亮与点击编辑。技能路径问题条目作为同表紧凑错误行排在数据行前；解析不了的来源按不存在处理，不在来源分类显示；空态分别在表内显示「当前没有技能路径。从预设（按工具预填）或自定义任意目录开始。」/「当前没有匹配的本地来源。」/「当前没有匹配的 Git 来源。」。

- **技能路径表**（`skills-paths-table`，标题 `skills-paths-header`「技能路径 · N 项」，N=全部配置技能路径数，不受来源搜索影响）：列 `名称 | 已装 | 外部 / 待清理 | 技能目录 | 操作`；计数读取失败在表头行显示「计数读取失败」提示（title 为错误详情，不阻塞列表）；先放 `skillPathProblems` 错误行，再按配置顺序放技能路径行。绑定了工具的路径在名称文字后紧跟对应工具图标（`skill-path-agent-icon-<id>`，`<id>` 为存储键），未绑定条目保持纯文本。
- **本地来源表**（`skills-local-sources-table`，标题 `skills-local-sources-table-header`，列 `来源 | 匹配规则 | 操作`）与 **Git 来源表**（`skills-sources-table`，标题 `skills-sources-table-header`，列 `来源 | 分支 / 上次拉取 | 匹配规则 | 操作`）：按当前分类只渲染一张（默认 Git 分类，本地来源在第二个 Tab），各自按业务域创建顺序放该分类来源行；分类内无匹配显示各自空态。

### 2.3 技能来源行

- 行结构（`source-card-N` 为表格行 TestID）：整行可点击（标题按钮 `source-card-edit-N`，`aria-label="编辑来源：<标题>"`，disabled=runningAction；Git 来源在全局拉取或该来源自身更新中同样禁用且整行点击被拦截，其他 Git 来源与本地来源不受影响）打开来源编辑弹窗；动作按钮「管理关联」独立不触发编辑，拉取中不禁用；长标题单行尾省略 + 完整 Tooltip，label/路径单行尾省略 + Tooltip；标题按钮无水平内边距，标题与第二行机器值左对齐。
- 列显示：
  - 来源：标题 = `description` 非空 trim 则取描述，否则取 git repo / local label；描述存在时第二行显示机器值副标题（git 为 repo，local 为路径；git 去掉域下发的 label 里重复的 ` · 分支` 后缀，因为分支在「分支 / 上次拉取」列展示）。
  - 分支 / 上次拉取：git 来源分两行显示 `分支：<ref ?? "main">` 与 `上次拉取：<formatTimestamp(lastFetchedAt)>`（`lastFetchedAt` 空/0 显示「尚未拉取」），每行单行截断 + Tooltip；local 显示「本地来源」。
  - 匹配规则：纯文字展示，名称匹配与路径匹配写在同一段文本里（`名称：<patterns 逗号分隔>` 与 `路径：<patterns 逗号分隔>`，超宽自然换行，不再用 chips）；都没有显示「匹配全部」。
  - 操作（右对齐，顺序：更新、管理关联）：
    - git 来源「更新」（`source-force-update-N`，小号次按钮，`aria-label="更新：<标题>"`，busy 时只显示转圈（隐藏「更新」文字、不显示忙碌文案、不额外预留宽度），disabled=runningAction 或全局拉取中或该来源自身正在更新（其他 Git 来源仍可同时发起更新，业务域按仓库缓存锁串行）；点击只调用 `RefreshGitSkillSource(source.id)`，不改全局上次拉取时间）；失败后按钮切警告色（警告色文字 + 警告色实线边框 `source-force-update-border-N-warning`）并用 Tooltip 显示错误原因（`source-force-update-error-N`）；重试成功清除该来源警告态；local 来源没有该按钮。
    - 「管理关联」（`aria-label="管理关联：<标题>"`）：loading 或 `associatedPathCount === 0` 时禁用；为 0 且非 loading 时 tooltip 说明「这个来源还没有已关联路径。先到技能路径的『管理技能』里把这个来源的技能装进路径。」；`associatedPathCount` 为 null（计数读取失败/未知）**不据此禁用**；拉取中仍可打开。

### 2.4 技能路径行

- 行结构（`skill-path-card-N` 为表格行 TestID）：整行或其标题按钮（`skill-path-card-edit-N`，`aria-label` 语义：编辑技能路径名称；正常路径且 overview 存在时附带「已装 N 个技能」提示）打开创建/编辑弹窗；runningAction 时不可点/标题按钮禁用；动作按钮「管理技能」（别名路径显示「查看技能」），`disabled=runningAction`，不触发编辑。
- 列显示：
  - 名称：路径名，单行尾省略 + Tooltip。
  - 已装 / 外部 / 待清理：已装为独立列，外部与待清理合并为「外部 / 待清理」一列并以 `<外部数>/<待清理数>`（如 `0/0`、`2/1`）展示，两数各自带 Tooltip 与可访问说明（`skill-path-external-pending-<name>`）；正常路径且 overview 存在时，已装数为 `Success` 绿色等宽 Semibold tabular 数字（Tooltip「已装 N 个技能：这个路径里由 Reins 写入的链接」，可访问名称保留「已装 N 个技能」）；外部数大于 0 为 `Danger` 红色、为 0 弱化为 `Muted`，待清理数大于 0 为 `Warn`、为 0 弱化为 `Muted`；斜杠为弱化分隔符；overview 缺失或别名路径时整列显示弱化 `—`。
  - 技能目录：`path.dir` 等宽文本，最多换行 2 行 + 尾省略 + Tooltip，按 inspection `dirState` 着色（见 §3）并有 `dirStateDetail` tooltip（未读到 inspection 时 muted，detail 兜底「正在读取目录状态。」）；别名路径在目录下方显示落点 `place`（`dirLink.linkTarget`）与归属说明（归属于技能路径 `linkedPathId` 若有；在管理弹窗里只读提示）。
- 路径摘要：随 `GetWorkspaceState` 同一次扫描返回（决策记录 [2026-12-25-workspace-state-single-scan](../decisions/2026-12-25-workspace-state-single-scan.md)）；摘要扫描失败只显示「计数读取失败」（tooltip 带原因）不挡面板，写操作后的后台重读与页头「刷新」天然带出最新摘要。overview 按 path ID（存储键）配对（行展示名取 `path.Name`）；别名路径 `dirLinkTarget` 有值时计数不显示，动作变「查看技能」。
- 路径行与来源行共用「整行点击编辑、hover/active 高亮整行、删除在编辑弹窗、标题是无障碍按钮（仅保留焦点环与禁用态，不叠加自身 hover/active 底色，避免整行高亮内二次高亮）、动作按钮不触发编辑」约定（见 shared-ui / 2026-12-26 决策）。

### 2.5 技能路径目录七态（业务域判定，UI 映射）

`dirState`：`ready`（存在可访问，muted/正常）、`missing`（尚未创建，warning）、`alias`（目录是软链接，info）、`brokenLink`（软链目标不存在，danger）、`notDirectory`（不是目录，danger）、`inaccessible`（无法访问，danger）、`unreadable`（存在但读不了内容，danger）；未知/零值 muted。`dirStateDetail` 由域入口给出可读说明，tooltip 展示；只读探测，不创建/修复目录。别名路径的 `dirLink` 提供 `linkTarget`（展示 location）与可选 `linkedPathId`。

### 2.6 Skills 来源拉取策略（全局自动/手动与单来源更新）

- **进入页面自动检查**：仅 Skills 顶层页（构造参数 `autoSyncSkills=true`）在首次前台加载 workspace state 成功后检查一次；配置无 git 来源则跳过；全局 `skillSourcesLastFetchedAt` 为 nil、距 `cx.Now()` ≥12 小时或时钟回退时后台调用 `SyncSkillSources(force=false)`。同页会话只检查一次；进入 MCP 顶层页不触发；全局时间仍新鲜时进入/重进不再拉取。
- **全局拉取**：`SyncSkillSources(force)` 在 `WorkspaceService.skillSyncMu` 内串行执行（同锁覆盖 `DiscoverGitSkills(refresh=true)`、`ImportBatchGitSkills`、涉及 git 来源的 `DeleteSkillSource(s)` / `UpdateSkillSource`，避免浅克隆换位与缓存清理/导入并发踩踏；本地来源的更新/删除不参与该锁）；单来源 `RefreshGitSkillSource` 不占该全局锁，浅克隆替换与缓存删除按仓库缓存目录分别加锁（同一仓库串行、不同来源互不阻塞）；`force=false` 锁内重新检查 12 小时是否到期。对所有 git 来源按配置顺序逐个浅克隆（临时目录 → `--depth 1 [--branch ref]` clone → 写来源标记 → 备份换位替换缓存）；单个失败继续其余来源，失败来源保留旧缓存；无论部分或全部失败都写全局标记刷新 `skillSourcesLastFetchedAt`；无 git 来源返回 `refreshed=false` 且不写标记。`refreshed=true` 的调用结果返回 `{refreshed, fetchedAt, failed:[{sourceId,error}]}`。
- **手动入口**：Git 分类表头「全部拉取」调用 `SyncSkillSources(force=true)`（不受 12 小时限制）；来源行「更新」调用 `RefreshGitSkillSource(sourceId)`（只更新该来源、只写该来源缓存标记，不写全局标记，不锁定其他来源）。
- **完成反馈**：全局拉取返回 `refreshed=true` 后写回本地全局时间并后台重读 workspace state；全部成功发通知 `skills-sources-sync`（成功通知 3 秒，文案「Skills 源更新完成：成功更新 N 个来源。」）；存在失败来源时常驻警告通知同 ID（「Skills 源更新完成：成功 S 个，失败 F 个。」+ 每行 `<来源标题>：<error>`，成功数按启动时的来源数快照计算）；命令级错误常驻错误通知 `skills-sources-sync-error`，下一次非错误返回（含 `refreshed=false`）清掉旧命令级错误。单来源更新成功发普通通知 `skills-source-refresh`（3 秒，来源「X」已更新），失败发常驻警告通知同 ID（来源「X」更新失败：<error>）。
- **失败状态作用域**：全局命令错误、`failed` 中每来源错误与单来源失败错误挂在 `workspaceVM` 的 `skillSourcesError` / `skillSourceErrors`：首页 ↔ 来源子页切换保留；离开 Skills 顶层页（切到 MCP/其他模式或重进重建页面）全部清空；重读 workspace state 时清掉已不存在来源的旧错误。再次全局拉取以新结果整体替换每来源错误；单来源重试成功清除该来源错误；单来源更新不影响全局失败的其它来源（只要仍有任一只来源错误，首页「管理来源」仍显示警告边框）。
- **忙碌与禁用范围**：全局拉取中 `skillSourcesSyncing=true`（锁定全部 Git 来源）；单来源更新中该 sourceId 在 `skillSourceSyncing`（只锁定该来源自身）。全局拉取中禁用 Git 来源编辑/删除与所有更新按钮；单来源更新中只禁用该来源的编辑、删除确认与更新按钮，其他 Git 来源的编辑/删除/更新不受影响；本地来源始终不受影响，编辑弹窗字段、保存与删除确认仍可用；`管理关联`及其弹窗「开始更新」、新增来源、导出、页面刷新、搜索不被锁。完成（成功或失败）后立即恢复。
- **首页外框**：首页「管理来源」按钮外层包活动边框层（`wrapWithActivityBorder`，不改变按钮布局盒与按压目标，Canvas `PointerEventsNone` + `ElementsHidden` 装饰）：`skillSourcesBusy` 为真时画四边连续圆角彩虹线条（`marqueeRainbow` 固定装饰色，按周长分段绘制、相邻段 0.5pt 重叠 + 圆头线帽避免断线，颜色相位沿周长匀速滚动），边框处于拉取中时由 `RequestAnimationFrame` 每帧推进相位（跟随显示刷新率，120Hz 屏幕即 120fps；reduced motion 时静态彩虹边框）；否则若 `hasSkillSourceErrors`（全局错误或任一来源错误）画警告色实线；否则不渲染边框。拉取中优先于警告态。
- **只读范围**：`GetSyncSkillOptions`（管理技能候选）、`PreviewSourceAssociatedUpdate`/`PreviewSourceAssociatedRemoval`/`UpdateSourceAssociated`（管理关联）与来源编辑预览（`DiscoverGitSkills(..., refresh=false)`）只读本地缓存，绝不检查新鲜度、fetch/clone 或取消。新增来源扫描（`DiscoverGitSkills(..., refresh=true)`）与批量导入（`ImportBatchGitSkills`）各拉取一次生成缓存，保证导入后缓存存在。

## 3. 配置问题条目（Skills 列）

见 [workspace.md](workspace.md) §4；本域涉及 `skillPath`（Skills 首页）；`skillSource` 问题按不存在处理，不在来源分类显示、不提供问题行删除入口：

- 问题条目作为同表紧凑错误行排在所属表最前；带名字的显示 id，删除按钮走对应类型现有删除确认；无名字只显示原因；`$zero` 文档问题在页面顶部以错误提示条显示并带 hint（不成卡）。
- 技能来源问题条目：按不存在处理，不在任何分类显示，不提供问题行删除入口（文档级 `$zero` 问题提示条保留）。
- 技能路径问题条目删除：按 `pathId=name` 打开技能路径删除确认（只删登记；解析不了的路径也按该路径的普通删除确认，只提醒不卸载 skills，无清理预演）。

## 4. 新增来源（SkillImportDialog 导入弹窗）

标题「导入 skills」，eyebrow 无或语义一致；关闭按钮 disabled=loading；操作区只有「导入」按钮（disabled=loading 或 `!canConfirm`；loading 时文案可保持/表达忙碌）。

### 4.1 来源形态三态（choice chips：Git 仓库 / 本地目录 / 批量 Git）

- 弹窗打开保留上次 `sourceKind`（默认 `git`）；关闭后保留上次选择的 kind（重置其它状态）；`ref` 默认 `main`（local 时为空；切到批量不读该字段）。来源形态选项为 choice chips（`skill-import-kind-git/local/batch`，`RoleButton` + `Pressed`）：选中项 Accent tint 底 + Accent 边框/文字 + 实心点，未选中项 Surface 底 + Line 边框 + 空心点；切换不清自定义字段，只切换对应表单区。
- **Git 仓库**：
  - 字段：描述（可选，placeholder 说明一句话用途会显示在列表标题）；Git 仓库（placeholder 示例；必填校验不在界面阻断，由扫描时检查，缺地址错误「缺少 git 仓库地址。」落到预览错误区）；分支 `ref`（默认 `main`，提交发现时 `ref.trim() || undefined`）；
  - 动作：「扫描来源」次按钮（loading 或 previewLoading 时禁用，Busy +「扫描中...」）；点击清空预览并显示 previewLoading，调用 `discoverGitSkills(repo, ref, refresh=true)`（浅克隆拉取一次保证缓存存在）；有 patterns 时再调 `filterDiscoveredSkills`；错误文案默认「发现 git skills 失败。」落到预览区错误（`previewError`，原位 LoadError/表单错误）；动作旁显示 discovery 摘要（`将导入 N 个 skills · 匹配 X 项 · 排除 Y 项`；includeCount = name+path patterns 数量，excludedCount = excludedSkills 数）；
  - 匹配名称/匹配路径输入框（逗号分隔，placeholder 示例 `agent-*,draft-*` / `python/*,docs/*`）；当已有 discovery 时，编辑 patterns 触发 300ms 防抖重筛（见 §4.3），扫描中 previewLoading 立即置真；无 discovery 时只保存文本不请求。
- **本地目录**：
  - 描述字段同上；导入目录只读输入框 + 「选择目录」按钮（`selectLocalSkillSourceDirectory(currentRootPath)`；取消选择返回 null 不改变状态；选后用返回的 `workspaceDir` 填 rootPath，清预览并立即 `discoverLocalSkills`；选择失败走应用内错误通知 `skill-import-pick-local-error`（fallback「选择本地目录失败。」），不写 previewError；后续 discover 失败仍落 previewError（fallback「发现本地 skills 失败。」）；按钮 Busy「读取中...」，预览 loading 时由预览区显示「正在读取来源...」）；
  - 同样带匹配名称/匹配路径与 SkillDiscoveryPreview（本地无「扫描来源」按钮，读取由选目录/重试触发）。
- **批量 Git**：
  - JSON 内容多行编辑框（placeholder 示例 JSON 数组：`repo`、`ref`、`description`、`include_name_patterns`、`include_path_patterns`）；「选择 JSON 文件」次按钮：调用 `selectSkillBatchImportFile`（域入口读文件返回 path/content），成功后 path 记入 `batchFilePath`（界面显示文件名 basename，title 完整路径）并回填内容；选择失败走应用内错误通知 `skill-import-pick-batch-error`（fallback「选择批量导入文件失败。」），不写 previewError；手动编辑不改通知；
  - 不显示 SkillDiscoveryPreview；提交成功后关闭弹窗、页面来源列表刷新表达结果；部分来源失败汇总到应用内错误通知 `skill-import-error`（常驻手动关闭），不保留导入结果列表。业务域 `ImportBatchGitSkills` 对每个来源浅克隆一次并扫描，使缓存始终存在。
- **描述**字段只对 Git/本地生效，批量 JSON 中每个来源自带 description。

### 4.2 可提交条件与提交行为

- 批量 Git：`batchJsonText.trim().length > 0` 才可提交；提交 `importBatchGitSkills(batchJsonText)`（整页 pageLock + loading，成功后关闭弹窗并后台 reload 整页 workspace 状态；有失败项时汇总 repo：error 发应用内错误通知 `skill-import-error` 常驻手动关闭；命令级失败同样通知 `skill-import-error` 并保留表单可重试）。
- Git/本地：`preview.discovery.skills` 非空才可提交；提交 `importDiscoveredSkills(discoveryId, description.trim(), namePatterns, pathPatterns)`；本地来源 rootPath 为空时本地抛错「缺少本地来源目录。」落到 previewError；成功后台 reload workspace 并关闭弹窗（保留 sourceKind）；失败发应用内错误通知 `skill-import-error`（常驻手动关闭）且弹窗保持可重试。
- 导入动作占整页 `runningAction`（弹窗 busy = runningAction || dialog.loading）；只读动作（扫描、选文件、选目录）不占整页锁定，只锁弹窗/预览 loading（`importDialogBusy` 语义）。

### 4.3 预览管线与防抖重筛（useSkillPreview）

- `includeNamePatternsText` / `includePathPatternsText` 由 `parseCommaSeparatedList`（按逗号分割、trim、去空）得到数组；提交/过滤均用该解析。
- 预览请求令牌（RequestGuard）保证仅最新请求生效；每次开始清旧 previewError 并设 loading（`clearPreview` 置 discovery=null、error=null、loading=true；编辑 patterns 时 loading=Boolean(discovery)）；结果落地还要求响应携带的 include patterns 与当前输入文本解析数组相同，否则丢弃（输入变化后的旧响应不回填）。
- 防抖：当弹窗 open 且有 `discoveryId`，名字/路径文本变化时：若当前已加载 discovery 的 patterns 与输入解析数组完全一致则不请求并清 loading；否则 300ms 后调用 `filterDiscoveredSkills(discoveryId, namePatterns, pathPatterns)`；期间 loading 真，失败写 previewError（默认「刷新预览失败。」）但保留上一次成功 discovery（不清空列表）；过期/作废丢弃；关闭/卸载清理 timer/令牌。
- 空/错误/加载展示：SkillDiscoveryPreview 错误优先于空态；加载或无结果显示 emptyText（导入弹窗：「正在读取来源...」/「先配置导入来源。」；来源编辑弹窗：「正在读取来源...」/「先刷新预览。」）；有结果时两列：**将导入**（count、行 name/relativePath/description tooltip；空态「没有匹配 include 条件的 skills。」）与**被排除的列表**（count、行同上；空态「暂无被排除的 skills。」）。列有 aria-label（将导入的列表 / 被排除的列表）语义。
- 摘要文案语义：「将导入 N 个 skills」+（有 patterns 时）` · 匹配 X 项` +（有 excluded 时）` · 排除 Y 项`。

### 4.4 批量导入结果（应用内通知）

- 不保留弹窗内导入结果列表；提交后关闭弹窗，成功来源由刷新后的来源列表表达；失败项（`entry.Error` 非空）以每条 `repo：error` 汇总为应用内错误通知 `skill-import-error`，常驻手动关闭。成功数量/skillNames 等仅由刷新后的列表展示，不再重复回执。

## 5. 编辑/删除来源

### 5.1 来源编辑弹窗（SkillSourceEditDialog）

- 打开 `编辑导入来源`：标题 `编辑导入来源: <label>`；eyebrow Source 语义；关闭 disabled=loading；底部操作区左「删除来源」危险按钮（disabled=loading），右主按钮「保存」/loading 时「保存中...」。
- 字段：
  - 描述（可编辑，提交 trim，空串按清空/null）；
  - Git 来源：`Git 仓库` 只读显示 repo；`分支` 可编辑 ref（提交 trim 后总是显式回写，空串表示清空分支覆盖、域入口落盘为 null，后续拉取/发现走仓库默认分支）；本地来源：`来源目录` 只读显示 rootPath 且不传 ref；
  - 匹配名称/匹配路径（逗号分隔文本，提交 parseCommaSeparatedList）；
  - 「刷新预览」次按钮（loading 或 previewLoading 禁用，Busy +「刷新中...」）与摘要；打开弹窗时自动请求一次预览（`discoverAndFilterSkills` → `discoverGitSkills(repo, ref, refresh=false)`，只读现有缓存，不拉取；缓存不存在时预览区原位显示读取错误，不自动 clone）立即显示当前过滤结果（含 excluded 列表），预览加载/错误由预览区原位表达；防抖重筛规则同 §4.3；关闭弹窗/取消作废在途预览请求。
- 错误：预览错误显示在弹窗表单错误区/预览区原位；保存失败发应用内错误通知 `source-edit-error`（常驻手动关闭），弹窗保持、loading 复位。
- 保存：调用 `updateSkillSource({sourceId, ref: sourceType==='git' ? ref.trim() : null, description: trim||null, includeNamePatterns, includePathPatterns})`（git 的 ref 即使清空也传空字符串指针，local 不传 ref）；域入口对 git ref trim：空串落盘为 null（清空分支覆盖），非空落盘为 trim 后字符串；不自动 clone/同步/撤回/修改现有链接；成功后后台 reload 并关闭弹窗；失败错误 `更新导入来源失败。`（或实际错误）。
- 删除入口：点击「删除来源」先关闭编辑弹窗，再打开来源删除确认（不直接从编辑提交删除）。

### 5.2 删除来源确认

确认弹窗 eyebrow Source 语义、标题 `删除来源: <label>`、危险确认按钮（loading 时「删除中...」/否则「确认删除」）、取消；loading 语义按 shared-ui，失败走应用内错误通知 `source-delete-error`（不预留错误槽位）。描述按情况：

- 来源是问题条目/不可解析（config 中没有同 id 可解析条目）：`这条来源解析不了，删除只移除登记：不会移除任何软链接，也不会删除来源目录里的任何内容。`
- `duplicate=true`（同 id/名字重复登记）：`这个名字下的来源登记不止一条：删除会把它们一并移除，并移除技能路径中指向该来源的软链接；不会删除来源目录里的原始 skills。`
- 可解析正常来源：`删除后会移除技能路径中指向该来源的软链接，但不会删除来源目录里的原始 skills。`

确认执行 `deleteSkillSource(id)`：业务域流程（保持不变）：配置锁内删 source 条目并原子写回；扫描所有技能路径删除解析后位于该来源根目录下的目录链接；git 来源仅当无其他 source 引用同一 repo 时删 cache 并尽力清理空父目录；不触碰 local 原目录、真实目录/文件、指向其他位置的链接、仍被其他 source 引用的共享 cache。失败（默认 `删除来源 ${label} 失败。`）弹窗保持可重试并走应用内错误通知 `source-delete-error`（常驻手动关闭，弹窗内不预留错误位）；成功关闭并后台 reload。备注：业务域另有批量删除 `DeleteSkillSources`（当前 UI 无调用入口、仅命令面/测试存在；重写不新增批量删除界面，矩阵标注「域入口命令保留/无 UI 入口」；不静默删除该能力）。

## 6. 导出批量导入 JSON

- 打开弹窗「导出批量导入 JSON」，eyebrow Source 语义；关闭；底部操作区「复制 JSON」主按钮（disabled 当 JSON 为空）；内容说明：导出全部远端来源；复制保存为 JSON 文件，或在「新增来源 → 批量 Git」中直接粘贴。
- JSON 生成（`buildSkillSourcesBatchJson`）：仅 git 来源（范围为面板当前可见过滤后的 git 来源）；每个条目 `{repo, ref}`（ref 取 `source.ref?.trim() || "main"`），`description` 非空 trim 才带 `description`，`include_name_patterns` / `include_path_patterns` 非空才带（键为 snake_case）；无 git 来源返回 null；`JSON.stringify(entries, null, 2)` 两空格缩进。
- 显示 `<pre>` JSON 文本（保留换行）；点击「复制 JSON」调用剪贴板写入：成功按钮文案短暂变「已复制」，失败变「复制失败」，1.5s 后恢复「复制 JSON」；不另设状态行；点击时 JSON 为空不执行；窗口关闭/卸载清理计时器；NSGo 使用 `cx.SetClipboard(text, core.ClipboardOptions{Sensitive:true})`（内容可能含私有 repo 描述/路径）并按 scope 清理计时；失败检测/反馈按 NSGo 剪贴板能力，至少保留「已复制/复制失败」按钮语义。
- 导出纯展示不调用域入口；关闭弹窗不改变数据。

## 7. 技能路径创建/编辑/删除

### 7.1 表单与校验

- 弹窗标题：创建「新增技能路径」/编辑「修改技能路径」；eyebrow 技能路径；确认按钮创建「添加」/编辑「保存」；编辑形态底部左「删除技能路径」危险按钮（disabled=loading），创建不显示；关闭 disabled=loading；字段错误原位显示，保存失败走应用内通知（不在弹窗顶部预留错误位）。
- 字段：名称（必填）、技能目录（必填）与「选择目录」次按钮（disabled=loading）；创建时通过下方「快捷填充」选定项目级工具后名称/目录只读，保存前下方字段禁用；编辑已绑定条目时整条只读、无快捷填充。
- 逐字段校验（`buildSkillPathErrors`）：`name` trim 空 → `请填写条目名。`；`dir` trim 空 → `请填写技能目录，或先选一个预设。`；提交时一次计算并展示全部字段错误，字段改动调用方按字段清错；输入框 aria-invalid/aria-describedby 与错误关联。
- 目录选择：`selectSkillPathDirectory(currentDir.trim() || undefined)`；取消返回 null 不改变状态；选中后填 `workspaceDir` 并清 dir 字段错误；失败走应用内错误通知 `skill-path-pick-dir-error`（默认 `选择技能目录失败。`），不在弹窗内预留错误位；只读/选择动作只锁弹窗（scoped loading）不占整页 runningAction。
- 提交：创建 `createSkillPath(name.trim(), dir.trim(), agent)`（`agent` 仅项目级工具绑定非空），失败默认 `添加技能路径失败。`；编辑 `updateSkillPath(currentID, name.trim(), dir.trim())`（绑定状态由业务域保留，绑定条目域入口拒绝修改），失败默认 `更新技能路径失败。`；提交占整页 pageLock 且弹窗 loading；成功后后台 reload workspace 并关闭弹窗、清表单/错误；保存失败写应用内通知（含「已存在」类重复错误用警告通知，其余用错误通知），弹窗保持可重试；字段必填校验仍原位显示。
- 打开创建时清空表单/错误并调用 `getSkillPathPresets()` 加载内置工具全局预设（不占整页；loading 显示「正在读取预设...」；失败走应用内错误通知 `skill-path-presets-error`（默认 `读取预设失败。`），不在弹窗内显示 LoadError/重试；成功后在下方工具区按工具回填全局预设；预设路径为域入口按当前 env 解析后的真实值，UI 不拼路径）。打开编辑时用 path 的 id/name/dir/agent 回填，不加载快捷填充、不显示工具区；打开编辑不改已保存内容，绑定工具的路径在编辑弹窗中全部字段只读、标题为「查看技能路径」、底部只有关闭与删除入口（不显示保存按钮）；未绑定条目正常可编辑。
- 关闭/取消清表单、预设、项目目录 composer 状态与错误；成功关闭同样重置。重名校验由业务域按同组唯一处理，保存失败（含重复）走应用内通知（重复为警告通知），弹窗保持可重试；字段必填校验仍原位显示（界面只做必填）。

### 7.2 快捷填充（创建技能路径/MCP 路径共用：顶部路径详情 + 下方所有工具）

- **位置与结构**：创建弹窗顶部是「路径详情」字段（名称、技能目录/配置文件、configPrefix、MCP 配置格式等）；下方「快捷填充」分组（`skill-path-tool-group` / `mcp-path-tool-group`）中**工具按钮在上、项目目录控制器在下**：工具按钮按 `AgentSpecs` 顺序列出（`skill-path-tool-<agentKey>` / `mcp-path-tool-<agentKey>`），项目目录控制器位于其下。编辑弹窗不显示该分组。
- **项目目录控制器**：项目目录输入框（placeholder「选择项目目录（留空表示全局）」）+「选择项目」按钮（`*-project-pick`）+ 已有内容时「清除」按钮（`*-project-clear`）；说明按模式切换（空：全局；已填：项目级）。根目录校验同 `isValidProjectRoot`（空/`/`/`~/`/盘符/UNC 合法，相对/`~`/`C:code` 报 `项目根目录需为绝对路径或以 ~/ 开头。`）；输入变化立即失效已加载项目预设但不清空输入；调 `getProjectPathPresets(root)` 在 blur/Enter、选择项目后触发；加载/选择失败走应用内错误通知（`*-project-error`/`*-project-pick-error`），不在 composer 内预留错误位；项目根目录不持久化、不建项目注册表。
- **全局模式（项目目录为空）**：点击工具回填该工具全局预设（技能：name/dir；MCP：name/configPath/configType/configPrefix），`agent` 保持为空、字段可编辑、不记录工具图标；再次点击其他工具覆盖；没有全局预设的工具置灰并 hover 提示。
- **项目级模式（项目目录已填）**：点击支持项目布局的工具回填项目级预设并绑定 `agent`（名称固定为项目目录文件夹名、字段只读；MCP 格式选项禁用）；再次点击其他工具或更换项目目录覆盖；不支持项目布局的工具置灰并 hover 提示（HermesAgent 技能/MCP、DeepSeek Harness MCP）。清除项目目录回到全局模式，按当前选中工具恢复其全局预设（无则解除绑定、字段恢复可编辑）。
- **双向互斥**：全局模式下选中不支持项目级的工具（HermesAgent 技能/MCP、DeepSeek Harness MCP）时，项目目录输入框与「选择项目」按钮禁用并 hover 提示原因（`*-project-blocked-tip`）；改选支持项目级的工具（或未选工具）后恢复可选。项目级模式下不支持项目级的工具同样置灰不可选。
- 切换操作一律覆盖当前表单值；保存时以最终表单（含 `agent`）为准。

### 7.3 删除技能路径

- 只删除 config.yaml 登记，**不卸载任何 skills**（受管链接/真实技能目录原样保留，链接对工具仍有效）；无清理预演接口/清单。
- 确认弹窗：eyebrow 技能路径，标题 `删除技能路径: <name>`，描述 `删除只移除这条技能路径，不会移除任何 skills：已写入的目录链接与目录里的内容都原样保留。想清掉某条链接，先在「管理技能」里单独移除。`，取消/「确认删除」（loading「删除中...」）；失败默认 `删除技能路径失败。` 发应用内错误通知 `skill-path-delete-error`（常驻手动关闭，弹窗保持可重试、不预留错误位）；成功关闭后台 reload。错误/loading/遮挡/焦点按 shared-ui。
- 编辑弹窗的删除按钮先关闭编辑再打开此确认。

### 7.4 同步已存在技能路径（自动识别全局目录）

- 入口仅 Skills 首页页头按钮「同步已存在路径」（`skills-sync-detected`）；启动/刷新/进入页面不自动扫描或改写 config.yaml，删除自动加入的路径后不会自动补回，需要时由用户再次点击按钮。
- 业务域 `SyncDetectedSkillPaths` 在配置锁内按 `AgentSpecs` 顺序检测每个工具的全局技能目录（`Root.ResolvePath` 解析 env 重定向；`os.Stat` 跟随符号链接且必须是目录）：解析失败、不存在或不是目录的跳过；只有磁盘上真实存在的目录才补齐。
- 去重与命名：新条目名取工具产品名 `spec.Label`（Codex / Claude Code / OpenCode / Grok Build / Pi / DeepSeek Harness / HermesAgent 等），目录写 `DisplayPath(resolved)`；已有条目名与产品名或内置键同名（忽略大小写）跳过；已有条目（任意名字）解析/规范化后的目录与候选相同也跳过；已有条目一律保留不覆盖/不删除。
- 单次扫描后一次性 `Commit` 写回；无新增不写盘。返回 `{added, updatedPaths}`（`added` 为按清单顺序的新增条目名；`updatedPaths` 为 config.yaml，空新增时为空数组）。写盘失败整份不生效，UI 发应用内错误通知 `skills-sync-detected-error`（常驻手动关闭，fallback `同步已存在技能路径失败。`）；成功由后台 reload 后的路径表表达。操作幂等：再次点击不会重复添加。

## 8. 路径侧：管理技能（SkillPathManageDialog）

标题 `管理技能: <pathName>`（别名路径也可标题仍同）；eyebrow 技能路径；关闭 disabled=busy；底部 actions 区域：未应用改动提示（`N 个来源有未应用改动`）常驻在动作区左侧 + 主按钮「应用更改」（busy/readOnly/无 dirty 时禁用；applying 时「应用中...」）；不预留错误/结果槽位，操作错误与警告走应用内通知。

### 8.1 内容读取与顶栏

- 打开/切 pathName 时清空旧状态并加载 `getSkillPathContent(pathName)`（latest-wins，失败默认 `读取技能路径内容失败。`，清空 content/sections；加载中且无 content 显示「正在读取技能路径内容...」；错误态显示错误（带重试语义，可按现有重试/关闭重开））；关闭时作废请求清状态/错误/确认弹窗。
- 内容有 `dirLinkTarget` 即别名路径：readOnly=true；顶部只读提示「该技能路径的目录是软链接，内容由链接另一端负责（归属于技能路径 <linkedPathId 若存在>）。这里只读展示，请到所有者路径管理。」；禁止所有写操作（加载来源技能、勾选/应用、移除按钮均不显示或禁用；业务域也拒绝）；仍可展开查看已装技能名称/状态/路径。
- 顶栏工具行（`skill-manage-toolbar`）合并为一行：左侧为非别名提示 + InfoTip（语义：勾选即期望状态；取消已装技能会在应用时移除；未勾选的新技能不会安装；每个来源独立收敛，失败不影响其他来源；单路径移除不是永久排除，来源侧「更新关联」仍可能按来源规则重新添加）或别名只读提示；右侧在有来源区块时显示搜索框（placeholder「搜索技能名、路径或描述」，与提示同排，不另起一行；无来源区块时不占位）。
- 搜索匹配技能 name/relativePath/description，以及待清理/非受管链接与外部技能的名称、路径、描述（trim、小写包含）；搜索词非空时自动展开并加载未加载来源（只读别名路径不加载，仅按现有链接/外部技能过滤），已加载来源自动展开含命中技能的区块；清空恢复全部。

### 8.2 来源区块

- 来源列表为无独立卡片表面的固定列列表：最上方有 `skill-manage-sources-header`（来源 / 关联状态），下方每个已登记来源一行（顺序按来源列表），行间 hairline 分隔；折叠态统一固定高度 56pt，行内容固定两行且单行尾省略 + Tooltip；整行左侧展开 chevron + 来源信息可点击（aria-expanded），`skill-manage-section-status-<id>` 固定 116pt 槽位保证跨行状态严格对齐；行内不再放置加载/刷新按钮（展开即自动加载）。状态点/状态 pill 语义保持：读取来源失败 danger、有未应用改动 warning；应用/跳过失败不进入行状态或行内文本，改为汇总应用内错误通知 `skill-manage-apply-error`；正常态的「已关联 N 项 / 未关联」不占彩色 pill，用弱化状态点（实心=已关联、空心=未关联）+ `Muted` caption 文本表达，把彩色强调留给错误与未应用改动；tooltip 说明对应语义：`读取来源失败：…` / `已关联 N 项；有未应用改动。` / `已关联 N 项；展开后可管理该来源在这个路径里的技能。` / `未关联；这个路径还没有安装该来源的技能，展开后可选择。`；状态文案 `已关联 N 项` / `未关联`。
- 来源行固定两行排版：第一行标题（description 优先，否则 git 为 repo、本地为路径，统一 `TypeLabel`/`TypeCode` 单行尾省略 + Tooltip）；第二行机器标识与分支：有 description 时显示 label（git 为 repo · 分支、本地为路径），无 description 的 git 来源显示 `分支：<ref>`、本地来源显示「本地来源」，避免标题内重复分支；两行始终存在以保证行高一致。
- 无独立操作按钮：展开未加载来源即自动加载，已加载来源展开直接展示技能列表；读取失败时在来源 body 错误行内提供「重试」（`skill-manage-retry-<id>`，busy 时禁用），其余刷新需关闭重开弹窗。busy 规则保持（busy 含 loading/applying/removing/removalConfirm/conflictDialog/runningAction/sectionLoading）；无取消拉取按钮。
- 展开即读取（只读本地缓存，不触发 git 拉取）：未加载来源展开触发 `getSyncSkillOptions(sourceId)`（读取该来源缓存/根目录全部技能，带 matched 标记、description 等；域只读本地缓存，不检查新鲜度、不 fetch/clone）；同一时刻最多一个来源加载：`loadingSourceId` 单槽；其他被展开的来源显示「前面的来源读取完成后会自动读取」，当前加载结束后自动接续 `nextSectionToLoad`（展开、未加载、未加载中、无错误的最前者；读取失败不自动重试，留给用户点重试）；加载中的区块保持展开（收起会让队列丢失当前展示），`toggleSection` 加载中忽略；收起已展开区块可以。
- 对齐：来源展开后的 body 内容（全选、技能行、未匹配/待清理列表）左缘与来源行标题文字左缘对齐（行内边距 8 + chevron 14 + gap 8 = 30pt，不贴行左缘或标题 chevron 左缘）；未匹配子区展开后子项与「未匹配 N 项」文字左缘对齐（18pt 缩进）。
- 搜索过滤覆盖全部条目：已加载技能按 name/relativePath/description 过滤；未加载时的已装链接列表、待清理区、非受管链接区、外部技能区按各自名称/路径/描述过滤，无命中显示「没有匹配的技能。」，过滤后无可见行的分组不渲染；搜索词非空自动展开并加载未加载来源走同一加载队列。
- 加载展示：`正在读取来源技能...`；已加载空技能显示「这个来源里没有发现技能。」；搜索无命中显示「没有匹配的技能。」。
- 加载完成后默认勾选（`initialCheckedForSource`）：只对 `matched` 技能；已装链接若 `sourceRelatives` 含当前 sourceId 则按相对路径集合判断，否则回退技能名匹配；已装且仍匹配 = 勾选；已装但被 patterns 排除（落 excluded，不在 matched 列表→未匹配组）默认不勾选；未装且匹配默认不勾选；`sourceMissing` 不在技能列表里，单列「待清理 N 项」。
- 区块内容：
  - 已匹配技能组：组头一行左侧是 SelectAllCheckbox「全选当前已匹配技能」（checked/indeterminate 仅基于当前 search 过滤后可见的匹配行；点击：全选则取消整组，否则补齐整组，不触碰组外），右侧是该组可见项数（caption/`Faint`），下方一条 hairline 分隔组头与行；每行 SkillOptionRow：第一行 checkbox（勾选按相对路径）+ 技能名（占满剩余宽度、单行尾省略 + Tooltip）+ 状态徽标（已装/未装/已排除/源已缺失/非受管等由对应链接状态映射：linked「已装」、excluded「已排除」、sourceMissing「源已缺失」、unmanaged「非受管链接」、无链接「未装」；状态徽标带 Tooltip 说明该状态与「取消勾选并应用会移除 / 勾选并应用才会装入」的下一步）；描述另起一整行并缩进到技能名左缘（勾选框 16 + 间距 8 = 24pt），最多 2 行尾省略 + 完整 Tooltip，不得作为同一行的弹性兄弟挤压勾选框/名称/徽标或撑出弹窗宽度；行本身不加水平内边距，勾选框必须与组头全选同列，状态徽标右缘与组头项数右缘同列；
  - 未匹配组（存在未匹配技能时）：与已匹配组**同款组头**（左侧三态全选「全选当前未匹配技能」、右侧可见项数、右端 chevron 折叠按钮），只是默认收起——收起时只显示组头、不渲染行；点击 chevron 展开/收起（aria-expanded，`skill-manage-unmatched-toggle-<sourceId>`，可访问名称「展开/收起未匹配 N 项」）。chevron 放右端是为了让两组的全选勾选框落在同一列。展开后行同 SkillOptionRow；未匹配组默认未勾选，用户可手动勾选保留已排除链接（“本次保留”）或主动选择未匹配技能；
  - 待清理区（存在 sourceMissing 链接时）：`待清理 N 项` 组头 + 一句说明「链接还在，但来源里已经没有这个技能。移除只删链接，来源目录不受影响。」，每行技能名 + 「源已缺失」危险徽标 / sourcePath /「移除」危险按钮（非只读时，busy 禁用），行结构与未加载链接、未受管链接、外部技能共用（名称+状态首行、路径/说明次行、动作固定右缘；长路径在行内省略，不把动作按钮顶出弹窗）。
- 勾选变化不清除已发出的应用错误/跳过通知（操作结果通知按手动关闭规则常驻）；关闭/切换路径重置页面状态。
- 脏/提交范围判定（`sectionNeedsApply`，唯一）：区块已加载且（勾选集合≠初始勾选集合 ∪ 有 sourceMissing 链接 ∪ 有未保留的 excluded 链接（不含用户重新勾选的未匹配行））；`dirtySections` 驱动「应用更改」可用性、数量提示、状态点/状态 pill。`isSectionDirty` 只比较勾选与初始。
- 内容刷新（loadContent 成功后 `syncSectionsFromContent`）：重建来源顺序；保留已有区块；已加载且**不 dirty** 的区块重算初始勾选与勾选集合为最新已装集合；dirty 区块保留用户当前勾选（后台刷新不能覆盖正在编辑的选择）；删除不再存在的来源区块。
- 来源归属展示：`linksForSource` 只把链接算给来源顺序中最靠前的匹配来源；`unmanagedLinks` 为不匹配任何来源的链接；`linkRelativePathsForSource` 优先 sourceRelatives（按 sourceId 过滤）否则按名称；`sourceMissingLinks` 只看本来源的 sourceMissing；`installedLinkForSkill` 用相同对应规则找行对应链接。

### 8.3 应用更改（路径侧）

- canApply = 非 busy、非别名、dirtySections 非空；点击先 `previewSkillPathChanges(buildSkillPathChangeInput(pathName, dirtySections))`：输入只含 dirty 来源，每个来源带它勾选的技能相对路径（按技能列表顺序；`relativePaths = section.skills.filter(checked).map(relativePath)`）。
- 预演错误（整份计划拒绝，如跨来源同名竞争/来源重复/来源不可读等）：发应用内错误通知 `skill-manage-apply-error`（常驻手动关闭）；不改任何盘面；applying 结束。预演返回 sources 中若有 conflicts：聚合为 `{sourceId, sourceLabel, conflict}`，打开冲突确认弹窗（`dialog pending = input`; `conflicts`），取消则全部不执行、关闭确认；确认则执行 `applySkillPathChanges(input, overwriteSourceIds)`，overwrite = 去重后的冲突来源 id 集合（只有冲突来源被覆盖；无冲突来源仍正常应用）。
- 冲突确认弹窗内容需展示冲突清单（按来源/技能与冲突详情），确认按钮语义；确认后关闭冲突弹窗再执行；若取消不调用执行也不产生通知。无冲突直接执行（overwrite=[]）。
- 执行结果 `SkillDistributionApplied` 的来源记入 applied 成功集合（成功由区块状态与内容刷新表达，不追加成功文案）；非 applied（skipped/failed）用 `distributionFailureOf(receipt, "已跳过", "应用失败")` 组成 `来源标题：{label}：{text}` 行，汇总为非空时发应用内错误通知 `skill-manage-apply-error`（常驻手动关闭），不再在来源行/展开体预留失败徽标或文本；回执文本含冲突原因（`receipt.reason` + 冲突列表 `skillName（detail）`）；失败来源保持 dirty 可重试（不重置 initialChecked）；成功来源 `initialChecked = checked`。
- 执行后重新 `loadContent()`（内容/计数/初始勾选刷新）+ 后台 reload workspace state；弹窗保持打开；`applying` 结束；执行整体抛错（命令级失败）发应用内错误通知 `skill-manage-apply-error` 默认 `应用更改失败。`；预演阶段抛错默认 `同步预演失败。`。
- 关闭/切换路径重置页面状态；busy 包含 applying/conflictDialog 期间锁关闭。

### 8.4 单条移除（链接/待清理/非受管/外部技能）

- 移除确认弹窗（与主管理弹窗嵌套；loading=removing；关闭 disabled=removing，`closeRemovalConfirm` 在 removing 时忽略；失败走应用内错误通知 `skill-manage-remove-error` 常驻手动关闭，弹窗保持可重试，不在确认内预留错误位）：
  - 移除链接（sourceMissing、非受管链接；行内按钮仅非只读）：eyebrow「移除确认」、标题 `移除 <name>`、描述 `只删除这条目录链接，来源目录和其中的技能内容不会被删除。`、确认 `确认移除`；执行 `removeSkillPathEntry(pathName, entryName, kind=link)`（对非受管链接同样走 link，业务域按实际链接删除）；失败默认 `移除失败。` 发应用内错误通知 `skill-manage-remove-error`（常驻手动关闭），弹窗保持可重试；成功关闭确认、重新 `loadContent()` + 后台 reload workspace。
  - 删除外部技能：强二次确认（防止连点同位置）：
    - 第一次：eyebrow「删除确认」、标题 `删除外部技能 <name>`、描述 `该目录不是 Reins 写入的链接。继续后将删除目录 <path> 及其中的全部内容，无法撤销。`、确认 `继续`；点击仅推进到第二次（reconfirmed=true），不调用域入口；
    - 第二次：eyebrow「二次确认」、标题 `再次确认删除外部技能 <name>`、描述 `这是最后一道确认：目录 <path> 及其中的全部内容会被永久删除，无法撤销。`、确认 `确认删除目录`；点击才调用 `removeSkillPathEntry(pathName, entryName, kind=externalSkill)`；关闭/取消重置 reconfirmed。
    - 域入口再次校验（真实目录、含 SKILL.md、不是另一条已登记技能路径的目录、不与其它技能路径互相包含；分类目录/普通文件拒绝）；失败错误走应用内通知 `skill-manage-remove-error`（常驻手动关闭）且弹窗保持可重试/取消；成功关闭确认、重读内容与 workspace 状态。
- 非受管链接区（存在时）：标题「非受管链接」+ N 项 + 一句说明「这些链接不属于任何已登记来源，可以按条移除。」；每行名称、状态徽标「非受管链接」、sourcePath、移除按钮（非只读），行结构与待清理/外部技能一致（名称+状态首行、路径次行、动作固定右缘）；只汇总 `unmanagedLinks`（primarySourceId === null）。
- 外部技能区（存在时）：标题「外部技能」+ N 项；说明这些是路径里直接存在的真实技能目录，不是 Reins 写入的链接，删除会移除目录内容（描述语义）；每行名称、路径与描述（最多 2 行尾省略 + Tooltip）、移除按钮 → 走上述二次确认；别名路径只读不显示移除。
- 未加载来源状态下（区块未加载）仍显示该来源在本路径已关联的链接列表（sourceMissing 可移除；其他链接状态展示），已装但技能来源未加载不能操作勾选（按加载/重试/待清理展示）；空态「这个路径还没有该来源的技能。」；别名/只读时不可移除。
- 区块状态点/文案在内容刷新与移除后同步。

## 9. 来源侧：管理关联（SourceAssociatedDialog）

单个弹窗单视图无模式，标题 `更新已关联路径: <source.label>`，eyebrow 来源更新，关闭 disabled=busy；底部左侧「全部移除 (N)」危险按钮（disabled=busy 或可移除链接总数 0）；右侧操作组只有未降级时的「开始更新 (N)」（N=可应用行数；disabled=busy 或 N=0；applying 时 BusyLabel「更新中...」并保留宽度）。无取消拉取/强制刷新/缓存新鲜度控件；危险/写操作状态由按钮 Busy 与对象刷新表达，不在弹窗内预留结果/错误槽位。

### 9.1 双预演读取（只读本地缓存，不拉取）

- 打开（open 或 source.id 变化）/重试切到新来源/后台刷新：
  - 调用 `previewSourceAssociatedUpdate(sourceId)`（只读本地缓存；可能降级失败）与 `previewSourceAssociatedRemoval(sourceId)`（并行加载）；只读本地、不拉网、不检查新鲜度、不 clone/fetch；
  - 前台读取（非 background）：loading=true、清 error、清 expanded/rowContent 缓存；无任何预览且 loading 时显示整窗占位「正在读取已关联路径...」；
  - 读取后：update 成功更新 `updatePreview` 并清 updateFailed/degradedReason；update 失败置 `updateFailed=true`、`degradedReason=extractErrorMessage(err,"来源不可发现。")` 并收集失败文案 `extractErrorMessage(err,"读取来源更新预演失败。")`；remove 成功更新 `removePreview`，失败收集 `读取来源移除预演失败。`；双预演 warnings 变化时发 `source-associated-warning`（非空/文本变化时替换，变空或关闭弹窗时 `Dismiss`，文本未变的后台静默重读不重复触发）；前台且两个预览都没有：`error = failures.join("；") || "读取来源预演失败。"`（原位错误 + 重试）；否则若至少一个成功：后台 reload workspace state（预演是权威口径，纠正卡片计数过期）；background 时失败只发应用内警告通知 `source-associated-refresh-warning`（`后台刷新预演失败：<failures joined；> 再次改动或重开弹窗会重试。`，常驻手动关闭；失败状态清空/关闭弹窗时关闭，同文本不重复触发）；background 且 update 已失败时不再重试 update（只重读 remove）；所有过期响应按请求令牌丢弃。
  - 不再有 cacheState 自动拉取、取消拉取或「强制刷新」；git 来源尚无本地缓存时 update 预演按来源本地内容不可读失败，remove 预演仍成功 → 进入降级（仅可移除），不自动 clone。
- 前台读取/失败状态展示：
  - 占位：loading 且无任何预览 → empty-state 文本「正在读取已关联路径...」；
  - `error`：显示错误文本 + 重试按钮；
  - 降级：`degraded = updateFailed && !loading`：显示提示「无法发现来源内容：<degradedReason> 已降级为仅可移除，更新动作不可用。」；隐藏「开始更新」；保留移除能力与行/展开；行 meta 退化为移除链接数；摘要文案显示将移除 N 个链接、涉及 N 条路径；
  - 双预演成功：显示说明「按来源的匹配规则收敛已关联路径：新增 X、净移除 Y、刷新 Z。冲突路径整条跳过，其余路径仍会更新。」+ 若有跳过行提示「跳过的路径不会被覆盖；请到对应技能路径的『管理技能』里处理冲突。」；双预演 warnings 合并后发应用内警告通知 `source-associated-warning`（常驻手动关闭，不在弹窗正文占位；跟随预览数据：变空/关闭弹窗时关闭，同文本后台重读不重复触发）；后台刷新预演失败走 `source-associated-refresh-warning` 通知（成功后关闭旧通知）。
  - 无行：`这个来源还没有已关联路径。请到对应技能路径的『管理技能』里添加。`（降级/空关联）；行标题区显示「关联路径 N 条」+「将更新 A 条，跳过 S 条」（降级时「将移除 N 个链接，涉及 M 条路径」）。

### 9.2 行集、行内容与操作

- 行集 = update 预演 pathId 列表 + 只在 remove 预演出现的 pathId（并集，后者避免「全部移除」清掉不可见路径）；每行：pathId 标题、dir 副标题、meta（counts 显示 `新增 A · 净移除 R · 刷新 F`；只移除行显示 `移除 N 个链接`；不渲染成功/失败 outcome 覆盖或行内失败文本）、跳过状态 pill（conflict →「冲突跳过」；alias →「别名跳过」；danger tone）、移除按钮（disabled=busy 或 skipped 或 removeLinks 数 0）、可展开 chevron（aria-expanded/aria-controls）；行展开 body 内容左缘与行头 pathId 标题文字左缘对齐（26pt + 卡片内边距 16 与标题同轴），不贴卡片左缘。
- 行展开懒加载 `getSkillPathContent(pathId)` 并过滤 `matchedSourceIds` 包含当前来源 id 的链接；loading「正在读取路径内容...」；失败错误文本 + 重试（重新 ensureRowContent）；已加载空「这个路径还没有该来源的技能。」；已加载行每项链接名、链接状态徽标、sourcePath、「移除」按钮（disabled=busy 或 row.skipped）；单技能移除调用 `removeSkillPathEntry(pathId, skillName, entryKind=link)`。
- 展开缓存 `rowContent` 在 `afterMutate` 全部失效并重读当前展开行。
- **开始更新**：只对 applicableRows（未 skipped 且 counts 非 null）执行；`applying=true`；调用一次 `updateSourceAssociated(source.id)` 返回逐路径回执；对每个 attempted path：`SkillDistributionApplied` 不再写成功结果（成功由后台重演后的内容/行状态表达）；非 applied 用 `distributionFailureOf(receipt, "已跳过", "更新失败")` 组成 `路径ID：{label}：{text}`（含冲突详情拼法）行，汇总为非空时发应用内错误通知 `source-associated-update-error`（常驻手动关闭）；完成后 `afterMutate`（清行内容缓存、后台静默重演 loadPreviews background、workspace 后台 reload）；命令级异常同样发 `source-associated-update-error` 通知（默认 `更新失败。`）；applying 结束。弹窗保持打开；冲突路径无覆盖重试；不再在行内回写成功/失败结果或底部汇总栏。
- **移除**（三层共用确认弹窗，嵌套在来源弹窗上）：
  - 全部移除：确认标题「全部移除」，描述 `将从 <removableRowCount> 条技能路径移除该来源的全部 <totalRemoveLinks> 个目录链接。只删链接，来源目录、真实目录和普通文件不会被删除。`（`removableRowCount`/`totalRemoveLinks` 只统计未跳过且 `removeLinks.length>0` 的行）；确认按钮「移除」；
  - 行移除：标题 `移除路径关联: <pathId>`，描述 `将移除该路径上指向本来源的 <count> 个目录链接。只删链接，真实目录和普通文件不会被删除。`；
  - 单技能移除：标题 `移除链接: <skillName>`，描述 `将删除「<destinationPath>」的目录链接。单路径移除不是永久排除，「开始更新」仍会按来源规则装回。`；
  - 确认弹窗 eyebrow 默认移除确认语义；loading=removing；关闭 ignored while removing；失败走应用内错误通知 `source-associated-remove-error`（常驻手动关闭），弹窗保持可重试/取消、不预留错误位；
  - 执行：全部移除逐路径 `removeSourceSync(source.id, [pathId])`（只遍历未跳过且 `removeLinks.length>0` 的行；单路径失败汇总为 `路径ID：错误` 行，不中断其余路径）；行移除同样调用单路径；单技能移除调用 `removeSkillPathEntry(pathId, skillName, link)`；失败结果汇总后发应用内错误通知 `source-associated-remove-error`（常驻手动关闭）；不再回写行 outcome；全部待确认动作结束后关闭确认弹窗，执行 `afterMutate`（行内容与双预演后台重演 + workspace 后台 reload）；执行整体异常（如单技能失败）发 `source-associated-remove-error` 通知（默认 `移除失败。`）；成功移除的路径随重演从行集消失（本身即成功反馈）。
  - 注意行级移除按钮在 skipped 行禁用；展开行单技能移除在 row.skipped 也禁用。

### 9.3 来源侧编辑/删除的状态刷新

- 来源关联弹窗与面板/工作区共享 workspace state；其它操作后后台 reload；打开关联弹窗要求 `associatedPathCount !== 0`（0 时入口禁用；null 未知可用）；无关联路径时弹窗显示无行空态。

## 10. 域入口映射（保持校验/文案/副作用）

| 功能 | 旧 API 方法（WorkspaceService） | 用途/说明 |
|---|---|---|
| 读取工作区 | `GetWorkspaceState` | 配置文档（含 problems）+ inspection（含目录七态、链接/来源匹配、MCP 巡检）+ skillPathOverviews（路径摘要与来源关联计数，单次扫描，见决策记录 2026-12-25-workspace-state-single-scan）+ `skillSourcesLastFetchedAt`（全局 `<appDir>/git/reins-last-fetch` mtime） |
| 技能路径预设 / 创建 / 更新 / 删除 | `GetSkillPathPresets`、`CreateSkillPath`、`UpdateSkillPath`、`DeleteSkillPath` | 预设按 env 解析；创建/更新必填校验与同组唯一由域入口负责；删除只删登记不移内容 |
| 同步已存在技能路径 | `SyncDetectedSkillPaths` | 按 `AgentSpecs` 检测磁盘上真实存在的全局技能目录并补写未登记路径；仅按钮触发；返回 `{added, updatedPaths}` |
| 来源目录/文件选择 | `SelectLocalSkillSourceDirectory`、`SelectSkillBatchImportFile`、`SelectSkillPathDirectory`、`SelectProjectDirectory` | 取消返回 null；目录选择用于导入/技能路径/项目根目录；批量导入文件返回 path+content |
| 导入来源/发现/过滤 | `DiscoverGitSkills(repo, ref?, refresh)`、`DiscoverLocalSkills`、`FilterDiscoveredSkills`、`ImportDiscoveredSkills`、`ImportBatchGitSkills` | `refresh=true`（导入弹窗扫描）浅克隆一次保证缓存；`refresh=false`（来源编辑预览）只读现有缓存，无缓存报错；导入只写 config；批量按 JSON 逐来源浅克隆导入并逐项结果 |
| 来源更新/删除/拉取 | `UpdateSkillSource`、`DeleteSkillSource`、`DeleteSkillSources`（无 UI）、`SyncSkillSources(force)`、`RefreshGitSkillSource(sourceID)` | 更新只改 config 不自动同步、不 clone；删除先清理链接/共享 cache 再写登记（清理在前提交在后）；全局拉取按 12h 到期或 force 串行浅克隆全部 git 来源并刷新全局标记（失败也刷新，返回 `{refreshed,fetchedAt,failed}`）；单来源更新只写该来源缓存，不改全局标记，按仓库缓存锁串行且不占全局 skillSyncMu；无取消命令 |
| 路径摘要与内容 | `GetSkillPathContent`（摘要并入 `GetWorkspaceState`，2026-12-25） | 摘要计数/别名信息随工作区状态返回；内容 links（分类 + matchedSourceIds/sourceRelatives）+ externalSkills |
| 路径侧管理 | `GetSyncSkillOptions`、`PreviewSkillPathChanges`、`ApplySkillPathChanges`、`RemoveSkillPathEntry` | 预演/执行共享分发计划；单条移除 link/externalSkill；GetSyncSkillOptions 只读本地缓存 |
| 来源关联 | `PreviewSourceAssociatedUpdate`、`PreviewSourceAssociatedRemoval`、`UpdateSourceAssociated`、`RemoveSourceSync` | 双预演与执行只读本地缓存（update 失败可降级为仅可移除）；无 cacheState/拉取/取消；移除只删链接并返回 removed |

业务规则与文案继续由 `internal/workspace` 及其测试守卫；UI 不重复实现匹配/判重/清理语义（仅视图态派生）。

## 11. 错误、竞态、幂等与边界清单

- 所有弹窗打开/关闭/切换路径/来源时作废旧预览/加载请求（令牌/失效）；关闭中的请求回调不得写已卸载/已切换状态。
- 勾选/输入变更清理旧字段/预览错误（字段错误按字段、预览错误每次读取清除、确认弹窗错误关闭/重开清）；操作结果错误/警告通知按手动关闭规则常驻，同 ID 新结果替换旧通知。
- 失败保持弹窗打开、保留用户输入/勾选/展开态，可重试或取消；取消不执行写操作。
- 成功由目标对象状态（卡片、计数、区块状态点、列表项移除、矩阵刷新）表达；操作结果错误/警告走应用内通知，不在对象行/弹窗内预留结果位，无底部汇总条。
- 删除顺序：盘面清理在前、登记提交在后；失败登记保留可重试；外部技能二次确认；删除技能路径不动盘面；删除来源清理解析得了路径的链接、共享 git cache 仅无引用时删除；批量删来源域保留、UI 不暴露。
- 别名路径只读；外部技能二次确认且域入口二次校验；同名竞争整份计划拒绝；来源内容不可读整份拒绝不回退空集。
- 来源 git 拉取策略：进入 Skills 顶层页按全局 12 小时时间检查一次，后台浅克隆全部 git 来源（临时目录 + 备份换位替换，失败保留旧缓存）；全局标记 `<appDir>/git/reins-last-fetch`（`skills`）在部分/全部失败后也刷新；单来源「更新」不改全局时间；全局/单来源失败状态只在当前 Skills 页面会话保留，离开顶层页清空；全局拉取中只禁用 Git 来源编辑/删除与更新，单来源更新只锁定该来源自身（其他 Git 来源不受影响），本地来源始终不受影响；管理关联/应用/新增来源/导出 JSON 不受限；其他使用路径只读本地缓存，不自动拉取、不检查新鲜度、无取消能力；执行阶段不拉取。
- 错误文案契约（旧测试逐字/关键语义）：预设「读取预设失败。」、读取路径内容「读取技能路径内容失败。」、读取来源技能「读取来源技能失败。」、读取来源更新/移除预演失败拼法、来源不可发现、读取路径内容失败、后台刷新预演失败文案、`拉取 git 仓库失败`、来源本地缓存说明、全局/单来源拉取汇总与失败通知、`项目根目录需为绝对路径或以 ~/ 开头。`、`该工具没有可用的项目内路径。`、`缺少 git 仓库地址。`、`缺少本地来源目录。`、字段必填文案、各删除/更新默认错误文案。重写可优化表达但不得丢失语义；被 Go 测试/旧文案断言钉住的域错误保持原文。

## 12. 测试与旧测试去向

- 迁 Go 单测/控制器：
  - `skillPathManage.test.ts`（14 组：来源归属/默认勾选/相对路径对应/dirty/set 不可变/提交输入/全选组状态/toggle 组/匹配查询/接续加载/已装链接对应/保留/提交范围）→ `internal/ui/workspace/skills` 纯函数测试（或 shared）。
  - `useSkillPreview.test.ts`（无 patterns 直接结果、过期 discovery 丢弃、失效后过期 filter 丢弃、patterns 变动后结果丢弃、300ms 防抖、已匹配不请求、失败保留旧结果并写错误）→ Go 预览控制器测试 + BDD。
  - `useSkillImport.test.ts`（扫描/选目录/选文件只锁弹窗不锁整页、导入锁整页并 reload、成功后关闭、批量失败项及命令级失败走 `skill-import-error` 通知）→ Go 导入控制器/BDD。
  - `useSkillSourceEdit.test.ts`（问题来源按 id+label 删除并刷新）→ BDD 来源删除。
  - `useSkillPathMutations.test.ts`（选目录只锁弹窗、保存锁整页并 reload）→ BDD 技能路径创建/编辑。
  - `useSourceAssociatedPreview.test.ts`（历史迁移记录）→ 当前行为由 `TestSKILLS16SourceAssociatedNoPullAndDegraded`（预演只读本地缓存、无预演按钮/无拉取）与 `TestSourceAssociatedPreviewReadsLocalCacheOnly` 覆盖；拉取/取消/新鲜度旧行为已随 2026-12-29 决策移除。
  - `useProjectPathPresets.test.ts`（13 组）→ Go 项目路径 composer 控制器测试 + BDD。
  - `model.test.ts`（buildSkillPathErrors、buildSkillSourcesBatchJson 等）→ Go 单测。
  - `configProblems.test.ts` 通用见 workspace BDD。
  - `syncAssociations.test.ts`（22 组 receipt 文案/成功/跳过/失败映射）→ Go 单测 + 关联 BDD。
  - `skillDirLink.test.ts`（5 组：七态映射/别名落点/inspection 索引/未知回退）→ Go 单测/UI 展示。
- BDD：[bdd-workspace-skills.md](../context/bdd-workspace-skills.md) 场景 SKILLS-01…SKILLS-20（首页/来源子页动作与搜索过滤/表格式行编辑入口/来源更新与管理关联/目录状态/问题条目/导入三态与刷新标志/批量 JSON/导出复制/来源编辑与删除/路径创建编辑删除/快捷填充工具选择器与项目 composer/预览防抖/管理技能默认勾选/全选与搜索/预演冲突确认与回执/移除确认/外部技能二次确认/来源关联双预演与降级/三层移除与失效重演/别名只读/全局与单来源拉取策略等）。
- 域测试保留：`internal/workspace/*_test.go`（安装面、分发计划、路径 CRUD、问题条目、来源更新/移除预演、浅克隆与全局拉取策略、配置文档、技能路径内容等；具体测试名在矩阵登记）。

## 13. 重设计自由度与已知文案/旧行为问题

- 可重构：首页/子页表格布局与样式、列表虚拟化、全选控件外观、折叠区形态（Accordion/Collapsible）、弹窗宽度/滚动分配、状态点/药丸样式、搜索框位置、图标；不要求复刻旧 CSS 或 `<details>`。
- 必须保留：以上功能入口、字段、校验/错误语义、默认勾选/提交范围、预演-确认-执行-回执流程、三层移除与二次确认强度、全局/单来源拉取策略与降级、别名只读、问题条目可删规则、导出 JSON 形状与复制反馈、下方统一工具选择器（全局/项目级两态）与加载触发时机。
- 已知旧文案不一致/细节（重写时按功能语义实现，不误保留缺陷）：导出弹窗文案称“全部远端来源”实际导出当前搜索可见的 git 来源（见 §6，应以可见范围为准并统一文案）；`SkillSourceEditDialog` 顶部错误与预览区可能同时显示同一错误（可收敛到一处就地展示）；旧 `useSkillImport` 批量导入 `skillImportDialog.loading` 在部分分支未提前置 true（以忙碌语义/禁用为准补齐，不应造成重复提交）。
