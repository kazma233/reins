# 单发取数的 latest-wins 状态机收进 shared/lib

- 日期：2026-12-12
- 状态：生效中
- 来源：2026-12-11 架构评审第 2 号候选（同一台「请求号 + 过期丢弃 + loading / error + 只有最新请求收尾」机器手写 8 份、零测试；4 处用 `createRequestGuard`、4 处裸计数器且命名各异）
- 前置：与 [createPagedList](../../frontend/src/features/sessions/composables/createPagedList.ts) 同构同级的收编（其注释记录了同一次性质的收编先例）；`shared/` 不承载业务类型（[域边界](2026-05-22-domain-boundaries.md)），本模块只依赖 Promise 与 ref

## 背景

单发取数（一次请求、最新结果生效）的竞态纪律此前每处手写：请求号捕获、成功 / catch / finally 三处过期检查、loading 与错误位的写回时序。跨 providers、sessions、workspace 三个域共 8 处，其中 4 处经 `createRequestGuard` 只收了令牌，另 4 处连令牌都是裸计数器（`requestToken` / `loadToken` / `overviewToken`）。全部住在没有测试环境的 .vue 里，竞态正确性零验证；命名分裂让「同一台机器」要靠读代码确认。

评审时第 8 处是 `SourceAssociatedDialog.vue`；卡 1（分发计划收后端）已把它的机器搬进 `useSourceAssociatedPreview` 组合式（有自己的测试），形状是「读预演 → 按需拉取 → 重读」的多段 await 管线，不是一次请求收尾的单发形状。

## 结论

### 1. 新模块：`shared/lib/latest-wins.ts`

- `createLatestWins<T>()` 返回 `{ loading, error, run, invalidate }`：一次 `run({ fetch, apply, failureText, isCurrent?, onFailed? })` 内部完成令牌捕获、启动置 loading 清 error、成功仅最新且未过期才 `apply`、失败仅最新才写 `error`（经 `extractErrorMessage` 归一）并调 `onFailed`、finally 仅最新清 loading；`isCurrent` 是调用方的额外过期判定（输入快照、选择 key、watch 清理标志），闭包自带每次运行的上下文。
- `invalidate()` 作废在途请求并把 loading / error 复位，对应各弹窗打开 / 关闭、清空选择时的既有动作。
- 令牌原语复用 `createRequestGuard`，不另造第二套；模块不收业务类型，数据落点由 `apply` / `onFailed` 声明（与 createPagedList 的 apply / onError 同法）。

### 2. 收编范围：8 处全部，两种方式

- **7 处 .vue 单发取数**（ProviderApplyDialog、ProviderSyncDialog、ModelsDevCompleteDialog、SessionWorkspace 详情、SessionDetail 子代理弹窗、SkillPathManageDialog、SkillsPanel）改用 `createLatestWins`，组件只保留取数发起、数据落点与文案。
- **第 8 处 `useSourceAssociatedPreview`**：多段管线中除令牌外的状态（前台 / 后台、拉取说明、降级通道）都是领域语义，单发模块不应为它加接管式钩子——避免为单一消费方扩接口。它收编的是令牌原语：裸计数器换成 `createRequestGuard`（新模块的同一地基），管线逻辑与其测试不动。
- `useSkillPreview` 不在收编范围：它是评审报告引用的先例形态（已测组合式），其防抖重筛与快照校验超出单发形状，保持现状。

### 3. 语义保持

- 过期判定的层级与搬移前一致：loading 的清除只看令牌（finally），`apply` / 错误写回同时看令牌与调用方 `isCurrent`。
- store 桥接：SessionWorkspace 的加载位在 store（`setLoadingDetail`），用 `watch` 把模块 loading 同步进去；早退分支靠 `invalidate()` 的复位经同一桥生效。
- 统一的两处微观差异（搬移前各调用点本就互不一致，取多数派口径）：
  - `run` 启动即清上一条错误。SkillsPanel 原来是成功才清，重读在途期间旧错误文案会提前消失；失败仍会写入新错误，收敛结果一致。
  - ModelsDevCompleteDialog 命中 exact-match 后弹窗状态由手写 `"loading"` 停留改为推导出空态；两个父组件都在 `@apply` 首行同步关闭弹窗，瞬态不可见。
- 组件零测试环境不变：模块配 vitest 直测（mock promise 驱动竞态），7 个调用点过类型检查与构建。

## 明确不做

- 不动 `createPagedList` / `createTimelineLoader` / `useSkillPreview` / `useSourceAssociatedPreview` 的管线逻辑。
- 不给 latest-wins 模块加重试、防抖、取消回调（后端协作式取消已有 `cancelSkillSourceFetch` 口径）等单发之外的机制。
- 不新增领域术语；「latest-wins」沿用 `request-guard.ts` 既有注释词汇。

## 影响面

- `frontend/src/shared/lib/`：新增 `latest-wins.ts` 与 `latest-wins.test.ts`。
- providers 域：`ProviderApplyDialog.vue`、`ProviderSyncDialog.vue`、`ModelsDevCompleteDialog.vue` 的预览 / 拉取函数改为模块消费。
- sessions 域：`SessionWorkspace.vue`（详情加载 + store 桥接）、`SessionDetail.vue`（子代理弹窗状态拆为 base + 模块状态的 computed 合成）。
- workspace 域：`SkillPathManageDialog.vue`、`SkillsPanel.vue`、`useSourceAssociatedPreview.ts`（令牌换 `createRequestGuard`）。
- 纯前端结构收拢，无 Go、bindings 变化。
