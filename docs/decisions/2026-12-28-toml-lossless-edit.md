# TOML 读写迁移到 pelletier/go-toml/v2 并保留用户排版

- 日期：2026-12-28
- 状态：生效中

## 结论

- TOML 解析/编码从 `github.com/BurntSushi/toml` 换成
  `github.com/pelletier/go-toml/v2`。
- 写入使用 `github.com/pelletier/go-toml/v2/unstable/edit` 做文档级手术编辑：
  只改动 Reins 自己拥有的键/表，保留其余行的注释、空行、键序与原始引用/键拼写。
  该包目前只由 v2 分支提供（未进正式 tag），依赖固定到 pseudo-version
  `v2.4.4-0.20260718201843-686c980c4758`。
- Reins 拥有的已有表按键级同步：已有键原位更新（保留键前注释与行尾注释），
  缺失键追加到该表键区，不再写入的旧键删除；表头注释保留；只有旧值类型与
  新值不兼容（如表/数组变标量）或整表替换时才删除后重建。移除条目只删对应
  键，不因删掉父表最后一个键而删除共享表头及其注释（如 Grok 的 `[model]`）。
- 旧式数组表（如 `[[model.<key>.reasoning_efforts]]`）按元素同步：保留数组
  表形态、元素表头与元素内键注释，元素长度收缩时删除多余元素，增长时追加
  新元素；只有元素类型不兼容才整路径删除重建。
- 新建表（含空表）写独立 `[path]` 表头并追加在最近父表子树之后
  （`unstable/edit` 的插入语义），不重排其他表。
- 落盘契约更新为：合法 TOML + 语义往返 + 幂等 + 未改动区域逐字节保留。
  新写入/更新值的拼写由 go-toml v2 编码器决定（不追求与旧 BurntSushi 或 Rust
  `toml` 的引号/空行拼版一致）。

## 关键取舍

- **保留注释和排版优先于逐字节最小 diff**：实际写入仍走各域现有原子写；
  已有 Reins 表不整表删除重建，避免丢用户写在表头/键上的注释。
- **读侧仍解码为 `map[string]any`**：Inspect/prefill 等业务形态不变；
  go-toml v2 的本地日期类型（`LocalDate` 等）只在配置值里透传/重写，不进入
  业务 DTO。
- 复现现实边界：头部 UTF-8 BOM 在解析前剥离、写回时保留（旧 BurntSushi 也会
  吃掉 BOM；go-toml/v2 直接拒绝 BOM）。空白/缺失文件按空文档创建，非法 TOML
  一律解析失败、不写盘。
- **错误契约保留**：providers 的 `TOML 解析失败：{path}` 与 workspace 的
  `TOML 配置解析失败：{path}：{err}` 文案不变；错误不携带整份配置内容。
- **依赖风险**：`unstable/edit` 不承诺 semver 兼容，升级需复测；固定版本避免
  上游变动直接影响构建与落盘行为。

## 失效文档

无。
