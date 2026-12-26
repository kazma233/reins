# Reins

统一管理多个 Harness 工具的本地桌面应用，支持浏览历史会话与 token 用量、分发 Skills 与 MCP 配置、管理聚合提供商并一键应用到各工具。界面使用 NSGo 原生 Go UI（`github.com/nsgo-dev/nsgo`），业务域保持纯 Go，无 WebView。

支持 Codex、Claude Code、OpenCode、Pi、Grok Build、ZCode、DSH（DeepSeek Harness），以及 Skills/MCP 分发到 HermesAgent。

## 主要功能

### 历史会话与用量

- 自动发现各工具的本地会话，跨来源搜索、筛选、排序与分页浏览。
- 查看消息、工具调用、子代理过程、所用模型与 token 消耗；会话族自动聚合续跑、fork 与 subagent 线程。
- 单独统计各工具的 token 用量、缓存命中率与模型分布，按今日/7/30/90 天/全部窗口筛选与趋势图。

### Skills 与 MCP

- Skills 与 MCP 是两个平级顶层页面（与模型配置、历史会话、会话统计同级），不再有配置与分发包装层。
- 首页分别管理技能路径与 MCP 路径，页头进入「技能来源」/「MCP 服务」子页管理来源与服务；列表采用无卡片表面的全宽表格行（与模型配置一致）。
- 所有进入/返回使用统一页头导航（返回按钮位于页头左侧，进入按钮位于页头右侧）；历史会话详情同样使用统一页头并去掉独立返回栏。
- 集中管理技能路径与 MCP 路径，内置 Codex、Claude Code、OpenCode、Pi、Grok Build、ZCode、DSH 等预设。
- Skills 支持本地目录与 Git 来源，可预演后以目录链接分发，冲突路径跳过，外部技能需强确认才能删除。
- MCP 支持多路径矩阵同步，写入前统一预演，按路径收敛配置。

### 模型配置

- 管理聚合提供商的端点、协议（OpenAI Responses / Chat Completions / Anthropic Messages）、模型目录与 API Key。
- 模型可手工添加、从提供商接口拉取，或用 models.dev 补全元数据。
- 一键应用或同步到各工具，写入前预览脱敏 diff；支持默认模型、默认思考等级与逐模型能力映射。
- 反读各工具配置，区分「已应用 / 配置有偏差 / 外部配置」。
- `providers.yaml` 中的 API Key 为明文，文件本身即凭据边界。

## 数据目录

`config.yaml`、`providers.yaml` 与 Git 缓存位于 Reins 数据目录：

- macOS：`~/Library/Application Support/reins`
- Linux：`~/.config/reins`（遵循 `XDG_CONFIG_HOME`）
- Windows：`%APPDATA%\reins`

## 开发与构建

技术栈：NSGo（Go ≥ 1.27.5，原生 macOS AppKit / Windows Direct2D / Linux GTK4），无 WebView、无 Node 工具链依赖；不做分发打包（无 DMG/安装器/发行包），只做本地构建与按用户安装。

```bash
go tool nsgo dev          # 本机原生开发运行
go tool nsgo check        # vet（框架工具）
go tool nsgo test         # 无窗口 headless 测试
target="$(go env GOARCH)"; [ "$target" = amd64 ] && target=x64
go tool nsgo build -target macos_${target} -installers=false
task build                # 本地构建
task install              # 安装到当前用户（macOS ~/Applications/Reins.app）
```

文档：架构 `docs/architecture.md`、功能规格 `docs/features/`、BDD `docs/context/bdd-*.md`、功能覆盖矩阵 `docs/context/nsgo-parity-matrix.md`、开发 runbook `docs/runbooks/nsgo-development.md`。

## 许可证

[MIT](./LICENSE)
