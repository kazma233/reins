# ZCode 反读：模型从 modelOrder / personalModelIds，模板条目的协议不落盘

- 日期：2026-12-09
- 状态：生效中
- 来源：用户反馈工具配置里 ZCode 的协议和模型为空

## 背景

ZCode 的 `provider_config.json` 有两种条目形态：

- Reins 写入的自定义条目：`config.api` 带 `type` / `baseUrl`，还写 `personalModelIds` 与 `modelOrder`；
- ZCode 官方模板条目：只带 `templateId` / `providerName` / `personalModelIds` / `modelOrder`，不写 `config.api`；模板的协议和内置模型由 ZCode 安装包内的 `resources/config/provider/zcode-builtin.json` 决定。

原反读只读 `config.api.type`，没有读 `modelOrder` / `personalModelIds`，所以：

- 所有 ZCode 条目（包括 Reins 写入的）模型清单都是空；
- 官方模板条目的协议本来就不在用户配置文件里，无法反读。

## 结论

1. **模型清单**：反读 `config.modelOrder`（ZCode 选择器的顺序），再追加 `personalModelIds` 中没有出现的自定义模型；Reins 条目与外部模板条目共用这一口径。
2. **协议**：只从自定义条目的 `config.api.type` 反读并归一化为 Reins 协议枚举；官方模板条目的协议保持未知。
3. **不读取 ZCode 安装包资源，也不按 providerId 猜协议**：内置模板路径跨平台不稳定，同名 provider 也不保证同一模板。官方模板条目在工具配置里显示「—」，备注说明协议由 ZCode 内置模板决定。
4. 默认模型不反读：ZCode 的模型选择是会话级，不落盘，Reins 不伪造一个默认值。

## 影响面

- `internal/providers/app_zcode.go`：新增 `zcodeEntryModelIDs`；`Inspect` 会为两类条目填 `ModelIDs`，模板条目补协议未知说明。
- `internal/providers/providers_zcode_test.go`：反读断言覆盖 Reins 条目和外部模板条目的模型清单。
- 无前端契约变更；工具配置的模型列直接显示反读结果。
- 验收：`gofmt`、`go vet ./...`、`go test ./internal/...`。
