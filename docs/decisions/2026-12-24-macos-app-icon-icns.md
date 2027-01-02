# macOS 应用图标使用 .icns 而非 Icon Composer .icon

- 日期：2026-12-24
- 状态：已被取代（2027-01-02 起图标源改为 SVG、由 NSGo 直接生成 `.icns`，仓库不再保留预渲染位图与 iconkit 步骤，见 [SVG 应用图标决策](2027-01-02-svg-app-icon.md)）；下文对白边根因的分析仍然成立，只是触发它的预渲染位图已不存在
- 来源：NSGo 原生 UI 重构后 Dock 图标出现白边，与旧 `.icns` 渲染效果不一致
- 关联：[NSGo 开发 runbook](../runbooks/nsgo-development.md)、[NSGo 原生 UI 重写](2026-12-23-nsgo-native-ui.md)、[SVG 应用图标决策](2027-01-02-svg-app-icon.md)

## 背景

- 现有 1024 主图 `assets/Icon.png` 已包含 96px 透明留边、圆角（220）与外阴影，是历史 iconkit 渲染出的预渲染位图，不是 full-bleed 画稿。
- NSGo 对 `icon.apple` 为 `.icon` 时会用 Xcode 的 `actool` 编译 Icon Composer 资源；macOS 26+ 把这套预渲染位图当作新式图标层，并叠加系统浅色底板，导致 Dock 出现白色边框。
- `.icns` 由 NSGo 原样复制进 bundle，不经过 `actool`，能保持旧图标的实际外观。

## 决策

- macOS 图标固定为 `assets/AppIcon.icns`；`nsgo.yaml` 的 `icon.apple` 指向它，不保留 `assets/AppIcon.icon`。
- `AppIcon.icns` 用 iconkit 从 `assets/Icon.png` 打包，禁用二次渲染以保留原构图：

  ```sh
  iconkit icons assets/Icon.png <dir> --inset 0 --corner-radius 0 --shadow off
  ```

- Windows 由 `icon.png` 生成，Linux 使用自动发现的 `assets/IconLinux.png`。
- 后续如要采用 Icon Composer 新式图标，应提供无留边/无预渲染圆角的 full-bleed 原始画稿并另行评审，不能直接把现有预渲染位图塞进 `.icon`。

## 影响

- 构建产物 `Contents/Resources/AppIcon.icns` 与旧版视觉一致，无白边；`Info.plist` 使用 `CFBundleIconFile=AppIcon`、不再生成 `Assets.car`。
- 图标更新流程：替换/生成新的 1024 主图后按上述 iconkit 命令重新打包 `assets/AppIcon.icns`，同步 Linux 图标并实机检查系统渲染。
- 文档同步：[runbook](../runbooks/nsgo-development.md)、[功能覆盖矩阵](../context/nsgo-parity-matrix.md) 第十九轮。
