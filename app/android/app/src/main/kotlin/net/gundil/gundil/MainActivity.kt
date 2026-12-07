package net.gundil.gundil

import android.app.Activity
import android.content.Intent
import android.net.VpnService
import android.os.Handler
import android.os.Looper
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel
import java.util.concurrent.Executors
import mobile.Mobile

class MainActivity : FlutterActivity() {
    private val io = Executors.newSingleThreadExecutor()
    private val main = Handler(Looper.getMainLooper())
    private var pendingUp: MethodChannel.Result? = null

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        Mobile.init(filesDir.absolutePath)
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "gundil/core")
            .setMethodCallHandler { call, result ->
                when (call.method) {
                    "call" -> background(result) {
                        Mobile.call(
                            call.argument<String>("method") ?: "GET",
                            call.argument<String>("path") ?: "/",
                            call.argument<String>("body") ?: ""
                        )
                    }
                    "up" -> up(result)
                    "down" -> background(result) {
                        val r = Mobile.call("POST", "/api/down", "")
                        stopService(Intent(this, GundilVpnService::class.java))
                        r
                    }
                    else -> result.notImplemented()
                }
            }
    }

    private fun background(result: MethodChannel.Result, work: () -> String) {
        io.execute {
            val out = try {
                work()
            } catch (e: Exception) {
                "{\"error\":\"${e.message?.replace("\"", "'")}\"}"
            }
            main.post { result.success(out) }
        }
    }

    private fun up(result: MethodChannel.Result) {
        val consent = VpnService.prepare(this)
        if (consent == null) {
            startCore(result)
        } else {
            pendingUp = result
            @Suppress("DEPRECATION")
            startActivityForResult(consent, REQ_VPN)
        }
    }

    private fun startCore(result: MethodChannel.Result) {
        startService(Intent(this, GundilVpnService::class.java))
        background(result) {
            // Wait until the service has registered itself with the core.
            var waited = 0
            while (GundilVpnService.instance == null && waited < 5000) {
                Thread.sleep(100)
                waited += 100
            }
            if (GundilVpnService.instance == null) {
                "{\"error\":\"VPN service did not start\"}"
            } else {
                Mobile.call("POST", "/api/up", "")
            }
        }
    }

    @Deprecated("Deprecated in Java")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode != REQ_VPN) return
        val r = pendingUp ?: return
        pendingUp = null
        if (resultCode == Activity.RESULT_OK) {
            startCore(r)
        } else {
            r.success("{\"error\":\"VPN permission was denied\"}")
        }
    }

    companion object {
        private const val REQ_VPN = 4164
    }
}
