package io.remotehub.mobile.host

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.Context
import android.content.Intent
import android.media.projection.MediaProjection
import android.media.projection.MediaProjectionManager
import android.os.Build
import android.os.IBinder
import io.remotehub.mobile.HubApiClient
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.launch

/**
 * Attended Android Host foreground service (D7).
 * Immediately stops the active Hub session with error_code="target_revoked"
 * when MediaProjection authorization is revoked by the user or system.
 */
class ScreenShareForegroundService : Service() {
    companion object {
        const val CHANNEL_ID = "remotehub_screen_share"
        const val EXTRA_RESULT_CODE = "result_code"
        const val EXTRA_RESULT_DATA = "result_data"
        const val EXTRA_HUB_URL = "hub_url"
        const val EXTRA_TOKEN = "token"
        const val EXTRA_SESSION_ID = "session_id"

        @Volatile
        var isSharing: Boolean = false
            private set
    }

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private var projection: MediaProjection? = null
    private var activeHubUrl: String = ""
    private var activeToken: String = ""
    private var activeSessionId: String = ""

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        ensureNotificationChannel()
        startForeground(1001, buildNotification())

        val resultCode = intent?.getIntExtra(EXTRA_RESULT_CODE, -1) ?: -1
        val resultData: Intent? = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            intent?.getParcelableExtra(EXTRA_RESULT_DATA, Intent::class.java)
        } else {
            @Suppress("DEPRECATION")
            intent?.getParcelableExtra(EXTRA_RESULT_DATA)
        }
        activeHubUrl = intent?.getStringExtra(EXTRA_HUB_URL).orEmpty()
        activeToken = intent?.getStringExtra(EXTRA_TOKEN).orEmpty()
        activeSessionId = intent?.getStringExtra(EXTRA_SESSION_ID).orEmpty()

        if (resultData == null) {
            stopSelf()
            return START_NOT_STICKY
        }

        val mgr = getSystemService(Context.MEDIA_PROJECTION_SERVICE) as MediaProjectionManager
        projection = mgr.getMediaProjection(resultCode, resultData)?.also { mp ->
            isSharing = true
            mp.registerCallback(object : MediaProjection.Callback() {
                override fun onStop() {
                    isSharing = false
                    notifyRevoked()
                    stopSelf()
                }
            }, null)
        }
        return START_NOT_STICKY
    }

    private fun notifyRevoked() {
        if (activeHubUrl.isBlank() || activeSessionId.isBlank()) return
        val client = HubApiClient(activeHubUrl, activeToken)
        scope.launch {
            runCatching {
                client.stopSession(activeSessionId, errorCode = "target_revoked", reason = "media_projection_revoked")
            }
        }
    }

    override fun onDestroy() {
        isSharing = false
        projection?.stop()
        projection = null
        scope.cancel()
        super.onDestroy()
    }

    private fun ensureNotificationChannel() {
        val mgr = getSystemService(NotificationManager::class.java)
        if (mgr.getNotificationChannel(CHANNEL_ID) == null) {
            mgr.createNotificationChannel(
                NotificationChannel(CHANNEL_ID, "RemoteHub 屏幕共享", NotificationManager.IMPORTANCE_LOW)
            )
        }
    }

    private fun buildNotification(): Notification {
        return Notification.Builder(this, CHANNEL_ID)
            .setContentTitle("RemoteHub 正在进行有人值守屏幕共享")
            .setContentText("随时可停止共享；撤回授权将立即中断会话")
            .setSmallIcon(android.R.drawable.ic_menu_view)
            .setOngoing(true)
            .build()
    }
}
