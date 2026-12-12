# 工具默认模型 / 默认档位的输入组装收进 model.ts

- 日期：2026-12-13
- 状态：生效中
- 来源：2026-12-11 架构评审第 3 号候选（工具默认模型/档位规则两条写入路径零测试、困在 670 行抽屉；「默认模型必须在已选集合内」三份拼写，其中一份在未测的 watch 里）
- 前置：[提供商工具级默认模型与档位](2026-12-09-provider-tool-defaults.md) 的行为口径不变——切默认模型 = 重写该模型所属条目、其余条目不动；改档位 = 写进当前默认模型所属条目

## 背景

应用弹窗与同步弹窗的输入构造器都在 `model.ts`、有直测；工具配置抽屉的第四条路径（工具默认模型 / 默认档位）的候选构建、当前值读取与两条写入输入全部住在抽屉 script 里，零测试。决策明文的用户可见规则（切默认模型 → 重写该提供商的模型集）没有接缝。同一条「默认模型必须在已选集合内」不变量写了三遍：`initialApplySelection`、`providerSyncInput`（都已测）与 `ProviderApplyDialog` 的 watch（未测）。

## 结论

- `model.ts` 新增工具默认输入构造器，与既有三个构造器同区同测法：
  - `toolDefaultModelOptions(appState, providers)`：候选 = 各受管条目实际写入的模型（跳过无提供商归属或空模型的条目），label 取提供商与模型的展示名。
  - `currentDefaultEntry(appState)`：有提供商归属且写了默认模型的条目（抽屉的档位禁用判定也消费它）。
  - `toolDefaultModelValue` / `toolDefaultReasoningValue`：当前默认模型选项值与档位值的读取。
  - `toolDefaultModelInput(appState, option)`：切默认模型的写入输入（重写该条目、档位保持当前值）。
  - `toolDefaultReasoningInput(appState, value)`：改档位的写入输入（写进当前默认条目）；无当前默认条目时返回 `null`，由调用方决定不动。
- 「默认模型必须在已选集合内」收成唯一实现 `defaultModelInSelection`：不在集合内顺延为第一项、集合为空清空。`initialApplySelection`、`providerSyncInput` 与应用弹窗的 watch 三处全部改它。
- 抽屉只剩事件接线：`saveToolDefault`（错误落点与刷新编排，依赖 `runProvidersAction`）留在抽屉，两个 setter 调用构造器后交它执行。

## 明确不做

- 不改任何行为口径：候选排序、label 拼写、档位保留规则逐字保持。
- 不把 `saveToolDefault` 搬进 model.ts——它依赖 providers 域的动作运行器，是编排不是规则。

## 影响面

- providers 域：`model.ts` 新增七个导出（含不变量 `defaultModelInSelection` 与 `currentDefaultEntry`）；`ToolConfigDrawer.vue` 删除同区私有函数改导入；`ProviderApplyDialog.vue` 的 watch 改用不变量；`model.test.ts` 新增直测（含不变量的三路行为）。
- 纯前端结构收拢，无 Go、bindings 变化。
