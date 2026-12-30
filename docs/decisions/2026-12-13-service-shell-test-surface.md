# Wails 方法薄壳进入测试面

- 日期：2026-12-13
- 状态：生效中（2026-12-29 修订：workspace 取消槽随 [全局浅克隆拉取决策](2026-12-29-skills-source-global-fetch.md) 删除，`service_test.go` 的取消槽分区改为验证 `SyncSkillSources`/`GetSyncSkillOptions` 等只读/串行入口；正文中的取消槽与 `TestSkillSourceFetchCancelStateCancelsCurrentSlotOnly` 仅作历史背景）
- 来源：2026-12-11 架构评审第 7 号候选（前端跨的接缝是 service.go 薄壳，全部测试却绕过它直达 *Inner——wire 接缝只有生产适配器没有测试适配器）
- 前置：不改任何生产代码与行为口径；域边界与命令面照旧（见各域 service.go 头注与 2026-05-22-domain-boundaries.md）

## 背景

薄壳里有真东西：wire 串 → 枚举的解析边界（providers 的 `parse*` 家族、workspace 的 `parseMcpTransport`、session 的 `ParseSourceApp` 调用位）、散参 → 域内 Input 的装配（workspace 的 9 个位置参数 → `RawMcpConfig`）、~~取消槽登记（`fetchCancel.Begin()` 的调用位）~~（2026-12-29 起取消槽已删除，改为验证只读/串行入口）。装配错位或解析漏分支时，编译期 bindings 只对齐参数顺序，守不住壳内逻辑——而测试全部绕过薄壳，这些都没有第二个适配器盯着。

## 结论

- 每域一张表驱动的薄壳测试（`service_test.go`，与生产同包），给同一接缝补上测试适配器。三个分区：
  - **正常路径**：经薄壳调一次真实命令，断言装配结果落库（workspace：`CreateWorkspaceMCP` 的 transport 解析、`created_at` 壳内填充与参数透传；providers/session：合法 wire 串解析通过并委托 inner）。
  - **解析报错**：未知 wire 串在壳内拒绝、无副作用，文案逐字断言（与 Rust serde 边界/`ParseSourceApp` 一致）。
  - **取消槽**（历史，2026-12-29 已废止）：~~取数命令进壳即登记取消槽（`fetchCancel.cancel` 非空），取消命令空操作不 panic（workspace 独有；槽本身的换槽语义已有 `TestSkillSourceFetchCancelStateCancelsCurrentSlotOnly` 守护）~~；改为验证 `SyncSkillSources`/`GetSyncSkillOptions` 等只读/串行入口。
- session 域无取消槽、providers 域无取消槽，各自按实际壳面取分区。

## 明确不做

- 不为薄壳引入接口抽象或 mock 框架；测试就是第二个适配器，直连真实 store 与状态。
- 不逐命令铺全量薄壳用例——inner 行为由既有测试守护，薄壳测试只守壳内三件事。

## 影响面

- 新增 `internal/workspace/service_test.go`、`internal/providers/service_test.go`、`internal/session/service_test.go`。
- 纯测试新增，无 bindings 变化。
