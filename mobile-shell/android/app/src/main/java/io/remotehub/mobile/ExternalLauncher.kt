package io.remotehub.mobile

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.net.Uri

object ExternalLauncher {
    private val peerIdRegex = Regex("^[0-9A-Za-z_-]{1,64}$")

    // Launches RustDesk Android via verified rustdesk://<peer_id> URI scheme without any password.
    fun launchRustDesk(context: Context, peerId: String, requestApproval: Boolean = false): Boolean {
        if (!peerIdRegex.matches(peerId)) return false
        val uriStr = if (requestApproval) {
            "rustdesk://$peerId?request-approval=true"
        } else {
            "rustdesk://$peerId"
        }
        val intent = Intent(Intent.ACTION_VIEW, Uri.parse(uriStr)).apply {
            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        }
        return try {
            context.startActivity(intent)
            true
        } catch (_: Exception) {
            false
        }
    }

    // Launches Moonlight Android (com.limelight) after copying host IP so the user can connect over LAN/IPv6/WireGuard.
    fun launchMoonlight(context: Context, hostIp: String): Boolean {
        val clipboard = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
        clipboard.setPrimaryClip(ClipData.newPlainText("Sunshine Host", hostIp))
        val launchIntent = context.packageManager.getLaunchIntentForPackage("com.limelight")
            ?: return false
        launchIntent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        return try {
            context.startActivity(launchIntent)
            true
        } catch (_: Exception) {
            false
        }
    }
}
