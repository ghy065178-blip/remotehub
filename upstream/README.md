# 上游项目版本与构建清单 (Upstream Pinning Registry)

本项目采用 **侧车进程 + 适配器（Sidecar + Adapter）** 架构融合以下开源上游项目，所有上游项目均不修改核心媒体或传输协议，不通过 Git Submodule 直接混入构建树，而是通过 `upstream/manifest.json` 固定到经过核验的 Release Tag 与 40 位 Commit SHA，并由 `scripts/fetch_upstream.py` 按需拉取至 `.cache/upstream-src/`。

## 1. 固定版本清单

| 名称 | 仓库地址 | 角色 | 固定 Tag | 固定 Commit | 许可证 | 本地补丁 |
|---|---|---|---|---|---|---|
| `rustdesk` | https://github.com/rustdesk/rustdesk | 通用远程协助控制端/被控端 | `1.5.3` | `95cca3f661f635b3cc85c04935fe8d96d8f432ef` | `AGPL-3.0-only` | 无 |
| `rustdesk-server` | https://github.com/rustdesk/rustdesk-server | `hbbs`/`hbbr` 会合与中继服务 | `1.1.16` | `73523b31cfd25d77dee862e6fc9f5e1fb5e485ef` | `AGPL-3.0-only` | 无 |
| `sunshine` | https://github.com/LizardByte/Sunshine | 高刷新桌面流被控端 | `v2026.914.233613` | `63d35f702ee9e362e43263742981836ec0710384` | `GPL-3.0-only` | 无 |
| `moonlight-qt` | https://github.com/moonlight-stream/moonlight-qt | 桌面高刷新控制端 | `v6.2.0` | `de2467e433821664cdd2224aad8c89a625be1ad9` | `GPL-3.0-only` | 无 |
| `moonlight-android` | https://github.com/moonlight-stream/moonlight-android | Android 高刷新控制端参考 | `v12.2` | `b48494cb96bff23d8886c4775cc4f39a1075495d` | `GPL-3.0-only` | 无 |
| `moonlight-ios` | https://github.com/moonlight-stream/moonlight-ios | iOS 高刷新控制端参考 | `v3.0.0` | `15fe5a06c29dbca9a8e0414e4f0e1d60b8fb6cb3` | `GPL-3.0-only` | 无 |
| `moonlight-common-c` | https://github.com/moonlight-stream/moonlight-common-c | GameStream 协议 C 核心参考 | `commit-ff760406382a` | `ff760406382ab819c1d371e954ac6a3de4f9984a` | `GPL-3.0-only` | 无 |

## 2. 平台范围与构建依赖

| 项目 | 目标平台 | 构建依赖 |
|---|---|---|
| `rustdesk` | Windows, macOS, Linux, Android, iOS | Rust, Flutter, CMake, vcpkg, clang, Windows SDK / Xcode |
| `rustdesk-server` | Linux, Windows, macOS (Docker / 二进制) | Rust, Cargo |
| `sunshine` | Windows, macOS, Linux | CMake, C++20, FFmpeg, Boost, OpenSSL, Node.js, Windows SDK / Xcode |
| `moonlight-qt` | Windows, macOS, Linux | Qt 6, CMake / qmake, FFmpeg, SDL2, OpenSSL, Windows SDK / Xcode |
| `moonlight-android` | Android | Android SDK, Android NDK, Gradle, JDK |
| `moonlight-ios` | iOS | Xcode, iOS SDK, Swift / Objective-C |
| `moonlight-common-c` | 跨平台 C 库 | CMake, C 编译器, OpenSSL, enet |

本仓库自身控制面、Host Agent 与统一控制台 CLI 使用 **Go 1.22+**（仅标准库，无外部依赖），核心协议骨架使用 **C++20 / CMake**。

## 3. 校验与升级流程

1. 校验清单、许可证文件及本地缓存一致性：
   ```bash
   python3 scripts/check_upstream_versions.py
   ```
2. 按清单重新拉取固定版本的上游源码并同步许可证文件：
   ```bash
   python3 scripts/fetch_upstream.py
   ```
3. 升级某个上游版本时：
   - 更新 `upstream/manifest.json` 中的 `tag` 与 `commit`（40 位 SHA）。
   - 重新运行 `python3 scripts/fetch_upstream.py --name <name>` 与 `python3 scripts/check_upstream_versions.py`。
   - 核实适配器接口变化并同步更新 `host-agent/*-adapter/profiles/*.json` 与 `docs/adapters.md`。
   - 严禁使用 `latest`、`main`、`master` 或 `nightly` 等浮动引用。

## 4. 本地补丁记录

当前所有上游项目 **本地补丁数量为 0**。任何未来新增补丁必须在此登记上游版本、修改原因、影响范围和回移上游评估。
