# 工程约束

- UI 仅通过 `internal/ui/<domain>` 与 `internal/ui/shared` 组织；跨域工具静态知识来自 `internal/agents`，界面域互不依赖（NSGo 重写后旧 Vue `@shared` 别名约束退役）。

## 存储位置契约

以下名称写入用户磁盘或会话数据，属产品契约，改动即换存储位置/标记：

- 应用数据目录：`~/Library/Application Support/reins/`（macOS；Linux 为 `~/.config/reins`、遵循 `XDG_CONFIG_HOME`，Windows 为 `%APPDATA%\reins`；config.yaml、providers.yaml、git cache 所在）
- 会话摘要缓存：`~/.reins/session-summary-cache_v5.db`（`SummaryDBFileName`，`internal/session/summary_cache.go`）
- 会话目录行缓存：`~/.reins/session-rows-cache_v1.db`（`RowsDBFileName`，`internal/session/rows_cache.go`）
- 用量小时桶缓存：`~/.reins/usage-day-cache_v3.db`（`UsageDayDBFileName`，`internal/session/usage_day_cache.go`）
- Git 来源刷新标记 key：`reins-last-fetch`（`internal/workspace/skills.go`），两处落点同 key：
  - 每来源：`<appDir>/git/<owner>/<repo>/.git/reins-last-fetch`，内容为直接克隆所用的 ref，mtime 为来源上次拉取时间；
  - 全局：`<appDir>/git/reins-last-fetch`，内容 `skills`，mtime 为 Skills 来源全局上次拉取时间（12 小时自动检查用，部分/全部失败也刷新）。

2026-09-09 项目由 agent-tools 改名 Reins，存储位置全新启用，旧 `agent-tools` 数据目录与 `.agent-tools` 缓存不做迁移、不做兼容。

2026-11-19 清理：导入器版本标记 `reins/0.1.0` 与 Pi 导入事件 customType `reins-import` / `reins-import-unknown-role` 在 Rust 源码（首提交）与 Go 全树均无代码引用，属文档残留，不再列为存储契约；Rust 时代的格式化工程约束随迁移退役（Go 侧用 `gofmt -w`，见 AGENTS.md 收尾检查）。
