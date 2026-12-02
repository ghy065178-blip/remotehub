import Foundation

struct ModeAvailability: Codable {
    let available: Bool
    let reasons: [String]?
    let warnings: [String]?
}

struct RustDeskStatus: Codable {
    let installed: String
    let peerID: String
    let online: Bool

    enum CodingKeys: String, CodingKey {
        case installed
        case peerID = "peer_id"
        case online
    }
}

struct SunshineStatus: Codable {
    let installed: String
    let hostID: String
    let running: Bool

    enum CodingKeys: String, CodingKey {
        case installed
        case hostID = "host_id"
        case running
    }
}

struct DeviceCapabilities: Codable {
    let encoderName: String?
    let maxWidth: Int
    let maxHeight: Int
    let maxFPS: Int

    enum CodingKeys: String, CodingKey {
        case encoderName = "encoder_name"
        case maxWidth = "max_width"
        case maxHeight = "max_height"
        case maxFPS = "max_fps"
    }
}

struct DeviceRecord: Codable, Identifiable {
    var id: String { deviceID }
    let deviceID: String
    let name: String
    let platform: String
    let online: Bool
    let revoked: Bool
    let rustdesk: RustDeskStatus
    let sunshine: SunshineStatus
    let capabilities: DeviceCapabilities
    let modes: [String: ModeAvailability]?

    enum CodingKeys: String, CodingKey {
        case deviceID = "device_id"
        case name, platform, online, revoked, rustdesk, sunshine, capabilities, modes
    }
}

struct DeviceListResponse: Codable {
    let devices: [DeviceRecord]
}

struct SessionRecord: Codable {
    let sessionID: String
    let state: String
    let errorCode: String?

    enum CodingKeys: String, CodingKey {
        case sessionID = "session_id"
        case state
        case errorCode = "error_code"
    }
}

struct SessionTicket: Codable {
    let sessionID: String
    let mode: String
    let targetPeerID: String?
    let targetHostIP: String?
    let networkPath: String?
    let pairRequired: Bool?
    let pairingPIN: String?

    enum CodingKeys: String, CodingKey {
        case sessionID = "session_id"
        case mode
        case targetPeerID = "target_peer_id"
        case targetHostIP = "target_host_ip"
        case networkPath = "network_path"
        case pairRequired = "pair_required"
        case pairingPIN = "pairing_pin"
    }
}
