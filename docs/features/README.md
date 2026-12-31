# Reins 功能说明（重写规格）

本目录是 Reins 的功能规格与验收依据（NSGo 原生 Go UI）。目标不是复刻旧界面，而是**功能不遗漏、行为约束不变**：界面允许完全重新设计（控件、布局、弹窗结构、交互细节都可换成 NSGo 惯用形态），但每项用户能力、状态、校验、错误语义、边界、并发/取消、持久化影响与部分成功语义必须保留。旧 Wails/Vue 前端与 `build/` 已移除，历史实现参考只作背景。

- 决策与口径：[docs/decisions/2026-12-23-nsgo-native-ui.md](../decisions/2026-12-23-nsgo-native-ui.md)
- 目标架构：[docs/architecture.md](../architecture.md)
- 功能覆盖矩阵（不遗漏的唯一清单）：[docs/context/nsgo-parity-matrix.md](../context/nsgo-parity-matrix.md)
- BDD 场景：`docs/context/bdd-*.md`
- 开发/测试/文档门禁流程：[docs/runbooks/nsgo-development.md](../runbooks/nsgo-development.md)
- 设计语言与主题令牌（外观可重构，主题仍遵循）：[docs/context/ui-design-language.md](../context/ui-design-language.md)

## 文档索引

| 文档 | 范围 | BDD |
|---|---|---|
| [app-shell.md](app-shell.md) | 应用壳、窗口、模式栏、关于页、模式切换状态保留 | [bdd-app-shell](../context/bdd-app-shell.md) |
| [shared-ui.md](shared-ui.md) | 共享控件、弹窗/确认/提示/下拉/多选/列表行为、反馈就地化、格式化、错误、通用约束 | [bdd-shared-ui](../context/bdd-shared-ui.md) |
| [sessions.md](sessions.md) | 历史会话：来源探测/切换、分页/搜索/排序/刷新、详情时间线/事件/子代理/图片/Markdown、缓存清理 | [bdd-sessions](../context/bdd-sessions.md) |
| [usage.md](usage.md) | 会话统计：时间窗、来源/模型筛选、指标、趋势图交互、图例/空态/错误 | [bdd-usage](../context/bdd-usage.md) |
| [workspace.md](workspace.md) | Skills 与 MCP 顶层页公共约束：首页/来源子页导航、表格式列表、配置文档与问题条目、刷新、共用加载/动作编排 | [bdd-workspace](../context/bdd-workspace.md) |
| [workspace-skills.md](workspace-skills.md) | Skills 顶层页：技能路径/来源 CRUD、发现/导入、路径内容管理、来源关联更新/移除、外部技能、预演/回执 | [bdd-workspace-skills](../context/bdd-workspace-skills.md) |
| [workspace-mcp.md](workspace-mcp.md) | MCP 顶层页：MCP 登记与路径 CRUD、表单校验、工具绑定与通知、矩阵同步、逐格结果 | [bdd-workspace-mcp](../context/bdd-workspace-mcp.md) |
| [providers.md](providers.md) | 模型配置：提供商 CRUD、密钥、模型目录/拉取/models.dev、思考等级、应用/同步、diff 预览、工具配置抽屉、外部条目 | [bdd-providers](../context/bdd-providers.md) |

## 读法约定

- **用语**：现行功能文档用「界面 / 界面层」与「业务域 / 域 / 域入口」；历史决策与归档里的「前端 / 后端」指已退役的 Wails/Vue 分层，仅作背景。
- **必须保留**：业务规则、校验与错误文案契约、状态分支（空/加载/错误/部分成功/禁用）、幂等/取消/竞态/回读、持久化与磁盘写入顺序、凭据脱敏；以及旧前端/后端测试中已守住的行为。
- **可重新设计**：布局、视觉样式、控件类型、弹窗组织方式、文案措辞（不改变语义与错误契约时）、滚动/折叠等交互细节；`docs/context/ui-design-language.md` 与 `better-ui` 提供设计参考而非像素验收。
- **不保留**：已移除的旧 Wails/Vue 实现细节（bindings、Teleport、CSS/z-index、DOM 定位、Events、KeepAlive 等）；历史文件路径只作背景，不作为实现依据。
- **无 i18n**：文案为中文 Go 常量；旧中文错误文案（被现有测试逐字断言）保持原文，UI 新文案可自然重写但不得丢失含义（发生了什么 + 当前可做什么）。
- **无截图**：本目录不要求和旧界面/浅深色截图对照；功能验收靠 `nsgotest` BDD、Go 单测与域测试。
- **状态**：功能条目在 `nsgo-parity-matrix.md` 标为 `已覆盖` 或 `明确移出（理由）`；§2–§6 旧清单仅保留历史去向（`已删除（旧前端清理）`）。
