# 平台矩阵

Phase 0 只冻结记录字段和限制，不代表任何平台验证已完成。所有证据状态目前为 not tested。

| 平台 | 控制端 | 被控端 | 采集 API | 输入 API | 权限状态 | 最低系统版本 | 测试设备 | 证据状态 | 当前限制 |
|---|---|---|---|---|---|---|---|---|---|
| Windows | 是 | 是 | Desktop Duplication API | SendInput | 未检查 | Windows 8+ API 基线，首批版本待冻结 | 待登记 | source implemented, device not tested | Windows adapter source added, CI build pending |
| macOS | 是 | 是 | ScreenCaptureKit | Core Graphics CGEvent | 未检查 | 待冻结 | 待登记 | not tested | 尚未实现权限引导和 Agent |
| Android | 是 | 分阶段 | MediaProjection | AccessibilityService dispatchGesture | 未检查 | 待冻结 | 待登记 | not tested | 尚未实现前台服务和厂商差异记录 |
| iOS/iPadOS | 是 | 屏幕共享和有限应用内交互评估 | ReplayKit 或公开版本适用的屏幕采集 API | 应用内 UIResponder 路径 | 未检查 | 待冻结 | 待登记 | not tested | 系统级远程触控进入 Phase 8 |

## 设备记录字段

每次真实测试至少记录操作系统版本、CPU、GPU、显示器分辨率、显示器刷新率、硬件编码器、网络类型、权限状态和客户端版本。

## 平台证据规则

- 任何已实现或已通过的表述必须链接到可重复的测试命令或设备记录。
- 权限被撤回、应用进入后台、显示器旋转、分辨率变化和网络切换需要单独记录。
- iOS 系统级控制结论必须来自公开 API 证据或可重复实验。

