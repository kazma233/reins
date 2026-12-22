# Reins

统一管理多个 Harness 工具的本地桌面应用，支持浏览历史会话与 token 用量、分发 Skills 与 MCP 配置、管理聚合提供商并一键应用到各工具。

支持 Codex、Claude Code、OpenCode、Pi、Grok Build、ZCode、DSH（DeepSeek Harness）。

## 主要功能

### 历史会话与用量

- 自动发现各工具的本地会话，跨来源搜索、筛选、排序与分页浏览。
- 查看消息、工具调用、子代理过程、所用模型与 token 消耗；会话族自动聚合续跑、fork 与 subagent 线程。
- 单独统计各工具的 token 用量、缓存命中率与模型分布。

### 配置与分发

- 集中管理技能路径与 MCP 路径，内置 Codex、Claude Code、OpenCode、Pi、Grok Build、ZCode、DSH 七种预设。
- Skills 支持本地目录与 Git 来源，可预演后以目录链接分发，冲突路径跳过，外部技能需强确认才能删除。
- MCP 支持多路径矩阵同步，写入前统一预演，按路径收敛配置。

### 模型配置

- 管理聚合提供商的端点、协议（OpenAI Responses / Chat Completions / Anthropic Messages）、模型目录与 API Key。
- 模型可手工添加、从提供商接口拉取，或用 models.dev 补全元数据。
- 一键应用或同步到七个工具，写入前预览脱敏 diff；支持默认模型、默认思考等级与逐模型能力映射。
- 反读各工具配置，区分「已应用 / 配置有偏差 / 外部配置」。
- `providers.yaml` 中的 API Key 为明文，文件本身即凭据边界。

## 数据目录

`config.yaml`、`providers.yaml` 与 Git 缓存位于 Reins 数据目录：

- macOS：`~/Library/Application Support/reins`
- Linux：`~/.config/reins`（遵循 `XDG_CONFIG_HOME`）
- Windows：`%APPDATA%\reins`

## 开发与构建

技术栈：Wails v3（Go）+ Vue 3 + TypeScript + Vite。

环境要求：Go ≥ 1.26、[wails3](https://v3.wails.io/learn/install/)、Node.js ≥ 20.19、pnpm、[go-task](https://taskfile.dev/)。

```bash
# frontend/
pnpm install   # 安装前端依赖
pnpm check     # 类型检查
pnpm test      # 前端测试

# 仓库根目录
task dev                 # 开发运行
task build               # 生产构建
go test ./internal/...   # Go 测试
```

## 许可证

[MIT](./LICENSE)
