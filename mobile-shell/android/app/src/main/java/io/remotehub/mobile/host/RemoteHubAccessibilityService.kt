package io.remotehub.mobile.host

import android.accessibilityservice.AccessibilityService
import android.accessibilityservice.GestureDescription
import android.graphics.Path
import android.view.accessibility.AccessibilityEvent

/**
 * Attended Android Host AccessibilityService (D7).
 * Provides touch injection only when explicitly enabled by the user in Android Settings.
 */
class RemoteHubAccessibilityService : AccessibilityService() {
    companion object {
        @Volatile
        var instance: RemoteHubAccessibilityService? = null
            private set

        @Volatile
        var onRevoked: (() -> Unit)? = null

        fun isEnabled(): Boolean = instance != null
    }

    override fun onServiceConnected() {
        super.onServiceConnected()
        instance = this
    }

    override fun onAccessibilityEvent(event: AccessibilityEvent?) {
        // No background observation outside active attended sessions.
    }

    override fun onInterrupt() {
        instance = null
        onRevoked?.invoke()
    }

    override fun onUnbind(intent: android.content.Intent?): Boolean {
        instance = null
        onRevoked?.invoke()
        return super.onUnbind(intent)
    }

    fun injectTap(x: Float, y: Float, durationMs: Long = 50L): Boolean {
        val path = Path().apply { moveTo(x, y) }
        val stroke = GestureDescription.StrokeDescription(path, 0L, durationMs)
        return dispatchGesture(GestureDescription.Builder().addStroke(stroke).build(), null, null)
    }
}
