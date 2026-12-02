package io.remotehub.mobile

import android.app.Activity
import android.content.Context
import android.content.Intent
import android.media.projection.MediaProjectionManager
import android.os.Bundle
import android.provider.Settings
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import android.widget.Toast
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.lifecycle.lifecycleScope
import io.remotehub.mobile.host.RemoteHubAccessibilityService
import io.remotehub.mobile.host.ScreenShareForegroundService
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

class MainActivity : AppCompatActivity() {
    private lateinit var hubInput: EditText
    private lateinit var tokenInput: EditText
    private lateinit var statusText: TextView
    private lateinit var devicesContainer: LinearLayout

    private val projectionLauncher = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult()
    ) { res ->
        if (res.resultCode == Activity.RESULT_OK && res.data != null) {
            val svc = Intent(this, ScreenShareForegroundService::class.java).apply {
                putExtra(ScreenShareForegroundService.EXTRA_RESULT_CODE, res.resultCode)
                putExtra(ScreenShareForegroundService.EXTRA_RESULT_DATA, res.data)
                putExtra(ScreenShareForegroundService.EXTRA_HUB_URL, hubInput.text.toString().trim())
                putExtra(ScreenShareForegroundService.EXTRA_TOKEN, tokenInput.text.toString().trim())
            }
            startForegroundService(svc)
            Toast.makeText(this, "已启动 Android 有人值守屏幕共享前台服务", Toast.LENGTH_SHORT).show()
            updateHostPermissionStatus()
        } else {
            Toast.makeText(this, "用户取消了屏幕共享授权", Toast.LENGTH_SHORT).show()
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val prefs = getSharedPreferences("remotehub", Context.MODE_PRIVATE)
        val root = ScrollView(this)
        val col = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(36, 48, 36, 48)
        }
        root.addView(col)

        col.addView(TextView(this).apply {
            text = "RemoteHub 双栈远程控制 (Android)"
            textSize = 20f
        })

        hubInput = EditText(this).apply {
            hint = "Hub API 地址 (例如 https://hub.example.com)"
            setText(prefs.getString("hub_url", "http://192.168.1.10:8780"))
        }
        tokenInput = EditText(this).apply {
            hint = "Operator Token"
            setText(prefs.getString("token", ""))
        }
        col.addView(hubInput)
        col.addView(tokenInput)

        col.addView(Button(this).apply {
            text = "保存并刷新设备目录"
            setOnClickListener {
                prefs.edit()
                    .putString("hub_url", hubInput.text.toString().trim())
                    .putString("token", tokenInput.text.toString().trim())
                    .apply()
                refreshDevices()
            }
        })

        statusText = TextView(this).apply { setPadding(0, 16, 0, 16) }
        col.addView(statusText)

        col.addView(Button(this).apply {
            text = "开启 Android 被控端屏幕共享 (MediaProjection)"
            setOnClickListener {
                val mgr = getSystemService(Context.MEDIA_PROJECTION_SERVICE) as MediaProjectionManager
                projectionLauncher.launch(mgr.createScreenCaptureIntent())
            }
        })

        col.addView(Button(this).apply {
            text = "检查并打开无障碍权限 (AccessibilityService)"
            setOnClickListener {
                startActivity(Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS))
            }
        })

        devicesContainer = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(0, 24, 0, 24)
        }
        col.addView(devicesContainer)

        setContentView(root)
        updateHostPermissionStatus()
    }

    override fun onResume() {
        super.onResume()
        updateHostPermissionStatus()
    }

    private fun updateHostPermissionStatus() {
        val proj = if (ScreenShareForegroundService.isSharing) "已授权运行中" else "未授权"
        val acc = if (RemoteHubAccessibilityService.isEnabled()) "已启用" else "未启用"
        statusText.text = "本机被控权限状态：MediaProjection=$proj | AccessibilityService=$acc"
    }

    private fun refreshDevices() {
        val client = HubApiClient(hubInput.text.toString().trim(), tokenInput.text.toString().trim())
        lifecycleScope.launch {
            runCatching { client.listDevices() }
                .onSuccess { renderDevices(client, it) }
                .onFailure {
                    Toast.makeText(this@MainActivity, "加载失败: ${it.message}", Toast.LENGTH_LONG).show()
                }
        }
    }

    private fun renderDevices(client: HubApiClient, devices: List<DeviceSummary>) {
        devicesContainer.removeAllViews()
        if (devices.isEmpty()) {
            devicesContainer.addView(TextView(this).apply { text = "暂无在线设备" })
            return
        }
        for (d in devices) {
            val card = LinearLayout(this).apply {
                orientation = LinearLayout.VERTICAL
                setPadding(24, 24, 24, 24)
            }
            card.addView(TextView(this).apply {
                text = "${d.name} (${d.platform}) - ${if (d.online) "在线" else "离线"}\n" +
                    "编码器: ${d.encoderName} | 最大刷新率: ${if (d.maxFps > 0) "${d.maxFps}Hz" else "未知"}"
            })
            card.addView(Button(this).apply {
                text = if (d.support.available) "普通远程协助 (RustDesk)" else "普通协助不可用 (${d.support.reasons.joinToString()})"
                isEnabled = d.support.available
                setOnClickListener { startSession(client, d.deviceId, "support", 60, 12_000_000L) }
            })
            card.addView(Button(this).apply {
                text = if (d.highFps.available) "高刷新 1080p/120 (Moonlight)" else "高刷新不可用 (${d.highFps.reasons.joinToString()})"
                isEnabled = d.highFps.available
                setOnClickListener { startSession(client, d.deviceId, "high_fps", 120, 30_000_000L) }
            })
            devicesContainer.addView(card)
        }
    }

    private fun startSession(client: HubApiClient, deviceId: String, mode: String, fps: Int, bitrate: Long) {
        lifecycleScope.launch {
            Toast.makeText(this@MainActivity, "等待目标设备确认…", Toast.LENGTH_SHORT).show()
            runCatching {
                val sid = client.createAndPrepareSession(deviceId, mode, fps, bitrate)
                repeat(120) {
                    val (state, errCode) = client.getSessionState(sid)
                    if (state == "approved") {
                        val ticket = client.startSession(sid)
                        if (mode == "support") {
                            if (!ExternalLauncher.launchRustDesk(this@MainActivity, ticket.targetPeerId)) {
                                Toast.makeText(this@MainActivity, "未安装 RustDesk Android 客户端", Toast.LENGTH_LONG).show()
                            }
                        } else {
                            val pinMsg = if (ticket.pairRequired && ticket.pairingPin.isNotBlank()) {
                                "（一次性 PIN: ${ticket.pairingPin}）"
                            } else ""
                            ExternalLauncher.launchMoonlight(this@MainActivity, ticket.targetHostIp)
                            Toast.makeText(this@MainActivity, "已复制主机 IP ${ticket.targetHostIp} $pinMsg", Toast.LENGTH_LONG).show()
                        }
                        return@launch
                    }
                    if (state == "failed" || state == "ended") {
                        error("会话失败: $errCode")
                    }
                    delay(1000)
                }
                error("等待目标确认超时")
            }.onFailure {
                Toast.makeText(this@MainActivity, it.message ?: "启动失败", Toast.LENGTH_LONG).show()
            }
        }
    }
}
