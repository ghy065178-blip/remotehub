# 当前开发状态

## 当前阶段
Phase 0

## 已完成
- Phase 0 设计规范已提交
- Phase 0 实现计划已提交
- 需求、架构、安全、平台、性能和测试边界已冻结
- C++20 协议核心与本地 Make 测试入口已实现
- Go 信令服务骨架、文档验证器和 GitHub Actions 工作流已实现

## 验证命令
- python3 scripts/validate_docs.py
- make test
- cd server/signaling && go test ./...
- cmake -S . -B build -DCMAKE_BUILD_TYPE=Release
- cmake --build build --parallel
- ctest --test-dir build --output-on-failure

## 验证结果
- 文档验证：已通过，输出 documentation checks passed
- C++ 协议测试：已通过，本地输出 all protocol tests passed
- Go 服务测试：当前机器未安装 go，待 CI 验证
- CMake 构建：当前机器未安装 cmake，待 CI 验证
- 真实设备和媒体链路：未测试

## 已知限制
- 尚未实现平台采集、编码、解码、输入注入、账号、TURN 或用户界面
- 当前机器没有 CMake 和 Go 工具链
- 尚无真实设备矩阵和平台运行证据
- HTTP 服务只提供健康和版本端点，不是信令服务实现

## 下一步
- 补跑 Phase 0 文档验证
- 通过 GitHub Actions 完成 CMake、C++、Go 和三平台矩阵验证
- 只有上述证据齐全后才进入 Phase 1

