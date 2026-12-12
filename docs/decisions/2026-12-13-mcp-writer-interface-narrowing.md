# 收窄 mcpFormatWriter：载体构造拆出、self 回填删除

- 日期：2026-12-13
- 状态：生效中
- 来源：2026-12-11 架构评审第 10 号候选（15 个接口方法里 7 个无调用方；`fileWriterBase.self` 回填是 Rust trait 默认方法的平移物，零值 struct 参与分发即空回调）
- 前置：[MCP 矩阵同步](2026-11-28-mcp-matrix-sync.md) 第 5 节不变——writer 四个操作入口与 `mcpFormatWriterFor` 唯一分发点都不动；[格式判定按扩展名](2026-11-19-mcp-format-detection-by-extension.md) 不变

## 背景

接口宽于任何实现的需要：条目构造（`desiredTomlEntry` / `desiredJSONEntry` / `desiredYAMLEntry` / `defaultJSONRoot`）对四种 config type 全量强制，于是 dsh patch（不进文件引擎）被迫填四个死桩、grokBuild（格式门只放行 TOML）被迫填三个；读者要逐个 writer 推可达性才能确认那些「仅支持 X」的报错无害。四个操作入口经嵌入基委托文件引擎时又要回调外层的构造方法，`self` 由构造函数回填——平移遗留，零值 struct 参与分发即空回调。

## 结论

- `mcpFormatWriter` 收窄到全员真实的 8 个方法：`prefixRequired` / `description` / `shapeExamples` / `entryKeyFor` + 四个操作入口。命令面（`entryKeyFor` / `prefixRequired` / `description` / `shapeExamples` 的消费点）与 dsh patch 的真实操作入口不受影响。
- 载体构造拆成按可达性声明的三个小接口 + 格式门：
  - `mcpFileDialect`：`ensureFormatSupported`（文件引擎的格式门；dsh 不进引擎，不再实现）。
  - `mcpJSONEntries`（`defaultJSONRoot` + `desiredJSONEntry`）：common、opencode。
  - `mcpTomlEntries`（`desiredTomlEntry`）：common、grokbuild，以及 opencode 的可达报错桩（保留原文案「OpenCode config type 不支持 TOML。」）。
  - `mcpYamlEntries`（`desiredYAMLEntry`）：仅 common。引擎的 YAML 分支对未声明该载体的方言回退同一句「该 config type 不支持 YAML 载体。」——与被删除的嵌入基桩逐字一致，opencode 指到 .yaml 文件的既有报错路径不变。
- 文件引擎四个函数（`readFileEntries` / `previewFileEntry` / `applyFileEntry` / `removeFileEntry`）的入参从 `writer mcpFormatWriter` 改为 `dialect mcpFileDialect`，载体分支内做类型断言；断言失败的新报错只可能在新 writer 漏声明载体时出现，替代旧死桩。断言置于根读取之后：文件解析错误优先于载体缺失（与旧实现的错误优先序一致）。
- `fileWriterBase` / `initSelf` / `newFileWriter` 整体删除：三个文件形态 writer 的四个操作入口改为一行委托（把自身作为方言传给引擎），不再有构造期回填与零值空回调隐患。
- grokBuild 删除 `desiredJSONEntry` / `desiredYAMLEntry` / `defaultJSONRoot` 三个死桩；dsh patch 删除四个死构造。新增 writer 只声明自己到得了的载体，漏声明在引擎分支得到明确报错而不是填桩。

## 明确不做

- 不动 `mcpFormatWriterFor` 唯一分发点与四个操作入口的签名（矩阵同步决策第 5 节）。
- 不合并三个载体接口为一个「条目构造」大接口——那会重新逼 grok / dsh 填死桩。

## 影响面

- `internal/workspace/mcp_formats.go`：接口拆分与收窄、删基与回填、三个 writer 的操作入口改一行委托、删 7 个死构造。
- `internal/workspace/mcps.go`：文件引擎四函数入参改方言 + 载体断言。
- 行为零变化：所有可达路径的报错文案逐字保持（opencode 的 TOML 桩、YAML 回退文案），既有 writer 测试全量守护。
