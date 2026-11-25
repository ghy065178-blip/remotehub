# 当前开发状态

## 当前阶段
Phase 0 已完成

## 已完成
- Phase 0 设计规范、实现计划和路线原文已纳入仓库
- 需求、架构、协议、安全、平台矩阵、性能和测试边界已冻结
- C++20 协议核心已实现输入事件 JSON 编码、解码、字段校验和会话状态迁移
- Go 信令服务骨架已实现健康检查和版本端点
- 文档验证器和 GitHub Actions 三平台矩阵已实现
- README 已写入项目用途、阶段入口和限制
- 私有 GitHub 仓库已创建并上传：<https://github.com/ghy065178-blip/remote-control>

## 验证命令

本地环境：

- `python3 scripts/validate_docs.py`
- `make test`
- C++ AddressSanitizer 和 UndefinedBehaviorSanitizer 版本的协议测试
- `make ci` 的文档与 C++ 部分

GitHub Actions：

- Workflow run `45661046950`
- 提交 `aa22302dd5288f1f7d16e92cde89a2b67449fc6c`
- `ubuntu-latest`、`macos-latest`、`windows-latest`
- CMake 配置、C++ 构建、CTest、Go 格式、Go 测试和 Go 构建

## 验证结果

- 文档验证：PASS，输出 `documentation checks passed`
- C++ 协议测试：PASS，输出 `all protocol tests passed`
- C++ Sanitizer 测试：PASS
- GitHub Actions 三个平台：PASS
- GitHub Actions Go 服务测试和构建：PASS
- 真实设备、屏幕采集、编码、解码、输入注入、权限流程、TURN、媒体链路和互联网会话：未测试

## 已知限制

- Phase 0 只提供协议核心和信令服务健康端点，不是可用的远程控制产品
- 尚未实现平台采集、硬件编码、解码、GPU 渲染、原生输入注入、账号、设备注册、ICE、TURN、移动端或用户界面
- 当前机器没有 CMake 和 Go 工具链，本地完整服务测试由 GitHub Actions 完成
- 尚无首批真实设备矩阵和最低系统版本，平台表中的证据状态仍为 `not tested`
- iOS 系统级远程触控仍属于 Phase 8 独立可行性评估

## 下一步

只有在补充首批测试设备、最低系统版本并批准 Phase 1 Windows 局域网闭环范围后，才进入 Phase 1。Phase 1 的验收必须新增可重复的 Windows 采集、编码、解码、渲染、输入和 10 分钟稳定性证据。
