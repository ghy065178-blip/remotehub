import SwiftUI
import ReplayKit

struct ContentView: View {
    @AppStorage("hub_url") private var hubURL: String = "http://192.168.1.10:8780"
    @AppStorage("operator_token") private var token: String = ""

    @State private var devices: [DeviceRecord] = []
    @State private var statusMessage: String = "请配置 Hub 地址与令牌后刷新"
    @State private var activeSessionID: String?
    @State private var handoffMessage: String?

    var body: some View {
        TabView {
            NavigationStack {
                List {
                    Section("控制面连接") {
                        TextField("Hub URL", text: $hubURL)
                            .textInputAutocapitalization(.never)
                            .autocorrectionDisabled()
                        SecureField("Operator Token", text: $token)
                        Button("刷新设备目录") {
                            Task { await loadDevices() }
                        }
                    }

                    if let msg = handoffMessage {
                        Section("会话状态") {
                            Text(msg).font(.footnote)
                            if let sid = activeSessionID {
                                Button("停止会话并释放租约", role: .destructive) {
                                    Task { await stopSession(id: sid) }
                                }
                            }
                        }
                    }

                    Section("设备列表 (\(devices.count))") {
                        if devices.isEmpty {
                            Text(statusMessage).foregroundStyle(.secondary)
                        }
                        ForEach(devices) { dev in
                            VStack(alignment: .leading, spacing: 8) {
                                HStack {
                                    Text(dev.name).font(.headline)
                                    Spacer()
                                    Text(dev.online ? "在线" : "离线")
                                        .font(.caption)
                                        .foregroundStyle(dev.online ? .green : .red)
                                }
                                Text("平台: \(dev.platform) · 编码器: \(dev.capabilities.encoderName ?? "未知") · 最大刷新率: \(dev.capabilities.maxFPS > 0 ? "\(dev.capabilities.maxFPS)Hz" : "未知")")
                                    .font(.caption)
                                    .foregroundStyle(.secondary)

                                let supAvail = dev.modes?["support"]?.available ?? false
                                let hfAvail = dev.modes?["high_fps"]?.available ?? false

                                HStack {
                                    Button("普通远程协助") {
                                        Task { await connect(device: dev, mode: "support", fps: 60, bitrate: 12_000_000) }
                                    }
                                    .buttonStyle(.borderedProminent)
                                    .disabled(!supAvail)

                                    Button("高刷新 120Hz") {
                                        Task { await connect(device: dev, mode: "high_fps", fps: 120, bitrate: 30_000_000) }
                                    }
                                    .buttonStyle(.bordered)
                                    .disabled(!hfAvail)
                                }
                            }
                            .padding(.vertical, 4)
                        }
                    }
                }
                .navigationTitle("RemoteHub")
            }
            .tabItem {
                Label("控制端", systemImage: "desktopcomputer")
            }

            NavigationStack {
                VStack(alignment: .leading, spacing: 16) {
                    Text("iOS 被控端能力边界说明")
                        .font(.title3.bold())
                    Text("• 首阶段仅支持基于 ReplayKit 的屏幕共享与查看验证。")
                    Text("• 普通 App Store 应用不具备系统级跨应用远程触控注入权限，本项目不将其纳入承诺。")
                    Text("• 如需系统级 iOS 远程控制，请使用 Apple 原生替代路径（FaceTime 远程控制或 macOS iPhone Mirroring）。")
                        .foregroundStyle(.secondary)
                    Spacer()
                }
                .padding()
                .navigationTitle("屏幕查看边界")
            }
            .tabItem {
                Label("iOS 边界", systemImage: "iphone")
            }
        }
    }

    private func loadDevices() async {
        let client = HubAPIClient(baseURL: hubURL, token: token)
        do {
            devices = try await client.listDevices()
            statusMessage = devices.isEmpty ? "暂无已注册设备" : ""
        } catch {
            statusMessage = "加载失败：\(error.localizedDescription)"
        }
    }

    private func connect(device: DeviceRecord, mode: String, fps: Int, bitrate: Int64) async {
        let client = HubAPIClient(baseURL: hubURL, token: token)
        handoffMessage = "正在等待目标设备 \(device.name) 确认…"
        do {
            let sid = try await client.createAndPrepareSession(deviceID: device.deviceID, mode: mode, fps: fps, bitrateBPS: bitrate)
            activeSessionID = sid
            for _ in 0..<120 {
                let s = try await client.getSession(id: sid)
                if s.state == "approved" {
                    let ticket = try await client.startSession(id: sid)
                    if mode == "support", let peer = ticket.targetPeerID {
                        _ = await ExternalLauncher.openRustDesk(peerID: peer)
                        handoffMessage = "已通过 rustdesk:// 拉起连接（Peer ID: \(peer)）"
                    } else if let hostIP = ticket.targetHostIP {
                        await ExternalLauncher.prepareMoonlightHandoff(hostIP: hostIP)
                        let pinNote = (ticket.pairRequired == true && !(ticket.pairingPIN ?? "").isEmpty)
                            ? "，一次性配对 PIN：\(ticket.pairingPIN!)"
                            : ""
                        handoffMessage = "已复制主机 IP \(hostIP)（路径：\(ticket.networkPath ?? "unknown")）\(pinNote)，请在 Moonlight 中连接。"
                    }
                    return
                }
                if s.state == "failed" || s.state == "ended" {
                    handoffMessage = "会话已结束：\(s.errorCode ?? s.state)"
                    activeSessionID = nil
                    return
                }
                try await Task.sleep(nanoseconds: 1_000_000_000)
            }
            handoffMessage = "等待目标端确认超时"
        } catch {
            handoffMessage = "发起失败：\(error.localizedDescription)"
        }
    }

    private func stopSession(id: String) async {
        let client = HubAPIClient(baseURL: hubURL, token: token)
        try? await client.stopSession(id: id)
        activeSessionID = nil
        handoffMessage = "已请求停止会话 \(id) 并释放显示器租约。"
    }
}
