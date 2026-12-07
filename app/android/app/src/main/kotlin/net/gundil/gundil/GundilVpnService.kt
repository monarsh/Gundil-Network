package net.gundil.gundil

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Intent
import android.content.pm.ServiceInfo
import android.net.VpnService
import android.os.Build
import android.util.Log
import mobile.Mobile
import mobile.Platform

/**
 * Owns the Android VPN interface. The Go core calls establish() to get a tun
 * file descriptor, and calls it again when routes change.
 */
class GundilVpnService : VpnService(), Platform {

    override fun onCreate() {
        super.onCreate()
        Mobile.init(filesDir.absolutePath)
        Mobile.setPlatform(this)
        instance = this
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        goForeground()
        return START_NOT_STICKY
    }

    /** A foreground service with a notification stops Android from killing the VPN. */
    private fun goForeground() {
        try {
            val nm = getSystemService(NotificationManager::class.java)
            val b = if (Build.VERSION.SDK_INT >= 26) {
                nm.createNotificationChannel(
                    NotificationChannel(CHANNEL, "VPN status", NotificationManager.IMPORTANCE_LOW)
                )
                Notification.Builder(this, CHANNEL)
            } else {
                @Suppress("DEPRECATION")
                Notification.Builder(this)
            }
            val open = PendingIntent.getActivity(
                this, 0, Intent(this, MainActivity::class.java),
                PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
            )
            val n = b.setContentTitle("Gundil Network")
                .setContentText("Connected to your network")
                .setSmallIcon(R.mipmap.ic_launcher)
                .setContentIntent(open)
                .setOngoing(true)
                .build()
            if (Build.VERSION.SDK_INT >= 34) {
                startForeground(NOTIFY_ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE)
            } else {
                startForeground(NOTIFY_ID, n)
            }
        } catch (e: Exception) {
            Log.w(TAG, "foreground failed", e)
            Mobile.log("android: foreground service failed: ${e.message}")
        }
    }

    override fun establish(ip: String, routes: String): Long {
        return try {
            val b = Builder()
                .setSession("Gundil Network")
                .setMtu(1280)
                .addAddress(ip, 16)
                .addRoute("100.96.0.0", 16)
            for (r in routes.split(",")) {
                val parts = r.trim().split("/")
                if (parts.size == 2) {
                    try {
                        b.addRoute(parts[0], parts[1].toInt())
                    } catch (e: Exception) {
                        Log.w(TAG, "skip route $r: ${e.message}")
                    }
                }
            }
            // Keep the app's own WebRTC and relay traffic outside the tunnel.
            b.addDisallowedApplication(packageName)
            val pfd = b.establish() ?: return -1
            pfd.detachFd().toLong()
        } catch (e: Exception) {
            Log.e(TAG, "establish failed", e)
            -1
        }
    }

    override fun release() {
        // The Go core closes the file descriptor. The service stays for the next start.
    }

    override fun onRevoke() {
        // Another VPN app took over, or the user turned off the VPN in system settings.
        Mobile.log("android: VPN permission revoked (another VPN app, or system settings)")
        Mobile.call("POST", "/api/down", "")
        stopSelf()
    }

    override fun onDestroy() {
        Mobile.log("android: VPN service destroyed")
        instance = null
        Mobile.setPlatform(null)
        super.onDestroy()
    }

    companion object {
        private const val TAG = "GundilVpn"
        private const val CHANNEL = "vpn"
        private const val NOTIFY_ID = 1
        @Volatile
        var instance: GundilVpnService? = null
    }
}
