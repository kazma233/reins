# MCP 登记名只收标识符字符集

- 日期：2026-12-21
- 状态：生效中
- 来源：产品要求——MCP 登记名会原样作为条目键写进各工具配置文件（JSON 键、TOML `[mcp_servers.<name>]`、YAML 键），并常被各工具 CLI 按标识符引用，空白与其他符号不可控

## 结论

- 新建 MCP server（`create_workspace_mcp`）与改名（`update_workspace_mcp` 的新名）的名字，trim 后只允许字母、数字、`-`、`_`；出现其他字符一律拒绝，报错点名名字。
- 历史数据不管：不迁移、不回查、不进问题条目（config problem）清单。存量条目的寻址、原地编辑（提交的名字与存量一致）、删除、矩阵同步照旧走 `normalizeMCPName` 的宽口径（trim + 非空）。用户主动改名时新名必须合法，改名手术（apply 新名条目 + remove 旧名条目）就是存量不合法名的唯一收敛路径。
- 收口点在前端表单与 Go inner 双侧：`buildMcpErrors` 的字段错误负责交互反馈，inner 校验是命令面契约门，前端校验不是安全边界。
- 范围只含登记 server 名。MCP 路径与技能路径的条目名是 Reins 内部寻址名，不进任何工具配置文件，维持 `normalizePathName` 的既有口径（trim 非空、不做字符集限制）。

## 明确不做

- 不给存量不合法名字新增问题条目类别——问题条目管「登记自身不成立」（空名、重名、必填缺失），字符集是输入门不是存量判定。
- 不做名字迁移或批量清洗。
- 不限制 MCP 路径 / 技能路径条目名的字符集。

## 影响面

- `internal/workspace/mcps.go`：新增 `validateMCPNameCharset`，接线 `CreateWorkspaceMCPInner` 与 `UpdateWorkspaceMCPInner`（改名分支）；`normalizeMCPName` 本身保持宽口径不动。
- `frontend/src/features/workspace/mcpForm.ts`：`buildMcpErrors` 名字字段新增字符集错误（存量名未变时豁免，与后端改名分支同口径）。
- 无 bindings 变化。
