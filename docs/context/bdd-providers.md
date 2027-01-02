# BDD：模型配置（providers）

- 对应功能说明：[features/providers.md](../features/providers.md)
- 测试规范同 [bdd-app-shell](bdd-app-shell.md)；`nsgotest` headless 为主，复杂逻辑优先用 Go 单测/控制器测试，再由下列场景覆盖界面集成。测试中的异步动作可用 fake/域入口替换，且等待 `app.WaitFor`/`WaitForGone` 或测试时钟；不要用 `time.Sleep`。

## PROV-01 页面加载、错误与搜索过滤

**Given** `GetProvidersState` 入口可返回固定状态（多个提供商、含 app 搜索词、configPath）/第一次失败/重试成功；整页 loading 状态。  
**When** 进入模型配置页。  
**Then** 首次调用一次读取，loading 显示「读取中…」底噪（可重设计文案），成功后按 provider.id 字典序渲染表格式列表；页头右侧只保留「工具配置」，「新增提供商」与搜索框位于列表上方区块动作区；失败时面板原位显示 `AppLoadError`（显示域入口错误原话，无错误文案时 fallback `读取模型配置失败。`）带重试，重试先清旧错误再读；成功清错误。  
**When** 在搜索框输入名称/ID/BaseURL/协议中文关键字（大小写不敏感、trim）。  
**Then** 只显示匹配行；无匹配显示「没有匹配的提供商。」；清空恢复全部；刷新/写后重读保留搜索词；无任何提供商显示空态新增引导。  
**And** 列表为表格式行（表头 提供商/协议/Base URL/模型/Key/已应用/操作，无卡片表面/网格）：每行显示提供商名称（单行尾省略+Tooltip）、ID、协议（最多 2 行尾省略+Tooltip）、Base URL（等宽最多 3 行尾省略+Tooltip）、模型数、已设/未设 Key 徽章、应用状态 chips（已应用含 drifted，外部不算）或「尚未应用到任何工具」；「同步模型」按钮常驻（未应用也显示，仅禁用不隐藏）；「应用到工具」与同步按钮在 runningAction 时禁用；操作列右对齐固定宽，只放业务动作按钮，不放操作临时态或结果徽标（无固定结果槽位）；行高不因 chips 多少改变列对齐，操作结果不改变行内元素。  

## PROV-02 列表行编辑入口与删除确认

**Given** 有提供商列表行与 provider 详情。  
**When** 点击行主体或标题按钮（aria-label 编辑提供商：名称）/键盘 Enter。  
**Then** 打开编辑弹窗并回填该提供商（ID/label/protocol/baseUrl/apiKey/models/keyPresent）；动作 button（应用/同步）阻止冒泡不触发编辑；无 Key 时 Key 徽章与表单提示正确；runningAction 时不能打开编辑；标题按钮仅保留焦点环/禁用态，不叠加自身 hover/active 底色（整行高亮内无二次高亮）。  
**And** 编辑弹窗左下「删除提供商」打开 ConfirmDialog：标题「删除提供商」，描述说明删除元数据与明文 Key、已写入工具配置不自动清理、Claude 引用会拒绝；取消不删除；确认调用 `DeleteProvider(id)`，loading 时按钮禁用，失败时弹窗保持并恢复可重试、错误走应用内通知 `provider-delete-error`（常驻手动关闭，弹窗内不预留错误位），成功关闭并后台整页 **先重读后** 回调；删除按钮创建态不显示。  
**And** 删除被 Claude 引用时域入口错误文案透传，平台保留。

## PROV-03 新增两步流程

**Given** 空/已有 provider id 列表，`UpsertProvider` fake。  
**When** 点击「新增提供商」打开编辑弹窗（创建态 step1）。  
**Then** 标题「新增提供商」；不显示删除按钮；只显示元数据区，不显示模型目录；按钮「下一步」；校验必填 ID/名称/Base URL（一次算全字段错误、输入清对应错误），step1 不要求模型，新增重名 ID（经归一化后比较）报 `该提供商 ID 已存在，请换一个。`，`reins-` 前缀/非法字符由域入口报错留在顶部表单错误。  
**When** 填合法元数据点「下一步」，fake 返回归一化 ID。  
**Then** 调用一次 `UpsertProvider(mode=create)`；成功后不关弹窗，`originalProviderId` 记录归一化 ID，切 step2 标题「新增提供商 · 模型目录」并显示 `提供商 {id} 已保存，请继续设置模型目录。`；元数据区隐藏，模型目录显示；按钮「完成」；此时关闭/取消不回滚已落库提供商（再次进入列表可见）。  
**When** 在 step2 不添加模型直接点「完成」。  
**Then** 字段级错误「至少添加一个模型。」阻止提交，不调用域入口。  
**When** 添加模型后完成且域入口成功。  
**Then** 调用 `UpsertProvider(mode=update)` 并包含 model 列表；先整页重读后关闭弹窗；失败错误显示在顶部 `provider-form-error`、弹窗保留可重试、表单不丢（添加/更新保存失败保留原位表单错误）。

## PROV-04 元数据字段与 Key 行为

**Given** 编辑弹窗打开，已知 keyPresent true/false，secret 输入。  
**When** 查看 API Key 控件。  
**Then** 默认遮蔽；眼睛按钮 aria-label 在显示密钥/隐藏密钥间切换且 aria-pressed 变化、不改变值；切换经 `MaskedFunc` 原地更新，输入框节点不重建（焦点/光标/内容保持）；disabled 时不可切换；关闭重开恢复遮蔽；InfoTip 文案随新建/已设/未设变化（明文保存、清空删除）。  
**When** 输入 ID `GLM_OAI` 或带空格/非法字符。  
**Then** 输入归一化为小写、`_`→`-` 去非法字符（不自动删 `reins-`）；编辑态 ID 输入禁用；名称/协议/Base URL 字段错误按字段显示并随输入清除，协议下拉顺序固定默认 Chat Completions；Base URL 仅界面非空，非法 scheme 错误以域入口返回的表单错误显示。  
**When** 清空已存 Key 保存。  
**Then** 提交 payload apiKey 为空串（业务域删除已存 Key）；模型/提供商保存成功后 Key 状态刷新为未设；编辑表单 `SecretInput` 默认遮蔽输入并可切换显示；输出侧（预览/错误摘要）不做密钥脱敏，按原文展示（见 PROV-06/PROV-17）。

## PROV-05 模型目录编辑、三态与折叠摘要

**Given** 编辑弹窗打开，模型列表有若干模型（含不同能力/元数据）。  
**Then** 每行默认收起；折叠行标题为模型 ID 或「未命名模型」，摘要 chip 按规则显示（上下文、输出、图像/不支持图像、思考等级/推理/无推理；null 不显示；token 格式化 K 规则）；折叠与展开行最右侧固定「自动补全」「移除」操作，不进入展开编辑区；行展开按钮支持点击/Enter/Space 且 aria-expanded 切换，展开显示 ID/显示名/数字字段/三态图像/三态推理/思考等级；展开编辑器与同行的模型 ID 标题文字左缘对齐（不贴齐行或 chevron 左缘），右侧留同胞内边距；关闭重开全部收起、展开集合清空；行稳定 key 不随改 ID 重建（可通过输入焦点/展开态验证）。  
**When** 编辑同一模型行把推理能力从「未设置」切到「支持」。  
**Then** 若 reasoningLevels 为空/null 填默认 `[low, medium, high]`，思考等级控件变为可用；切回「未设置」保留已有等级；切到「不支持」reasoning=false 并清空 reasoningLevels；为空数组 `[]` 切「支持」时不覆盖（保留为空数组，按现有规则；重写若修正为 null/空都填需记录并测试）。  
**When** 点行尾「移除」某行（其 models.dev 弹窗若开则同时关闭）。  
**Then** 行立即从列表移除无确认；模型数大于 0 时清 models 错误；空列表显示内联 `还没有模型。可以从提供商拉取，或手工新增。`；上下文窗口/最大输出使用数字输入框（空保持空并在保存时写 null、不写 0；非数字输入不保留；负数提交收敛 0）。

## PROV-06 拉取模型：成功、去重、空列表与失败逐跳

**Given** 编辑弹窗的模型目录；`FetchProviderModelsDirect` fake 可控制返回/错误，传入表单当前 protocol/baseUrl/apiKey（未保存值，trim 后）。  
**When** 点击「从提供商拉取」主色按钮（与「新增提供商」同色）打开拉取弹窗。  
**Then** 打开即调一次拉取（不用手动点击），使用表单当前值而非已存 providers.yaml；请求经应用层注入的 HTTP client（生产跟随系统代理 `systemproxy.ForRequest`）；loading「拉取中…」；成功后显示 `拉取地址：<url>` 与 ModelSelectionList（已有目录 ID 勾选禁用并标注「已在模型目录」；可搜索/全选可见/清空全部/计数分母全部可选/归一按目录顺序）。  
**When** 勾选新模型（不含已有）点 `加入已选（N）`。  
**Then** emit 仅新勾选项（FetchedModel 含 name，按拉取顺序）；父层合并 `mergeFetchedModels`：新 model 以新 row 加入并保留字段，列表已有或本批重复（trim、大小写敏感）跳过；若有跳过弹 Confirm「部分模型未加入」列出 ID，只确认「知道了」；关闭拉取弹窗，模型目录出现新行。  
**When** 拉取返回空列表。  
**Then** 显示「提供商返回了空的模型列表。」+ 重试；确认按钮不可用。  
**When** 拉取返回 `error` 且 attempts 有多次（含 status=0 传输失败、HTTP 404/401 等）。  
**Then** 显示 AppLoadError 错误文案并保留 `实际请求（N 次）` 列表：每项 GET URL + `HTTP <status> <statusText> · <detail>` 或 `detail || 未收到响应`；重试按钮重新拉取并清空旧 attempts；失败列表在弹窗滚动区滚动；attempts detail 与响应体摘要按原文展示（不做 API Key 脱敏），界面原样显示。  
**When** 表单 Key 或 URL 为空，域入口拒绝错误。  
**Then** 仅 AppLoadError（无 attempts），弹窗不崩、可修正后重试。

## PROV-07 手工新增模型与重复检查

**Given** 编辑弹窗/模型目录，点击「手工新增」打开 ProviderModelDialog。  
**Then** 打开时重置草稿并自动聚焦模型 ID；空 ID 点「加入」报 `请先填写模型 ID。`；providerId 或 ID 为空时「自动补全」禁用并提示 `请先填写提供商 ID 与模型 ID。`；数字输入/三态/思考等级规则同 PROV-05。  
**When** 输入与当前目录已有 ID 重复（trim 后、大小写敏感）。  
**Then** 弹确认「模型 ID 已存在」说明 `「{id}」已在当前模型目录里，请换一个 ID，或直接编辑已有条目。`；确认只关闭确认不改目录；改成唯一 ID 点「加入」→ 新增模型行并关闭手工弹窗；label 空时使用？保留空由域入口回落 id（最终列表 refresh 后显示 id）；数字空归一为 nil，非数字输入不保留。  
**When** 点击「自动补全」打开 ModelsDevComplete 且查到匹配。  
**Then** 只填补模型草稿空缺字段（不覆盖已填/0/false/非空数组）。

## PROV-08 models.dev 补全：唯一、多候选、未找到、失败

**Given** 编辑行或手工新增传入 providerId/modelId，`FetchModelsdevCatalog` fake；域内 models.dev 拉取经应用层注入的 HTTP client（生产跟随系统代理 `systemproxy.ForRequest`）并保持 24h 缓存/45s 超时。  
**When** 打开补全弹窗（每次打开调用一次，forceRefresh=false）。  
**Then** loading「获取数据中…」；若返回 exact+meta 直接回填父表单空缺并关闭弹窗（不显示候选选择）。  
**When** 返回多个候选（candidates）。  
**Then** 显示提示「models.dev 返回多个匹配，请选择实际的来源提供商；确认后预填该行的空缺元数据。」与 radio 列表（默认选 0；文本 provider · modelId [· label]）；点「使用该来源补全」把选中候选 meta 只填空缺并关闭。  
**When** 返回 not_found 或空 candidates。  
**Then** 显示「models.dev 未找到该模型。」+「重试」（仍 forceRefresh=false；测试断言调用参数 forceRefresh=false）；有错误页时显示 AppLoadError + 重试；关闭后迟到的响应被丢弃（不写回/不弹错误）；补全过程中删除目标行再关闭 → 只关弹窗不回填。

## PROV-09 应用到工具选择与阻断

**Given** `state` 含多个目标（additive/single、applied/drifted/none、含替换对象、含 blockers：协议不兼容/无 Key/空目录）；DSH 的多个 profile 以独立目标行（`targetKey=app-profile`）出现。  
**When** 点击提供商列表行「应用到工具」。  
**Then** 若工具抽屉打开先关闭；打开目标选择弹窗（title 应用 X 到工具）；loading 显示读取中；**协议不支持当前提供商的目标不展示（行/勾选/批量均不含它）**；每目标行按 state.apps 顺序（DSH 各 profile 独立成行并固定带仅含 profile 名的 profile tag，TestID 后缀 `dsh-{profile}`）：checkbox（Label `选择 {targetLabel}`，checkbox 内目标名前显示对应工具图标 `apply-target-agent-icon-{targetKey}`，禁用条件 loading 或 blockers 非空）、目标名、DSH profile tag、模式徽标、非 additive 且存在其他 provider 条目显示「将替换」+ tooltip 当前提供商列表、状态徽标、动作按钮（applied/drifted 调整，none 应用）、默认模型/配置路径/协议支持行；勾选 DSH 行即选中该 profile，取消只影响该行；blocked 行按钮禁用且 Tooltip/aria-label 列出 blockers（未设 Key、空模型目录等；协议不兼容行已隐藏）；所有目标协议均不兼容时显示空态「还没有可应用的工具。」；说明/批量按钮计数为当前无阻断勾选数，勾选顺序按 targets 排序。  
**When** 点击单个目标动作按钮。  
**Then** 打开 ProviderApplyDialog（标题目标为 `targetLabel`，DSH 含 profile），目标选择弹窗保持在下层；关闭应用弹窗返回目标选择。  
**When** 勾选多个无阻断目标（可同时包含同一 DSH 的不同 profile）点「批量应用所选（N）」。  
**Then** 打开 ProviderSyncDialog(mode=apply)，目标选择器保留在下层；关闭批量弹窗回目标选择；目标选择关闭才结束；弹窗叠放顺序符合 shared-ui；无可用目标显示空态「还没有可应用的工具。」。

## PROV-10 单工具应用：初始选择、自动预览、确认与失败

**Given** 目标工具 appState（含已写 models/默认模型/defaultReasoningLevel/协议/Key/目录），`PreviewProviderApply` 与 `ApplyProviderToApp` fake。  
**When** 打开单工具应用弹窗。  
**Then** 标题与顶部提示按 additive/非 additive/不写入字段展示（Codex 重启等 applyNotes 不放顶部，延迟到变更预览对应 agent 分组名后展示）；固定说明按是否支持逐模型思考等级显示（支持：`本次更新模型选择与各模型的默认思考等级，不改默认模型；需要切换默认模型请到「工具配置」。`；不支持：`本次只更新模型选择，不改默认模型与默认思考等级；需要切换默认设置请到「工具配置」。`）；模型列表为 ModelSelectionList（关闭销毁搜索）；初始选择=已写模型∩目录（空则整目录）并按目录顺序归一；默认模型当前值不在选择则顺延第一项（空选择 ""）；默认档位仅工具支持时保留否则 null；无默认控件显示但值随输入写回；支持的工具有模型选择列表行内内联的思考等级 Select（紧跟在模型 Checkbox/名称后面同一行，TestID `provider-apply-model-reasoning-{modelId}`，选项=模型 reasoning_levels∩目标中所有支持逐模型设置工具的 supported 交集（未声明等级时取该交集），模型不支持的思考等级不展示不可选，显式非推理/空等级不渲染 Select，默认最高档；修改后自动重预览并影响输入 modelReasoningLevels）+ 列表下方灰色提示 `provider-apply-model-reasoning`；不支持的 DSH/ZCode 不渲染 Select 与提示；空选/协议/Key blockers 显示红色列表并禁用确认。  
**When** 勾选变化（含取消当前默认模型/改选）。  
**Then** 默认模型自动保持在选择内；自动重新 `PreviewProviderApply(currentInput)`（无预览按钮）；预览中已有 preview 保持显示并标「预览更新中…」，无 preview 标「生成预览中…」；输入变化中途旧响应被丢弃（latest-wins）；预览失败清空预览并显示 AppLoadError + 可重试；确认按钮仅在 !loading && 无 blockers && 预览完成非空时可用。  
**When** 点击确认且 fake 成功。  
**Then** 调用一次 ApplyProviderToApp，含 providerId/app/profile/当前 modelIds/联动默认模型/defaultReasoningLevel/modelReasoningLevels（按已选过滤，空字符串表示不设置）/preserveDefaultModel=true（additive 强制当前工具默认，非 additive chosen 在候选集则保留否则 null）；additive 工具当前默认属于其他条目时落盘保留该默认及其默认思考等级，无默认或本次移除当前条目默认时按 defaultModelId 写已选首项；先单目标刷新 `GetProviderAppState(app, profile)`（不进入整页 loading，其他目标卡不动）再关闭弹窗，并把预览 warnings 与结果 `ProviderMutationResult.Warnings` 合并去重后发 `provider-apply-warnings`（常驻手动关闭）；目标选择器仍在；成功后工具列表行状态更新。  
**When** 域入口 Apply 失败。  
**Then** 弹窗保持 open，确认恢复可用可重试/取消；错误通过应用内错误通知 `provider-apply-error`（常驻手动关闭）展示，不在弹窗内预留错误位；关闭清预览/字段状态，重开重新初始化。  
**When** 预览失败但 blockers 为空。  
**Then** 确认仍禁用，错误在预览区就地展示并可重试。  
**And** Codex 与 Grok 落盘的 `config.toml` 使用文档级无损编辑：只改 Reins 自己的键/表，保留其他行的注释、空行、键序与拼写；已有 Reins 表按键级同步（保留表头与未删键注释，删除不再写入的旧键），移除条目不删除共享表头（如 Grok `[model]`）；旧式 `[[...reasoning_efforts]]` 数组表按元素同步并保留元素注释；新建表（含空表）写独立表头并追加在最近父表子树之后；头部 UTF-8 BOM 解析前剥离、写回保留；非法 TOML 写前解析失败且不写盘、错误保留 `TOML 解析失败：{path}` 且不携带整份配置内容；写盘经既有原子写。`TestProviderTOMLPreservesCommentsAndAppendsAfterParent`、`TestProviderTOMLStaleKeyRemovalAndIdempotence`、`TestGrokTOMLReconcilesLegacyReasoningEffortsArrayTables`、`TestGrokTOMLRemoveKeepsSharedModelTableHeader`、`TestProviderTOMLInvalidConfigReportsContractWithoutWriting`、`TestProviderTOMLPreservesUTF8BOM`、`TestProviderTOMLPreservesLocalDateValue` 覆盖。
**And** 当前默认思考等级与工具/模型不兼容时，预览仍成功并在收到非空 `warnings` 时发应用内警告通知 `provider-apply-warnings`（常驻手动关闭，不在弹窗内占位），确认按钮保持可用；实际写入按受支持的最近低档降档、无低档则跳过该默认档（已有配置不变）。

## PROV-11 同步模型：候选/跳过、初始选择、逐工具预览与结果

**Given** provider 有管理条目/漂移/无条目/外部无条目；state.apps 含协议阻断、无 Key 阻断、空目录；`providerSyncTargets` 计算。  
**When** provider 列表行查看「同步模型」按钮。  
**Then** 「同步模型」按钮常驻（未应用也显示，仅禁用，不隐藏）；disabled=runningAction 或无 targets（未应用 / 目标全部被阻断）；Tooltip 文案：runningAction「正在执行其他操作，请稍候。」、无 targets 时 buttonTitle（未应用「尚未应用到任何工具。」；全部阻断 `无法同步：{skipLines.join("；")}。`）；skipLines 文案 `${targetLabel}（${blockers joined 去整体尾句号}）`（内部句号保留，DSH 目标名含 profile）；目标候选仅 applied/drifted 管理条目，不含 external，不因空目录阻断。  
**When** 点击同步打开弹窗。  
**Then** 标题「同步 X 的模型目录」；正文顶部以 UI chip 展示参与的目标工具（`provider-sync-targets` 内每项 `provider-sync-target-{targetKey}` 显示工具图标 `provider-sync-target-agent-icon-{targetKey}` + 目标名，DSH 含 profile），不在顶部说明文字里罗列 agent；顶部不显示写入/移除与默认设置说明，仅在 skipLines 非空时显示未同步项；写入/移除与默认设置语义、逐模型默认思考等级提示合并为模型列表下方唯一 `provider-sync-hint`（前半句 `勾选的模型会写入并保留在{scope}的本提供商条目里，未勾选的会被移除；` + 有支持工具时 `{scope}的默认模型保持当前值，默认思考等级按下方模型设置写入。` 否则 `{scope}的默认模型与思考等级保持当前值。` + 有支持工具时追加 `每个模型的默认思考等级会写入 {supportedLabels}；默认取模型支持的最高档。` 或混合目标 `只对 {supportedLabels} 生效；{unsupportedLabels} 不支持按模型设置默认思考等级，设置对它们无效。`）；applyNotes（Codex 提示）不放在顶部，而是在变更预览对应 `(app, profile)` 分组头 agent 名后逐条显示（`diff-apply-note-{targetKey}`）；不显示「变更预览会自动生成…」提示行；初始选择=参与工具该 provider 已写模型并集∩目录，空则整目录顺序；ModelSelectionList；空选择显示阻断「至少选择一个模型。」；只要至少一个目标 `perModelReasoning=true` 就在模型选择列表每行 Model Checkbox 后直接内联 Select（`provider-sync-model-reasoning-{modelId}`）；选项与默认最高档规则同单工具应用；自动预览对 targetApps 顺序逐个调用 `PreviewProviderApply(providerSyncInput(state, provider, app, selectedIds, modelLevels))`，输入带 `preserveDefaultModel=true` 与按已选过滤的 `modelReasoningLevels`（不支持工具也带但域忽略），默认模型当前仍在选择内保持、为空或本次被移除时顺延已选首项，默认档位沿用工具当前；修改某模型等级更新 `syncModelLevels` 并重新触发全部目标预览；预览展示多 app 分组、重新测算/过期丢弃/失败清空+重试；确认按钮仅 !loading && 选择非空 && previews 非空 && 预览完成。  
**And** additive 工具当前默认模型属于其他提供商/外部条目时，同步保留该默认模型与其默认思考等级不覆盖（OpenCode 按 json/jsonc 合并后的生效 model 判断；Grok 默认模型显式不推理时保留已有 `default_reasoning_effort` 并发警告）；无默认模型或当前默认属于本次同步提供商且被移除时写入已选首项；单活动 Provider 工具替换旧配置时按已选首项写入。  
**When** 点确认且逐工具全部成功。
**Then** 按 targetApps 顺序串行 ApplyProviderToApp，每个目标 try/catch 不中断其他；写用 providerSyncInput(state, provider, target, selectedIds, modelLevels)（含各自默认/档位与按已选过滤的 modelReasoningLevels）；`reload` 整页状态先于 onSuccess；onSuccess 关闭同步弹窗（成功由刷新后的列表状态表达，不在列表行写结果徽标），并把预览 warnings 与结果 `ProviderMutationResult.Warnings` 合并去重后发 `provider-sync-warnings`（常驻手动关闭）；不追加成功提示；关闭重开同步弹窗重新取最新 targets/初始选择/预览。  
**When** 点确认且逐工具结果部分成功/部分失败。
**Then** 保持同步弹窗打开、保留选择与说明可重试/关闭；结果句 `providerSyncResultText(synced, failures, skipLines, verb=sync)`（成功/跳过/失败结果句格式：仅成功/合成成功+跳过+失败/无成功动词/失败项 `${targetLabel}：${error}`）写入应用内错误通知 `provider-sync-error`（常驻手动关闭，弹窗内不预留错误位）；预览 warnings 与结果 warnings 合并去重后发 `provider-sync-warnings`（常驻手动关闭；结果 warnings 按操作结果保留到手动关闭或下一次同步操作，仅预览 warnings 在取消关闭弹窗时清理）；`reload` 仍先于 onSuccess；onSuccess 发错误通知后重新发起预览；列表行不渲染任何同步结果徽标；若外层 action 抛错同样发 `provider-sync-error` 通知、选择/预览保留可重试。  
**And** 某目标默认思考等级不兼容时只进入 preview warnings 并降档/跳过，不阻断该目标或其他目标同步；warnings 发应用内警告通知 `provider-sync-warnings`（常驻手动关闭，多目标时前缀 `{targetLabel}：`），不在弹窗内占位。

## PROV-12 批量应用（apply 模式）

**Given** 目标选择器勾选多个无阻断工具，点击批量应用打开同步弹窗（mode=apply）。  
**Then** eyebrow/标题/按钮/说明/结果句动词为 apply 语义；顶部 chips 展示所选目标工具（图标 + 名称）；skipLines 为空不显示未同步/未应用前缀；初始选择=整目录全部 ID（包括目录空则不可确认）；targetApps=所选工具；自动预览调用目标逐个 preview；无目标/无选择时清空预览；确认后 `runSync` 使用 verb=应用逐工具调用 providerSyncInput(state, provider, app, selectedIds, modelLevels)；全部成功关闭弹窗（不写列表行结果徽标）；部分失败保持弹窗打开并由应用内错误通知 `provider-sync-error` 显示 `providerSyncResultText(..., verb=应用)`（`已应用到 …`/`没有可应用的工具`）并刷新预览可重试；成功后目标选择器仍在后面（关闭批量弹窗返回）；失败/部分成功后行为同 PROV-11。

## PROV-13 Key/协议/空目录/默认值域入口阻断错误与思考等级警告落点

**Given** provider 无 Key/协议不支持/模型目录空/默认模型不在已选等业务域 `ValidatePlan` 阻断错误；以及默认思考等级工具不支持 / Grok 默认模型不推理或默认档不在模型菜单等不兼容输入。  
**Then** 目标选择仅展示协议兼容工具（协议不兼容工具已过滤不展示）；展示行/应用弹窗界面 blockers 立即呈现对应文案（Key/空模型/空选；目标选择行的协议项不会命中）；域入口阻断/预览错误（模型不在目录、默认模型不在选择、缺 Key 等）通过 Preview 的 LoadError 显示在原位并可重试，不关闭弹窗；Apply 确认动作失败走应用内错误通知 `provider-apply-error`（弹窗保持可重试，不预留错误位）；预览失败时确认禁用；域入口不满足时不得执行写入；`appState` 缺失边界不 panic，按初始选择/输入规则处理。  
**And** 默认思考等级不兼容不阻断：Preview/Apply 成功，warning（如 `%s 不支持思考等级 %s，默认思考等级降为 %s。`、`%s 不支持思考等级 %s，本次跳过默认思考等级写入。`、`%s 不支持思考等级 %s，模型 %s 的默认思考等级降为 %s。`、`%s 不支持思考等级 %s，本次跳过模型 %s 的默认思考等级写入。`、`默认模型 X 声明为不支持思考等级，本次跳过默认思考等级写入。`、`默认思考等级 X 不在模型 Y 的菜单内（可选：...），已降为 %s。`、`默认思考等级 X 不在模型 Y 的菜单内（可选：...），没有更低的可用档位，本次跳过默认思考等级写入。`）发应用内警告通知（应用弹窗 `provider-apply-warnings`；同步/批量弹窗 `provider-sync-warnings`，常驻手动关闭），确认按钮保持可用；`ValidatePlan` 对 `modelReasoningLevels` 逐模型按工具 supported 校验归一，不支持的档位按最近低档降档、无低档则跳过并清空该模型等级；Grok 默认模型档位不在菜单时降档/跳过并同步回写 map；实际写入按降档结果，无低档则跳过该默认档（已有配置中的值不变），Apply 结果 `warnings` 携带同一组文本。  
**And** 应用/同步域入口成功但存在其他 warnings（缺 contextWindow/maxOutputTokens）时同样发应用内警告通知（常驻手动关闭）；确认阶段这些 `ProviderMutationResult.Warnings` 与预览 warnings 合并去重后发通知；不阻断应用；apply detail 可含能力警告数（UI 不展示 detail）。

## PROV-14 工具配置抽屉：打开、筛选搜索、空态、定位

**Given** providers state 含各目标 entries（applied/drifted/external、notes、protocol/modelIds/configPaths、defaultModelId、loadError 等；DSH 每个 profile 独立目标条目并带仅含 profile 名的 profile tag）；有 `focusTarget` 来自列表行已应用 chip。  
**When** 点击页头「工具配置」或 provider 列表行已应用 chip。  
**Then** 抽屉以 DialogShell 打开（eyebrow 应用到工具/title 工具配置/关闭按钮）；带 focusTarget 时打开后下一帧滚动到对应目标列表行（顶部留 8pt）且只首次挂载执行；说明段展示反读规则。  
**When** state 存在时查看工具栏。  
**Then** 搜索框与状态筛选组（全部/已应用/配置有偏差/外部配置）随正文正常滚动而非吸顶（避免滚到底部出现空白条）；输入关键字/切状态：匹配规则为工具名/profile/路径/协议/entry provider label/key/label/baseUrl/defaultModelId/modelIds/notes/protocol；无筛选时保留工具名命中工具；激活筛选且无条目匹配的工具隐藏；条目数显示在「已配置供应商：」标题行（匹配条目数 vs 条目数）；空态按 hasActiveFilter 区分 `没有匹配的工具配置。`/`还没有可查看的工具配置。`；loading 显示读取中；state 空且非 loading/error 时工具栏不渲染；关闭后重开重置筛选/错误/焦点。  
**And** 每个工具列表行显示工具图标（工具名前，`tool-agent-icon-{targetKey}`）+ 名称、模式徽标、行为说明 `?`（有 notes 时 hover Tooltip 直接展示 notes，不打开弹窗；工具头不显示条目数）；卡片内 loadError → AppLoadError `读取失败：{err}` 重试 reloadTarget；appErrors[target] → `刷新失败：{err}` 重试 reloadTarget；配置路径/支持协议/方言映射文本按规则显示。

## PROV-15 工具配置条目表与三类操作

**Given** 工具条目列表含 managed applied/drifted、external、平台已删漂移等。  
**Then** 条目使用紧凑表格（提供商/协议与地址/模型/操作 四列，协议与地址同列；模型列略宽且允许换行，表格本体相对工具头缩进 12pt；表格前始终显示与工具头对齐的标题：有条目时「已配置供应商：」+ 右侧条目数，无条目时「未配置供应商」且表格整体隐藏），缩进区域内允许表头下与行间 hairline，最后一行不加，工具之间仍只有一条全宽分隔线；表头仅在有条目时显示；模型列对 entry.modelReasoningLevels 中的模型如实显示 `{modelId}（{等级中文}）`（无等级保持 id，不融合全局默认思考等级；额外等级键按字典序补列）；提供商列显示主名称（external 显示 label 或「外部配置」、managed 显示当前 provider label（缺失回退 entry label/key）并在不同 key 时显示键）；notes 非空时名称右侧 `?` hover Tooltip 展示原始 notes（换行连接；无 notes 不显示问号；名称自身 Tooltip 只包名称文字，悬停问号时不触发名称气泡），不再把 notes 平铺在行内；key 仍作为名称下方元信息显示（等宽单行 + Tooltip）；drifted 徽标「配置有偏差」；地址列显示协议（最多 2 行）与 baseUrl（等宽最多 3 行换行截断 + Tooltip），空 baseUrl 不占位；模型列/地址列无内容显示 `—`；模型非空用 `、` 连接等宽最多 3 行换行截断；操作列右对齐显示按钮；操作按钮显示条件：重新应用仅 reapplyTarget 非空（有 providerId 且 provider 可解析；external/已删平台无）；移除仅 providerId 且非 external（含 drifted）；删除仅 external 且非 Claude；runningAction 时按钮禁用。  
**When** 点「重新应用」。  
**Then** 打开内嵌 ProviderApplyDialog（复用状态/动作），关闭后回抽屉；成功只刷新该目标列表行（`GetProviderAppState(app, profile)`），失败弹窗保持可重试、错误发应用内错误通知 `provider-apply-error`（常驻手动关闭，弹窗内不预留错误位）。  
**When** 点 managed「移除」→ 确认弹窗标题「移除应用」/描述说明将移除条目及默认模型引用清空、loading；确认调用 RemoveProviderFromApp(providerId, app, profile)，先单卡刷新后成功清 target；失败弹窗保持可重试，错误走应用内通知 `provider-remove-error`（常驻手动关闭，弹窗内不预留错误位）。  
**When** 点 external「删除」→ 确认标题「删除外部条目」/描述说明直接删外部内容不可恢复；确认调用 RemoveExternalEntry(app, profile, entryKey)；Claude 外部无删除按钮；失败弹窗保持可重试、错误发应用内错误通知 `provider-remove-error`（常驻手动关闭）；成功后单卡刷新、目标条目消失。  
**And** 关闭确认清 target；成功由单卡刷新/条目消失表达，失败通知手动关闭；确认弹窗叠在抽屉上。

## PROV-16 工具默认模型与默认思考等级

**Given** 工具列表行 state 条目含不同 provider/modelIds/defaultModelId/defaultReasoningLevel、工具 supportedReasoningLevels、providers 含/不含对应 provider。  
**Then** 默认模型下拉选项来自所有受管条目实际写入的 modelIds（跳过无 providerId/空 modelIds；一个模型一个候选；label provider.label/model.label 回退 id；即使 provider 删除或模型不在目录也出项；重复 provider+model 可出现重复 value）；value 为当前默认条目（JSON stringify pair）或空；placeholder「未设置」；disabled=runningAction 或 options 空；支持搜索过滤选项（输入关键字仅显示匹配 label 的选项，无匹配显示「没有匹配的模型。」）。  
**When** 切换默认模型。  
**Then** 调用 ApplyProviderToApp（含该目标 `profile`），仅重写所选模型所属 provider 条目：modelIds=该条目原 modelIds、defaultModelId=所选模型、defaultReasoningLevel=当前工具默认档位（保持）、preserveDefaultModel=false（显式切换必须覆盖现有默认），不传其他条目；先 reloadApp，成功由刷新行表达，返回的 warnings 发应用内警告通知 `provider-tool-default-warnings-<targetKey>`（常驻手动关闭）；失败发应用内错误通知 `provider-tool-default-error-<targetKey>`（手动关闭），不改动卡片默认值，不静默。  
**When** 域入口 Apply 成功但返回非空 warnings（如默认思考等级不在默认模型菜单、已降档或跳过写入）。  
**Then** 保存成功并刷新卡片，warnings 发应用内警告通知 `provider-tool-default-warnings-<app>`（常驻手动关闭，不在卡片内预留警告位）；错误与警告分别通过 `provider-tool-default-error-<app>` / `provider-tool-default-warnings-<app>` 通知表达。  
**And** 默认思考等级控件只在 supportedReasoningLevels 非空时显示（ZCode 不显示）；选项含「不设置（应用不改档位）」空值与 supported 顺序各档（label 中文（wire）或带「写入 X」映射）；选项与当前默认模型能力匹配：默认模型 `reasoning=false` 或 `reasoning_levels` 不含的档位 disabled 不可选，模型缺失/无等级元数据时工具 supported 全可选，当前值不在 supported 集合时在末尾追加禁用选项（label 中文（wire），未知标签回退 wire）使当前值即使不支持仍显示但不可选；value 当前默认 raw level 或空；disabled=runningAction 或没有当前默认条目（providerId 且 defaultModelId 的条目）；切换写进当前默认条目（保持其 providerId/modelIds/defaultModelId），档位空→null；无当前默认条目时不发请求（控件 disabled/输入 null）。

## PROV-17 Diff 预览（NSGo diff 组件与原文展示）

**Given** 业务域 previews 含多个 app、多文件，`file = {path, exists, oldContent, newContent}` 原文（旧/新内容可含明文 API Key）；旧文件可能不存在；业务域已就绪原文且未预计算 diff 行。  
**When** 打开单工具应用或同步/批量应用预览（或直接对 `diffPreview` 组件 fixture 测试）。  
**Then** 按 `(app, profile)` 分组显示目标名（DSH 另带仅含 profile 名的 profile tag；目标有 `applyNotes` 时在 agent 名后逐条以 muted 文案展示，TestID `diff-apply-note-{targetKey}`）；文件全部直接铺开、不做文件级收起/展开（无 toggle/chevron，静态路径 header `diff-file-path-<preview>-<file>` 使用 `ui.ListRow`，不 sticky），diff 不做外层缩进（与文件路径标题左缘对齐）；diff 本体使用 NSGo `ui/diff` View（`FitContent: true`），仅保留 diff 默认的未变行收起分隔条，其余默认行为完整保留：split 双栏、行号/gutter、增删行 tint、行内词级高亮、按后缀语法高亮、默认 `ContextLines` 折叠未变行为可展开分隔条（允许 NSGo 默认英文文案如 `Expand all` / `N unchanged lines`）、竖条 indicators、每侧独立横向滚动；不渲染内部纵向 `diff-scroll`，纵向滚动由弹窗唯一滚动区承担；不再有自绘「当前/应用后」栏标题、`sideBySideRows` 配对、`+ `/`- ` 前缀或 `diff-cell-*` TestID。  
**And** 预览直接展示真实内容：明文 API Key 原样出现在 old/new diff 文本中，不出现 `******`，弹窗标题为「变更预览」；目标文件不存在（`exists=false`、`oldContent=""`）时展示新增行，不显示读取失败；旧文件读取失败使预览失败显示错误并允许重试。  
**And** 能力警告不进入 diff 组件，由应用内警告通知呈现（常驻手动关闭）；模板复用 DSH `.credentials.yaml` 无实际变化时旧/新原文相同，diff 无增减行。

## PROV-18 模型选择列表共享组件

**Given** ModelSelectionList 传 items（普通项/disabled「已在模型目录」）、空 name、loading。  
**Then** 搜索按 model ID 与 name（trim lower）过滤；搜索无结果显示「没有匹配的模型。」，空数据/无搜索显示 emptyText；计数 `已选 N / M`（N 仅非 disabled 且选中，M 全部非 disabled，不随搜索变）；全选只加当前可见可选项（清空按钮 disabled 规则）；清空清全部含隐藏已选；disabled 项显示为勾选态不可交互并追加 ` · 已在模型目录`；普通行 label `id · name`（name=id 时不重复）；每次变更按 items 顺序归一 selected（测试可断言输出顺序）；loading 时禁用勾选/全选/清空；搜索状态随组件关闭销毁重置。

## PROV-19 动作包装 useProvidersAction/State 行为

**Given** fake api，记录调用。  
**Then** runProvidersAction 刷新语义（迁 Go 控制器单测）：
- `reloadTarget` 只调 GetProviderAppState(app, profile)，不调整页/不进入整页 loadingState，action 期间 runningAction=true，结束后 false；onSuccess 在刷新完成后调用且此时新卡片已落位；刷新失败保留旧目标卡片、appErrors[target] 记录错误、仍调 onSuccess、runningAction 复位；
- `reload` 调 GetProvidersState 一次在 onSuccess 前完成；失败写全局 error、仍调 onSuccess；不声明 reload/reloadApp 均不请求；
- action 抛错：onError 收到 extractErrorMessage 优先文案（fallback options.error「保存失败。」等），跳过刷新与 onSuccess，runningAction 复位；空错误用兜底；无 onError 静默吞掉不上抛仍复位。
**And** `useProvidersState`：整页重读 loadingState 置位/复位、error 成功清；背景/单卡刷新不改整页 loading；retry 清旧 error 再读；patch 单目标清对应 appErrors。

## PROV-20 模型/协议/思考等级纯规则单测矩阵

迁 Go 表驱动单测（原 `model.test.ts` 全部用例必须保留，不在此重复界面场景）：协议兼容、阻断文案顺序、三态转换/选项顺序、归一化 ID、entriesForProvider/appliedApps/applyTargets 三状态与替换列表/additive（协议不兼容工具过滤）、reapplyProvider、initialApplySelection（多模型/默认顺延/等级过滤/无 applied/目录空）、reasoningLevelOptions（未约束/交集）、reasoningLevelChoices（交集/保留 current/空选/additive 全集）、reasoningEffortWrite（映射/回退）、reasoningEffortMappingText（差异/全同名 null）、toolLevelOptions（含越界当前值追加禁用项）、hasModelId（trim/大小写）、mergeFetchedModels（已有/空 name/内部重复/trim）、providerSyncApps/initialSyncSelection/providerSyncInput（含按已选过滤的 modelReasoningLevels）/ providerSyncTargets（skipLines 去尾句号/partial/无候选 buttonTitle）/providerSyncResultText（全部组合与 apply 动词）、APP_LABELS 与 AGENT_LABELS 镜像、validateProviderForm（重名/编辑保留/allowEmptyModels）、formToInput、defaultModelInSelection、工具默认输入（候选/默认值/写入/无默认 null）、模型行不变量 `reasoningLevelChoices` 等。

## 测试命名建议（仅命名建议，不作为覆盖证据；实际测试函数名以覆盖矩阵 §1 为准）

- `TestPROV01PanelLoadSearchAndCards`
- `TestPROV02ProviderCardEditAndDelete`
- `TestPROV03CreateProviderTwoSteps`
- `TestPROV04ProviderMetadataAndSecretInput`
- `TestPROV05ModelDirectoryEditorTristateAndRows`
- `TestPROV06FetchModelsDialogFlowAndAttempts`
- `TestPROV07ModelDialogCreateAndDuplicate`
- `TestPROV08ModelsDevCompletionDialog`
- `TestPROV09ApplyTargetDialogNestingAndBlockers`
- `TestPROV10SingleApplyDialogSelectionPreviewAndApply`
- `TestPROV11SyncModelsDialogAndPerToolResults`
- `TestPROV12BatchApplyMode`
- `TestPROV13ProviderValidationErrorsAndWarnings`
- `TestPROV14ToolConfigDrawerSearchFilterFocus`
- `TestPROV15ToolConfigEntriesActionsAndRemovals`
- `TestPROV16ToolDefaultModelAndReasoning`
- `TestPROV17DiffPreviewNSGoViewAndRawContent`
- `TestPROV18ModelSelectionList`
- `TestPROV19ProvidersActionAndStateControllers`
- `TestPROV20ProvidersModelRulesTableTests`

## PROV-21 Codex 模型目录反读与配置路径

**Given** Codex `config.toml` 有活跃 `reins-` 条目与默认 `model`，同目录存在 Reins 写出的 `reins-models.json`；或 `model_catalog_json` 缺失/指向用户自有目录；或指针指向 Reins 目录但文件缺失/格式非法。  
**When** `GetProvidersState` / `GetProviderAppState` 反读 Codex，或打开工具配置抽屉/单工具应用弹窗。  
**Then** Codex 卡片 `configPaths` 始终包含 `config.toml` 与 `reins-models.json` 两个路径（配置不存在时也展示）；`model_catalog_json` 指向 Reins 自有 `reins-models.json` 时活跃条目 `modelIds` = 目录 `models[].slug` 按目录顺序（重复 slug 保留首个），`defaultModelId` 仍取 `config.toml` 的 `model`，工具抽屉模型列与默认模型下拉、应用/同步弹窗初始选择据此包含全部已写模型；指针缺失或指向用户自有目录时回退 `modelIds = [model]`（非空）；指针指向 Reins 目录但文件缺失或 `models` 结构非法时 Codex 卡片进入读取错误（`loadError`），不静默回退。  
**And** `reins-models.json` 的改动经单工具刷新（`GetProviderAppState`）与全量状态给出同一组 `modelIds`。

## PROV-22 DSH profile 独立目标、发现与共享凭据

**Given** `$DSH_HOME/profiles` 下存在多个 profile 目录（如 `web`、`desktop`、自定义名）以及应忽略的隐藏目录/`node_modules`/普通文件；或 profiles 目录不存在/为空；或 profiles 路径被同名普通文件占用；或同一 DSH 的 profile patch 中分别有 Reins 管理的条目与外部条目。  
**When** 调用 `GetProvidersState` 或 `GetProviderAppState("dsh", profile)`。  
**Then** 每个有效 profile 目录是一条独立 DSH `ProviderAppState`（`app=dsh`、`profile=<目录名>`、按名称排序；`configPaths` 指向该 profile 的 `cordis.patch.yml` 与共享 `.credentials.yaml`），非 DSH 工具仍只有一条 profile 空串的状态；忽略隐藏目录、`.name.staging-*`、`node_modules` 与普通文件；无可用 profile 目录时不生成 DSH 状态/预设（Reins 不创建 profile）；profiles 路径存在但不是目录时整次 `GetProvidersState` 返回错误 `读取 dsh profile 目录失败：<DisplayPath>：该路径不是目录（请检查是否被同名文件占用）`（`support.ErrNotDirectory`，`errors.Is` 可判），不吞成「无可用 profile」；单个 profile patch 损坏只给该 profile 条目 `loadError`，不阻断其它 profile；DSH 空 profile 报「无效的 dsh profile」，非 DSH 传非空 profile 报错；DSH Apply 目标 profile 目录不存在报 `dsh profile 不存在：{profile}` 且不创建目录。  
**When** `PreviewProviderApply` / `ApplyProviderToApp` 带 `profile` 应用同一提供商到两个 profile。  
**Then** 预览与实际写入分别只指向 `$DSH_HOME/profiles/<profile>/cordis.patch.yml`；两个 profile 的条目、默认模型、默认思考等级与漂移互不串扰；`.credentials.yaml` 共享同一 `REINS_*` ref 且保持 owner-only 0600；应用弹窗/同步弹窗输入带对应 profile；旧版全局 `cordis.patch.yml` 的 reins-only `llm-pi-ai` 行只作为文件输出清理（预览全量展示旧/新原文，不在预览时写盘）。  
**When** 从一个 profile 执行 `RemoveProviderFromApp`（或 `RemoveExternalEntry`）且另一 profile 仍保留同一路由/外部条目。  
**Then** 只改所移除 profile 的 patch 与该 profile 对应的默认引用；若其它 profile（或全局 patch）仍引用同一凭据 ref 则保留共享 `.credentials.yaml` 中的 ref，最后一个引用移除时才删除；外部条目删除在其它 profile 保持原样。  
**When** 在 UI 中对含多个 DSH profile 的状态执行目标选择、单工具应用、批量应用/同步、工具抽屉查看与操作。  
**Then** 每个 DSH profile 在 provider 行已应用 chip、目标选择行、单工具应用标题、工具抽屉卡片/默认设置/条目行与 diff 分组中均为独立目标（目标 key `dsh-{profile}`，含 `profile` 的 TestID）；每个 DSH 条目通过仅含 profile 名的 profile name tag 标识（tag 组件不带图标；provider 行已应用 chip 仅显示 `DeepSeek Harness · profile` 文本，不带图标），非 DSH 无 tag；目标选择行 Checkbox 内与工具抽屉卡片头工具名前均显示对应工具图标（`apply-target-agent-icon-{targetKey}` / `tool-agent-icon-{targetKey}`）；目标选择/勾选/批量计数/预览/确认/单目标刷新/移除/外部删除均携带该目标 profile；同一提供商可同时出现在多个 profile 的已应用 chip 与同步目标中，各自展示独立标签与结果；工具抽屉搜索匹配 profile，focus 精准定位对应 profile 卡片。  
**And** 纯 UI 规则：`providerApplyInput`/`providerSyncInput` 带 target `profile`；`findAppState` 按 `(app, profile)` 精确匹配；目标展示标签非 DSH 为 `appLabel`、DSH 为 `appLabel · profile`；应用/同步 warnings 与失败结果的多目标前缀使用目标标签。

## 旧测试去向

- `frontend/src/features/providers/model.test.ts`（1084 行）→ Go 表驱动单测 `TestPROV20`（全部规则逐条迁移，不得删弱断言；另补 UI 集成的 PROV-04/05/06/07/08/09/10/11/12/13/16 场景）。
- `frontend/src/features/providers/composables/useProvidersAction.test.ts`（10 断言）→ Go 控制器单测 + PROV-19 行为验证。
- 旧 Vue 组件（ProvidersWorkspace/ProvidersPanel/ProviderEditDialog/ProviderModelDialog/ProviderFetchModelsDialog/ModelsDevCompleteDialog/ProviderApplyTargetDialog/ProviderApplyDialog/ProviderSyncDialog/ToolConfigDrawer/ModelSelectionList/ProviderDiffPreview/ReasoningLevelsSelect）无前端组件测试 → 由上述 BDD 场景首次覆盖（注意同心实现：不要求与旧组件内部结构一样，只验收可观察功能）。
- `internal/providers/*_test.go`（约 119 个测试）与 `service_test.go` → 全部保留；入口层 parse 边界文案测试保留在 Go 入口测试；`types_wire_test.go` 等只为旧 TS bindings 的 wire 形状约束按架构决策清理或保留持久化需要部分。
- 旧文档漂移已在本功能文档 §7 记录，不按漂移旧文档实现。
