# Reins Skills 同步逻辑（2026-12-04 路径优先版）

本文说明 Skills 来源如何被发现、缓存，以及技能如何分发到技能路径。这里的“同步”只指 Skills 目录分发，不包括 MCP 配置分发。

2026-12-04 起，入口从“来源行打开全量同步弹窗”改为双入口：路径侧「管理技能」负责单路径精调，来源侧「更新关联 / 移除关联」负责已关联路径的批量传播与清理。决策见 [路径优先同步](../decisions/2026-12-04-skill-path-first-sync.md)。旧来源优先弹窗已删除。

2026-12-12 起，两条入口的「预演 → 确认 → 执行 → 回执」收为后端的**分发计划**：预演与执行调用同一份计算，执行只扫描本地目录、不拉取，逐单元回执一次返回。决策见 [技能分发的预演与执行收为后端分发计划](../decisions/2026-12-12-skill-distribution-plan.md)。

## 1. 核心模型

### 1.1 来源（source）

source 是配置中的一个 Skills 来源，也是同步时解析出的“来源根目录”。配置文件为 `<系统 config 目录>/reins/config.yaml`。

支持两种 source：

| 类型 | 配置字段 | 同步时的来源根目录 |
| --- | --- | --- |
| `local` | `root_path` | 配置指定的本地目录 |
| `git` | `repo`、可选 `ref` | 持久化 git cache 目录 |

source 配置还包含 `include_name_patterns` 与 `include_path_patterns`：按 Skill 目录名、相对来源根的路径过滤。导入 source 只写入 `config.yaml`，不会创建技能路径里的链接；实际分发由之后的同步操作完成。

source ID 由后端生成 UUID。配置只保存 source 定义与 include patterns，不保存“本次选中了哪些 Skill”；逐个 Skill 的选择是一次同步请求的临时输入。

### 1.2 技能路径（skill path）

技能路径是 agent 工具实际扫描 Skills 的命名目录条目，配置在 `skill_paths:` 下。没有项目注册表，也没有 `project:agent` 复合地址；项目内路径只是创建条目时的预填辅助。

内置工具的默认技能路径：

| agent | 默认技能路径 |
| --- | --- |
| Codex | `~/.agents/skills` |
| Claude | `~/.claude/skills` |
| OpenCode | `~/.config/opencode/skills` |
| ZCode | `~/.zcode/skills` |
| Pi | `~/.pi/skills` |
| Grok Build | `~/.grok/skills` |
| DSH | `~/.dsh/skills` |
| Hermes | `<hermes_home>/skills` |

技能路径可以自定义目录。目录本身是软链接（别名路径）时，内容由链接另一端负责：该条目不参与安装与清理，路径侧弹窗只读展示，来源侧批量入口跳过并给出警告。

### 1.3 安装状态的权威来源

没有 workspace Skills 副本目录，也没有安装注册表。安装状态只由技能路径目录中的实际目录链接表示：

```text
<skill_path.dir>/<skill.name>  ->  <source.root>/<skill.relative_path>
```

`config.yaml` 只描述 source 与 skill path，不能单独证明某个 Skill 已安装。路径侧对受管技能的移除不是持久排除；来源侧批量更新会按 matched 集合把它重新装回。

## 2. Skill 发现与过滤

发现逻辑递归扫描来源根目录下所有名为 `SKILL.md` 的文件。每个文件对应一个 Skill，记录：

- `name`：包含 `SKILL.md` 的父目录名。
- `relative_path`：该 Skill 目录相对于来源根目录的路径。
- source 文件路径与 Skill 目录路径。
- frontmatter 的 `description`（可选，只用于列表识别）。

发现结果按 `relative_path` 排序。patterns 规范化只做 trim 与删除空字符串；匹配规则：

- `*` 匹配任意长度字符串，`?` 匹配一个字符；
- 同一维度内任一 pattern 匹配即可（OR），name 与 path 两个维度同时存在时必须同时匹配（AND）；
- 某一维度为空表示不限制该维度。

## 3. Git cache

git cache 位于 `<系统 config 目录>/reins/git/<owner>/<repo>/`，同一 repo 的不同 source/ref 共用一个 cache 工作树。支持 HTTPS、SSH、scp-style 与 `owner/repo` 形式。

2026-12-29 起拉取策略改为进入 Skills 顶层页检查的全局浅克隆（详见 [决策](../decisions/2026-12-29-skills-source-global-fetch.md)）：

- 全局上次拉取时间保存在 `<系统 config 目录>/reins/git/reins-last-fetch`（内容 `skills`，mtime 即时间），随 `GetWorkspaceState` 返回为 `skillSourcesLastFetchedAt`。
- 进入 Skills 顶层页（不是 MCP 顶层页）首次加载成功后检查一次：无 git 来源跳过；从未拉取、满 12 小时或时钟回退时后台调用 `SyncSkillSources(force=false)`。
- 全局拉取按配置顺序逐个浅克隆每个 git 来源：`git clone --depth 1 [--branch <ref>]` 到临时目录，成功后写来源标记 `<cache>/.git/reins-last-fetch`（内容 ref，mtime 为来源拉取时间），再以备份目录换位替换旧缓存；失败清理临时目录并保留旧缓存。部分或全部来源失败仍刷新全局标记；结果返回 `{refreshed, fetchedAt, failed}`。
- 来源子页页头有全局「全部拉取」（force=true）与全局上次拉取时间；git 来源行有只更新该来源的「更新」（不写全局标记，只占该仓库缓存锁，不锁定其他来源）；全局拉取经 `WorkspaceService.skillSyncMu` 串行，无取消能力。
- 路径侧「管理技能」(`GetSyncSkillOptions`)、来源侧「管理关联」双预演与执行、来源编辑预览（`DiscoverGitSkills(refresh=false)`）一律只读本地缓存，不检查新鲜度、不 fetch/clone、不提供取消/强制刷新。
- 新增加 git 来源时拉取一次：导入弹窗扫描调用 `DiscoverGitSkills(refresh=true)` 浅克隆并写缓存；批量导入 `ImportBatchGitSkills` 对每个来源浅克隆。两条入口的**执行**只扫描本地目录（git 来源读现有缓存），不 fetch / clone；来源的本地内容不可读时执行报错，不回退成「来源里没有技能」——否则计划会把已装链接全判成净移除。

## 4. 路径侧：管理技能

入口：技能路径卡片「管理技能」（别名路径为「查看技能」，只读）。

### 4.1 读取模型

- `get_skill_path_overview`：全部路径的卡片摘要。`installedCount` = 状态 `linked` 的链接数；`pendingCleanupCount` = `excluded` + `sourceMissing`；`externalCount` = 非受管链接 + 外部技能。别名路径计数为 0，只下发 `dirLinkTarget` / `linkedPathId`。
- `get_skill_path_content`：单路径内容。`links` 是目录直接子项里的全部目录链接（含受管、已排除、源缺失、非受管）；`externalSkills` 是直接子目录里自身含 `SKILL.md` 的真实技能目录（不递归）。

### 4.2 来源区块与勾选

- 来源技能按需加载：展开来源区块时调用 `get_sync_skill_options`（只读本地缓存，不拉取）；多个来源串行读取：同一时刻只有一个在途读取，加载中被展开的来源在前一个结束后自动接续。
- 每个来源区块的勾选集合 = 该路径对该来源的期望安装集合：
  - 已装且仍匹配 → 默认勾选；
  - 已装但被 patterns 排除 → 默认不勾选，标注“应用将移除”；
  - 未装且匹配 → 默认不勾选；
  - `sourceMissing` 不在技能列表里，单独列为待清理；应用该来源时清理，也可行内立即移除。
- 主「全选已匹配」选择全部匹配技能；未匹配折叠区提供独立「全选未匹配」。
- 跨来源同名技能（含同来源不同相对路径同名）不再在前端判重：点「应用更改」后由后端的分发计划校验（按技能名大小写不敏感），整份拒绝并把同名清单显示在按钮旁；勾选时没有即时提示，改动勾选后提示消失。

### 4.3 应用

- 一个「应用更改」按钮，只提交用户实际改动过的来源区块（dirty sources），每个来源带它勾选的相对路径（= 该路径对该来源的期望集合）。
- 点下去先调一次 `preview_skill_path_changes`：后端对全部 dirty 来源算出分发计划，逐来源给出冲突。冲突聚合一次确认：
  - 取消 → 本次所有来源都不执行；
  - 确认 → 只有冲突的来源带覆盖。
- 再调一次 `apply_skill_path_changes`（同一份输入 + 确认覆盖的来源）：后端重算同一份计划落盘，逐来源回执一次返回。失败的来源不中断其余来源；失败来源保持 dirty，可重试。
- 计划不成立（同名竞争、勾选的技能已不在来源里、相对路径越界等）时预演与执行都整份拒绝，一个链接都不动，后端给出的原因显示在按钮旁。
- 成功来源的结果由区块状态（状态点、已关联 N 项、未应用改动徽标）与内容刷新表达，不再追加逐来源成功提示；应用失败 / 跳过的来源把红色状态与原因回写到对应来源区块行，不设底部回执栏。勾选变化或下一次应用时清掉该失败状态。
- 成功来源的初始勾选重置为当前勾选；随后重读路径内容、路径摘要与工作区状态，弹窗保持打开。
- 每个来源应用时，后端先清掉该来源在此路径上解析后的旧链接，再按勾选安装；未选中的来源不参与，不会误清其他来源的链接。

### 4.4 移除与非受管内容

- 受管且可发现的技能：取消勾选 + 应用 = 移除。
- `sourceMissing` 链接、非受管链接、外部技能：行内「移除」/「删除」+ 确认，立即生效；成功由条目从列表消失与内容刷新表达，不追加底部提示，失败留在确认弹窗内报错。
- 外部技能删除是强确认动作，走二次确认：第一个确认弹窗显示真实目录路径并明确“删除目录及内容，不可撤销”，点「继续」后进入第二个确认弹窗，再确认才执行。后端再次校验：真实目录、含 `SKILL.md`、不是另一条已登记技能路径的目录，也不与其它技能路径互相包含；分类目录与普通文件拒绝。
- 别名路径拒绝所有写操作，包括穿链接移除。

## 5. 来源侧：管理关联（更新 / 移除）

入口：来源行「管理关联」按钮，打开单个弹窗。来源视图携带 `associatedPathCount`（打开弹窗前即可预知关联）：纯本地归属扫描、与弹窗的「已关联」同口径，无关联时入口按钮禁用并以悬浮提示说明，计数未能计算（null，未知）时不禁用；随 workspace state 各处 reload 自动保鲜。**单视图无模式**：每条已关联路径一行，行内提供「移除」（把该来源从这条路径移除）；行可展开，懒加载 `get_skill_path_content` 过滤出本来源的链接，逐技能「移除」走 `remove_skill_path_entry`；底部动作区提供「开始更新」（一次 `update_source_associated`）与「全部移除」（逐路径 `remove_source_sync`）。三层移除动作都走确认弹窗，逐路径回执、部分成功。

### 5.1 已关联路径

“已关联路径”= 至少一条链接解析后落在该来源根目录下的技能路径，包含 `excluded` 与 `sourceMissing` 待清理项。来源侧只作用于这组路径。

### 5.2 预演与数据组装

1. 打开弹窗并行加载双预演，都只读本地，不 fetch/clone 也不检查缓存新鲜度：`preview_source_associated_update`（git 来源读现有缓存）与 `preview_source_associated_removal`（只解析缓存路径，不校验存在、不拉网）。弹窗没有取消拉取/强制刷新控件；git 来源缓存缺失时 update 预演失败而 removal 成功，按既有降级为仅可移除，需先在来源子页用全局/单来源拉取恢复缓存。
2. 行集 = 双预演 pathId **并集**：新增/净移除/刷新计数、跳过原因与冲突来自 update 预演（新增 = matched 但未装，净移除 = 已装但不在 matched，刷新 = 已装且仍 matched；冲突路径 `skipReason=conflict`、别名路径 `skipReason=alias`）；移除目标集（行内移除、全部移除的确认计数与执行范围）来自移除预演。只在移除预演出现的路径（指进来源但不匹配规则）也要可见，否则「全部移除」会清掉用户看不见的路径。
3. 「开始更新」调用一次 `update_source_associated`（只收来源 id）：后端重算与预演同一份分发计划并落盘，逐路径回执一次返回；只扫描本地目录（git 来源读现有缓存），不 fetch / clone。某个路径落盘失败不影响其余路径；冲突与别名路径按规则跳过并在回执里带原因。结果全部回写到各自的路径行，不设底部汇总提示栏：更新成功标绿色「已更新」与移除 / 写入刷新摘要（无变化标「没有链接变化」），更新失败 / 跳过标红色状态并在行内展示原因；单技能移除成功标绿色「已移除」与链接名，路径级移除成功后该路径随重演从列表消失，移除失败仍留在该行并标红色原因。冲突路径不提供覆盖重试，用户回到路径侧处理。预演与执行之间盘面漂移不设重试：执行时新出现冲突的路径回执为跳过，用户重新发起即可。
4. 来源内出现两个相对路径不同的同名 matched 技能时，更新与预演整份拒绝并列出同名技能（与路径侧同一套计划校验）；此前只警告并按相对路径顺序后者覆盖前者。

### 5.3 移除与失效传播

- 单技能移除 `remove_skill_path_entry(pathId, skillName, link)`；行移除与全部移除逐路径 `remove_source_sync`。只删目录链接，不删来源目录、git cache、真实目录或普通文件；别名路径的移除动作前端禁用（后端也拒绝）。
- 三层移除都会改变链接面：行内容缓存与双预演全部失效，**后台静默重演**（不进加载态、不清空当前视图，计数就绪后原地更新；失败以软提示呈现，不抢主视图）。
- 单路径移除不是永久排除：「开始更新」仍会按来源规则把匹配技能装回。

### 5.4 降级（来源不可发现）

- update 预演失败而移除预演成功（典型：本地来源目录被删、git 来源尚无本地缓存或缓存不可读）：降级为**仅可移除**——横幅说明原因，隐藏「开始更新」，行 meta 退化为移除计数；行展开与三层移除照常可用。移除预演不依赖来源发现，这条救赎路径必须保留。
- 双预演都失败 → 整体错误态，错误区内联「重试」重跑（或重开弹窗）。

### 5.5 口径差异（有意保留，呈现时不抹平）

- 冲突与覆盖语义只属于更新动作；移除不装东西，没有冲突概念，冲突路径行允许移除。
- 「来源足迹」判定：更新、移除与执行都走安装面的指向判定（`linksIntoSource`），预演与执行同一口径。链接归类（`scanPathSkillLinks` 的 excluded / sourceMissing 状态机）只服务路径侧读模型，不参与分发计划。

## 6. 编辑和删除来源

### 6.1 编辑来源

`update_skill_source` 只更新 `config.yaml` 中的 Git ref 与 name/path include patterns；不会自动 clone、同步、撤回或修改现有链接。编辑后由路径侧或来源侧的下一次同步按新规则调整。

### 6.2 删除来源

`delete_skill_source` / `delete_skill_sources`：

1. 在配置锁内删除 source 条目并原子写回。
2. 扫描所有技能路径，删除解析后位于该来源根目录下的目录链接。
3. Git 来源仅当没有其他 source 引用相同 repo 时删除 cache，并尽力清理空父目录。

不触碰 local 原始目录、真实目录/文件、指向其他位置的链接、仍被其他 source 引用的共享 cache。

## 7. 相关代码入口

后端：

- `internal/workspace/skill_paths.go`：路径摘要/内容/单条移除与外部技能识别。
- `internal/workspace/source_associated.go`：来源更新的预演与执行、来源移除预演。
- `internal/workspace/skill_distribution.go`：分发计划（单元、同名竞争校验、执行与回执）。
- `internal/workspace/skills.go`：来源发现、git 浅克隆缓存/全局与来源标记、`SyncSkillSources`/`RefreshGitSkillSource`、按来源清理。
- `internal/workspace/skill_install.go`：安装面（落点分类、冲突、装/卸）。
- `internal/workspace/paths.go`：技能路径寻址、别名与 skip 判定。
- `internal/workspace/service.go`：Wails 命令面。

前端：

- `features/workspace/components/panels/SkillsPanel.vue`：路径卡片计数与管理关联入口。
- `features/workspace/components/dialogs/SkillPathManageDialog.vue`：路径侧管理弹窗。
- `features/workspace/components/dialogs/SourceAssociatedDialog.vue`：来源侧管理关联弹窗（单视图无模式：「开始更新」与三层移除）。
- `features/workspace/skillPathManage.ts`：默认勾选、dirty 判定、分发计划入参组装。
- `features/workspace/syncAssociations.ts`：链接状态展示、来源标签与分发回执文案。
