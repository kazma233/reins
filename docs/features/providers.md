# 模型配置（providers）

- 功能域：providers 顶层页与全部弹窗/抽屉（`internal/ui/providers`，业务域 `internal/providers`）
- 历史参考（旧 Wails/Vue 前端已于 2026-12-24 删除，仅作背景）：`docs/decisions/` 下 providers 相关决策、`internal/providers/**`、`internal/agents` 工具清单与 `docs/context/2026-09-25-providers-contract-verification.md`；旧前端路径与测试名不再作为实现依据。
- 文档依据：`docs/decisions/2026-09-24-provider-model-management-plan.md`、`2026-12-05-provider-card-edit-entry.md`、`2026-12-09-provider-single-surface.md`、`2026-12-09-provider-ui-first-pass.md`、`2026-12-09-provider-sync-preview-and-grouped-tools.md`、`2026-12-09-provider-tool-defaults.md`、`2026-12-09-provider-model-selection-and-tristate.md`、`2026-12-13-tool-default-inputs-to-model.md`、`2026-11-26-provider-models-fetch-failure-report.md`、`2026-12-22-provider-reasoning-consistency.md`、`2026-12-22-opencode-reasoning-capabilities.md`、`2026-10-11-provider-dialect-tables.md`、`2026-12-09-zcode-inspect-models-and-protocol.md`、`2026-10-12-provider-removal-policy.md`、`2026-12-13-adapter-entry-identity-single-site.md`、`2026-12-26-provider-preview-nsgo-diff.md`、`2026-12-26-remove-provider-key-masking.md`、`2026-12-28-per-model-default-reasoning-and-preserve-default.md`、`2026-12-28-dsh-profile-targets.md`、`2026-12-31-provider-target-agent-icons.md`
- 壳/公共约定：[shared-ui.md](shared-ui.md)、[workspace.md](workspace.md)（问题条目/模板不受本域使用）
- BDD：[bdd-providers](../context/bdd-providers.md)

## 1. 模型与边界

- **聚合平台（provider）**：除官方 OpenAI / Anthropic 外的一切模型平台/自建网关，由 `providers.yaml` 管理元数据与明文 API Key：`id`（保存后不可改；纯本地标识，只允许小写字母、数字、`-`，不能以 `reins-` 开头）、`label`、`protocol`（`openai_chat_completions` / `openai_responses` / `anthropic_messages`）、`baseUrl`、`apiKey`（可为空）、模型目录（每模型 `id`、`label`、`contextWindow`、`maxOutputTokens`、`supportsImages` 三态、`reasoning` 三态、`reasoningLevels` 多选 7 档）。
- 工具（ProviderApp）：Codex、Claude Code、OpenCode、Pi、Grok Build、DeepSeek Harness、ZCode（来自 `internal/agents` 清单与产品名唯一来源；Hermes 不是 providers 应用）。每个工具有配置路径、支持协议、是否 additive（多提供商并存）、支持思考等级、不会写入的模型字段、方言映射（`reasoningLevelWrites`/protocol 拼写）、行为说明 `behaviorNotes` 与应用提醒 `applyNotes`（均由域清单只读下发）。
- 目标条目（app + profile）：只有 DeepSeek Harness 有 profile 维度，其余工具 profile 恒为空串（默认环境）。`ProviderAppState`、`ApplyProviderInput`、`ProviderApplyPreview`、`ProviderMutationResult` 用 `profile` 字段区分；`GetProvidersState` 按工具顺序展开，DSH 每个发现的 profile 一条独立 `ProviderAppState`，其余工具一条空 profile。DSH profile 来自 `$DSH_HOME/profiles` 的实际直接子目录（跳过隐藏目录与 `node_modules`，按名称排序；目录缺失或无可用 profile 时不生成 DSH 目标，Reins 不创建 profile）；每个 DSH profile 的配置写入各自的 `$DSH_HOME/profiles/<profile>/cordis.patch.yml`。每个 DSH 目标条目固定显示仅含 profile 名的 profile name tag（不带图标，见下方目标行/工具抽屉/diff 等位置）；provider 列表「已应用」chip 只显示 `DeepSeek Harness · profile` 文本，不带图标；非 DSH 不显示 tag。
- 凭据边界：`providers.yaml` 为明文凭据边界；日志不记录请求头/响应体或 API Key；预览 diff、拉取模型失败 Attempts 明细与错误描述直接展示真实内容，不做 `******` 脱敏（2026-12-26 决策）。UI 列表行仅显示「已设/未设 Key」，编辑表单 `SecretInput` 默认遮蔽且可切换显示；预览标题固定「变更预览」。
- 网络与代理：远端模型拉取（`FetchProviderModelsDirect`）与 models.dev 目录拉取（`FetchModelsdevCatalog`）的 HTTP client 由根 `main` 包 `deps.go` 的 `DefaultDeps` 构造（带 `systemproxy.ForRequest` 的 Transport 跟随系统代理）；业务域保持纯 Go 不导入 NSGo，超时仍按操作分别 10s / 45s（注入 client 未设 Timeout 时补齐）。
- `app_settings.defaultReasoningLevel`（providers.yaml，camelCase 唯一例外键）是旧工具级默认档设置；当前 UI 不再调用 `SetProviderAppReasoningLevel`，工具配置反读 `ProviderAppState.defaultReasoningLevel` 优先；旧设置只在配置反读不到默认档时作为 `AppReasoningLevel` 回退初值显示。界面状态存在 `defaultReasoningLevel` 与 `appReasoningLevel`，UI 只使用前者；`SetProviderAppReasoningLevel` 保留域入口为兼容/测试面。
- `ProviderAppState.applyNotes` 是应用/同步弹窗需要展示的工具行为提醒（Codex 后台守护进程缓存提示）；对应文案由领域能力表提供并同时并入 `behaviorNotes`，UI 不维护第二份提示常量。applyNotes 不在弹窗顶部铺开，而是显示在变更预览对应 agent 分组名之后（`diff-apply-note-{targetKey}`）。工具配置抽屉工具头的「?」hover 提示展示完整 `behaviorNotes`（不打开弹窗）。
- UI 结构：单页（无提供商/Agent 页签），页头右侧唯一「工具配置」入口；提供商为主，工具配置收进抽屉；应用从提供商列表行发起。

## 2. Providers 页面与面板

### 2.1 页头与加载

- `shared.PageHeader`：标题「模型配置」，说明「集中管理聚合提供商的模型配置并一键应用到各工具」；右侧「工具配置」次按钮（打开抽屉，无焦点工具）。
- 进入页面首次加载调用 `GetProvidersState`；`loadingState` 时面板显示「读取中…」；`runningAction` 时页面操作按钮/列表行编辑等按动作锁禁用。
- 整页读取失败：`shared.LoadErrorBox` 就地显示错误（fallback `读取模型配置失败。`），retrying=loadingState；重试先清旧错误再重读。成功自动清 error。
- 状态存根：
  - `state`（`ProvidersState`：configPath、providers 按 id 字典序、apps 按工具顺序）、`errorMsg`、`appErrors[target]`（按 `(app, profile)` 记录单目标刷新失败）、`loadingState`、`runningAction`；
  - 单目标定点刷新只调 `GetProviderAppState(app, profile)`，**不进入整页 loading**，不动其他目标列表行；失败写 `appErrors[target]` 保留旧行；成功替换该目标列表行并清该目标错误。整页刷新失败/重读会清/替换所有 appErrors 对应状态。工具配置抽屉内的工具条目为无卡片表面的列表分段（行间 hairline）。
- 动作包装 `runProvidersAction`：
  - 进入置 `runningAction=true`，结束后复位；
  - action 成功 → 先刷新（单工具优先，再整页；未声明则不读）→ 再 `onSuccess(result)`；刷新失败由状态存根自己记录（整页 `errorMsg` 或单目标 `appErrors[target]`），不阻止/不跳过 onSuccess；
  - action 抛错 → `shared.ExtractErrorMessage(err, 指定 fallback 或「操作失败。」)` 交 `onError`，跳过刷新与 onSuccess；无 `onError` 时吞掉、不上抛；
  - 写后刷新静默、先刷新后回调、错误落位由调用方声明；单工具刷新不切整页 loading，整页重读也不闪整页 loading。

### 2.2 列表区与搜索

- 区块标题「聚合提供商」+ InfoTip：`提供商元数据与 API Key（明文）保存在 {configPath 或 providers.yaml}。官方 OpenAI / Anthropic 不在此纳管。`。
- 区块标题右侧动作区（列表上方）放搜索框与主按钮「新增提供商」（runningAction 时禁用）；页头右侧只保留「工具配置」。点击「新增提供商」重置表单进入新增流程。
- 搜索框（placeholder「搜索提供商」，Label「搜索提供商」）：按 `label / id / baseUrl / protocolLabel(protocol)` 拼接后小写 trim 包含匹配；搜索词为页面局部状态，刷新页面重置，切换顶层页后重新加载。
- 列表表格以 provider.id 为稳定键；过滤后无结果：`没有匹配的提供商。`；无任何提供商：`还没有聚合提供商。点击「新增提供商」添加 OpenRouter、自建网关等。`。
- 表格式列表（`providers-table`）：单行表头 `providers-table-header`（提供商 / 协议 / Base URL / 模型 / Key / 已应用 / 操作，caption 弱化）+ 每个 provider 一行（`provider-card-{id}`，保留原 TestID 供既有交互测试），行间 hairline，整行 hover/active 高亮；不渲染卡片表面/阴影/网格。列宽用 flex 分配（提供商与 Base URL 可伸缩、协议/模型/Key/操作固定列宽），长值在单元格内单行尾省略 + 完整 Tooltip。
- 行内容：
  - 整行可点击打开编辑（runningAction 忽略点击）；提供商列上行为标题按钮（Label `编辑提供商：{label}`，disabled=runningAction，动作按钮阻止触发编辑，仅保留焦点环与禁用态、不叠加自身 hover/active 底色避免整行高亮内二次高亮），标题单行尾省略 + 完整 Tooltip；下行为 `ID：{id}`（等宽单行尾省略 + 完整 Tooltip）。
  - 协议列：`protocolLabel(protocol)`（caption 最多 2 行尾省略 + Tooltip）；Base URL 列：`{baseUrl}`（等宽最多 3 行尾省略 + Tooltip）。
  - 模型列：`{模型数} 个模型`（caption）；Key 列：「已设 Key」（`apiKey.trim()` 非空、applied 语义色）/「未设 Key」（muted）徽章。
  - 已应用列：`providerAppliedTargets(state, provider.id)` 非空（已应用 + 配置有偏差的受管条目，外部不计）→ 每个目标 chip（非 DSH 为 `appLabel`；DSH 显示 `appLabel · profile`，不带图标；按钮点击阻止冒泡并打开工具配置抽屉并定位对应目标卡片 `Ref.ScrollTo`，TestID 目标 key 后缀）；无 →「尚未应用到任何工具」；多 chip（含同一 DSH 的多个 profile）在列内自动换行，整行仍保持对齐。
  - 操作列（右对齐，固定宽）：「同步模型」按钮常驻（未应用也显示，仅禁用，不隐藏），disabled=runningAction 或该 provider 无可用同步目标（未应用 / 目标全部被阻断）；Tooltip：runningAction →「正在执行其他操作，请稍候。」；无可用目标 → buttonTitle（未应用 `尚未应用到任何工具。` / 全部阻断 `无法同步：…。`）；有目标不显示；点击打开同步弹窗。「应用到工具」次按钮（disabled=runningAction，先关闭工具抽屉再打开目标选择弹窗）。
- 列表行只展示由 `state` 与工具配置派生的持久状态（协议、Base URL、模型数、Key、已应用 chips 等），不放操作临时状态或结果徽标；同步成功由刷新后的列表状态表达，部分/全部失败汇总与 warnings 走应用内通知（见 §4.3）；操作结果错误与警告统一走应用内通知（常驻手动关闭）。
- 列表层不显示协议不兼容/无 Key 阻断；阻断在目标选择、应用、同步弹窗/按钮提示与域入口错误中呈现；漂移工具计入「已应用」chip，需进工具配置看「配置有偏差」；外部条目只在工具配置抽屉出现，不计入 applied、不计入同步候选、不计入替换列表。

### 2.3 协议兼容、阻断与状态判定（纯规则）

- `protocolCompatible(appState, provider)`：`supportedProtocols` 含 `provider.protocol`。
- `hasApiKey(provider)`：`apiKey` trim 非空。
- `applyPrerequisites(appState, provider)`（顺序）：
  1. 协议不支持 → `{appLabel} 不支持协议 {protocolLabel}。`
  2. 无 Key → `尚未设置该提供商的 API Key。`
- `applyBlockers(appState, provider, selectedModelIds)` = prerequisites + 若选中模型为空 → `至少选择一个模型。`；顺序固定；用于单工具应用弹窗（目标选择已过滤协议不兼容工具，协议项仅作通用规则保留）。
- 目标选择额外阻断：`providerApplyTargets` 先过滤 `protocolCompatible` 为 false 的工具（不展示、不进入勾选与批量），再对剩余工具计算 `blockers` = applyPrerequisites（协议项恒不命中）+ 若 `provider.models` 为空追加 `该提供商还没有模型。`；不检查默认模型/域能力（由业务域 `ValidatePlan` 兜底）。
- `providerAppliedTargets`：遍历 `state.apps`，每个 `(app, profile)` 目标有 `providerId` 等于该 provider 的管理条目（状态 applied/drifted；外部无 providerId 排除）即算已应用，顺序同 state.apps。
- `providerApplyTargetStatus`：每个目标取该 provider 的第一个 managed entry：status=drifted → `drifted`「配置有偏差」；有 entry 其他 → `applied`「已应用」；无 → `none`「未应用」。`replacedProviderLabels`：仅非 additive 工具，遍历该目标所有 `providerId` 非空且不等于当前 provider 的管理条目，映射到当前 providers 中 label（缺失回退 providerId）去重；additive 恒空。阻断时行动作按钮禁用并有 Tooltip/Label `「{动作}：{blockers 用空格连接}」`；无阻断按钮 disabled=runningAction。
- 工具行附加：entry 的 defaultModelId 存在显示 `默认 {modelId}`；configPaths 首个路径（Tooltip 展示全路径 ` · ` 拼接）；`协议支持：` + 支持协议中文以 ` · ` 连接或 `—`。
- 状态徽标文案：applied「已应用」、drifted「配置有偏差」、external「外部配置」；空 `$zero` 空串。
- 同步候选 `providerSyncApps(state, provider)`：遍历 state.apps，只收 `entriesForProvider(appState, provider.id)` 非空的目标（已应用/偏差；排除外部）；每项带 `{target, blockers: applyPrerequisites}`；不拦空模型目录。`providerSyncTargets(apps)`：targets=无阻断目标；skipLines=被阻断项 `「{targetLabel}（{blockers 拼接并去掉整体末尾中文句号}）」`（DSH 的 targetLabel 为 `DeepSeek Harness · profile`）；buttonTitle：apps 空 → `尚未应用到任何工具。`；targets 空 → `无法同步：{skipLines 用「；」连接}。`；否则空串。
- 模型能力三态：可空布尔字段 `supportsImages`、`reasoning` 用三态选项顺序「未设置 / 支持 / 不支持」↔ `nil / true / false`；`reasoning` 三态切换：未设置 → nil 且保留已有 `reasoningLevels`；支持 → true，若 levels 为空/nil 填默认 `[low, medium, high]`（已存在空数组 `[]` 不覆盖）；不支持 → false 且清空 `reasoningLevels=nil`；`reasoningLevels` 只在 `reasoning == true` 时可编辑；空等级集合保存为 nil（未设置，不写该元数据），非空保留（业务域排序去重）。
- 思考等级枚举及中文：`off` 无、`minimal` 最低、`low` 低、`medium` 中、`high` 高、`xhigh` 超高、`max` 最高；思考等级选择使用共享 `shared.MultiSelect`，选项固定声明序，每项 label `中文（wire）`、summary 中文标签；触发区摘要按 options 顺序 ` / ` 展示，空集合显示「未设置」；空集合回调写回 nil。
- `reasoningLevelOptions(appState, model)`：模型 `reasoningLevels` 为 nil/空 → 工具支持集全集；否则取工具支持顺序与模型声明集合的交集。
- `reasoningLevelChoices(appState, provider, selectedModelIds, current)`：additive 工具候选 = 工具支持全集（不因模型声明收窄），current 非空且不在集合时追加尾部；非 additive：仅取**被选中模型**（在目录匹配）各 `reasoningLevelOptions` 的交集（任一模型未约束视为全集）；无选中模型或模型不在目录 → 空集；current 非空且不在交集时追加尾部（目录收窄仍保留已写档位）。
- `reasoningEffortWrite(appState, level)`：取域下发的 `reasoningLevelWrites[level]`（方言写入值），无映射回退 level 枚举 wire 串本身（界面不复刻方言规则）；`reasoningEffortMappingText(appState)`：只列 `writes != level` 项以 `、` 连接（`${level}→${writes}`），全同名返回空串（不产生噪音）；`toolLevelOptions(appState)`：首项 `{value:"", label:"不设置（应用不改档位）"}` + 工具 supported 逐档 `${中文}（${wire}）` 或 `${中文}（${wire}，写入 ${writes}）`；支持集空只剩首项。
- `unwrittenModelFieldsText(appState)`：非空时显示 `「{appLabel} 不会写入这些模型元数据：{fields 用「、」连接}；在模型里填写的对应值不会应用到该工具。」`；空不显示。

## 3. 新增 / 编辑提供商弹窗

### 3.1 结构

- 打开：新增 → 空表单，creating=true，step=1；编辑 → 从 provider 生成表单，keyPresent=hasApiKey(provider)，creating=false，step=2（编辑态同时显示元数据与模型目录）。
- 标题：编辑「编辑提供商」；新增 step1「新增提供商」；新增 step2「新增提供商 · 模型目录」。关闭按钮 disabled=loading。
- 底部左侧仅编辑形态显示「删除提供商」危险按钮（disabled=loading），点击先关编辑弹窗再打开删除确认（取消删除不回编辑）；右侧主按钮：loading →「保存中…」（禁用）；否则新增 step1「下一步」、新增 step2「完成」、编辑「保存」。
- 新增第一步成功不关闭弹窗：写入保存后的真实 provider ID、重算 keyPresent、切到 step2；顶部提示 `提供商 {id} 已保存，请继续设置模型目录。`（第一步已落库；中途关闭/取消第二步不回滚）。step2 保存走 update 且要求至少一个模型。
- 顶部表单错误 `provider-form-error`；提交失败显示域入口错误并留在弹窗。

### 3.2 元数据表单（新增 step1 与编辑态）

| 字段 | 控件与规则 |
|---|---|
| 提供商 ID | 必填 `*`；InfoTip `唯一标识，保存后不可修改（纯本地标识，Key 存同一份 providers.yaml 的条目里）。只允许小写字母、数字和 -，不能以 reins- 开头。`；编辑/已保存态禁用；输入经 `normalizeProviderIdInput`（小写、`_`→`-`、删除非 `[a-z0-9-]`，不 trim/不删 `reins-`）；错误 `provider-id-error`，输入变化清错；界面必填，域入口校验空/字符集/`reins-` 前缀/创建冲突/更新不存在 |
| 名称 | 必填 `*`；Tip `提供商显示名，可随时修改。`；错误 `provider-label-error`，输入清错；域入口 trim 空 → `平台名称不能为空。` |
| 协议 | 下拉（stacked）：OpenAI Chat Completions (`openai_chat_completions`)、OpenAI Responses (`openai_responses`)、Anthropic Messages (`anthropic_messages`) 固定顺序；默认 Chat Completions；Tip `决定写入各工具时的接口形态。`；无字段校验错误；域内 YAML 解析非法协议整份失败 |
| Base URL | 必填 `*`；Tip `聚合提供商的 API 根地址，例如 https://openrouter.ai/api/v1。`；错误 `provider-base-url-error`，输入清错；界面仅非空，业务域要求 trim 后 `http://` 或 `https://` 前缀，否则 `Base URL 必须以 http:// 或 https:// 开头：{trimmed}` |
| API Key | 标签 `API Key（可选）`；`shared.SecretInput`：默认遮蔽、支持显示/隐藏切换且不改变值、切换按钮 Label 为显示密钥/隐藏密钥、disabled 随 loading；显隐切换经 `Input.MaskedFunc` 原地更新遮蔽态，不重建输入框、不丢焦点与光标；InfoTip 动态：新建 `明文写入 providers.yaml，不加密；留空表示不设置。`；编辑且已设 `当前已存 Key（明文显示）；修改后保存将覆盖，清空保存即删除。`；编辑未设 `未设置。填写后随保存明文写入 providers.yaml。`；trim 为空保存即删除 Key；重新打开弹窗恢复遮蔽 |

- 界面校验 `validateProviderForm`：
  - `providerId = normalizeProviderIdInput(form.providerId.trim())` 空 → `请填写提供商 ID。`；创建且现有 ID 含 → `该提供商 ID 已存在，请换一个。`（编辑自身不报冲突，ID 输入禁用）；
  - `label.trim()` 空 → `请填写名称。`；
  - `baseUrl.trim()` 空 → `请填写 Base URL。`；
  - 未允许空模型且模型数为 0 → `至少添加一个模型。`（新增 step1 allowEmptyModels=true）；
  - 不校验模型 ID 空/重复、URL scheme、`reins-` 前缀、思考等级（域入口报错显示表单错误）。
- `formToInput`：传原始 providerId（域入口归一化落盘并返回归一化 ID）、mode `create`/`update`、label、protocol、baseUrl、`apiKey`（trim 空清除）、models 映射（id 原始、label 原始、contextWindow/maxOutputTokens 使用 `*int64`、supportsImages/reasoning 为三态值、reasoningLevels 空写 nil）。上下文窗口/最大输出用 `shared.NumberField`（包装 `base.NumberInput`，支持可空值）：空保持 nil（不写 0）；非数字输入不保留；负数在提交时收敛到 0；按整数吸附。
- 保存失败：留在弹窗；域入口返回归一化 provider ID，创建 step1 保存它。

### 3.3 模型目录编辑

- 标题「模型目录」+ InfoTip `元数据（上下文窗口、最大输出、图像、思考等级）会随应用写入目标工具；缺失时对应工具可能展示能力警告。`；右侧「从提供商拉取」主色按钮（与「新增提供商」同色）与「手工新增」次按钮（loading 禁用）；`provider-models-error` 显示在标题行（模型数 >0 时清错）。
- 模型行：每行稳定 `rowKey`（全局递增 `model-N`，不以模型 id 作为 key；避免改 id 时组件重建），默认全部收起；打开编辑弹窗清空展开集合；折叠行是可聚焦按钮（RoleButton + 展开态），点击/Enter/Space 切换，chevron；标题显示 `row.ID != "" ? row.ID : "未命名模型"`（不显示 display label）。
- 行尾操作（折叠与展开一致，放在 item 行最右侧，不进入展开编辑区）：能力摘要 chips 右侧依次为「自动补全」次按钮（providerId 或 row.ID trim 为空时禁用并 Tooltip `请先填写提供商 ID 与模型 ID。`；点击打开 models.dev 补全弹窗）与「移除」危险小按钮（移除行无确认；若该行打开着补全弹窗先关闭之）。
- 折叠摘要 chips（`formatTokens`：nil/非有限/≤0 不显示；<1000 原数字；≥1000 千分位整数直接 K（128000→128K）、小数保留 1 位 K（1500→1.5K））：`上下文 X`；`输出 X`；`supportsImages == true` → `图像`，false → `不支持图像`，nil 无；`reasoning == true` 时有等级 → `思考 {中文用/连接}`，无等级 → `推理`；false → `无推理`；nil 无。
- 展开编辑行：从模型 ID 标题文字左缘开始缩进（对齐 `ui.ListRow` 标题：行内边距 8 + leading 槽 18 + 间距 8 = 34pt；编辑器左右内边距 34/8），不贴齐行或 chevron 左缘；模型 ID / 显示名 输入；上下文窗口 / 最大输出数字输入框（`shared.NumberField`，空保持空并在保存时写 nil；非数字输入不保留；Min 0，整数吸附）；能力三列：图像输入三态下拉、推理能力三态下拉（带上述 toggle 规则）、思考等级 `shared.MultiSelect`（disabled 当 loading 或 reasoning != true）；展开区不再放模型行操作按钮。
  - 空目录：`还没有模型。可以从提供商拉取，或手工新增。`（内联，不用大虚线空态）。
- 拉取回填：拉取弹窗确认模型后合并：按 trim 后 id（大小写敏感）与已有及本批前项判重；新增行以 `emptyModelForm(id)` 叠 `{id, label: name 或 id}`；skipped 非空弹确认弹窗：eyebrow「模型目录」，标题「部分模型未加入」，描述 `以下模型已在模型目录中，已自动忽略：{ids 用「、」连接}。`，确认「知道了」；关闭/确认清空 skipped 并关闭拉取弹窗。
- 手工新增回填：追加新行并关闭手工弹窗；display label 空由域入口保存时回落 id；数字字段空值归一为 nil。
- models.dev 回填：只填空缺（对应值仍为 nil；不覆盖已有值含 0/false/空数组）：contextWindow、maxOutputTokens、supportsImages、reasoning、reasoningLevels；按 rowKey 找当前行，关闭弹窗；行已移除则只关不回填。

### 3.4 子弹窗

**手工新增模型**
- 弹窗 eyebrow「手工新增」/标题「新增模型」/主按钮「加入」；打开重置草稿为空/nil、关闭 models.dev、清重复确认与字段错误；模型 ID 变化清 ID 错误。
- 字段：模型 ID（AutoFocus；错误 `manual-model-id-error` + 关联）→ 空提交 `请先填写模型 ID。`；显示名；「自动补全」次按钮（providerId 或 id 空时禁用+Tip `请先填写提供商 ID 与模型 ID。`）；提示段落同编辑弹窗 InfoTip 语义；上下文窗口/最大输出数字输入框（`shared.NumberField`，空保持空、非数字不保留、Min 0）；图像输入三态；推理能力三态与思考等级；models.dev 补全只填空缺。
- 提交查重：trim 后精确、大小写敏感 → 弹确认 eyebrow「模型目录」/标题「模型 ID 已存在」/描述 `「{id}」已在当前模型目录里，请换一个 ID，或直接编辑已有条目。`/确认「知道了」；否则以 `{id(trim), label(trim), contextWindow, maxOutputTokens, supportsImages, reasoning, reasoningLevels}` 加入当前目录（空数字归一为 nil）。

**从提供商拉取模型**
- eyebrow「从提供商拉取」/标题「选择要加入的模型」/主按钮 `加入已选（N）`（disabled=fetching 或 N=0）；用表单当前未保存的 protocol/baseUrl(trim)/apiKey(trim) 直连拉取，不读已保存 providers.yaml。
- 打开即清空 models/fetchedUrl/attempts/selectedIds/errorText 并发起 `FetchProviderModelsDirect`；fetching 显示「拉取中…」；结果先取 `attempts`：
  - 返回 `error` 非空 → 失败态：`shared.LoadErrorBox`（fallback `拉取模型列表失败。`）带重试，下方 attempts 非空时显示 `实际请求（N 次）` + 逐项 `GET {url}`（等宽换行）与描述：`status == 0` → `detail` 或 `未收到响应`；否则 `HTTP {status}`（有 statusText 追加空格与它）+ 有 detail 时 ` · {detail}`；失败列表无固定内部高度，随弹窗唯一滚动区滚动；无 attempts 时只有错误条；
  - 成功 → 吸顶条 `拉取地址：{fetchedUrl}`（实际命中候选 URL，可能是 `/v1/models`、`/models`、去 `/anthropic` 回退）；成功但 models 为空显示「提供商返回了空的模型列表。」+ 重试按钮；非空显示 `ModelSelectionList`：items `{id, name, disabled=已在当前目录, disabledText:"已在模型目录"}`，空态「提供商返回了空的模型列表。」；确认只返回勾选且不在已有目录中的 FetchedModel（按拉取列表顺序、去重），父层合并后再判重并弹 skipped。
- 输入失败由域入口 error 返回（空 Key → `请先填写 API Key，再拉取模型列表。`；空 URL → `请先填写 Base URL，再拉取模型列表。`）只显示错误条，无 attempts。域返回的结果错误（网络/HTTP/非 JSON/缺 data）走返回值 `error` 并保留 attempts；attempts detail/响应体摘要按原文展示（不做 Key 脱敏），界面原样显示/不二次替换。
- 域拉取候选：anthropic（`UsesAPIKeyHeader`）base 以 `/v1` 结尾只试 `{base}/models`，否则 `{base}/v1/models`、`{base}/models`，头 `x-api-key` + `anthropic-version: 2023-06-01`；其他协议 `{base}/models` + `Authorization: Bearer key`；base 以 `/anthropic` 结尾额外追加 `{root}/models`（Bearer）；HTTP client 由应用层注入以跟随系统代理；超时 10s；仅 404 且有下一候选才继续；每次 attempt 带 status/statusText/detail（body head 限 4KB、单行化、截断 1000 字符、空显示 `（响应体为空）`，不做 Key 脱敏）；传输失败 detail `未收到响应：请求超时` / `连接失败`；成功解析支持顶层数组或 `{data:[...]}`；对象无 data 提取 upstream 错误摘要（`error.code`/`message`/`msg` 等截断 200 runes 加 `…`，空则 `无法从返回中识别错误原因。`）且有下一候选时可继续；只有 id 非空对象的模型保留，name 取 display_name/name，按 id 稳定排序去重；错误文案：`模型列表请求失败：HTTP %d %s`、`请求模型列表失败：{url}`、`读取模型列表响应失败：{url}`、`模型列表返回的不是 JSON：{url}：{detail}`、`模型列表返回缺少 data 字段：{detail}`、`模型列表返回格式无法识别。`、`模型列表返回缺少 data 字段：...` 等；成功 attempts detail `返回 N 个模型` 且 URL 非空；失败 URL/Models 为空。

**models.dev 补全**
- eyebrow「从 models.dev 补全」；标题候选态 `「{modelId}」有多个匹配来源`，否则 `「{modelId}」`；操作主按钮「使用该来源补全」（仅候选态可用）；每次打开更新状态并先作废旧请求再请求；打开即清 candidates/selected=0，调 `FetchModelsdevCatalog(providerId, modelId)`（`forceRefresh=false`）；结果：`exact && meta` → 直接回填空缺并关闭弹窗（不展示选择界面）；否则 candidates 非空进入候选态；not_found/空候选进入空态；失败 fallback `models.dev 查询失败。`；过期/关闭后响应丢弃；loading「获取数据中…」；候选吸顶提示 `models.dev 返回多个匹配，请选择实际的来源提供商；确认后预填该行的空缺元数据。`；radio 列表文本 `${candidate.provider} · ${candidate.modelId}` + 可选 ` · ${candidate.label}`，默认索引 0；确认取候选 meta 回填并关闭；空态：有错误 → LoadError 带重试；否则 `models.dev 未找到该模型。` + 次按钮「重试」（重试仍 forceRefresh=false，24h 缓存内可能仍返回缓存；强制刷新能力仅域参数，UI 无入口）；业务域：目录 `https://models.dev/api.json` 缓存 `<appDir>/modelsdev-cache.json` TTL 24h、超时 45s，HTTP client 由应用层注入以跟随系统代理，forceRefresh 绕过缓存并写新缓存；匹配先完整 modelID 与首个 `/` 后 bareID 在同名小写 provider 下查找，否则遍历全库收集候选；恰好 1 个候选按 exact+meta 返回；多候选排序；`limit.context/output` 仅存在时给指针；`supportsImages` 按 `modalities.input` 数组是否含 `image`（非数组 nil）；`reasoning` bool；`reasoning_options` 字符串数组或 `{values:[]}` 兼容，值按写入形态归一（`none`→off、`off` 不当写入形态丢弃、未知丢弃）、排序去重、非空才给。

## 4. 应用到工具与同步

### 4.1 应用到工具选择

- eyebrow「应用到工具」；标题 `应用 {provider.label} 到工具`；说明 `选择一个工具进入模型选择。`；操作区取消 + `批量应用所选（N）`（disabled=loading 或 N=0）。每个目标按 `(app, profile)` 独立成行；目标行 Checkbox 内工具名前显示对应工具图标（`shared.AgentIcon`，TestID `apply-target-agent-icon-{targetKey}`）；DSH 行固定带仅含 profile 名的 profile tag（TestID `apply-target-profile-tag-{targetKey}`）。
- loading →「读取中…」；无 targets → `还没有可应用的工具。`；否则逐目标行（顺序 state.apps，**协议不支持当前提供商的工具直接过滤不展示**，不进入 targets/勾选/批量；同一 DSH 的多个 profile 各占一行）；
  - 多选 Checkbox（Label `选择 {targetLabel}`，TestID `apply-target-check-{targetKey}`，disabled=loading 或 blockers 非空；选中集合按 targets 顺序重建，打开时清空；选中该行即选中对应 profile）；
  - 目标名；DSH 固定显示仅含 profile 名的 profile tag；模式徽标 additive「多提供商并存」/单活动「单活动提供商」；非 additive 且 replacedProviderLabels 非空 → 警告徽标「将替换」+ Tooltip `当前提供商：{labels 用「、」连接}`；
  - 状态徽标 applied「已应用」/drifted「配置有偏差」/none「未应用」；
  - 动作按钮（applied/drifted「调整」，none「应用」，TestID `apply-target-action-{targetKey}`；disabled=loading 或 blockers 非空）；Tooltip blockers（协议不支持的目标已隐藏，展示行的 blockers 为无 Key / 空目录等）空格拼接，blocked 时 Label `${动作}：${blockers 空格拼接}`；点击进入单工具应用弹窗（目标选择器保留在下层，携带该目标的 profile）；
  - 附加信息 defaultModelId / 首个 configPath（Tooltip 全部路径 ` · `）/ 协议支持列表（中文 ` · ` 或 `—`）；
  - 批量按钮仅将当前仍无阻断且勾选的目标打开批量同步弹窗（mode=apply），目标选择器保持在下层，关闭上层回到目标选择器。
- 弹窗嵌套顺序：从工具抽屉打开目标选择器前先关闭抽屉；应用弹窗/批量弹窗关闭后回目标选择器；目标选择器关闭才退出；弹窗叠放按打开顺序（见 shared-ui）。

### 4.2 单工具应用弹窗

- eyebrow「应用到工具」；标题 `应用 {provider.label} 到 {targetLabel}`（DSH 含 profile，如 `DeepSeek Harness · web`）；关闭 disabled=loading；主按钮 `应用`（loading「应用中…」，Busy 保留宽度）；操作结果错误走应用内错误通知 `provider-apply-error`，弹窗内不预留错误位。
- 打开初始化：作废预览；清预览/字段状态；`preview=nil`；`initialApplySelection(appState, provider)` → selectedModelIds/defaultModelId/defaultReasoningLevel（默认控件隐藏但值保留）；打开即自动预览。
- `initialApplySelection`：
  1. 已写入模型 = 该工具中该 provider 管理条目 `modelIds` 并集（保持顺序去重）∩ 当前 provider 目录（丢弃已下架）；非空沿用；为空则预选整目录（顺序）；
  2. current 默认模型 = 第一个有 defaultModelId 的条目的值；经 `defaultModelInSelection` 不在已选集合则顺延第一项（空集 `""`）；
  3. 默认思考等级 = `appState.defaultReasoningLevel`，仅当工具 supportedReasoningLevels 包含该值保留，否则 nil；
  4. appState 缺失视为无 applied：整目录、默认首项、level nil；目录空则空选择/`""`。
- 提示：additive → `该工具支持多个聚合提供商并存，本次应用只新增/更新本提供商的条目。`；非 additive → `该工具只保留一个活动聚合提供商，本次应用会替换旧提供商的配置。`；`unwrittenModelFieldsText` 非空显示；`appState.applyNotes` 逐条显示在变更预览对应 agent 分组名之后（TestID `diff-apply-note-{targetKey}`，Codex 为 `已运行的 Codex 不会自动读取本次变更：请完全退出 Codex 后重开；仍未生效时执行 codex app-server daemon restart（Codex 0.159 起模型目录由后台守护进程缓存）。`），不在弹窗顶部显示；固定说明：不支持逐模型思考等级的工具为 `本次只更新模型选择，不改默认模型与默认思考等级；需要切换默认设置请到「工具配置」。`，支持的工具为 `本次更新模型选择与各模型的默认思考等级，不改默认模型；需要切换默认模型请到「工具配置」。`。
- 逐模型默认思考等级：仅目标工具 `appState.perModelReasoning=true`（Codex/Claude Code/OpenCode/Pi/Grok Build）时，模型选择列表每一行在 Checkbox/模型名后面直接内联 Select（TestID `provider-apply-model-reasoning-{modelId}`，同一行紧邻模型），不在下方另起区域；列表下方灰色提示 `provider-apply-model-reasoning`：`每个模型的默认思考等级会写入 {appLabel}；默认取模型支持的最高档。`；选项 = 模型 `reasoning_levels`（未声明时取工具 `supportedReasoningLevels`）∩ 目标中所有 `perModelReasoning=true` 工具的 `supportedReasoningLevels` 交集（不支持的思考等级不展示/不可选）；显式 `reasoning=false` 或显式空等级集不渲染该 Select；默认值为选项最高档；修改后自动重预览并影响输入 `modelReasoningLevels`。不支持的 DSH/ZCode 不渲染 Select 与提示。
- 阻断 `applyBlockers(appState, provider, selectedModelIds)`：协议/Key/空选（无空目录阻断那个由目标选择/同步用）；红色列表逐条展示；注意无 Key 时仍会发预览，预览可能报域入口 Key 错误。
- 默认思考等级不兼容（工具不支持 / Grok 默认模型不推理或档位不在模型菜单）不再阻断：业务域把它降级为 `previews[*].warnings`（UI 发应用内警告通知，常驻手动关闭），优先降到受支持的最近低档再写入，没有更低可用档位才跳过写入；预览成功、确认可用，已有配置中的默认档不被清空。
- 模型列表 `ModelSelectionList`（关闭重开重置搜索态）：items = provider.models（id + label）；loading=runningAction；空态 `该提供商还没有模型。`；勾选按目录顺序归一；选择变化联动 `defaultModelId = defaultModelInSelection(defaultModelId, ids)`。
- 输入组装 `providerApplyInput(appState, provider, target, selection)`：返回 `{providerId, app, profile, modelIds, defaultModelId, defaultReasoningLevel, modelReasoningLevels, preserveDefaultModel: true}`；`modelReasoningLevels` 按已选模型过滤（包含每个已选模型键，空字符串表示不设置）；additive 工具强制用 `appState.defaultReasoningLevel`（忽略 chosen）；非 additive 仅当 chosen 非空、appState 存在且 `reasoningLevelChoices` 包含 chosen 时保留，否则 nil；appState 缺失 level nil；不校验 modelIds 是否在目录（业务域 ValidatePlan）。`preserveDefaultModel` 含义：自动应用/同步只更新模型选择，additive 工具当前默认模型属于其他条目（其他提供商或外部配置）时保留不覆盖；工具当前没有默认模型或本次移除了当前条目的默认模型时，才按 `defaultModelId`（已选首项）写入。
- 自动预览：输入键变化或打开时发起 `PreviewProviderApply(input)`；latest-wins 丢弃过期响应；关闭/重开作废在途预览；失败清空预览并显示 LoadError 可重试。显示：错误 → `shared.LoadErrorBox` retrying=previewLoading 重试；有预览或 loading 时标题 `变更预览`；loading 文案已有预览 →「预览更新中…」，否则「生成预览中…」；能力警告不占弹窗内槽位，非空时发应用内警告通知 `provider-apply-warnings`（常驻手动关闭），预览/选择变化后 warnings 变空、预览失败或取消关闭弹窗时关闭该通知，确认成功按合并结果重发（见下），`diffPreview` 只展示文件 diff。
- 确认可用性：`!loading && blockers 为空 && preview 非空 && !previewLoading`；点击确认：调用 `ApplyProviderToApp(input)`（只刷新该目标卡片 `GetProviderAppState(app, profile)`；成功关闭弹窗，并把预览 warnings 与返回结果的 warnings 合并去重后发 `provider-apply-warnings` 通知（常驻手动关闭）；失败弹窗保持、确认恢复可重试，错误走应用内错误通知 `provider-apply-error` 手动关闭，弹窗内不预留错误位）；取消关闭清预览/字段状态。切换目标工具时表单/预览随之重置。

### 4.3 同步模型 / 批量应用

- 入口：
  - `sync` 模式：列表行「同步模型」→ `providerSyncTargets` 重算；targetApps=targets；skipLines；initialSelectedIds=`initialSyncSelection(state, provider, targets)`（仅参与工具中该 provider 管理条目 modelIds 并集 ∩ 目录；空则回退整目录顺序 ID）；
  - `apply` 批量模式：目标选择器批量按钮 → targetApps=所选无阻断工具；skipLines 空；initialSelectedIds=provider.models 全部 ID。
- eyebrow/标题：sync「同步到工具」/`同步 {provider.label} 的模型目录`；apply「应用到工具」/`应用 {provider.label} 到所选工具`；确认按钮 sync「确认同步」/apply「确认应用」（loading 同步中…/应用中…）；关闭 disabled=loading；操作结果错误与警告走应用内通知（常驻手动关闭），弹窗内不预留错误/结果位。
- 目标展示：弹窗正文顶部 `provider-sync-targets` 用自动换行的 UI chip 展示参与的目标工具（按 targetApps 顺序；每项 `provider-sync-target-{targetKey}` 显示 16pt 工具图标 `provider-sync-target-agent-icon-{targetKey}` + `target.label()` 文本，DSH profile 显示 `DeepSeek Harness · profile`），不再在顶部说明文字里罗列 agent 名称。
- 说明提示：顶部目标 chip 下方仅保留未参与同步/应用的 skipLines 说明（`未同步：{skipLines 用「；」连接}。`，apply 为 `未应用：...`；无则不留空行）；写入/移除与默认设置语义、逐模型默认思考等级提示合并为模型列表下方唯一一条灰色文案（TestID `provider-sync-hint`，只显示一次）：`勾选的模型会写入并保留在{scope}的本提供商条目里，未勾选的会被移除；` + 若有目标 `perModelReasoning`：`{scope}的默认模型保持当前值，默认思考等级按下方模型设置写入。` 否则 `{scope}的默认模型与思考等级保持当前值。`（sync scope=`各工具`，apply scope=`所选工具`），紧接着按目标能力追加：全部支持 → `每个模型的默认思考等级会写入 {supportedLabels}；默认取模型支持的最高档。`，混合目标 → `每个模型的默认思考等级只对 {supportedLabels} 生效；{unsupportedLabels} 不支持按模型设置默认思考等级，设置对它们无效。`，无支持目标不追加逐模型句；`appState.applyNotes` 不放在顶部，而是在变更预览对应 `(app, profile)` 分组头 agent 名后逐条显示（`diff-apply-note-{targetKey}`，Codex 提示同理）；不显示额外的预览操作提示行（变更预览区自动生成）。
- 逐模型默认思考等级内联设置：只要 targetApps 中至少一个工具 `perModelReasoning=true`，模型选择列表每行在 Checkbox/模型名后面直接内联 Select（TestID `provider-sync-model-reasoning-{modelId}`，同一行紧邻模型），否则不渲染；选项/默认值规则同单工具应用；提示文案并入模型列表下方唯一的 `provider-sync-hint`（规则见上）；修改某模型等级会更新 `syncModelLevels` 并自动重新预览；不支持逐模型设置的目标仍收到 `modelReasoningLevels`，由业务域适配器忽略（无效果）。
- 模型列表 `ModelSelectionList`（关闭重开重置搜索态），items provider.models（id+label）；loading=runningAction；空态 `该提供商还没有模型。`；选择为空显示阻断 `至少选择一个模型。`。
- 自动预览：selection 变化或打开时调用 `runPreview`：若未打开、state 为空、targetApps 为空或 selectedIds 为空 → 作废并清空 previews；否则并行调用各目标 `PreviewProviderApply(providerSyncInput(state, provider, target, selectedIds, modelLevels))`，结果按 targetApps 顺序存入 previews；失败清空 previews、关闭警告通知并显示 LoadError 重试；过期丢弃。显示：previewError → LoadError 重试；`previews` 非空或 loading 时标题 `变更预览`；loading 文案同应用弹窗；能力警告不占弹窗内槽位，非空时发应用内警告通知（`provider-sync-warnings`，多目标时每条前缀 `{targetLabel}：`，常驻手动关闭），预览/选择变化后 warnings 变空或取消关闭弹窗时关闭仅由预览产生的通知（含执行结果 warnings 的保留到手动关闭，重新打开/下次同步后按新预览更新），`diffPreview` 按多 app 分组展示文件 diff。
- 某目标默认思考等级不兼容时只记入该目标 preview 的 warnings（UI 发应用内警告通知，常驻手动关闭），并按同样规则降档或跳过；不阻断该目标或其他目标的同步/批量应用。
- `providerSyncInput(state, provider, target, modelIds, modelLevels)`：用 `initialApplySelection(findAppState(state, target), provider)` 取 current defaultModelId/defaultReasoningLevel；返回 `{providerId, app, profile, modelIds, defaultModelId: defaultModelInSelection(current.defaultModelId, modelIds), defaultReasoningLevel: current.defaultReasoningLevel, modelReasoningLevels: modelReasoningLevelsForIDs(modelLevels, modelIds), preserveDefaultModel: true}`；默认模型规则：当前默认仍在勾选列表则保持；当前为空或本次被移除（不在新选择内）时顺延为已选首项（空选择 `""`）；additive 工具当前默认属于其他条目时业务域按 `preserveDefaultModel` 保留不覆盖。默认档位保持（工具不支持已为 nil；目录收窄仍保留已写档位；additive 同样保持工具当前默认）。
- 确认可用性：`!loading && selectedIds 非空 && previews 非空 && !previewLoading`；点击确认：
  1. 取当前 provider/state；复制 targets 与 skipLines；verb = apply→应用，sync→同步；
  2. worker 内按目标顺序串行 `ApplyProviderToApp(providerSyncInput(state, provider, target, selectedIds, modelLevels))`；每个目标独立处理错误：成功记录 targetLabel 并收集返回 `ProviderMutationResult.Warnings`（多目标加 `{targetLabel}：` 前缀），失败记录 `${targetLabel}：${ExtractErrorMessage(err, "${verb}失败。")}`；返回 `{synced, failures, warnings}`；
  3. 整页重读在 onSuccess 之前；onSuccess：failures 为空时关闭 syncDialog（成功由刷新后的列表状态表达，不额外提示），并把预览 warnings 与结果 warnings 合并去重后发 `provider-sync-warnings`（常驻手动关闭）；failures 非空时保持弹窗打开，将 `providerSyncResultText(synced, failures, skipLines, verb)` 发应用内错误通知 `provider-sync-error`（常驻手动关闭），合并后的 warnings 发 `provider-sync-warnings` 且结果 warnings 保留到手动关闭或下一次同步操作，并刷新预览（可重试或关闭）；弹窗内不预留错误位；
  4. onError（仅外层意外错误传出，如整体动作异常）：同样发应用内错误通知 `provider-sync-error`，保留选择与说明可重试；普通逐工具写入失败不走外层 error，而是汇总到结果句通知（部分失败保持打开、不回写列表）。
- `providerSyncResultText(synced, failures, skipLines, verb)`：done=已同步到/已应用到；none=没有可同步的工具/没有可应用的工具；skipped=未同步/未应用；parts 依次为：首个（synced 非空 → `「{done} {synced 用「、」连接}」` 否则 none）+ skipLines 非空 → `「{skipped}：{skipLines 用「；」连接}」` + failures 非空 → `「失败：{failures 用「；」连接}」`；最后用 `；` 连接各部分并加 `。`。结果示例：`已同步到 Codex、ZCode；未同步：Claude Code（未设 API Key）；失败：Grok Build：连接超时。`；`没有可同步的工具；未同步：…。`（用于部分失败时应用内错误通知的文案）

### 4.4 工具配置抽屉

- 外壳：按是否打开挂载/卸载；eyebrow「应用到工具」、标题「工具配置」；底部「关闭」次按钮；宽可重设计；runningAction 期间关闭按动作安全处理。
- 说明段语义：反读各工具全局配置文件；`reins-` 前缀条目按 providers.yaml 归类「已应用 / 配置有偏差」，其余按外部配置展示；已应用条目可重新打开应用弹窗调整；默认模型与思考等级在本页切换。DSH 按 profile 拆成多张独立卡片（`tool-card-{targetKey}`），每张卡片头固定显示仅含 profile 名的 profile tag，卡片内条目/默认设置 TestID 也使用 `{targetKey}`，搜索也匹配 profile。
- 工具栏（state 存在时）：随正文正常滚动（不吸顶，避免滚到底部时出现空白条）；搜索（Label「搜索工具配置」，placeholder「搜索提供商、注册键、模型或路径」）；状态筛选组（Label「按状态筛选」）：全部/已应用/配置有偏差/外部配置（对应 all/applied/drifted/external），当前项选中态。
- 搜索规则：工具匹 haystack = appLabel + profile（如有）+ configPaths + supportedProtocols 中文 protocolLabel；条目匹 haystack = entryProviderLabel 或空、key、label、baseUrl、defaultModelId、modelIds、notes、protocolLabel（非空）；小写包含 query。`entryProviderLabel`：有 providerId → 当前 state.providers 匹配 label（实时当前 label），找不到回退 entry.label，再回退 nil。
- 过滤：每工具先按状态过滤 entries（all 不过滤）；query 非空保留 `matchedByTool 或 entryMatches`；工具保留条件为 `无活跃过滤 或 entries 非空 或（matchedByTool 且 status 为 all）`；`有活跃过滤 = query trim 非空 或 status 非 all`。空态：loadingState → 读取中…；state 且 filteredTools 空 → 有活跃过滤时显示「没有匹配的工具配置。」，否则显示「还没有可查看的工具配置。」；state 空且非 loading/无错误时正文空（工具栏不渲染）。
- 工具列表行（`tools-cards` 内每个目标一段无卡片表面列表分段 `tool-card-{targetKey}`（非 DSH 与旧 `tool-card-{app}` 相同），Ref 用于 focus 滚动；段间唯一一条全宽 hairline `tools-divider-{i}`；段内默认设置/元信息不画线，条目的紧凑表格相对工具头缩进 12pt（1 字符）且在缩进区域内允许表头下与行间 hairline（最后一行不加）；每段上下 16pt 留白，工具头左侧工具图标 + 名称 + 行为说明 `?`（hover 展示），右侧模式徽标）：
  - header：工具名前显示对应工具图标（`shared.AgentIcon`，16pt，TestID `tool-agent-icon-{targetKey}`），其后工具名 `appLabel(app)`；DSH 紧邻显示仅含 profile 名的 profile tag（`tool-profile-tag-{targetKey}`）；`behaviorNotes` 非空时 `?` 图标（Label `${工具名} 行为说明`，CircleQuestionMark 图标）hover Tooltip 直接展示 notes（换行连接，`tool-help-bubble-{targetKey}`），不打开二级弹窗；模式徽标（additive 多提供商并存/单活动提供商）；工具头不显示条目计数（移到条目标题行）。
  - 默认设置组：
    - 默认模型下拉：value `toolDefaultModelValue(appState)`，options `toolDefaultModelOptions(appState, state.providers)`，placeholder「未设置」，disabled=runningAction 或 options 空，Label「默认模型」；支持搜索（`Searchable`，搜索框 placeholder「搜索模型」、无匹配「没有匹配的模型。」）；变更 → `toolDefaultModelInput`。
    - 默认思考等级下拉：仅 `supportedReasoningLevels` 非空渲染；value `toolDefaultReasoningValue`（`defaultReasoningLevel` 或空串），options `toolLevelOptions(appState, providers)`（首项「不设置（应用不改档位）」始终可选 + 工具 supported 各档中文（wire）及可选写入映射；按当前默认条目的默认模型匹配能力：找到该 provider/model 时，模型 `reasoning=false` 或 `reasoning_levels` 不含的档位标记 disabled 不可选，模型无等级元数据/缺失时回退工具 supported 全可选；当前值不在 supported 集合时在末尾追加禁用选项（label 中文（wire），未知标签回退 wire），保证下拉框如实显示当前值且不可重新选择）；disabled=runningAction 或无当前默认条目；Label「默认思考等级」；变更 → `toolDefaultReasoningInput`（无当前默认条目返回 nil 不动）。
  - 默认设置规则（迁 Go 单测）：
    - `toolDefaultModelOptions(appState, providers)`：遍历受管条目，跳过无 providerId 或 modelIds 空的条目；每个 modelId 一候选 `{value: [providerId, modelId] 的 JSON 编码, label: 「{provider.label 或 providerId} · {model.label 或 modelId}」, providerId, modelId, modelIds 副本}`；即使 provider 已删/模型不在当前目录也照常出候选（label 回退）；重复 provider+model 可出现重复 value；
    - `currentDefaultEntry(appState)`：第一个 `providerId && defaultModelId` 的条目；
    - `toolDefaultModelInput(appState, option)`：`{providerId: option.providerId, modelIds: option.modelIds, defaultModelId: option.modelId, defaultReasoningLevel: appState.defaultReasoningLevel}`（只重写该模型所属条目，其他条目不动，档位保持当前工具默认）；
    - `toolDefaultReasoningInput(appState, value)`：写进当前默认条目 `{providerId, modelIds: entry.modelIds 或 [], defaultModelId: entry.defaultModelId, defaultReasoningLevel: value == "" ? nil : value}`；无当前默认条目返回 nil；
    - `toolDefaultModelValue` 当前默认 value 或空串；`toolDefaultReasoningValue` raw level 或空串。
  - 提交 `saveToolDefault(target, input)`：调用 `ApplyProviderToApp({...input, App: target.App, Profile: target.Profile})` 并按 `ReloadTarget` 单目标刷新；成功由刷新行表达，返回的 warnings（含默认档自动降档/跳过说明）发应用内警告通知 `provider-tool-default-warnings-<targetKey>`（常驻手动关闭）；失败发应用内错误通知 `provider-tool-default-error-<targetKey>`（常驻手动关闭），不改动卡片默认值；不再在卡片内预留错误/警告槽位。
  - 工具元信息：配置路径（configPaths 每个路径，Tooltip 全路径、等宽）；支持协议（中文 ` · `）；`reasoningEffortMappingText` 非空显示「思考等级」+ 映射文本（只列 writes != level 如 `max→xhigh、off→none`）。
  - 状态语义：工具配置抽屉/编辑表单保留字段校验、表单字段错误与读取/刷新失败 LoadError；操作结果类错误（删除/移除/默认保存等）与警告走应用内通知；添加/更新保存失败仍作为表单级保存错误原位保留在编辑弹窗顶部 `provider-form-error`（弹窗保持可重试）。确认弹窗（删除提供商/移除应用）失败时弹窗保持、按钮恢复可重试，错误通知 `provider-delete-error`/`provider-remove-error` 常驻手动关闭；工具抽屉默认保存失败通知 `provider-tool-default-error-<targetKey>`，成功返回的 warnings 通知 `provider-tool-default-warnings-<targetKey>`（常驻手动关闭），成功由刷新行表达；不再在卡片/按钮旁预留错误或警告槽位。
  - 条目紧凑表格（每行 key `${targetKey}-${entry.key}`；表格前始终显示与工具头对齐（不缩进）的标题 `tool-entries-title-{targetKey}`：有条目时为「已配置供应商：」（正文色 Text）+ 右侧条目计数（筛选激活时「N 个匹配条目」否则「N 个条目」），无条目时只写「未配置供应商」且下方表格整体隐藏（不显示「无提供商」）；有条目时标题下先显示无卡片表头 `tool-entries-header-{targetKey}` 列 提供商 / 协议 / 地址 / 模型 / 操作（协议与地址同列；模型列略宽且允许换行），列宽与行共用 `toolEntryTableColumns` 网格；表格本体相对工具头缩进 12pt，在缩进区域内表头下与行间允许 hairline、最后一行不加，工具之间的分隔仍是唯一的全宽 hairline）：
    - 提供商列（`tool-entry-provider-{targetKey}-{key}`）：提供商主名称（外部条目 → `entry.label` 或「外部配置」；其他 → `entryProviderLabel(entry)` 或 `entry.key`；单行尾省略并保留完整 Tooltip）；完整名称 Tooltip 只包名称文字（`tool-entry-name-bubble-{targetKey}-{key}`），notes 非空时名称右侧显示 `?`（`tool-entry-help-{targetKey}-{key}`），hover Tooltip（`tool-entry-help-bubble-{targetKey}-{key}`）用换行连接展示该条目的原始 notes 提示；两个气泡互斥触发，悬停 `?` 不弹名称 Tooltip；无 notes 不显示该问号；+ drifted 徽标「配置有偏差」；其下仅显示等宽注册键（primary 不等于 key 时，带 Tooltip），notes 不再平铺在行内；地址列（`tool-entry-address-{targetKey}-{key}`）：协议（非空 protocol → protocolLabel，否则 `—`，最多 2 行尾省略）与 baseUrl（存在时等宽最多 3 行尾省略 + Tooltip）上下同格；模型列（`tool-entry-models-{targetKey}-{key}`）：modelIds 非空 → 每个模型按顺序如实显示 `{modelId}（{思考等级中文}）`（仅 entry.modelReasoningLevels 实际配置了该模型等级时显示，未配置只显示 id，不融合全局默认思考等级；额外等级键按字典序补在后面），用「、」连接等宽最多 3 行尾省略 + Tooltip，否则 `—`；操作列右对齐按钮组：重新应用（`reapplyTarget(entry)` 非空：有 providerId 且当前 providers 能按 id 找到；external/已删平台漂移无）→ 打开单工具应用弹窗（抽屉内复用同一应用弹窗；loading=runningAction，小按钮）；移除（`entry.providerId != ""` 且非 external，含 drifted）→ 移除确认（managed：标题「移除应用」，描述 `将从 {label} 的配置文件中移除 {entryKey} 相关条目（默认模型仍引用时随移除清空）。`）；删除（仅 external 且 app 非 Claude）→ 删除确认（external：标题「删除外部条目」，描述 `将从 {label} 的配置文件中直接删除外部条目「{entryKey}」。这是工具配置中手工添加的内容，删除后无法从 Reins 恢复。`）；ConfirmDialog 确认统一「删除」，loading=runningAction；确认 external → `RemoveExternalEntry(app, profile, entryKey)`；managed → `RemoveProviderFromApp(providerId, app, profile)`；单卡刷新该目标 `GetProviderAppState(app, profile)`；成功清 removeTarget（条目消失/刷新由列表表达）；失败弹窗保持可重试、错误发应用内错误通知 `provider-remove-error`（常驻手动关闭，弹窗内不预留错误位）；关闭清状态。
    - 长内容必须换行或截断在对应单元格内，不溢出抽屉或工具列表行边界；条目表格缩进区域外不得添加横线，工具之间的分隔线保持唯一。
  - 内嵌应用弹窗：抽屉内复用同一应用弹窗状态/动作；关闭后回抽屉；重新应用成功单卡刷新。
  - focus 滚动：从列表 applied chip 打开带 `focusTarget` 时，挂载后把对应目标列表行滚到可视区（`Ref.ScrollTo`，顶部留 8pt）；只首次挂载执行。
- 工具行为说明内容（域清单 notes，逐条原样展示；`applyNotes` 是其中应用弹窗额外提醒的子集）：
  - **Codex**：`behaviorNotes` 包含单活动提供商：应用替换 Codex 当前配置中的供应商设置；Codex 桌面应用模型控件只展示其设置里「可用推理强度」勾选过的档位；Reins 另写 `reins-models.json` 模型目录（整体替换语义）：应用期间 Codex 内置模型不出现在选择器，移除平台后恢复。`applyNotes` 另含：`已运行的 Codex 不会自动读取本次变更：请完全退出 Codex 后重开；仍未生效时执行 codex app-server daemon restart（Codex 0.159 起模型目录由后台守护进程缓存）。`（同一文案并入 `behaviorNotes`）。
  - **Claude Code**：单活动提供商：应用即替换 settings.json 里的 base URL、认证、模型与 effortLevel，文件中其他键保留；聚合模型对 Claude Code 是「不认识的模型 ID」，上下文窗口按内置同名模型推断。
  - **OpenCode**：逐模型默认思考档写入模型条目的 `settings`（openai 系 `reasoningEffort`，anthropic 包 `thinking` 预算）。OpenCode 的 **Select variant** 显示的是「当前选中的变体」，不是模型默认档：未选时界面显示空白，列表中的 `Default` 表示请求不叠加任何变体、直接使用模型 `settings` 里的默认档；它既不是关闭思考，也不是「默认模型」选择（OpenCode 配置里的顶层 `model` 才指默认选中的模型，与 variant 的 `Default` 无关），而且这个默认档本身**不会显示在变体列表或模型选择器里**。因此不能用 OpenCode 的变体显示判断 Reins 是否写入成功，应看工具配置抽屉的模型列/反读值。手动选过任何变体（如 `medium`）会在请求时覆盖默认档并长期保留：OpenCode 会记住这次选择（会话的 `model.variant` 记录当前变体；TUI/CLI 另按 `provider/model` 保存到 `model.json` 的 `variant` 映射，值 `default` 表示恢复默认档）；要让 Reins 的默认档重新生效，请在 Select variant 里选回 `Default`。模型声明的思考等级会写入 `capabilities.reasoning` 的 effort 列表（含 max，off 写成 none），由 OpenCode 生成可选变体；**列表外的档位不可选**（例如 deepseek 只有 low/high/max，没有 medium），出现 `medium` 只可能来自 OpenCode 侧对该模型选择过的变体。OpenCode 同时加载 opencode.json 与 opencode.jsonc（后者整键优先），Reins 写入两者中已存在的最高优先级文件。
  - **Pi**：默认 Provider、模型与思考档写在 settings.json；移除平台时这三项随删清空。
  - **Grok Build**：思考档位是每模型菜单：Reins 按模型声明写 `reasoning_efforts`，未声明沿用默认菜单（low/medium/high/xhigh，端点自报菜单为准）；每个菜单标默认项：应用/同步按逐模型默认思考等级设置，否则默认模型优先用工具默认档、其余模型取 high（未声明 high 时取最高档）；否则 Grok 退回菜单第一项，按枚举序可能为「无」；默认思考等级只作用于默认模型，不在模型菜单内时降到菜单内最近低档并记录警告（UI 以应用内警告通知展示），没有更低可用档位或模型不支持推理时跳过默认档写入并保留已有默认档、发出警告，不阻断模型应用（Grok 的 /effort 与 --effort 仍只接受菜单内档位）；「最高（max）」只在菜单声明 max 时写 max，模型未声明等级时折算 `xhigh`；关闭档写 none（Grok 不接受 off），不推理模型写 `supports_reasoning_effort = false`；Anthropic Messages 协议下 Grok 固定请求 `{Base URL}/messages`，不自动补 `/v1`。
  - **DeepSeek Harness**：settings.yaml 是一次性导入语义（启动改名 .imported），Reins 不写它；每个 profile 作为独立目标条目（如 desktop、web 或自定义 profile），路由与默认档以行级 patch 写入各自的 `$DSH_HOME/profiles/<profile>/cordis.patch.yml`，全局 `cordis.patch.yml` 仅清理旧版本残留的 reins-only llm-pi-ai 行。密钥写入共享的 dsh 托管 `.credentials.yaml`（严格名字映射，0600），路由经 `apiKeyEnv` 引用；移除某个 profile 时仅在没有其它 profile/全局路由继续引用该 ref 才清理凭据。
  - **ZCode**：模型与思考档选择是会话级、不落盘：Reins 不写这两项；官方 OAuth 登录不经 Reins（凭据由 ZCode 自管理 credentials.json，不读写）。
- 工具能力表（UI 展示/校验来源，业务域 `agents.AgentSpecs` 派发）：

| 工具 | 支持协议 | additive | 不写入模型字段 | 支持思考等级 |
|---|---|---|---|---|
| Codex | 仅 `openai_responses` | 否 | 最大输出 | minimal/low/medium/high/xhigh/max（无 off） |
| Claude Code | 仅 `anthropic_messages` | 否 | 图像输入、推理能力 | low/medium/high/xhigh/max（无 off/minimal） |
| OpenCode | 三协议全支持 | 是 | 无 | 全部 7 档 |
| Pi | 三协议全支持 | 是 | 无 | 全部 7 档 |
| Grok Build | 三协议全支持 | 是 | 最大输出、图像输入 | 全部 7 档 |
| DeepSeek Harness | 三协议全支持 | 是 | 推理能力 | 全部 7 档 |
| ZCode | 三协议全支持 | 是 | 无 | 空集 `[]` |

## 5. Diff 预览

- 输入 `previews: ProviderApplyPreview[]`（应用弹窗 1 个；同步/批量按 targetApps 顺序多个）。按 `(preview.app, preview.profile)` 分组，header 显示 `appLabel(app)`（DSH 另显示仅含 profile 名的 profile tag，TestID `diff-preview-app-{targetKey}`），存在对应目标 `applyNotes` 时在 agent 名（及 profile tag）后逐条以 muted 文案展示（TestID `diff-apply-note-{targetKey}`）；组内每个 `file` 直接全部铺开，不做文件级收起/展开（无 chevron/点击切换，静态路径 header 使用 `ui.ListRow`，TestID `diff-file-path-<preview>-<file>`，不再 sticky）；文件 diff 不做左缩进，与路径标题左缘对齐；应用/同步弹窗宽可重设计。
- 域内只提供原文，不预计算 diff：`file = {path, exists, oldContent, newContent}`；旧文件不存在时 `exists=false`、`oldContent=""`；旧文件读取失败使预览失败显示错误并允许重试（`Failed to read <path>`），不当作空文件展示全量新增。预览直接展示真实内容，不做密钥脱敏，弹窗标题固定「变更预览」。
- 文件 diff 区直接使用 NSGo 官方 `github.com/nsgo-dev/nsgo/ui/diff` 的 `View`（`base/diff.DiffView` + NSGo 外观），不做外层缩进；仅保留 diff 自身的默认收起（未变行折叠分隔条），其余默认行为完整保留：split 双栏、行号/gutter、增删行 tint、行内词级高亮、Chroma 语法高亮（按文件后缀映射 `.json`/`.jsonc`→`json`、`.toml`→`toml`、`.yaml`/`.yml`→`yaml`，其余纯文本）、默认 `ContextLines`（0 等价 3 行；其余未变行折叠为可展开分隔条，NSGo 默认英文文案如 `Expand all` / `N unchanged lines` 原样接受）、竖条 indicators、每侧独立横向滚动；不设置 `NoLineNumbers`/`ExpandAll`/`SoftWrap`/`Indicators`/`RenderSeparator`/`RenderFileHeader` 等覆盖；`FitContent: true` 使高度随行自适应，纵向滚动交给弹窗唯一滚动区（不渲染内部 `diff-scroll`）。不再有自绘「当前/应用后」栏标题、`sideBySideRows` 配对、`+ `/`- ` 文本前缀、cell Tooltip 或 `diff-cell-*` TestID。
- `previews[*].warnings`: 每条非空发应用内警告通知（warning 语义，常驻手动关闭），不进入 `diffPreview`；应用弹窗 `provider-apply-warnings`，同步/批量弹窗 `provider-sync-warnings`（多目标时每条前缀 `{targetLabel}：`）；预览/选择变化导致 warnings 变空或仅含预览 warnings 的弹窗关闭时关闭通知；确认结果中的 warnings 作为操作结果保留到手动关闭；确认成功时把预览 warnings 与 `ApplyProviderToApp` 返回的 `ProviderMutationResult.Warnings` 合并去重后发同一通知；来源域 `ValidatePlan` 能力警告（缺上下文窗口/最大输出，以及默认思考等级不兼容：`%s 不支持思考等级 %s，默认思考等级降为 %s。`、`%s 不支持思考等级 %s，本次跳过默认思考等级写入。`、`%s 不支持思考等级 %s，模型 %s 的默认思考等级降为 %s。`、`%s 不支持思考等级 %s，本次跳过模型 %s 的默认思考等级写入。`、`默认模型 X 声明为不支持思考等级，本次跳过默认思考等级写入。`、`默认思考等级 X 不在模型 Y 的菜单内（可选：...），已降为 %s。`、`默认思考等级 X 不在模型 Y 的菜单内（可选：...），没有更低的可用档位，本次跳过默认思考等级写入。`）；不阻断 apply。

## 6. 域入口映射与关键约束

### 6.1 11 个方法

| 方法 | 用途/关键行为 |
|---|---|
| `GetProvidersState` | 读 providers.yaml + appSettings，按工具清单顺序 inspect 每个目标（非 DSH 一条空 profile；DSH 按 `$DSH_HOME/profiles` 实际发现目录逐 profile 一条，无目录不生成 DSH 状态），providers 按 id 字典序；返回 configPath 等；只读。单个目标巡检失败不拖垮整页：该目标 state 带 `loadError` 与空条目 + 配置路径 |
| `GetProviderAppState(app, profile)` | 单目标定点反读；app 必须可由 agents 识别，否则 `未知的工具：{value}`；DSH 空 profile 报「无效的 dsh profile」，非 DSH 非空 profile 报错；只读 |
| `UpsertProvider(input)` | 唯一写 providers.yaml/Key 入口；mode create/update/upsert；归一化 ID（trim+lower+`_`→`-`）并校验（空 `平台 ID 不能为空。`；非法 `平台 ID 只能包含小写字母、数字和 -：{trimmed}`；`reins-` 前缀 `平台 ID 不能以 reins- 开头。`）；名称 trim 空 `平台名称不能为空。`；Base URL 必须 `http://`/`https://`（`Base URL 必须以 http:// 或 https:// 开头：{trimmed}`）；模型 ID trim 空 `模型 ID 不能为空。`、输入内重复 `模型 ID 重复：{id}`、模型 label trim 空回落 id、`reasoning_levels` 按枚举声明序排序去重；create 已存在 `提供商 ID 已存在：{id}`；update 不存在 `提供商不存在：{id}`；api_key trim 空省略/删键；返回归一化 ID；同锁内冲突检查与原子写 |
| `SetProviderAppReasoningLevel(app, level)` | 旧工具级默认档设置；app 校验 `未知的工具：…`；level 可选枚举（nil 清 `app_settings` 条目）；当前 UI 不调用，保留域入口；UI 不再消费 `appReasoningLevel`（仅 fallback 初值） |
| `DeleteProvider(id)` | 只做 Claude Code 引用检查（Claude 配置反读失败也阻断并透传错误；任一 Claude 条目 providerId == id → `Claude Code 仍在引用该平台，请先从 Claude Code 移除后再删除平台。`）；不存在 `平台不存在：{id}`；删 providers.yaml 条目且不动任何工具配置（其他工具条目下次反读 drifted「平台已删除。」）；返回 details「平台 X 已删除。」 |
| `FetchProviderModelsDirect(protocol, baseURL, apiKey)` | 用表单当前值拉取（不读已存 yaml）；协议未知 `未知协议：…`；空 Key/URL error 见 §3.4；请求失败返回 `{error, attempts}`（不 reject），成功返回 `{models, url, attempts}`；超时 10s；候选/解析/展示规则见 §3.4 |
| `FetchModelsdevCatalog(providerID, modelID, forceRefresh?)` | 查 models.dev（缓存 TTL 24h/超时 45s/可选强制刷新）；返回 `{status, meta, candidates}`（exact/not_found/candidates）；错误文案见 §3.4；forceRefresh nil=false |
| `PreviewProviderApply(input)` | 计算目标写入计划（不写盘）；返回 `{app, profile, files: [{path, exists, oldContent, newContent}], warnings}`；校验错误（provider 不存在/app 未知/协议不兼容/空选择/模型不在目录/默认模型不在选择/缺 Key `请先设置平台 X 的 API Key。`）通过 error 返回；默认思考等级与工具/模型不兼容时进 warnings 不阻断，并按最近低档降档、无低档才从实际写入计划移除；旧文件读取失败 error；旧文件原文与真实新内容分别写入 `oldContent`/`newContent`（不脱敏、不预计算 diff 行） |
| `ApplyProviderToApp(input)` | 同 plan + 实际原子写文件（DSH 要求目标 profile 已存在，不创建 profile，否则 `dsh profile 不存在：{profile}`；不兼容默认思考等级按最近低档降档写入，降无可降则跳过写入）；只更新所选工具、只写本 provider 的管理条目（additive 保留其他、single 替换旧 provider 配置）；写文件后同锁内确保；敏感文件 owner-only 权限；返回 `{app, profile, providerId, action:"apply", detail:"已写入：…（N 条能力警告）", warnings}`；中途失败不回滚已写文件（幂等重试 + 预览收敛） |
| `RemoveProviderFromApp(providerId, app, profile)` | app 未知 `未知的工具：…`；目标 profile 校验；adapter.Remove 生成该目标移除后文件内容再 restricted 写；DSH 移除只改该 profile patch，当前 profile 剩余条目、其它 profile 与全局 patch 均无引用时才清理共享凭据；识别规则（手工改过的条目拒绝 `条目 reins-x 已被手工修改，无法自动识别，请手动处理。`；找不到 `{app} 中没有可识别的 {name} 条目。`；Claude base_url 归属校验与元数据缺失拒删；移除同时清指向该条目的默认引用，Codex model 裸名不属于条目保留不动）；Claude 清理 env 中 base/auth token/legacy api key/max tokens 与匹配 model/effortLevel，保留其他键；detail `已从 {targetLabel} 移除：…` |
| `RemoveExternalEntry(app, profile, entryKey)` | app 未知；目标 profile 校验；跳过内容识别校验，按原样 key 结构化删外部条目；Claude 固定 `Claude 的外部配置不支持按条目删除。`；找不到 `{app} 中没有外部条目 {key}。`；同时清指向被删条目的默认引用（Codex active provider、OpenCode default model、Pi defaultProvider、Grok models/default）；不自动恢复；返回 `{app, profile, providerId:nil, action:"remove_external"}`；写入 owner-only |

`GetProvidersState` 状态字段契约：`ProvidersState{configPath, providers[], apps[], appSettings?}`；`ProviderView` 含 id/label/protocol/baseUrl/apiKey?（仅非空，明文）；`ProviderAppState{app, profile?, label?, configPaths, configExists, supportedProtocols, supportedReasoningLevels, reasoningLevelWrites, defaultReasoningLevel?, appReasoningLevel?, additive, perModelReasoning, unwrittenModelFields, requiredModelFields?, behaviorNotes, applyNotes, entries[], loadError?}`；`entry` 字段含 key、providerId?、label?、protocol?、baseUrl?、modelIds[]、defaultModelId?、modelReasoningLevels?（模型 ID → 默认思考等级）、status（applied/drifted/external）、notes[]、managed? 等（Go 域类型为唯一口径，不保留 TS）。`entriesForProvider` 只取 providerId==当前；外部无 providerId。

### 6.2 业务域工具适配器与状态边界（保留）

- 配置解析：`providers.yaml` 固定在应用数据目录 `reins/providers.yaml`（`support.ConfigDirInApp`），不得改到 NSGo ConfigDir；不存在/空内容按空；读取失败 `Failed to read <path>`；YAML/枚举解析失败统一 `providers.yaml 解析失败：<path>`（不泄露内容）；`ProviderProtocol`/`ReasoningLevel` 未知值解析失败；写入 `support.WriteAtomic`；文件锁 mutex 覆盖 load/settings/upsert/delete；`WriteAtomic` 失败 `Failed to write <path>`。
- TOML 落盘（Codex/Grok）：改用 `pelletier/go-toml/v2` 的 `unstable/edit` 文档级无损编辑，只改动 Reins 自己的键/表，保留其余行的注释、空行、键序与拼写；已有 Reins 表按键级同步（保留表头与未删键注释，删除不再写入的旧键，旧值类型冲突才删后重建），移除条目不删除共享表头（如 Grok `[model]`）；旧式数组表（如 `[[...reasoning_efforts]]`）按元素同步并保留元素注释与数组表形态；新建表（含空表）追加在最近父表子树之后；落盘契约是合法 TOML + 语义往返 + 幂等 + 未改动区域逐字节保留，新写入值的引号/排版由 go-toml v2 决定（不追求与旧 BurntSushi/Rust 拼版逐字节一致）。
- 默认模型写入边界：`preserveDefaultModel=true`（自动应用/同步）时，additive 适配器先反读文件当前默认是否指向其他条目，是则保留默认字段及其默认思考等级；无默认或默认指向本次条目时写入 `plan.DefaultModelID`。OpenCode 按合并后的生效视图判断（`opencode.json`/`opencode.jsonc` 中实际生效的顶层 `model` 键，低优先级文件也算）。显式切换默认（工具抽屉）不带该标记，始终覆盖。
- 逐模型默认思考等级写入/反读（`perModelReasoning=true` 的 Codex/Claude Code/OpenCode/Pi/Grok Build；`modelReasoningLevels` 非 nil 时缺失或空值表示该模型不写默认档，nil 时沿用旧 `defaultReasoningLevel` 行为）：
  - `ValidatePlan` 对 per-model 工具逐个已选模型校验 `modelReasoningLevels`：档位不在工具 supported 集合时按最近低档降档、无更低档则清空该模型等级并计入 warnings；归一后的 map 写回实际计划，适配器只消费归一结果。Grok 还会在默认模型不支持推理或档位不在模型菜单时降档/跳过并同步回写 map；不支持逐模型设置的工具忽略 `modelReasoningLevels`。
  - Codex：`reins-models.json` 每个 `models[]` 写 `default_reasoning_level`（并按模型补进 `supported_reasoning_levels`），config.toml 顶层 `model_reasoning_effort` 写默认模型对应的等级；反读只取各模型实际写入的 `default_reasoning_level`（缺失不展示，不融合全局 `model_reasoning_effort`）。
  - Claude Code：写 `modelSettings[modelId].effortLevel`（保留已有 `maxEffortLevel` 等其他字段与其他模型条目；空值清该模型的 effortLevel 并移除空条目），顶层 `effortLevel` 维持旧行为；反读只取 modelSettings 中各模型的 effortLevel（不融合全局 `effortLevel`）。
  - OpenCode：每个模型条目 `settings.reasoningEffort` / `settings.thinking` 按该模型等级写；反读每个模型 settings。
  - Pi：`settings.json` 的 `modelThinkingLevels[registration/modelId]` 写该模型等级（保留其他 provider 的键，移除本 registration 旧键；空 map 删键），删除时清理本 registration 前缀键；反读只按 registration 前缀取 `modelThinkingLevels`（不融合全局 `defaultThinkingLevel`）。
  - Grok Build：每个模型 `reasoning_efforts` 菜单的 `default=true` 按该模型等级标（映射仍走方言表），`[models].default_reasoning_effort` 写默认模型等级；默认模型显式不推理时跳过写入并警告、保留已有 `default_reasoning_effort`；反读只取各模型菜单实际默认项（不融合全局 `default_reasoning_effort`）。
  - DSH / ZCode：`perModelReasoning=false`，忽略 `modelReasoningLevels`（应用无效果）。
- 方言表（`dialect.go`）和 agent 清单是唯一来源：identityReasoning（off→none）、piAIReasoning（off→off）、grokReasoning（off→none）、zcodeReasoning（off→disabled）；协议 spelling 各工具不同（例如 Codex responses、Pi/dsh openai-responses/openai-completions/anthropic-messages、Grok responses/chat_completions/messages、ZCode openai-responses/openai-chat-completions/anthropic-messages、OpenCode 包名/别名反读）；规则不复制，UI 消费 `reasoningLevelWrites`/supported 列表/notes。
- 各工具落盘路径/格式/默认键清理/owner-only：
  - Codex：`CODEX_HOME/config.toml`（`model_providers`）与同目录 `reins-models.json`，`ConfigPaths` 同时暴露两个路径；`reins-models.json` 经 `model_catalog_json` 指针引用（整文件替换语义；移除平台时只在属于 Reins 时清理）；反读活跃 `reins-` 条目时，`model_catalog_json` 指向 Reins 自有 `reins-models.json` 则把目录 `models[].slug` 按顺序填入 `modelIds`（重复 slug 只保留首个），默认模型仍取 config.toml 的 `model`——应用弹窗初始选择、工具抽屉模型列与默认模型下拉据此恢复全部已写模型；指针缺失或指向用户自有目录时只回退默认模型；指针指向 Reins 自有目录但文件缺失或 `models` 结构非法时 `Inspect` 返回读取错误（`loadError`）；model 裸名默认；不写 max_output_tokens（能力警告）；默认 provider 被删清 active；
  - Claude Code：`CLAUDE_CONFIG_DIR`/默认 settings.json 的 env（ANTHROPIC_BASE_URL/AUTH_TOKEN/MODEL/SMALL_FAST_MODEL/默认 opus/sonnet/haiku 等、effortLevel、model）；清理遗留 `ANTHROPIC_API_KEY`；保留其他键；外部条目（非 reins-）不支持删除；移除需 base_url 归属与元数据校验；不写图像/推理；
  - OpenCode：同时读写 `opencode.json`/`opencode.jsonc`（jsonc 优先整键，写已有最高优先级文件），模型 `capabilities.reasoning` effort 列表（off→none），移除清理 default model；`Select variant` 未选时界面显示空白、列表中的 `Default` 表示使用模型 `settings` 默认档；手动选择的变体会覆盖默认档并保留在 OpenCode 侧（会话 `model.variant`；TUI/CLI 另按 `provider/model` 持久化，行为说明）；
  - Pi：`PI_CODING_AGENT_DIR`/默认 `~/.pi/agent`（settings.json/models.json/auth 等），默认 Provider/模型/思考档移除时清空；支持全部档位 off→off；remove 要求条目仍带 baseURL 可识别；不写推理能力布尔；
  - Grok Build：`GROK_HOME/config.toml`，支持协议拼写、思考菜单 `reasoning_efforts`、默认档优先、max→xhigh 旧式、off→none、模型不推理写 `supports_reasoning_effort=false`、Anthropic 协议 `/messages` 不补 `/v1`、不写最大输出/图像；默认档不可用时降到菜单内最近低档并警告，无低档则跳过写入（不阻断）；
  - DSH：按 `(app, profile)` 拆分；`$DSH_HOME/profiles/<profile>/cordis.patch.yml` 行级 patch 写路由与默认档（profile 实际目录发现/不创建 profile/凭据共享与引用保留见 `docs/decisions/2026-12-28-dsh-profile-targets.md`）；密钥 `dsh` 托管 `.credentials.yaml` 按严格名字映射经 apiKeyEnv 引用；不写推理布尔；
  - ZCode：`~/.zcode/cli/config.json`（或重定向 root）；模型从 `modelOrder`/`personalModelIds` 反读，模板条目协议未知（note）；不写模型/思考档；不读写 credentials.json；模型能力字段在 `optionSpecs.reasoningLevel.values`（off→disabled）。
- 各目标 `appState.loadError` 隔离（单个目标反读失败不阻断整页，包括同一 DSH 的其它 profile）；`configExists` 字段当前 UI 未展示但保留数据；`appSettings` 旧默认档仅 fallback 初值。
- `providers.yaml` 文档字段：`version: 1`、`providers` map、`app_settings`（键 `defaultReasoningLevel` camelCase）；模型字段 snake_case：`context_window/max_output_tokens/supports_images/reasoning/reasoning_levels`；provider `base_url/api_key`（明文，空省略）；模型 `reasoning_levels` 保存排序去重；`api_key` 空/空白省略。

## 7. 错误、边界与实现核对点

- 文案契约：UI 校验文案见 §3.2/§3.3/§3.4；应用目标选择仅展示协议兼容工具（协议不兼容 app 过滤不展示，空则「还没有可应用的工具。」）；工具配置默认思考等级选项与当前默认模型匹配、不支持的档位 disabled 不可选；工具阻断/结果句见 §2.3/§4；域入口错误见 §6.1；models.dev 错误（超时 `拉取 models.dev 目录失败：请求超时（>45s），可稍后重试或点「自动补全」刷新。`、连接 `拉取 models.dev 目录失败：无法连接到上游（%s）`、非 2xx `models.dev 请求失败：HTTP %d %s`、非 JSON `models.dev 返回的不是 JSON：<body head>` 等）；拉取模型错误见 §3.4；删除/移除/外部删除错误见 §6.1；`Claude Code 仍在引用该平台，请先从 Claude Code 移除后再删除平台。`、`请先设置平台 %s 的 API Key。`、`至少选择一个模型。`、`模型 %s 不在平台 %s 的目录中。`、`默认模型必须在已选模型中。`、`%s 中没有外部条目 %s。`、`Claude 的外部配置不支持按条目删除。` 等；能力警告见 §5（含默认思考等级不兼容的降档与跳过写入文案）。
- 边界/易漏：
  - 逐模型默认思考等级：`ApplyProviderInput.modelReasoningLevels` 仅对支持工具（Codex/Claude Code/OpenCode/Pi/Grok Build）生效，DSH/ZCode 忽略；UI 默认值为模型支持的最高档；不支持推理或显式空等级的模型不设置；业务域 `ValidatePlan` 统一校验/降档/跳过并计数 warnings；工具配置条目模型列显示每模型思考等级（无等级保持旧显示）；工具抽屉默认档下拉对超出工具 supported 的当前原始值追加禁用选项显示。
  - 默认模型保留：`ApplyProviderInput.preserveDefaultModel` 为 true 时，OpenCode/Pi/Grok Build/DSH 等 additive 适配器若工具现有默认模型指向其他条目，则不改写默认字段（包括其默认思考等级字段；OpenCode 按合并生效视图判断）；无默认或当前默认属于本次条目且被移除时按 `defaultModelId` 写入；单活动 Provider 工具（Codex/Claude Code）替换旧配置时旧默认随旧条目移除，按 `defaultModelId` 写入；工具抽屉显式切换默认模型不传该标记（false），始终写入所选默认；Grok 默认模型显式不推理时跳过默认档写入，保留已有 `default_reasoning_effort` 并发出警告；
  - DSH profile 维度：目标身份 `(app, profile)`；非 DSH profile 恒空且传入非空报错；DSH 空 profile 报错；发现实际目录跳过隐藏/`node_modules`、无可用目录不生成目标且 Reins 不创建 profile（Apply 目标 profile 目录不存在报 `dsh profile 不存在：{profile}`）；profile 目录读取失败（非不存在）返回错误，格式 `读取 dsh profile 目录失败：<DisplayPath>：<原因>`：路径存在但不是目录时原因固定为「该路径不是目录（请检查是否被同名文件占用）」（`support.ErrNotDirectory`，`errors.Is` 可判），其余附系统错误；profile patch 隔离，共享凭据仅最后引用移除时清理；DSH tag 条目固定带仅含 profile 名的 profile tag（provider 列表已应用 chip 只显示文本、无图标）；
  - 新增两步第一步已落库不可回滚；step1 不要求模型、step2 必须至少一个模型；删除按钮仅非创建态；
  - 编辑弹窗模型行编辑 ID 允许重复由域入口报；稳定 rowKey 不用 id 防止改 id 重建行；展开状态仅本次弹窗内存；模型目录错误/空态/操作位置细节见 §3.3；
  - Key 明文边界与显示：state `ProviderView.apiKey` 返回明文，列表行只显示有无；SecretInput 每次重开重置遮蔽（输入控件，仍可切换显示明文）；清空保存删 Key；预览/diff 与拉取模型错误摘要直接展示真实内容，不做脱敏；日志仍不记录请求头/响应体或 Key；
  - 应用弹窗默认模型/思考等级隐藏但回写，逐模型默认思考等级区域按目标支持情况展示并默认最高档；默认模型取消选择顺延第一项；additive 强制当前工具默认档；非 additive current 档位在候选集外追加保留；`providerApplyInput` 不校验选择在目录/默认在目录，域入口校验；默认思考等级与工具/模型不兼容时业务域降级为 warnings，优先降到受支持最近低档，无低档才跳过该默认档写入（已有配置不变）；
  - 自动预览无按钮、旧预览在更新中保留文案、失败清空 preview、确认必须在非 loading 且 preview 完整；关闭重开作废旧请求；输入 key 变化防乱序；
  - 同步/批量应用：sync 候选只 applied/drifted 管理条目、不含外部；skipLines 规则与去句号；批量 apply 目标来自目标选择器当前无阻断且勾选；逐工具串行、失败不中断、全部成功才关同步弹窗；部分失败保持弹窗打开并走应用内错误通知（手动关闭）且刷新预览可重试；结果句动词/无成功/失败格式；reload 先于 onSuccess；同步成功由列表刷新状态表达、列表不放临时结果徽标；外层异常也走 `provider-sync-error` 通知；警告走应用内警告通知；目标选择器保留下层；工具抽屉先关再开目标选择器；嵌套弹窗顺序；工具抽屉通过焦点定位滚动到目标工具；
  - 模型选择列表：搜索只影响可见/全选范围，清空清全部，计数按全部可选项、全选只加可见未禁，禁用项显示勾选+标注，结果按 items 顺序归一，空搜索无结果 vs 空数据文案，关闭重开重置搜索；
  - 手工新增/编辑模型：三态推理切换规则与空数组保留 levels、思考等级禁用条件；空提交/重复 ID 确认框；models.dev 只填空缺、对行找不到先关弹窗不回填；补全弹窗唯一匹配直接回填、多匹配单选、重试不强制刷新缓存；
  - 拉取弹窗用未保存表单值、空 key/URL 走 error、失败 attempts 展示、成功地址/空列表/重试、已有目录禁用标注、确认只返回新增且父层再判重 skipped 确认；
  - 工具配置抽屉：状态筛选与搜索组合规则、工具名命中在非 all 筛选下消失、空态分区、条目列展示（当前 provider label 实时映射、drifted 徽标、外部名称/Claude 无删除、notes/协议/模型/路径）、重新应用/移除/删除按钮显示条件与确认文案、默认设置选项/disabled/保存失败与 warnings 通知、工具行为说明 hover 提示、条目行小字 hover 说明、条目计数位于标题行、空条目隐藏表格、工具栏随正文滚动、focus 滚动、筛选/错误状态重开重置；
  - `ProviderAppState.appReasoningLevel`/`configExists` 暂未消费但保留契约；`ProviderMutationResult.detail/action` UI 不展示，但域语义与测试保留；
  - 运行时入口动作互斥：新增按钮、目标选择关闭、拉取/modelsdev/手工模型弹窗关闭/输入在 runningAction 时按动作包装规范处理，不静默引入双重提交；
  - 模型数量/搜索性能可用 NSGo List/网格虚拟化重设计；表格/矩阵密度可重排。
- 实现口径/已定决策：
  - 旧计划中的「OpenCode/Pi/Grok 默认模型引用要求先切换再移除」已更新为“移除时同时清默认引用”；`appReasoningLevel` 仅 fallback；以代码/功能文档为准；
  - `reasoningLevelWrites` 由域清单下发，UI 不得写死方言表；
  - `ProviderAppState.loadError` 与 `appErrors` 两条错误分开（单工具读取失败 vs 单工具刷新失败），不合并成全局错误；
  - Codex 重启提示唯一来源是领域 `CodexRestartHint`/`applyNotes`；UI 不再维护副本常量；
  - 拉取模型返回 `name` 可为空，label 回落 id 由合并逻辑/业务域处理；模型表单空数字归一为 nil，非数字输入由数字输入框拒绝。

## 8. 测试与验收

- 纯逻辑测试：`internal/ui/providers/*_test.go` 中的 Go 表驱动单测覆盖协议兼容/思考等级/三态/归一化/derived targets/initial apply 选择/reasoning 候选/工具默认输入/同步输入与结果/validateProviderForm/formToInput/defaultModelInSelection/mergeFetchedModels 等全部规则（如 `TestProtocolCompatible`、`TestReasoningLevelOptions`、`TestValidateProviderForm`、`TestFormToInput`、`TestInitialApplySelection`、`TestProviderSyncInput`、`TestProviderSyncResultText` 等）；覆盖矩阵逐项登记实际 Go 测试函数。
- 控制器测试：`internal/ui/providers` 的 action 包装与状态控制器测试（`TestPROV19...` 系列）守住单卡/整页刷新、先刷新后回调、失败仍 onSuccess、错误兜底与 runningAction 复位。
- UI 行为测试：`nsgotest` + BDD `docs/context/bdd-providers.md` PROV-01…PROV-22 场景（如 `TestPROV01PanelLoadSearchAndCards`、`TestPROV01ProviderTableRowsAlignColumns`、`TestPROVLongProviderRowContentStaysInsideRow`、`TestPROV05ModelDirectoryCollapsedSummaryTristateAndSave`、`TestPROV07ManualModelDialogDuplicateAndMeta`、`TestPROV09ApplyTargetDialogBlockersNestingAndBatchMode`、`TestPROV10SingleApplySelectionPreviewApplyAndErrors`、`TestPROV11SyncModelsDialogPreviewPartialFailureNotification`、`TestPROV12BatchApplyModeAndTargetRemains`、`TestPROV16ToolDefaultReasoningWarningNotification`、`TestPROV17DiffPreviewNSGoViewAndRawContent`、`TestPROV18ModelSelectionListSearchSelectClearDisabledAndLoading` 等）；旧前端测试去向只登记在覆盖矩阵 §2–§6，不再作为本功能说明的实现依据。
- 业务域 `internal/providers/*_test.go` 与进程内入口 `service_test.go` 保持全绿；parse helper 断言由入口测试守护，未知 app/protocol/reasoning 文案保留。域断言含：providers.yaml 读写/冲突/权限/归一化/模型去重排序；各工具适配器 apply/inspect/remove/remove_external 幂等、漂移、保留其他键、默认引用清理、旧键清理、owner-only、错误文案（逐字）；Codex 目录/settings/active provider；Claude env/legacy key/modelSettings 写入与空值清理/外部拒绝/base_url 归属；OpenCode json/jsonc 优先级、保留生效默认与 capabilities.reasoning；Pi 条目识别/baseURL 守卫/默认清空/modelThinkingLevels 前缀清理；Grok 思考菜单/逐模型默认档降档与警告/非推理默认模型保留已有默认档/max→xhigh/off→none/Anthropic /messages；DSH 多 profile 发现/隔离/共享凭据/权限；ZCode modelOrder/personalModelIds/协议未知；catalog 候选/重试/响应摘要与 models.dev 缓存匹配/推理选项；dialect 方言表往返。

## 9. 重设计自由度

- 外观与布局可完全重设计：提供商列表（网格→列表/表格/卡片均可）、搜索位置、编辑弹窗步骤布局（是否仍分两步可保留功能语义；第一步保存/第二步模型的副作用与提示必须保留）、模型行折叠/展开/摘要样式、三态控件（可用 NSGo Select/Radio/分段，但必须表达未设置/支持/不支持与联动规则）、目标选择列表/抽屉表格样式、diff 预览（使用 NSGo `ui/diff` 组件，必须保留按工具分组/文件折叠/警告展示）、默认设置控件、行为说明弹窗、focus 滚动等。
- 必须保留：所有入口、字段、校验与错误文案语义、阻断与状态判定、两/三态转换与思考等级规则、默认模型/档位归属写入规则、自动预览/确认前置、同步/批量应用的部分成功与结果语义、工具抽屉全部条目操作与外部条目边界、凭据展示口径（预览/错误摘要展示真实内容不做脱敏；编辑表单 `SecretInput` 仍默认遮蔽）、工具落盘路径/方言/键清理域契约、成功由对象状态表达、操作结果错误/警告走应用内通知、弹窗嵌套/焦点语义、就地重读/单卡刷新语义。
- 不新增：官方 OpenAI/Anthropic 纳管、按工具分别同步模型、写入前备份/回滚、全站对比度治理推进、复制 URL/模型 ID 按钮、强制刷新 models.dev 按钮等旧“未纳入”功能（除非另立需求）；保持无 i18n，临时反馈统一走应用内通知（见 shared-ui §2.9）。
