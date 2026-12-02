# Third-Party Notices and License Boundaries

本项目（RemoteHub 统一控制面、Host Agent 与统一控制台）通过 **独立进程（Sidecar）与适配层接口（CLI / 本地 Web API / URI）** 调度下列开源上游项目。本项目未将上述上游项目的源代码直接编译链接进统一控制面或 Agent 二进制中，也未修改上游核心媒体与传输协议。

## 上游项目清单与许可证

1. **RustDesk Client (`rustdesk/rustdesk`)**
   - 固定版本：`1.5.3` (`95cca3f661f635b3cc85c04935fe8d96d8f432ef`)
   - 源码地址：https://github.com/rustdesk/rustdesk
   - 许可证：`AGPL-3.0-only`（完整文本见 [upstream/licenses/rustdesk/LICENSE](upstream/licenses/rustdesk/LICENSE)）

2. **RustDesk Server OSS (`rustdesk/rustdesk-server`)**
   - 固定版本：`1.1.16` (`73523b31cfd25d77dee862e6fc9f5e1fb5e485ef`)
   - 源码地址：https://github.com/rustdesk/rustdesk-server
   - 许可证：`AGPL-3.0-only`（完整文本见 [upstream/licenses/rustdesk-server/LICENSE](upstream/licenses/rustdesk-server/LICENSE)）

3. **Sunshine (`LizardByte/Sunshine`)**
   - 固定版本：`v2026.914.233613` (`63d35f702ee9e362e43263742981836ec0710384`)
   - 源码地址：https://github.com/LizardByte/Sunshine
   - 许可证：`GPL-3.0-only`（完整文本见 [upstream/licenses/sunshine/LICENSE](upstream/licenses/sunshine/LICENSE)）

4. **Moonlight PC (`moonlight-stream/moonlight-qt`)**
   - 固定版本：`v6.2.0` (`de2467e433821664cdd2224aad8c89a625be1ad9`)
   - 源码地址：https://github.com/moonlight-stream/moonlight-qt
   - 许可证：`GPL-3.0-only`（完整文本见 [upstream/licenses/moonlight-qt/LICENSE](upstream/licenses/moonlight-qt/LICENSE)）

5. **Moonlight Android (`moonlight-stream/moonlight-android`)**
   - 固定版本：`v12.2` (`b48494cb96bff23d8886c4775cc4f39a1075495d`)
   - 源码地址：https://github.com/moonlight-stream/moonlight-android
   - 许可证：`GPL-3.0-only`（完整文本见 [upstream/licenses/moonlight-android/LICENSE](upstream/licenses/moonlight-android/LICENSE)）

6. **Moonlight iOS (`moonlight-stream/moonlight-ios`)**
   - 固定版本：`v3.0.0` (`15fe5a06c29dbca9a8e0414e4f0e1d60b8fb6cb3`)
   - 源码地址：https://github.com/moonlight-stream/moonlight-ios
   - 许可证：`GPL-3.0-only`（完整文本见 [upstream/licenses/moonlight-ios/LICENSE](upstream/licenses/moonlight-ios/LICENSE)）

7. **Moonlight Common C (`moonlight-stream/moonlight-common-c`)**
   - 固定版本：`commit-ff760406382a` (`ff760406382ab819c1d371e954ac6a3de4f9984a`)
   - 源码地址：https://github.com/moonlight-stream/moonlight-common-c
   - 许可证：`GPL-3.0-only`（完整文本见 [upstream/licenses/moonlight-common-c/LICENSE](upstream/licenses/moonlight-common-c/LICENSE)）

## 合规与分发审查提醒

- RustDesk 与 RustDesk Server OSS 采用 **AGPL-3.0**；Sunshine 与 Moonlight 系列采用 **GPL-3.0**。
- 独立进程运行可以降低代码级静态/动态链接耦合，但 **不自动免除** 安装包捆绑分发、署名保留、许可证附带以及 AGPL-3.0 下网络交互对应源码披露的法律义务。
- 任何商业化或对外统一打包发布前，必须由有权限的法务与合规负责人审查最终分发形态、服务部署边界与源码提供方式。
