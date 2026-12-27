# 未受管控 MCP 快捷回填

日期：2026-12-27

## 背景

MCP 路径巡检已把目标配置文件里存在、但不在 `config.yaml` 的 `mcps` 登记中的条目列为未受管控条目（`inspection.mcpPaths[*].entries` 中 `managed=false`），界面只以中性 pill 展示。用户要把这类既有 MCP 纳入 Reins 时，仍需在「新增 MCP 服务」弹窗里手填名称、传输方式、命令/参数/环境变量或 URL/请求头/超时；这些字段已经存在于目标配置文件里，重复录入既易错又无必要。

## 决策

1. **候选随巡检下发，不新增取数 API。** `McpPathEntryInspection` 对未受管控条目附加可选 `prefill`（canonical `transport/command/args/env/url/headers/timeout`），受管条目不携带。数据来自 `GetWorkspaceState` 的既有巡检读取，随工作区状态刷新更新；不落盘、不维护第二份状态。
2. **反读归 writer。** 在每个 `mcpFormatWriter` 上提供既有条目 → `prefill` 的反读方法，经唯一分发点 `mcpFormatWriterFor` 调用；`common` JSON/TOML/YAML、`opencode` JSON、`grokbuild` TOML、`dsh` Cordis patch 各自解析自己的字段口径与超时单位（统一回毫秒），UI 不复制格式知识。反读是 best-effort：无法识别的条目保留在候选列表但省略 `prefill`。
3. **候选聚合在 UI，按名称去重排序。** 只收集 `managed=false` 条目；跨路径同名只展示一次，优先保留带 `prefill` 的条目（否则保留首个出现项），按名称字典序展示。同一名称在不同路径配置不同时，回填用首个可解析的那份配置，其余仍由用户在表单中调整。
4. **点击只回填，不自动登记。** 仅在「新增 MCP 服务」弹窗创建形态的 body 顶部显示一行 `未受管控：` 和可点击名称；点击后回填表单并清除字段/表单错误，保持弹窗打开，仍由用户点击「添加」走既有 `CreateWorkspaceMCP` 校验与写入。名称不自动清洗或改写，非法字符由既有的名称字符集校验提示。

## 边界

- 不改矩阵同步、删除清理、路径条目展示与在场判断；未受管控条目仍然只读展示、不参与同步。
- 回填只恢复 Reins canonical 字段；目标配置里的 `enabled`/`disabled`、`cwd` 等 Reins 无对应字段的键不进入表单。
- 编辑弹窗不显示该行。
