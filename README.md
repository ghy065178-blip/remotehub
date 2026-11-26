# 跨平台远程控制软件

本项目按“跨平台远程控制软件开发规划路线”分阶段建设，目标是实现经过用户授权的跨平台设备查看与控制。

## 当前阶段

当前处于 **Phase 1：Windows 局域网闭环开发**。

Phase 1 正在实现 Windows 桌面采集、H.264 编码、输入注入和局域网会话边界。当前已完成设备无关核心和 Windows API 适配器源码，仍需 Windows CI 编译和两台真实 Windows 设备验收。

## 快速验证

本地安装 C++20 编译器和 Python 3 后运行：

    make ci

当前开发环境若没有 Go，make ci 会在服务端检查处明确报告缺少 Go 工具链。GitHub Actions 会使用 Go、CMake 和三平台矩阵完成完整构建验证。

也可以分别运行：

    python3 scripts/validate_docs.py
    make test
    cd server/signaling && go test ./...

## 文档

- [完整路线](docs/roadmap.md)
- [需求与边界](docs/requirements.md)
- [架构](docs/architecture.md)
- [协议](docs/protocol.md)
- [安全设计](docs/security.md)
- [平台矩阵](docs/platform-matrix.md)
- [性能口径](docs/performance.md)
- [测试体系](docs/testing.md)
- [开发状态](docs/STATUS.md)

## 阶段顺序

1. Phase 0 需求冻结与工程初始化
2. Phase 1 Windows 局域网闭环
3. Phase 2 信令、身份和互联网连接
4. Phase 3 macOS 桌面端与移动控制端
5. Phase 4 Android 被控端
6. Phase 5 音频、剪贴板和文件传输
7. Phase 6 144Hz、30 Mbps 与高画质模式
8. Phase 7 生产化与安全加固
9. Phase 8 iOS 被控端独立可行性评估

每次只推进一个阶段。后续阶段只有在当前阶段的验收证据齐全后才开始。

## 当前非目标

- 不绕过越狱、Root、DRM 或系统安全策略。
- 不把 iOS 系统级远程触控写成已实现能力。
- 不在 Phase 0 宣称真实设备、媒体链路、权限流程或互联网会话已经通过验证。

