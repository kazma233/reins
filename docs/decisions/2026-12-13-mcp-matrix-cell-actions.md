# MCP 矩阵同步的收敛判定收成逐格动作

- 日期：2026-12-13
- 状态：生效中
- 来源：2026-12-11 架构评审第 6 号候选（「勾选 × 在场 → 创建 / 移除」的判定在预演与执行各写一遍，对称靠约定）
- 前置：[MCP 矩阵同步](2026-11-28-mcp-matrix-sync.md) 的命令面、按列收敛语义与「不做泛型同步引擎」都不变；预演确认清单仍只列状态会变化的格子（纯刷新不进清单）

## 背景

`planMcpSync` 只解释入参格子（哪些格子勾了），收敛判定散在两处消费点：预演用 `switch { case isChecked && !isPresent … }` 列变化，执行用 `if checked[…]/else isPresent` 收敛。同一张「勾选 × 在场」真值表写两遍，两处漂移（比如执行侧漏掉一种在场形态）不会让任何测试变红——语义靠对称约定维系。

## 结论

- 收敛判定收成唯一落点 `resolveMcpCellAction(checked, present) mcpCellAction`，动作是类型：`create`（勾选未装）、`refresh`（勾选已装，预演确认清单不列）、`remove`（未勾已装）、`none`（未勾未装）。
- 预演与执行都消费同一份动作：预演渲染 `create` / `remove` 两类（构造失败的创建项照旧只进 `FailedCreates`）；执行对 `create` / `refresh` 走 apply、`remove` 走移除。`existing`（盘面在场表）仍在各自命令内读取——预演与执行各自面对当下盘面，不共享一张落地的动作表（执行不拉快照的口径与分发计划决策一致）。
- 新增对称断言：同一份格子在预演清单与执行回执间的对应关系（create/remove 进预演，create/refresh 全部落 Applied，remove 落 Removed），守两处消费不被单边改写。

## 影响面

- `internal/workspace/mcp_sync.go`：新增 `mcpCellAction` 与 `resolveMcpCellAction`，预演与执行的循环改消费动作；命令面、DTO、writer 分发点不动。
- `workspace_mcp_sync_test.go`：新增动作表直测与预演/执行对称用例。
- 纯 Go 结构收拢，无 bindings 变化。
