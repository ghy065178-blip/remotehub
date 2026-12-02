package io.remotehub.mobile

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject
import java.io.BufferedReader
import java.io.InputStreamReader
import java.io.OutputStreamWriter
import java.net.HttpURLConnection
import java.net.URL

data class ModeAvailability(
    val available: Boolean,
    val reasons: List<String>,
    val warnings: List<String>
)

data class DeviceSummary(
    val deviceId: String,
    val name: String,
    val platform: String,
    val online: Boolean,
    val rustdeskPeerId: String,
    val sunshineRunning: Boolean,
    val encoderName: String,
    val maxFps: Int,
    val support: ModeAvailability,
    val highFps: ModeAvailability
)

data class SessionTicket(
    val sessionId: String,
    val mode: String,
    val targetPeerId: String,
    val targetHostIp: String,
    val networkPath: String,
    val pairRequired: Boolean,
    val pairingPin: String
)

class HubApiClient(
    private val baseUrl: String,
    private val token: String
) {
    private val cleanBase = baseUrl.trimEnd('/')

    private suspend fun request(method: String, path: String, body: JSONObject? = null): JSONObject =
        withContext(Dispatchers.IO) {
            val conn = (URL("$cleanBase$path").openConnection() as HttpURLConnection).apply {
                requestMethod = method
                connectTimeout = 10_000
                readTimeout = 15_000
                setRequestProperty("Accept", "application/json")
                if (token.isNotBlank()) {
                    setRequestProperty("Authorization", "Bearer $token")
                }
                if (body != null) {
                    doOutput = true
                    setRequestProperty("Content-Type", "application/json")
                }
            }
            try {
                if (body != null) {
                    OutputStreamWriter(conn.outputStream, Charsets.UTF_8).use { it.write(body.toString()) }
                }
                val code = conn.responseCode
                val stream = if (code >= 400) conn.errorStream else conn.inputStream
                val text = stream?.let { BufferedReader(InputStreamReader(it, Charsets.UTF_8)).readText() }.orEmpty()
                val json = if (text.isNotBlank()) JSONObject(text) else JSONObject()
                if (code >= 400) {
                    val errCode = json.optString("error", "http_$code")
                    throw IllegalStateException("$errCode (${json.optString("detail")})")
                }
                json
            } finally {
                conn.disconnect()
            }
        }

    suspend fun listDevices(): List<DeviceSummary> {
        val obj = request("GET", "/v1/devices")
        val arr = obj.optJSONArray("devices") ?: JSONArray()
        val out = mutableListOf<DeviceSummary>()
        for (i in 0 until arr.length()) {
            val d = arr.getJSONObject(i)
            val rd = d.optJSONObject("rustdesk") ?: JSONObject()
            val sun = d.optJSONObject("sunshine") ?: JSONObject()
            val caps = d.optJSONObject("capabilities") ?: JSONObject()
            val modes = d.optJSONObject("modes") ?: JSONObject()
            out.add(
                DeviceSummary(
                    deviceId = d.getString("device_id"),
                    name = d.optString("name", d.getString("device_id")),
                    platform = d.optString("platform", "unknown"),
                    online = d.optBoolean("online", false),
                    rustdeskPeerId = rd.optString("peer_id", ""),
                    sunshineRunning = sun.optBoolean("running", false),
                    encoderName = caps.optString("encoder_name", "未知"),
                    maxFps = caps.optInt("max_fps", 0),
                    support = parseMode(modes.optJSONObject("support")),
                    highFps = parseMode(modes.optJSONObject("high_fps"))
                )
            )
        }
        return out
    }

    suspend fun createAndPrepareSession(deviceId: String, mode: String, fps: Int, bitrateBps: Long): String {
        val body = JSONObject().apply {
            put("device_id", deviceId)
            put("controller_device_id", "android-mobile")
            put("controller_name", android.os.Build.MODEL ?: "android")
            put("mode", mode)
            put("requested_resolution", "1920x1080")
            put("requested_fps", fps)
            put("requested_bitrate_bps", bitrateBps)
            put("permissions", JSONObject().apply {
                put("view", true)
                put("input", true)
            })
        }
        val created = request("POST", "/v1/sessions", body)
        val sessionId = created.getString("session_id")
        request("POST", "/v1/sessions/$sessionId/prepare", JSONObject())
        return sessionId
    }

    suspend fun getSessionState(sessionId: String): Pair<String, String> {
        val s = request("GET", "/v1/sessions/$sessionId")
        return s.optString("state") to s.optString("error_code")
    }

    suspend fun startSession(sessionId: String): SessionTicket {
        val t = request("POST", "/v1/sessions/$sessionId/start", JSONObject())
        return SessionTicket(
            sessionId = t.optString("session_id", sessionId),
            mode = t.optString("mode"),
            targetPeerId = t.optString("target_peer_id"),
            targetHostIp = t.optString("target_host_ip"),
            networkPath = t.optString("network_path"),
            pairRequired = t.optBoolean("pair_required", false),
            pairingPin = t.optString("pairing_pin")
        )
    }

    suspend fun stopSession(sessionId: String, errorCode: String = "", reason: String = "mobile_stop") {
        val body = JSONObject().apply {
            put("reason", reason)
            if (errorCode.isNotBlank()) put("error_code", errorCode)
        }
        request("POST", "/v1/sessions/$sessionId/stop", body)
    }

    private fun parseMode(obj: JSONObject?): ModeAvailability {
        if (obj == null) return ModeAvailability(false, listOf("unknown"), emptyList())
        return ModeAvailability(
            available = obj.optBoolean("available", false),
            reasons = jsonStrings(obj.optJSONArray("reasons")),
            warnings = jsonStrings(obj.optJSONArray("warnings"))
        )
    }

    private fun jsonStrings(arr: JSONArray?): List<String> {
        if (arr == null) return emptyList()
        return (0 until arr.length()).map { arr.optString(it) }
    }
}
