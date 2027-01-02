# reins

reins 是管理多个 AI CLI 编码工具的桌面应用：浏览历史会话、统计 token 用量、配置聚合平台模型、向各工具分发 MCP 与 skills。术语按域分组，中文名为准。历史决策与归档里的「前端 / 后端」指已退役的 Wails/Vue 分层，只作背景，不作为现行口径。

## 语言

### 通用

**界面层（UI / 根 `main` 包 + `internal/ui`）**：
NSGo 原生 Go 界面：根 `main` 包是应用壳（`App`/`MainWindowOptions`/`Root`、模式栏、关于页、`Deps` 组合根、picker 端口），`internal/ui` 按功能域分包 feature（shared/sessions/usage/workspace/providers）；除根 `main` 包（应用壳）外，各 feature 只依赖对应业务域、`internal/agents`/`support` 与 `internal/ui/shared`。与业务域同进程，没有独立前端工程、WebView 或 IPC。
_Avoid_: 前端 / Web 前端（指代当前界面层时；「无前端构建链 / 无前端工程」这类明确否定与历史描述除外）

**业务域（domain / `internal/session|workspace|providers`）**：
纯 Go 业务实现与进程内入口，不导入 NSGo；界面只经域入口调用。三域两两不依赖。
_Avoid_: 后端、服务端（上游字段名如 `api_backend` 除外）

**域入口（domain entry / `service`）**：
业务域暴露给界面的进程内方法面（`internal/<域>/service.go`），承担参数归一/校验、诊断日志与取消登记；界面不直接触碰域内 store。
_Avoid_: API 层、RPC、command（Wails/Tauri 时代的调用概念）

**工具清单（agents / AgentSpec）**：
reins 管理的全部 AI 编码工具的静态描述表：规范键、产品名、跨域 id 映射、全局布局，以及仅供创建路径时拼接的项目内布局；是唯一的单一来源，各域的 defaults 表与文案从中派生。
_Avoid_: agent 列表、target 表（指派生出的副本）

### 会话（session 域）

**来源（Source / SourceApp）**：
reins 读取会话数据的一个 CLI 工具（Codex、Claude Code、OpenCode、Pi、Grok Build、ZCode、DSH）。
_Avoid_: 工具、app、backend

**来源注册表（source registry）**：
全部来源静态描述的单张表，一个来源一条；来源的探测、缓存清理、用量采集都由它驱动，新增来源即新增一条。
_Avoid_: 分发表、来源清单（指迭代结果时另说）

**读取器（reader）**：
一个来源的会话数据解析实现，每个来源恰好一个。
_Avoid_: backend

**读取器引擎（reader engine）**：
family 形态读取器共享的机械底座：缓存生命周期（目录索引、双半时间线、三级摘要）、失效判定、marker 注入、排序分页、clear 编排；读取器只声明真差异，典型来源零覆写。
_Avoid_: harness（域内该词专指 DSH/DeepSeek Harness 这类被管理的 agent 运行时）、runtime

**会话目录（catalog）**：
一个来源的会话文件枚举结果与缓存，列表分页的数据源。
_Avoid_: 索引（易与会话族索引混淆）

**会话族（family）**：
同一逻辑会话的全部转录文件（root、resume 段、子代理线程），列表与时间线以族为单位聚合。
_Avoid_: 会话组

**孤儿策略（orphan policy）**：
父链分组的族根上溯在父节点缺失时的处置语义：认领缺失父 id 自成一家（OpenCode/ZCode）、保留最后已知 id 挂靠存活祖先（Codex）；DSH 走 catalog 声明的边集、链断即隐藏，不经共享部件。由 family_index 的 `OrphanPolicy` 显式声明，读取器不得静默统一。
_Avoid_: 兜底分组

**会话身份（session identity）**：
跨层寻址一个会话的唯一二元组（来源, source_session_id）；transcript_path 只是展示字段，不参与寻址、缓存键或界面主键。
_Avoid_: 路径主键、transcript key

### 工作区（workspace 域）

**技能路径（skill path）**：
接受 skills 分发的一个命名目录条目：技能以目录链接装入，同步、冲突预演与卸载的物理语义都挂在这条路径上。路径侧「管理技能」是查看与精调该路径内容的主入口；来源侧只批量更新/移除已关联路径。skills 与 MCP 各自独立配置，互不引用。通过项目内快捷拼接选定工具时条目可带 `agent`（工具规范键），此后名称固定为项目根目录文件夹名并在列表显示工具图标，不可编辑。
_Avoid_: 目标、target（已废弃的旧概念）、容器

**技能路径内容（skill path content）**：
一条技能路径里实际存在的东西：目录链接（受管、已排除、源缺失、非受管）与外部技能。路径侧弹窗以「现状」为默认视图，来源技能按需加载。
_Avoid_: 技能列表（只指来源发现结果时另说）、安装注册表

**外部技能（external skill）**：
技能路径的**直接子目录**里、自身含 `SKILL.md`、且不是 Reins 写入的目录链接的真实技能目录。可见、可逐个强确认删除；分类目录（自身无 `SKILL.md`）与普通文件不属于外部技能，只读。
_Avoid_: 未知技能（未知还包含非受管链接）、未注册技能

**已关联路径（associated skill path）**：
至少有一条链接解析后落在某技能源根目录下的技能路径（含 `excluded` / `sourceMissing` 待清理项）。来源侧「更新关联 / 移除关联」只作用于这组路径，不向未关联路径扩散。
_Avoid_: 全部路径、项目列表

**MCP 路径（MCP path）**：
接受 MCP 分发的一份命名条目：MCP 配置文件路径 + 格式 writer + 前缀。与技能路径互不约束。`agent` 字段与技能路径同义，绑定工具后名称固定为项目根目录文件夹名。
_Avoid_: 目标、target（已废弃的旧概念）

**目标（target）**：
已废弃。2026-11-28 前接受 skills 与 MCP 分发的一份工具配置（分全局与项目两级、二者捆绑寻址），由技能路径与 MCP 路径替代；见 [技能路径决策](docs/decisions/2026-11-28-skill-and-mcp-paths.md)。
_Avoid_: 在新代码与文档里继续使用

**环境重定向（env redirect）**：
工具官方支持的全局目录重定位（如 `CODEX_HOME`、`CLAUDE_CONFIG_DIR`、`GROK_HOME`、`PI_CODING_AGENT_DIR`、`DSH_HOME`）。认哪个变量、默认目录是什么由 `internal/agents` 清单的 `GlobalRoot` 持有，解析统一走 `internal/support` 的 `Environment.Resolve`；不随重定向搬移的落点在清单里以 `~/` 前缀显式标注。域内自己再拼一份 `~/.codex` 之类的路径视为重复定义。
_Avoid_: 路径助手（指各域自带的路径拼接函数）

**安装面（install surface）**：
「把一个 skill 装进一个技能路径」的物理语义：路径是否参与分发、目录链接落在哪、落点当前是什么（未安装 / 已指向本 skill / 指向同来源别的 skill / 指向别处 / 真实文件目录）、装与卸的结果。路径侧管理与来源侧批量更新都经 `internal/workspace/skill_install.go`，判定只此一份；外部技能不是安装面产物。
_Avoid_: 链接工具函数（指各调用方自带的路径比较与 skip 判断）

**启停（enable/disable）**：
已废弃的概念。技能路径、MCP 路径与 MCP 条目都没有开关：配置在盘上就是生效的，不需要分发就不写进该路径的配置；旧 config.yaml 里的 `enabled` 键被忽略且不再写回。
_Avoid_: 停用路径、禁用 MCP（指旧版本里的开关语义）

**别名路径（alias skill dir）**：
某个技能路径的目录本身是指向别处的软链接。此时该条目不拥有那个目录：内容由链接另一端负责，它不参与技能分发，界面也不给勾选，只标注「内容属谁」与「文件实际在哪」。
_Avoid_: 继承（只在需要强调来源时使用）、写穿（这是个动作描述，不是状态）

**跳过（skip）**：
「这条技能路径不参与分发」的领域判定，只有一处（寻址层）。它回答原因（条目不存在 / 目录整层是链接），调用方只决定表现方式：报错、提示或静默。
_Avoid_: 禁用（已废弃的启停概念）、忽略

**技能源（skill source）**：
workspace 管理的 skill 来源（git 或本地目录），负责发现、同步、导入与分发。来源侧「更新关联」按该来源的 include patterns 收敛已关联路径；git 来源缓存通过 `git clone --depth 1` 浅克隆建立与替换，进入 Skills 顶层页按全局 12 小时上次拉取时间检查一次（全部 git 来源逐个刷新），来源子页按本地 / Git 分类同页切换，Git 分类表头可手动「全部拉取」与「导出」、每个 git 来源行可「更新」单个来源；其他使用路径一律只读本地缓存，不检查新鲜度、不自动拉取。
_Avoid_: skill 仓库

**来源更新（source update）**：
把一个技能源的已关联路径按 matched 集合收敛的批量动作：新增未装、净移除不再匹配、刷新已装；冲突路径整条跳过，其余路径逐个应用，属于部分成功语义。与路径侧「管理技能」的单路径精调是两条入口，共用同一安装面。
_Avoid_: 批量同步、全量分发

**分发计划（distribution plan）**：
一次技能分发批量动作的完整内容：对哪些「技能路径 × 技能源」收敛到哪个技能集合，以及每一项的预判结果（新增、移除、刷新、冲突、跳过）。来源更新与路径侧「管理技能」各自产出一份，预演呈现的就是它，执行照它落盘。
_Avoid_: 同步计划、预演结果、变更清单

**MCP 格式 writer（MCP format writer）**：
一种目标工具 MCP 配置格式的完整知识（条目形态、支持的文件格式、前缀约束、读写与预览）；mcps 域的编排只经唯一分发点调用 writer，不再按工具类型写特例。
_Avoid_: config type 分发（指旧的散落 match 形态）

**MCP 同步（MCP sync）**：
把登记的 MCP server 批量收敛进各 MCP 路径的单一动作：格子矩阵（行 = server、列 = 路径）勾出期望态，同步 = 每条路径收敛到该列勾选集合（勾选写入/刷新、已装未勾移除），只动登记在册的 server 名；写前聚合预演，结果逐格收集。
_Avoid_: 应用（apply，指旧的逐路径写入动作）、分发目标、启停

**项目内路径拼接（project path composer）**：
创建技能路径或 MCP 路径时的可选辅助：选定项目根目录后，按工具清单的项目布局拼出该工具在项目内的固定落点并回填表单。只回填表单，不持久化项目根目录，不建立项目注册表，不参与寻址或同步；手填、原生选择器与全局预设仍然有效。
_Avoid_: 项目级 target、项目注册表、项目分发

**问题条目（config problem）**：
config.yaml 里自身不成立的一条登记：条目名或 id 为空、重复，或必填项缺失。它不进入解析形态、单独列出（类别、名字、原因），不连累其余条目；界面把它标在所属列的最前面，可删除。YAML 读不出来不算问题条目（没有可逐条判断的文档）：语法错误、字段类型不对，以及来源 `type`、MCP 路径 `config_type` 这两个枚举字段取了不认识的值——这些在读 YAML 时就整份拒绝。
_Avoid_: 坏条目（口语）、无效配置（指整份）、解析失败（只指 YAML 读不出来）

### 模型配置（providers 域）

**聚合平台（provider）**：
除 OpenAI、Anthropic 官方外的一切模型平台与自建网关，由 reins 管理端点、协议、模型与 API Key。
_Avoid_: 供应商、平台（单独使用太泛）

**方言（dialect）**：
一个归一化枚举（协议、思考档位）在某工具配置文件里的实际拼写知识：正向写入、反向识别（含只读别名与有损折叠）由同一张表派生，各适配器经 `AppAdapter` 声明（Pi 与 dsh 共用 pi-ai 方言），roundtrip 测试守卫正反互逆。
_Avoid_: 映射函数（指散落在适配器里的正反函数对）

**模型默认思考档（model default reasoning level）**：
Reins 按模型写入目标工具的默认思考等级（OpenCode 为模型条目 `settings.reasoningEffort` / `settings.thinking`；Codex 为 `default_reasoning_level` 等），工具在没有显式选择变体时使用。它不等于工具界面上「当前选中的变体」，也不保证会显示在变体列表里。
_Avoid_: 默认档（单独使用易与默认模型混淆）、当前变体

**OpenCode 变体（variant）**：
OpenCode 的请求级思考档覆盖层（Select variant）：未选时界面显示空白，列表中的 `Default` 表示不叠加变体、使用模型 `settings` 的模型默认思考档；它不是关闭思考，也不是「默认模型」选择（OpenCode 配置里的顶层 `model` 才指默认选中的模型，与 variant 的 `Default` 无关）。手动选中的变体会覆盖默认档并保留这次选择（会话的 `model.variant`；TUI/CLI 另按 `provider/model` 保存到 `model.json`），选回 `Default` 才恢复。可选变体只来自 `capabilities.reasoning.effort`，列表外的档位不可选。
_Avoid_: 默认思考等级（指 Reins 写入的模型 settings 时）、默认模型

**DSH profile**：
DeepSeek Harness 在 `$DSH_HOME/profiles/<name>/` 下的一份独立运行组合（如 `desktop`、`web` 或自定义 profile），路由与默认模型的用户 patch 位于该目录的 `cordis.patch.yml`。在 providers 域它是仅 DSH 拥有的环境/目标维度；workspace MCP 也为每个发现的 profile 生成独立的 `mcp_paths` 路径（指向该 profile 的 patch 文件）。
_Avoid_: 配置档案、工作区（workspace 域已有专指）

**目标条目（provider target）**：
providers 域一次应用/反显/同步/移除的目标身份 `(app, profile)`：非 DSH 工具的 profile 恒为空串；DSH 按每个发现的 profile 展开成独立条目，界面固定以仅含 profile 名的 profile name tag 标识。
_Avoid_: 工具条目（工具清单条目另有专指）、环境（单独使用太泛）
