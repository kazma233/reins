# 应用图标改为 SVG 单一源，由 NSGo 纯 Go 栅格化到各平台

- 日期：2027-01-02
- 状态：生效中（Windows 构建验证通过；macOS Dock / Linux 桌面实机渲染为本机证明缺口，见「验证」）
- 来源：用户要求生成适合项目、符合 NSGo 约定的应用图标并替换旧图
- 关联：取代 [macOS 应用图标使用 .icns 决策](2026-12-24-macos-app-icon-icns.md)、[NSGo 开发 runbook](../runbooks/nsgo-development.md)

## 背景

- 旧图标是 AI 生成的动漫风插画预渲染位图：`assets/Icon.png`（1024，自带 96px 留边、220 圆角与外阴影）、`assets/AppIcon.icns`（只能在 Mac 上用 iconkit 从 PNG 打包）、`assets/IconLinux.png`（128px）。三个二进制不可 diff、不可审，视觉上也与原生桌面图标的 squircle + 单一图形符号语言脱节。
- NSGo 的图标管线（v0.8.0 `cmd/nsgo/icon.go`、`image/svg`）：`icon.svg` 单一 SVG 源在纯 Go 中栅格化为 1024 位图；macOS 的 `.icns` 由 NSGo 自己从该位图生成（不经 `actool`，无需 Xcode），Windows 的 `.ico`（16–256）与 Linux 的 `<id>.png`（512）均由同一位图 box 降采样；`icon.windows`/`icon.linux` 可各指向自己的 SVG。
- 自动发现优先级：`assets/AppIcon.icon` > `assets/AppIcon.icns` 会被选为 `icon.apple`，`assets/Icon.png` > `assets/Icon.svg`；只要旧位图留在 `assets/`，就会压过 SVG。
- `image/svg` 对资产 SVG 是白名单：支持路径/基本形状、`linearGradient`/`radialGradient`、`transform`、`<use>`、`clipPath`、`opacity`；不支持 filter、mask、text、dash、嵌套 `<svg>`、`var()`，遇到即报错而不是静默丢弃。

## 决策

1. 图标源统一为 SVG，`assets/` 下不再保留任何位图：
   - `assets/Icon.svg`：macOS 形态——824/1024 留边的 squircle 底板（超椭圆 |x/a|⁵+|y/a|⁵=1，a=412，按对称性用 8 段三次贝塞尔拟合，每段两端切向固定、只优化两个手柄长，最小二乘解 d0=191.45 / d1=83.61，rms 0.47px；按 45° 镜像 + 90° 旋转拼成闭合路径），靛蓝对角渐变底（`#4338CA` → `#1E1B4B`）叠一层自上 14% 衰减到 0 的高光；图形为「缰绳汇束」：三根圆头缰绳（金 `#FBBF24` / 薄荷 `#5EEAD4` / 珊瑚 `#FB7185`，stroke 68）从上方收束进一个白色环（r=50，stroke 46），对应 Reins 的产品语义——多个工具（三色）由一个掌控点（环）收束。
   - `assets/IconWindows.svg`、`assets/IconLinux.svg`：同一图形与底色，底板改为近满幅 squircle（a=496，留 16px 边，手柄 d0=231.75 / d1=100.42），缰绳与环整体包在一个 `<g transform="scale(1.204)">`（= 496/412）中等比放大以保持与底板的比例——Windows/Linux 不做系统级遮罩也不留边，满幅更贴平台习惯；品牌形状与 macOS 一致。
   - `nsgo.yaml` 显式写 `icon.svg`、`icon.windows`、`icon.linux`，不写 `icon.apple`：没有 `.icns`/`.icon` 时 NSGo 从 SVG 生成 `.icns`，这是唯一不依赖 Xcode 且不会走 `actool` 的路径。
2. 视觉语言改为原生桌面图标（squircle + 单一图形符号 + 克制渐变），不再是插画；图形语义取自产品名——多根缰绳收束进一个环，三色区分「多个工具」、白环是「一个掌控点」。固定颜色只存在于图标资产，应用内 UI 仍全部取 NSGo 语义色（`ui-design-language` 的数据色/品牌色例外清单不变，图标资产不属于应用内 UI）。
3. SVG 只用栅格器支持的特性，不引入 filter/mask 阴影；底板高光用第二个 `<use href="#tile">` 叠一层带透明度的线性渐变实现（`<use>` 上的 `fill` 只在被引用元素自身未设 `fill` 时生效，故 `#tile` 在 `<defs>` 内不带填充）。缰绳汇束有两处绘制顺序/几何约束：白环必须画在三根缰绳之后，以盖住缰绳圆头伸入环带的部分；缰绳终点落在环外缘半径 76 处（stroke 68 → 圆头半径 34，向内只到 r=42），既不会触及环孔（内半径 27），也不会在环外露出彩色残端。
4. 图标更新流程：改 SVG → 用 NSGo 自带 `image/svg.Rasterize` 出预览（栅格结果即构建产物）→ `go tool nsgo check` → 本机目标 `go tool nsgo build` 核对产物。不再需要 iconkit。

## 影响

- 删除 `assets/AppIcon.icns`、`assets/Icon.png`、`assets/IconLinux.png`；`AGENTS.md`、`docs/architecture.md` 的资产说明同步。
- `Taskfile.yaml` `install-linux`/`uninstall-linux`：Linux 图标改为安装 NSGo 构建输出中与二进制同目录的 `<id>.png`（512px）到 `hicolor/512x512/apps/`，不再从 `assets/` 取 128px PNG；Windows 图标由 NSGo 嵌入 exe 资源，安装脚本不动。
- [2026-12-24 决策](2026-12-24-macos-app-icon-icns.md) 标记为已被取代：其中「预渲染位图经 `actool` 在 macOS 26+ 出现白边」的根因分析仍然成立，但仓库里不再有预渲染位图，该路径不再被触发。
- 后续若要采用 Icon Composer 新式图标（深色/浅色/着色变体），需在 Mac 上用 Xcode 26 制作 `.icon` 并另行评审；SVG 源可直接作为画稿来源。

## 验证

- 预览：三个 SVG 均经 `image/svg.Rasterize` 以 1024 与 512/256/128/64/32/16（box 降采样，与 `icon.go` 的 `scaledTo` 同算法）栅格通过；三色缰绳在 48px 及以上清晰可辨、32px 仍可区分，16px 下三根缰绳并成一个亮斑（stroke 68 在 16px 仅约 1px 宽），这是该图形的已知小尺寸表现，不是栅格缺陷。
- `go tool nsgo check`：`nsgo.yaml` 显式配置的图标路径在加载时 stat 校验；`go tool nsgo build -target windows_x64 -installers=false` 构建产物 exe 内含图标资源。
- Windows x64 / NSGo v0.8.0 实测：`gofmt -l .` 对受版本控制的 Go 文件为空；`go tool nsgo check -target macos,windows,linux` 6 个 vet 变体全过；`go tool nsgo test` 895 passed / 5 failed / 7 skipped（5 个失败全为 `internal/workspace` git 浅克隆测试，即矩阵第三十一轮记录的 MAX_PATH 环境项，本轮未改 Go 代码）；`go tool nsgo build -target windows_x64 -installers=false` 通过，`ExtractAssociatedIcon` 从 `Reins.exe` 取出 32px 图标为彩色缰绳图形，三色可区分。
- 证明缺口：本机为 Windows，macOS Dock 与 Linux 桌面的实机渲染未验证；两条路径与 Windows 共用同一 `readIcon` → `scaledPNG` 代码，差异只在 `.icns` 容器封装（`icns()`）与 Linux 写文件，实机检查留待在对应平台执行。
