import Foundation

enum HubAPIError: LocalizedError {
    case invalidURL
    case httpError(Int, String)

    var errorDescription: String? {
        switch self {
        case .invalidURL: return "无效的 Hub 地址"
        case .httpError(let code, let body): return "HTTP \(code): \(body)"
        }
    }
}

final class HubAPIClient {
    private let baseURL: String
    private let token: String

    init(baseURL: String, token: String) {
        self.baseURL = baseURL.trimmingCharacters(in: CharacterSet(charactersIn: "/"))
        self.token = token
    }

    private func send<T: Decodable>(method: String, path: String, body: [String: Any]? = nil) async throws -> T {
        guard let url = URL(string: baseURL + path) else { throw HubAPIError.invalidURL }
        var req = URLRequest(url: url)
        req.httpMethod = method
        req.setValue("application/json", forHTTPHeaderField: "Accept")
        if !token.isEmpty {
            req.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        if let body = body {
            req.setValue("application/json", forHTTPHeaderField: "Content-Type")
            req.httpBody = try JSONSerialization.data(withJSONObject: body)
        }
        let (data, response) = try await URLSession.shared.data(for: req)
        if let http = response as? HTTPURLResponse, http.statusCode >= 400 {
            throw HubAPIError.httpError(http.statusCode, String(data: data, encoding: .utf8) ?? "")
        }
        return try JSONDecoder().decode(T.self, from: data)
    }

    func listDevices() async throws -> [DeviceRecord] {
        let resp: DeviceListResponse = try await send(method: "GET", path: "/v1/devices")
        return resp.devices
    }

    func createAndPrepareSession(deviceID: String, mode: String, fps: Int, bitrateBPS: Int64) async throws -> String {
        let body: [String: Any] = [
            "device_id": deviceID,
            "controller_device_id": "ios-mobile",
            "controller_name": "iOS",
            "mode": mode,
            "requested_resolution": "1920x1080",
            "requested_fps": fps,
            "requested_bitrate_bps": bitrateBPS,
            "permissions": ["view": true, "input": true]
        ]
        let created: SessionRecord = try await send(method: "POST", path: "/v1/sessions", body: body)
        let _: SessionRecord = try await send(method: "POST", path: "/v1/sessions/\(created.sessionID)/prepare", body: [:])
        return created.sessionID
    }

    func getSession(id: String) async throws -> SessionRecord {
        try await send(method: "GET", path: "/v1/sessions/\(id)")
    }

    func startSession(id: String) async throws -> SessionTicket {
        try await send(method: "POST", path: "/v1/sessions/\(id)/start", body: [:])
    }

    func stopSession(id: String) async throws {
        let _: SessionRecord = try await send(method: "POST", path: "/v1/sessions/\(id)/stop", body: ["reason": "ios_stop"])
    }
}
