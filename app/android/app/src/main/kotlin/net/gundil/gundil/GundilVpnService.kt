package net.gundil.gundil

import android.content.Intent
import android.net.VpnService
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
        return START_NOT_STICKY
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
        Mobile.call("POST", "/api/down", "")
        stopSelf()
    }

    override fun onDestroy() {
        instance = null
        Mobile.setPlatform(null)
        super.onDestroy()
    }

    companion object {
        private const val TAG = "GundilVpn"
        @Volatile
        var instance: GundilVpnService? = null
    }
}
