## Routilet 0.2.1

- 正式版：继承 beta.1 和 beta.2 的 Windows 工具链共享临时目录设置、安全检查及手动选择。
- 采用 Routilet UI 0.4.0，独立关于面板和 Adapter 组件详情，提供离线许可、版本和诊断复制。
- 保留安装、更新、回退、下载源和离线使用机制。
- 与 Companion 0.2.1、Observer 0.3.1 配套；用户已完成 Windows 实机验收。

## Routilet 0.2.1-beta.2（测试版）

- 采用 Routilet UI 0.4.0，独立关于 Routilet 面板及 Adapter 组件详情；提供版本、离线许可、反馈与诊断复制。
- 保留 beta.1 的 Windows 工具链临时目录设置与既有更新、回退机制。
- 仅更新 next，稳定版 latest 不变。

## Routilet 0.2.1-beta.1（测试版）

- Windows 工具链临时目录共享设置：自动选择、手动选择和目录检查。
- 关于 Routilet 和 Accoding Adapter 组件详情。
- 只发布到 next；保留稳定版 latest。目录检查不代替真实编译和调试验收。

## Routilet 0.2.0

- 更新通道与下载源采用统一的下拉选择器，支持键盘操作；修复读取状态残留。
- 默认使用国内镜像查询及下载安装，失败时回退 npm 官方源；继续由 pnpm 负责缓存和完整性检查。
- 统一视觉与交互状态，支持 Exam Kit v2 扁平手册资源。
- 保留安装、更新、回退、历史快照及离线运行机制。
